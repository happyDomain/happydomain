package zone_test

import (
	"net"
	"strings"
	"testing"

	"github.com/miekg/dns"

	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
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

	uc := zoneUC.NewListRecordsUsecase(serviceUC.NewListRecordsUsecase())
	records, err := uc.List(domain, zone)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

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

	uc := zoneUC.NewListRecordsUsecase(serviceUC.NewListRecordsUsecase())
	records, err := uc.List(domain, zone)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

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

	uc := zoneUC.NewListRecordsUsecase(serviceUC.NewListRecordsUsecase())
	records, err := uc.List(domain, zone)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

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

// TestToZoneFile_Deterministic checks the zone file comes out the same on
// every call, although services live in a map: the git history of a zone
// hashes this text, so a different order would rewrite the whole history.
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

	uc := zoneUC.NewListRecordsUsecase(serviceUC.NewListRecordsUsecase())
	first, err := uc.ToZoneFile(domain, zone)
	if err != nil {
		t.Fatalf("ToZoneFile failed: %v", err)
	}

	for range 50 {
		again, err := uc.ToZoneFile(domain, zone)
		if err != nil {
			t.Fatalf("ToZoneFile failed: %v", err)
		}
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
		"example.com. A 192.0.2.10",
		"example.com. NS ns1.example.com.",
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
