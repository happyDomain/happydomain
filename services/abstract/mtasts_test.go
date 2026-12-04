// This file is part of the happyDomain (R) project.
// Copyright (c) 2020-2026 happyDomain
// Authors: Pierre-Olivier Mercier, et al.
//
// This program is offered under a commercial and under the AGPL license.
// For commercial licensing, contact us at <contact@happydomain.org>.
//
// For AGPL licensing:
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package abstract_test

import (
	"encoding/json"
	"testing"

	"github.com/miekg/dns"

	svc "git.happydns.org/happyDomain/internal/serviceanalyzer"
	happydns "git.happydns.org/happyDomain/model"
	"git.happydns.org/happyDomain/services"
	"git.happydns.org/happyDomain/services/abstract"
)

// decoded gives s as the API decodes it when the editor sends it back.
func decoded[T any](t *testing.T, s *T) *T {
	t.Helper()
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	ret := new(T)
	if err := json.Unmarshal(raw, ret); err != nil {
		t.Fatalf("Unmarshal %s: %v", raw, err)
	}
	happydns.DropStubRecords(ret)
	return ret
}

func mkTXT(name, value string) *happydns.TXT {
	return &happydns.TXT{
		Hdr: dns.RR_Header{Name: name, Rrtype: dns.TypeTXT, Class: dns.ClassINET, Ttl: 3600},
		Txt: value,
	}
}

func TestMTASTS_GetRecords(t *testing.T) {
	s := &abstract.MTASTS{
		Mode:        "enforce",
		MaxAge:      604800,
		MX:          []string{"mail.example.com", "*.example.net"},
		Record:      mkTXT("_mta-sts", "v=STSv1; id=20260814T101500Z"),
		PolicyCNAME: mkCNAME("mta-sts", "happydomain.example.com."),
	}

	if n := s.GetNbResources(); n != 2 {
		t.Errorf("GetNbResources() = %d; want 2", n)
	}

	rrs, err := s.GetRecords("", 3600, "example.com.")
	if err != nil {
		t.Fatalf("GetRecords: %v", err)
	}
	if len(rrs) != 2 {
		t.Fatalf("GetRecords() returned %d records; want 2", len(rrs))
	}
	if got := rrs[0].Header().Name; got != "_mta-sts" {
		t.Errorf("first record name = %q; want %q", got, "_mta-sts")
	}
	if got := rrs[1].Header().Name; got != "mta-sts" {
		t.Errorf("second record name = %q; want %q", got, "mta-sts")
	}
}

// A service whose editor never enabled hosting must not publish the stubs the
// service-spec auto-initializer leaves behind.
func TestMTASTS_GetRecords_Stubs(t *testing.T) {
	s := decoded(t, &abstract.MTASTS{
		Mode:        "testing",
		Record:      &happydns.TXT{},
		PolicyCNAME: &dns.CNAME{},
	})

	if n := s.GetNbResources(); n != 0 {
		t.Errorf("GetNbResources() = %d; want 0", n)
	}

	rrs, err := s.GetRecords("", 3600, "example.com.")
	if err != nil {
		t.Fatalf("GetRecords: %v", err)
	}
	if len(rrs) != 0 {
		t.Errorf("GetRecords() returned %d records; want 0", len(rrs))
	}
}

func TestMTASTS_PolicyFile(t *testing.T) {
	s := &abstract.MTASTS{
		Mode:        "enforce",
		MaxAge:      604800,
		MX:          []string{"mail.example.com.", " ", "*.example.net"},
		PolicyCNAME: mkCNAME("mta-sts", "happydomain.example.com."),
	}

	want := "version: STSv1\r\n" +
		"mode: enforce\r\n" +
		"mx: mail.example.com\r\n" +
		"mx: *.example.net\r\n" +
		"max_age: 604800\r\n"

	if got := string(s.PolicyFile()); got != want {
		t.Errorf("PolicyFile() = %q; want %q", got, want)
	}
}

func TestMTASTS_PolicyFile_Defaults(t *testing.T) {
	s := &abstract.MTASTS{
		MX:          []string{"mail.example.com"},
		PolicyCNAME: mkCNAME("mta-sts", "happydomain.example.com."),
	}

	want := "version: STSv1\r\n" +
		"mode: testing\r\n" +
		"mx: mail.example.com\r\n" +
		"max_age: 604800\r\n"

	if got := string(s.PolicyFile()); got != want {
		t.Errorf("PolicyFile() = %q; want %q", got, want)
	}
}

func TestMTASTS_PolicyFile_Empty(t *testing.T) {
	if body := (&abstract.MTASTS{}).PolicyFile(); body != nil {
		t.Errorf("PolicyFile() = %q; want nil", body)
	}
}

