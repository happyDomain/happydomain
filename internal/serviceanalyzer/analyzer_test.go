// This file is part of the happyDomain (R) project.
// Copyright (c) 2020-2025 happyDomain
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

package serviceanalyzer

import (
	"errors"
	"strings"
	"testing"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/helpers"
	"git.happydns.org/happyDomain/model"
)

// testService is a service body standing for any service, or an orphan.
type testService struct {
	kind   string
	Record happydns.Record
}

func (s *testService) GetNbResources() int { return 1 }
func (s *testService) GenComment() string  { return s.kind }

// withServices runs the analysis with only the given analyzers registered,
// in their order, and a stub orphan creator.
func withServices(t *testing.T, analyzers ...ServiceAnalyzer) {
	t.Helper()

	savedServices, savedOrdered, savedOrphan := services, ordered_services, OrphanCreator
	t.Cleanup(func() {
		services, ordered_services, OrphanCreator = savedServices, savedOrdered, savedOrphan
	})

	services = map[string]*Svc{}
	ordered_services = nil
	for i, analyzer := range analyzers {
		services[string(rune('a'+i))] = &Svc{Analyzer: analyzer, Weight: uint32(i)}
	}
	OrphanCreator = func(record happydns.Record) happydns.ServiceBody {
		return &testService{kind: "orphan", Record: record}
	}
}

func TestAnalyzeZoneKeepsUnclaimedRecordsIntact(t *testing.T) {
	// Both change the record handed, then leave it.
	relativize := func(a *Analyzer) error {
		for _, rr := range a.SearchRR(AnalyzerRecordFilter{Type: dns.TypeTXT}) {
			helpers.RRRelativeSubdomain(rr, a.GetOrigin(), "example.com.")
		}
		return nil
	}
	withServices(t, relativize, relativize)

	rr, err := dns.NewRR("_adsp._domainkey.example.com. 300 IN TXT \"dkim=all;\"")
	if err != nil {
		t.Fatalf("dns.NewRR: %v", err)
	}

	svcs, _, err := AnalyzeZone("example.com.", []happydns.Record{rr})
	if err != nil {
		t.Fatalf("AnalyzeZone: %v", err)
	}

	orphans := svcs["_adsp._domainkey"]
	if len(orphans) != 1 || len(svcs) != 1 {
		t.Fatalf("services = %v; want one orphan on _adsp._domainkey", svcs)
	}
	if name := orphans[0].Service.(*testService).Record.Header().Name; name != "" {
		t.Errorf("orphan name = %q; want the record relative to its subdomain once", name)
	}
	if rr.Header().Name != "_adsp._domainkey.example.com." {
		t.Errorf("the record handed was changed: %q", rr.Header().Name)
	}
}

// A service claiming only an SPF directive has no record of its own: it
// follows the default TTL, whatever the TTL of the records on its name.
func TestAnalyzeZoneSPFDirectiveOnlyFollowsTheDefaultTTL(t *testing.T) {
	contributor := &testService{kind: "contributor"}
	withServices(t, func(a *Analyzer) error {
		return a.ClaimSPFDirective("example.com.", "include:_spf.example.net", contributor)
	})

	var rrs []happydns.Record
	for _, s := range []string{
		"example.com. 300 IN TXT \"v=spf1 include:_spf.example.net -all\"",
		"www.example.com. 3600 IN A 192.0.2.1",
		"mail.example.com. 3600 IN A 192.0.2.2",
	} {
		rr, err := dns.NewRR(s)
		if err != nil {
			t.Fatalf("dns.NewRR: %v", err)
		}
		rrs = append(rrs, rr)
	}

	svcs, _, err := AnalyzeZone("example.com.", rrs)
	if err != nil {
		t.Fatalf("AnalyzeZone: %v", err)
	}
	for _, svc := range svcs[""] {
		if svc.Service == contributor && svc.Ttl != 0 {
			t.Errorf("TTL of the contributor = %d, want 0", svc.Ttl)
		}
	}
}

// The analyzers store the records as they find them: the analysis makes them
// relative, their owner to the subdomain of their service, their RDATA to the
// zone.
func TestAnalyzeZoneMakesTheRecordsRelative(t *testing.T) {
	withServices(t, func(a *Analyzer) error {
		for _, rr := range a.SearchRR(AnalyzerRecordFilter{Type: dns.TypeSRV}) {
			if err := a.UseRR(rr, "www.example.com.", &testService{kind: "srv", Record: rr}); err != nil {
				return err
			}
		}
		return nil
	})

	rr, err := dns.NewRR("_imaps._tcp.www.example.com. 300 IN SRV 0 1 993 mail.example.com.")
	if err != nil {
		t.Fatalf("dns.NewRR: %v", err)
	}

	svcs, _, err := AnalyzeZone("example.com.", []happydns.Record{rr})
	if err != nil {
		t.Fatalf("AnalyzeZone: %v", err)
	}
	if len(svcs["www"]) != 1 {
		t.Fatalf("services on www = %v; want 1", svcs["www"])
	}

	srv := svcs["www"][0].Service.(*testService).Record.(*dns.SRV)
	if srv.Hdr.Name != "_imaps._tcp" || srv.Target != "mail" {
		t.Errorf("SRV stored as %q -> %q; want _imaps._tcp -> mail", srv.Hdr.Name, srv.Target)
	}
}

func TestAnalyzeZoneFile(t *testing.T) {
	withServices(t)

	svcs, defaultTTL, err := AnalyzeZoneFile(strings.NewReader("$TTL 600\nwww IN A 192.0.2.1\n"), "example.com.", "the domain example.com.")
	if err != nil {
		t.Fatalf("AnalyzeZoneFile: %v", err)
	}
	if len(svcs["www"]) != 1 || defaultTTL != 600 {
		t.Errorf("AnalyzeZoneFile = %v, %d; want the service of www and a TTL of 600", svcs, defaultTTL)
	}

	var ve happydns.ValidationError
	if _, _, err = AnalyzeZoneFile(strings.NewReader("; nothing\n"), "example.com.", "the domain example.com."); !errors.As(err, &ve) || ve.Msg != "Your zone file contains no record" {
		t.Errorf("AnalyzeZoneFile of an empty file = %v, want a ValidationError", err)
	}

	if _, _, err = AnalyzeZoneFile(strings.NewReader("www.example.org. IN A 192.0.2.1\n"), "example.com.", "the domain example.com."); !errors.As(err, &ve) || !strings.Contains(ve.Msg, "is not part of the domain example.com.") {
		t.Errorf("AnalyzeZoneFile of a record out of origin = %v, want a ValidationError naming the domain", err)
	}

	if _, _, err = AnalyzeZoneFile(strings.NewReader("www IN A not-an-ip\n"), "example.com.", "the domain example.com."); !errors.As(err, &ve) || !strings.HasPrefix(ve.Msg, "Unable to read your zone file: ") {
		t.Errorf("AnalyzeZoneFile of a broken file = %v, want a ValidationError", err)
	}
}
