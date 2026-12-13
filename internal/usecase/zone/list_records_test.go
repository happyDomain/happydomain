package zone_test

import (
	"net"
	"slices"
	"strings"
	"testing"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/helpers"
	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	"git.happydns.org/happyDomain/model"
	"git.happydns.org/happyDomain/services"
	"git.happydns.org/happyDomain/services/abstract"
	"git.happydns.org/happyDomain/services/providers/google"
)

func TestListRecords_SPFMerge_GSuiteOnly(t *testing.T) {
	gsuite := &google.GSuite{}
	gsuite.Initialize()

	domain := &happydns.Domain{DomainName: "example.com."}
	zone := &happydns.Zone{
		ZoneMeta: happydns.ZoneMeta{DefaultTTL: 3600},
		Services: map[happydns.Subdomain][]*happydns.Service{
			"": {
				{
					ServiceMeta: happydns.ServiceMeta{Domain: ""},
					Service:     gsuite,
				},
			},
		},
	}

	uc := zoneUC.NewListRecordsUsecase()
	records := uc.List(domain, zone)

	// Should have MX records + 1 merged SPF TXT record
	spfCount := 0
	for _, rr := range records {
		if txt, ok := rr.(*happydns.TXT); ok && strings.HasPrefix(txt.Txt, "v=spf1") {
			spfCount++
			if !strings.Contains(txt.Txt, "include:_spf.google.com") {
				t.Errorf("SPF record should contain Google include, got %q", txt.Txt)
			}
			if !strings.Contains(txt.Txt, "~all") {
				t.Errorf("SPF record should contain ~all, got %q", txt.Txt)
			}
		}
	}

	if spfCount != 1 {
		t.Errorf("expected 1 SPF record, got %d", spfCount)
	}
}

func TestListRecords_SPFMerge_SPFOnly(t *testing.T) {
	spfSvc := &svcs.SPF{
		Record: &happydns.TXT{
			Hdr: dns.RR_Header{Rrtype: dns.TypeTXT, Class: dns.ClassINET},
			Txt: "v=spf1 ip4:203.0.113.0/24 ~all",
		},
	}

	domain := &happydns.Domain{DomainName: "example.com."}
	zone := &happydns.Zone{
		ZoneMeta: happydns.ZoneMeta{DefaultTTL: 3600},
		Services: map[happydns.Subdomain][]*happydns.Service{
			"": {
				{
					ServiceMeta: happydns.ServiceMeta{Domain: ""},
					Service:     spfSvc,
				},
			},
		},
	}

	uc := zoneUC.NewListRecordsUsecase()
	records := uc.List(domain, zone)

	spfCount := 0
	for _, rr := range records {
		if txt, ok := rr.(*happydns.TXT); ok && strings.HasPrefix(txt.Txt, "v=spf1") {
			spfCount++
			if !strings.Contains(txt.Txt, "ip4:203.0.113.0/24") {
				t.Errorf("SPF record should contain ip4 directive, got %q", txt.Txt)
			}
		}
	}

	if spfCount != 1 {
		t.Errorf("expected 1 SPF record, got %d", spfCount)
	}
}

func TestListRecords_SPFMerge_GSuiteAndSPF(t *testing.T) {
	gsuite := &google.GSuite{}
	gsuite.Initialize()

	spfSvc := &svcs.SPF{
		Record: &happydns.TXT{
			Hdr: dns.RR_Header{Rrtype: dns.TypeTXT, Class: dns.ClassINET},
			Txt: "v=spf1 ip4:203.0.113.0/24 -all",
		},
	}

	domain := &happydns.Domain{DomainName: "example.com."}
	zone := &happydns.Zone{
		ZoneMeta: happydns.ZoneMeta{DefaultTTL: 3600},
		Services: map[happydns.Subdomain][]*happydns.Service{
			"": {
				{
					ServiceMeta: happydns.ServiceMeta{Domain: ""},
					Service:     gsuite,
				},
				{
					ServiceMeta: happydns.ServiceMeta{Domain: ""},
					Service:     spfSvc,
				},
			},
		},
	}

	uc := zoneUC.NewListRecordsUsecase()
	records := uc.List(domain, zone)

	// Count SPF records — should be exactly 1 merged record
	spfCount := 0
	var spfTxt string
	for _, rr := range records {
		if txt, ok := rr.(*happydns.TXT); ok && strings.HasPrefix(txt.Txt, "v=spf1") {
			spfCount++
			spfTxt = txt.Txt
		}
	}

	if spfCount != 1 {
		t.Fatalf("expected 1 SPF record, got %d", spfCount)
	}

	// Merged record should contain both directives
	if !strings.Contains(spfTxt, "include:_spf.google.com") {
		t.Errorf("merged SPF should contain Google include, got %q", spfTxt)
	}
	if !strings.Contains(spfTxt, "ip4:203.0.113.0/24") {
		t.Errorf("merged SPF should contain ip4 directive, got %q", spfTxt)
	}

	// Strictest policy wins: -all from SPF service > ~all from GSuite
	if !strings.HasSuffix(spfTxt, "-all") {
		t.Errorf("merged SPF should end with -all (strictest), got %q", spfTxt)
	}
}