// Blank/whitespace-only MX entries must not count towards satisfying the
// "at least one mx" guard: serving enforce/testing with zero actual mx lines
// would tell senders no MX is authorized, locking mail out of the domain.
func TestMTASTS_PolicyFile_BlankMXOnly(t *testing.T) {
	s := &abstract.MTASTS{
		Mode:        "enforce",
		MaxAge:      604800,
		MX:          []string{"", "  "},
		PolicyCNAME: mkCNAME("mta-sts", "happydomain.example.com."),
	}

	if body := s.PolicyFile(); body != nil {
		t.Errorf("PolicyFile() = %q; want nil (no non-blank mx)", body)
	}
}

// Leaving the hosting checkbox off means self-hosting: happyDomain must not
// serve a policy file it was never asked to serve, even if Mode/MX/MaxAge are
// otherwise fully configured.
func TestMTASTS_PolicyFile_NotHosted(t *testing.T) {
	s := &abstract.MTASTS{
		Mode:   "enforce",
		MaxAge: 604800,
		MX:     []string{"mail.example.com"},
	}

	if body := s.PolicyFile(); body != nil {
		t.Errorf("PolicyFile() = %q; want nil (no PolicyCNAME)", body)
	}
}

// The TXT record alone still belongs to the low-level svcs.MTA_STS service:
// nothing tells us happyDomain serves the policy file.
func TestMTASTS_Analyze_TXTOnlyStaysLowLevel(t *testing.T) {
	rr, err := dns.NewRR(`_mta-sts.example.com. 3600 IN TXT "v=STSv1; id=20240601T000000;"`)
	if err != nil {
		t.Fatalf("dns.NewRR: %v", err)
	}

	services, _, err := svc.AnalyzeZone("example.com.", []happydns.Record{rr})
	if err != nil {
		t.Fatalf("AnalyzeZone: %v", err)
	}

	if len(services[""]) != 1 {
		t.Fatalf("Expected 1 service at the apex, got %d", len(services[""]))
	}
	if _, ok := services[""][0].Service.(*svcs.MTA_STS); !ok {
		t.Fatalf("Expected *svcs.MTA_STS, got %T", services[""][0].Service)
	}
}

// The TXT record plus the mta-sts. CNAME is the unambiguous signal that the
// policy file is hosted for this domain: both records go to one MTASTS.
func TestMTASTS_Analyze_WithPolicyHost(t *testing.T) {
	abstract.SetServiceHostingHost("happydomain.example.com")
	defer abstract.SetServiceHostingHost("")

	txt, err := dns.NewRR(`_mta-sts.example.com. 3600 IN TXT "v=STSv1; id=20240601T000000;"`)
	if err != nil {
		t.Fatalf("dns.NewRR: %v", err)
	}
	cname, err := dns.NewRR(`mta-sts.example.com. 3600 IN CNAME happydomain.example.com.`)
	if err != nil {
		t.Fatalf("dns.NewRR: %v", err)
	}

	services, _, err := svc.AnalyzeZone("example.com.", []happydns.Record{txt, cname})
	if err != nil {
		t.Fatalf("AnalyzeZone: %v", err)
	}

	if len(services[""]) != 1 {
		t.Fatalf("Expected 1 service at the apex, got %d", len(services[""]))
	}

	s, ok := services[""][0].Service.(*abstract.MTASTS)
	if !ok {
		t.Fatalf("Expected *abstract.MTASTS, got %T", services[""][0].Service)
	}
	if s.Record == nil || s.Record.Hdr.Name != "_mta-sts" {
		t.Errorf("TXT record name = %q; want %q", s.Record.Hdr.Name, "_mta-sts")
	}
	if s.PolicyCNAME == nil || s.PolicyCNAME.Hdr.Name != "mta-sts" {
		t.Errorf("CNAME record name = %q; want %q", s.PolicyCNAME.Hdr.Name, "mta-sts")
	}
	if n := s.GetNbResources(); n != 2 {
		t.Errorf("GetNbResources() = %d; want 2", n)
	}
}

// A CNAME using the same _mta-sts./mta-sts. naming convention but pointing at
// a third-party host must not be misclassified as hosted by happyDomain.
func TestMTASTS_Analyze_WithPolicyHost_TargetMismatch(t *testing.T) {
	abstract.SetServiceHostingHost("happydomain.example.com")
	defer abstract.SetServiceHostingHost("")

	txt, err := dns.NewRR(`_mta-sts.example.com. 3600 IN TXT "v=STSv1; id=20240601T000000;"`)
	if err != nil {
		t.Fatalf("dns.NewRR: %v", err)
	}
	cname, err := dns.NewRR(`mta-sts.example.com. 3600 IN CNAME third-party.example.net.`)
	if err != nil {
		t.Fatalf("dns.NewRR: %v", err)
	}

	services, _, err := svc.AnalyzeZone("example.com.", []happydns.Record{txt, cname})
	if err != nil {
		t.Fatalf("AnalyzeZone: %v", err)
	}

	for _, s := range services[""] {
		if _, ok := s.Service.(*abstract.MTASTS); ok {
			t.Fatalf("mismatched CNAME target must not be claimed as abstract.MTASTS")
		}
	}
}

func TestMTASTS_PolicyFile_ModeNone(t *testing.T) {
	// A withdrawn policy lists no MX, which is the one case where that is valid.
	s := &abstract.MTASTS{
		Mode:        "none",
		PolicyCNAME: mkCNAME("mta-sts", "happydomain.example.com."),
	}

	want := "version: STSv1\r\nmode: none\r\nmax_age: 604800\r\n"

	if got := string(s.PolicyFile()); got != want {
		t.Errorf("PolicyFile() = %q; want %q", got, want)
	}
}

// An unknown mode would be ignored by senders at best: serve nothing instead.
func TestMTASTS_PolicyFile_UnknownMode(t *testing.T) {
	for _, mode := range []string{"Enforce", "strict", " testing"} {
		s := &abstract.MTASTS{
			Mode:        mode,
			MX:          []string{"mail.example.com"},
			PolicyCNAME: mkCNAME("mta-sts", "happydomain.example.com."),
		}

		if body := s.PolicyFile(); body != nil {
			t.Errorf("PolicyFile() with mode %q = %q; want nil", mode, body)
		}
	}
}

func TestMTASTS_IsHosted(t *testing.T) {
	for name, tc := range map[string]struct {
		service *abstract.MTASTS
		want    bool
	}{
		"empty":         {&abstract.MTASTS{}, false},
		"txt only":      {&abstract.MTASTS{Record: mkTXT("_mta-sts", "v=STSv1; id=1")}, false},
		"stub cname":    {&abstract.MTASTS{PolicyCNAME: &dns.CNAME{}}, false},
		"hosted policy": {&abstract.MTASTS{PolicyCNAME: mkCNAME("mta-sts", "happydomain.example.com.")}, true},
	} {
		if got := tc.service.IsHosted(); got != tc.want {
			t.Errorf("%s: IsHosted() = %v; want %v", name, got, tc.want)
		}
	}
}

func TestMTASTS_GenComment(t *testing.T) {
	hosted := mkCNAME("mta-sts", "happydomain.example.com.")

	for name, tc := range map[string]struct {
		service *abstract.MTASTS
		want    string
	}{
		"empty":     {&abstract.MTASTS{}, ""},
		"mode only": {&abstract.MTASTS{Mode: "enforce"}, "enforce"},
		"mx only":   {&abstract.MTASTS{MX: []string{"a.example.com", "b.example.com"}}, "2 MX"},
		"hosted":    {&abstract.MTASTS{PolicyCNAME: hosted}, "hosted policy"},
		"all": {
			&abstract.MTASTS{Mode: "testing", MX: []string{"a.example.com"}, PolicyCNAME: hosted},
			"testing, 1 MX + hosted policy",
		},
	} {
		if got := tc.service.GenComment(); got != tc.want {
			t.Errorf("%s: GenComment() = %q; want %q", name, got, tc.want)
		}
	}
}

// analyzeMTASTS analyzes a zone made of the given records, with happyDomain
// hosting at happydomain.example.com, and returns the services found by
// subdomain.
func analyzeMTASTS(t *testing.T, records ...happydns.Record) map[happydns.Subdomain][]*happydns.Service {
	t.Helper()

	abstract.SetServiceHostingHost("happydomain.example.com")
	t.Cleanup(func() { abstract.SetServiceHostingHost("") })

	services, _, err := svc.AnalyzeZone("example.com.", records)
	if err != nil {
		t.Fatalf("AnalyzeZone: %v", err)
	}
	return services
}

func mustRR(t *testing.T, text string) happydns.Record {
	t.Helper()

	rr, err := dns.NewRR(text)
	if err != nil {
		t.Fatalf("dns.NewRR(%q): %v", text, err)
	}
	return rr
}

func countMTASTS(services []*happydns.Service) (hosted int) {
	for _, s := range services {
		if _, ok := s.Service.(*abstract.MTASTS); ok {
			hosted++
		}
	}
	return
}