// Services live in a map: the export must still come out in the same order.
func TestToZoneFile_Deterministic(t *testing.T) {
	server := func(sub, ip string) *happydns.Service {
		return &happydns.Service{ServiceMeta: happydns.ServiceMeta{Domain: sub}, Service: &abstract.Server{A: &dns.A{
			Hdr: dns.RR_Header{Rrtype: dns.TypeA, Class: dns.ClassINET},
			A:   net.ParseIP(ip),
		}}}
	}

	domain := &happydns.Domain{DomainName: "example.com."}
	zone := &happydns.Zone{
		ZoneMeta: happydns.ZoneMeta{DefaultTTL: 3600},
		Services: map[happydns.Subdomain][]*happydns.Service{
			"b.www": {server("b.www", "192.0.2.5")},
			"www":   {server("www", "192.0.2.4"), server("www", "192.0.2.3")},
			"mail":  {server("mail", "192.0.2.2")},
			"a":     {server("a", "192.0.2.1")},
			"": {
				server("", "192.0.2.10"),
				{Service: &abstract.Origin{
					SOA: &dns.SOA{
						Hdr:    dns.RR_Header{Rrtype: dns.TypeSOA, Class: dns.ClassINET},
						Ns:     "ns1.example.com.",
						Mbox:   "hostmaster.example.com.",
						Serial: 2026113001,
						Minttl: 3600,
					},
					NameServers: []*dns.NS{{
						Hdr: dns.RR_Header{Rrtype: dns.TypeNS, Class: dns.ClassINET},
						Ns:  "ns1.example.com.",
					}},
				}},
			},
		},
	}

	uc := zoneUC.NewListRecordsUsecase()
	first := uc.ToZoneFile(domain, zone)

	for range 50 {
		again := uc.ToZoneFile(domain, zone)
		if again != first {
			t.Fatalf("ToZoneFile is not deterministic:\n%s\nthen:\n%s", first, again)
		}
	}

	var owners []string
	for _, line := range strings.Split(strings.TrimSpace(first), "\n") {
		f := strings.Fields(line)
		owners = append(owners, f[0]+" "+f[3]+" "+f[len(f)-1])
	}
	want := []string{
		"example.com. SOA 3600",
		"example.com. NS ns1.example.com.",
		"example.com. A 192.0.2.10",
		"a.example.com. A 192.0.2.1",
		"mail.example.com. A 192.0.2.2",
		"www.example.com. A 192.0.2.3",
		"www.example.com. A 192.0.2.4",
		"b.www.example.com. A 192.0.2.5",
	}
	if strings.Join(owners, "\n") != strings.Join(want, "\n") {
		t.Errorf("unexpected order:\n%s\nwant:\n%s", strings.Join(owners, "\n"), strings.Join(want, "\n"))
	}
}