func TestMTASTS_Analyze_Subdomain(t *testing.T) {
	services := analyzeMTASTS(t,
		mustRR(t, `_mta-sts.sub.example.com. 3600 IN TXT "v=STSv1; id=20240601T000000;"`),
		mustRR(t, `mta-sts.sub.example.com. 3600 IN CNAME happydomain.example.com.`),
	)

	if n := countMTASTS(services["sub"]); n != 1 {
		t.Errorf("found %d abstract.MTASTS under sub; want 1", n)
	}
	if n := countMTASTS(services[""]); n != 0 {
		t.Errorf("found %d abstract.MTASTS at the apex; want 0", n)
	}
}

func TestMTASTS_Analyze_SeveralDomains(t *testing.T) {
	services := analyzeMTASTS(t,
		mustRR(t, `_mta-sts.example.com. 3600 IN TXT "v=STSv1; id=1"`),
		mustRR(t, `mta-sts.example.com. 3600 IN CNAME happydomain.example.com.`),
		mustRR(t, `_mta-sts.sub.example.com. 3600 IN TXT "v=STSv1; id=2"`),
		mustRR(t, `mta-sts.sub.example.com. 3600 IN CNAME happydomain.example.com.`),
	)

	if n := countMTASTS(services[""]); n != 1 {
		t.Errorf("found %d abstract.MTASTS at the apex; want 1", n)
	}
	if n := countMTASTS(services["sub"]); n != 1 {
		t.Errorf("found %d abstract.MTASTS under sub; want 1", n)
	}
}

// RFC 8461 sec. 3.1: a TXT record not starting with "v=STSv1;" is discarded.
func TestMTASTS_Analyze_NotAnMTASTSRecord(t *testing.T) {
	services := analyzeMTASTS(t,
		mustRR(t, `_mta-sts.example.com. 3600 IN TXT "something else"`),
		mustRR(t, `mta-sts.example.com. 3600 IN CNAME happydomain.example.com.`),
	)

	if n := countMTASTS(services[""]); n != 0 {
		t.Errorf("found %d abstract.MTASTS; want 0", n)
	}
}

// The CNAME alone does not announce any policy: nothing to claim.
func TestMTASTS_Analyze_CNAMEOnly(t *testing.T) {
	services := analyzeMTASTS(t,
		mustRR(t, `mta-sts.example.com. 3600 IN CNAME happydomain.example.com.`),
	)

	if n := countMTASTS(services[""]); n != 0 {
		t.Errorf("found %d abstract.MTASTS; want 0", n)
	}
}

func TestMTASTS_Analyze_NoHostConfigured(t *testing.T) {
	txt := mustRR(t, `_mta-sts.example.com. 3600 IN TXT "v=STSv1; id=1"`)
	cname := mustRR(t, `mta-sts.example.com. 3600 IN CNAME happydomain.example.com.`)

	services, _, err := svc.AnalyzeZone("example.com.", []happydns.Record{txt, cname})
	if err != nil {
		t.Fatalf("AnalyzeZone: %v", err)
	}

	if n := countMTASTS(services[""]); n != 0 {
		t.Errorf("found %d abstract.MTASTS with no hosting host configured; want 0", n)
	}
}

func TestMTASTS_EnrichFromPrevious(t *testing.T) {
	previous := &abstract.MTASTS{
		Mode:        "enforce",
		MaxAge:      86400,
		MX:          []string{"mx.example.com"},
		Record:      mkTXT("_mta-sts", "v=STSv1; id=1"),
		PolicyCNAME: mkCNAME("mta-sts", "happydomain.example.com."),
	}

	// As an analysis gives it: the records only.
	analyzed := &abstract.MTASTS{
		Record:      mkTXT("_mta-sts", "v=STSv1; id=1"),
		PolicyCNAME: mkCNAME("mta-sts", "happydomain.example.com."),
	}
	analyzed.EnrichFromPrevious(previous)
	if analyzed.Mode != "enforce" || analyzed.MaxAge != 86400 || len(analyzed.MX) != 1 || analyzed.MX[0] != "mx.example.com" {
		t.Errorf("policy not restored: %+v", analyzed)
	}

	edited := &abstract.MTASTS{Mode: "testing", MaxAge: 600, MX: []string{"other.example.com"}}
	edited.EnrichFromPrevious(previous)
	if edited.Mode != "testing" || edited.MaxAge != 600 || edited.MX[0] != "other.example.com" {
		t.Errorf("own policy overwritten: %+v", edited)
	}

	other := &abstract.MTASTS{}
	other.EnrichFromPrevious(&svcs.MTA_STS{})
	if other.Mode != "" || other.MaxAge != 0 || other.MX != nil {
		t.Errorf("enriched from another type: %+v", other)
	}
}