// exportFixture is a zone with names in and out of it, on and under the apex,
// and one record whose TTL is not the default one.
func exportFixture() (*happydns.Domain, *happydns.Zone) {
	domain := &happydns.Domain{DomainName: "example.com."}
	zone := &happydns.Zone{
		ZoneMeta: happydns.ZoneMeta{DefaultTTL: 3600},
		Services: map[happydns.Subdomain][]*happydns.Service{
			"": {
				{Service: &abstract.Origin{
					SOA: &dns.SOA{
						Hdr:     dns.RR_Header{Rrtype: dns.TypeSOA, Class: dns.ClassINET},
						Ns:      "ns1",
						Mbox:    "hostmaster",
						Serial:  2026121301,
						Refresh: 7200,
						Retry:   900,
						Expire:  1209600,
						Minttl:  300,
					},
					NameServers: []*dns.NS{
						{Hdr: dns.RR_Header{Rrtype: dns.TypeNS, Class: dns.ClassINET}, Ns: "ns1"},
						{Hdr: dns.RR_Header{Rrtype: dns.TypeNS, Class: dns.ClassINET}, Ns: "ns.example.net."},
					},
				}},
				{Service: &svcs.MXs{MXs: []*dns.MX{
					{Hdr: dns.RR_Header{Rrtype: dns.TypeMX, Class: dns.ClassINET}, Preference: 10, Mx: "mail"},
				}}},
			},
			"www": {{
				ServiceMeta: happydns.ServiceMeta{Domain: "www"},
				Service: &svcs.SpecialCNAME{Record: &dns.CNAME{
					Hdr:    dns.RR_Header{Rrtype: dns.TypeCNAME, Class: dns.ClassINET},
					Target: "@",
				}},
			}},
			"a.b": {{
				ServiceMeta: happydns.ServiceMeta{Domain: "a.b"},
				Service: &svcs.SpecialCNAME{Record: &dns.CNAME{
					Hdr:    dns.RR_Header{Rrtype: dns.TypeCNAME, Class: dns.ClassINET, Ttl: 300},
					Target: "cdn.example.net.",
				}},
			}},
			"mail": {{
				ServiceMeta: happydns.ServiceMeta{Domain: "mail"},
				Service: &abstract.Server{A: &dns.A{
					Hdr: dns.RR_Header{Rrtype: dns.TypeA, Class: dns.ClassINET},
					A:   net.ParseIP("192.0.2.25"),
				}},
			}},
		},
	}
	return domain, zone
}

func TestToRelativeZoneFile(t *testing.T) {
	domain, zone := exportFixture()
	uc := zoneUC.NewListRecordsUsecase()

	absolute := strings.Split(strings.TrimSpace(uc.ToZoneFile(domain, zone)), "\n")
	relative := strings.Split(strings.TrimSpace(uc.ToRelativeZoneFile(domain, zone)), "\n")

	var got []string
	for _, line := range relative {
		f := strings.Fields(line)
		got = append(got, f[0]+" "+f[3]+" "+f[len(f)-1])
	}
	want := []string{
		"@ SOA 300",
		"@ NS ns.example.net.",
		"@ NS ns1",
		"@ MX mail",
		"a.b CNAME cdn.example.net.",
		"mail A 192.0.2.25",
		"www CNAME @",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("unexpected relative export:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	// Each line reads back, as AddRecords reads it, into the absolute record.
	if len(relative) != len(absolute) {
		t.Fatalf("%d relative lines for %d absolute ones", len(relative), len(absolute))
	}
	for i, line := range relative {
		rr, err := helpers.ParseRelativeRecord(line, "example.com.")
		if err != nil {
			t.Fatalf("line %q does not read back: %s", line, err)
		}
		if back := helpers.RecordAbsolute(rr, "example.com.", "").String(); back != absolute[i] {
			t.Errorf("line %q reads back as %q, want %q", line, back, absolute[i])
		}
	}
}

func TestToBindZoneFile(t *testing.T) {
	domain, zone := exportFixture()
	uc := zoneUC.NewListRecordsUsecase()

	text, err := uc.ToBindZoneFile(domain, zone)
	if err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimSpace(text), "\n")
	if lines[0] != "$ORIGIN example.com." || lines[1] != "$TTL 3600" {
		t.Errorf("unexpected header:\n%s", strings.Join(lines[:2], "\n"))
	}
	for _, want := range []string{" IN MX    10 mail\n", " IN CNAME @\n", " IN NS    ns.example.net.\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in:\n%s", want, text)
		}
	}
	if !strings.Contains(text, "a.b        300   IN CNAME") {
		t.Errorf("the TTL other than the default should be written:\n%s", text)
	}
	if strings.Count(text, " 3600 ") != 0 {
		t.Errorf("the default TTL should not be written on records:\n%s", text)
	}

	// Read as a zone file, it gives the records of the absolute export.
	var got []string
	zp := dns.NewZoneParser(strings.NewReader(text), "", "")
	for rr, ok := zp.Next(); ok; rr, ok = zp.Next() {
		got = append(got, rr.String())
	}
	if err := zp.Err(); err != nil {
		t.Fatalf("the BIND export does not parse: %s\n%s", err, text)
	}
	want := strings.Split(strings.TrimSpace(uc.ToZoneFile(domain, zone)), "\n")
	slices.Sort(got)
	slices.Sort(want)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the BIND export reads as:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
