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

package orchestrator_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/usecase/orchestrator"
	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	"git.happydns.org/happyDomain/model"
	_ "git.happydns.org/happyDomain/services"
)

func TestZoneImporter_StoresPartial(t *testing.T) {
	for _, partial := range []bool{false, true} {
		storage := newInMemoryZoneStorage()
		domain := &happydns.Domain{
			Id:         happydns.Identifier([]byte("test-domain")),
			DomainName: "example.com.",
		}
		uc := orchestrator.NewZoneImporterUsecase(
			&mockDomainUpdater{domain: domain},
			zoneUC.NewCreateZoneUsecase(storage),
			zoneUC.NewGetZoneUsecase(storage),
		)

		records := []happydns.Record{
			&dns.A{
				Hdr: dns.RR_Header{Name: "www.example.com.", Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 300},
				A:   []byte{192, 0, 2, 1},
			},
		}
		zone, err := uc.Import(&happydns.User{}, domain, records, partial)
		if err != nil {
			t.Fatalf("Import(partial=%v): %v", partial, err)
		}
		if zone.Partial != partial {
			t.Errorf("Import(partial=%v) returned a zone with Partial = %v", partial, zone.Partial)
		}

		if len(domain.ZoneHistory) != 1 {
			t.Fatalf("Import(partial=%v) left a history of %d zones; want 1", partial, len(domain.ZoneHistory))
		}
		stored, err := storage.GetZoneMeta(domain.ZoneHistory[0])
		if err != nil {
			t.Fatalf("GetZoneMeta: %v", err)
		}
		if stored.Partial != partial {
			t.Errorf("Import(partial=%v) stored a zone with Partial = %v", partial, stored.Partial)
		}
	}
}

func newFileImporter(domain *happydns.Domain) *orchestrator.ZoneImporterUsecase {
	storage := newInMemoryZoneStorage()
	return orchestrator.NewZoneImporterUsecase(
		&mockDomainUpdater{domain: domain},
		zoneUC.NewCreateZoneUsecase(storage),
		zoneUC.NewGetZoneUsecase(storage),
	)
}

func TestZoneImporter_ImportFile(t *testing.T) {
	domain := &happydns.Domain{
		Id:         happydns.Identifier([]byte("test-domain")),
		DomainName: "example.com.",
	}
	uc := newFileImporter(domain)

	zone, err := uc.ImportFile(&happydns.User{}, domain, strings.NewReader("$TTL 3600\nwww IN A 192.0.2.1\nmail IN A 192.0.2.2\n"))
	if err != nil {
		t.Fatalf("ImportFile: %v", err)
	}
	if zone.Partial {
		t.Error("ImportFile returned a partial zone; a zone file is the whole zone")
	}
	if len(zone.Services["www"]) == 0 || len(zone.Services["mail"]) == 0 {
		t.Errorf("ImportFile returned services under %v, want www and mail", zone.Services)
	}
	if len(domain.ZoneHistory) != 1 {
		t.Errorf("ImportFile left a history of %d zones; want 1", len(domain.ZoneHistory))
	}
}

// A syntax error used to stop the reading silently, the zone then holding
// only the records before it.
func TestZoneImporter_ImportFileRefusesBrokenFile(t *testing.T) {
	for _, file := range []string{
		"www 3600 IN A 192.0.2.1\nmail 3600 IN A not-an-ip\nftp 3600 IN A 192.0.2.3\n",
		"$ORIGIN example.org.\nwww 3600 IN A 192.0.2.1\n",
	} {
		domain := &happydns.Domain{
			Id:         happydns.Identifier([]byte("test-domain")),
			DomainName: "example.com.",
		}
		uc := newFileImporter(domain)

		_, err := uc.ImportFile(&happydns.User{}, domain, strings.NewReader(file))
		var verr happydns.ValidationError
		if !errors.As(err, &verr) {
			t.Errorf("ImportFile(%q) = %v, want a validation error", file, err)
		}
		if len(domain.ZoneHistory) != 0 {
			t.Errorf("ImportFile(%q) created a zone; want none", file)
		}
	}
}

// An empty file is a failed export, not a request to empty the zone: it
// would replace the current zone with nothing.
func TestZoneImporter_ImportFileRefusesEmptyFile(t *testing.T) {
	for _, file := range []string{
		"",
		"; only a comment\n",
		"$TTL 3600\n",
	} {
		domain := &happydns.Domain{
			Id:         happydns.Identifier([]byte("test-domain")),
			DomainName: "example.com.",
		}
		uc := newFileImporter(domain)

		_, err := uc.ImportFile(&happydns.User{}, domain, strings.NewReader(file))
		var verr happydns.ValidationError
		if !errors.As(err, &verr) {
			t.Errorf("ImportFile(%q) = %v, want a validation error", file, err)
		}
		if len(domain.ZoneHistory) != 0 {
			t.Errorf("ImportFile(%q) created a zone; want none", file)
		}
	}
}

// Fetched again, the zone of the provider keeps the identity of the services
// of the current zone: one changed on its name, alone of its type, and the
// one giving the same records among several, whatever their order.
func TestZoneImporter_RefetchKeepsTheServices(t *testing.T) {
	for _, newFirst := range []bool{false, true} {
		domain := &happydns.Domain{
			Id:         happydns.Identifier([]byte("test-domain")),
			DomainName: "example.com.",
		}
		uc := newFileImporter(domain)

		zone, err := uc.Import(&happydns.User{}, domain, parseRecords(t, "www 300 IN A 192.0.2.1\nsvc 300 IN HTTPS 1 . alpn=h2\n"), false)
		if err != nil {
			t.Fatal(err)
		}
		www, svc := zone.Services["www"][0], zone.Services["svc"][0]
		www.UserComment = "the site"
		svc.UserComment = "the service"

		svcs := "svc 300 IN HTTPS 1 . alpn=h2\nsvc 300 IN HTTPS 2 . alpn=h3\n"
		if newFirst {
			svcs = "svc 300 IN HTTPS 2 . alpn=h3\nsvc 300 IN HTTPS 1 . alpn=h2\n"
		}
		zone, err = uc.Import(&happydns.User{}, domain, parseRecords(t, "www 300 IN A 192.0.2.9\n"+svcs), false)
		if err != nil {
			t.Fatal(err)
		}

		if got := zone.Services["www"]; len(got) != 1 || !got[0].Id.Equals(www.Id) || got[0].UserComment != "the site" {
			t.Errorf("newFirst=%v: www after the fetch: %+v, want the id %s and comment of the zone", newFirst, got, www.Id)
		}
		same := serviceGiving(t, zone.Services, "svc", "h2")
		if !same.Id.Equals(svc.Id) || same.UserComment != "the service" {
			t.Errorf("newFirst=%v: svc giving the same records: id %s, comment %q; want %s, %q", newFirst, same.Id, same.UserComment, svc.Id, "the service")
		}
		if other := serviceGiving(t, zone.Services, "svc", "h3"); other.Id.Equals(svc.Id) {
			t.Errorf("newFirst=%v: the new svc took the id %s", newFirst, svc.Id)
		}
	}
}

func parseRecords(t *testing.T, text string) []happydns.Record {
	t.Helper()
	zp := dns.NewZoneParser(strings.NewReader(text), "example.com.", "")
	var rrs []happydns.Record
	for rr, ok := zp.Next(); ok; rr, ok = zp.Next() {
		rrs = append(rrs, rr)
	}
	if err := zp.Err(); err != nil {
		t.Fatal(err)
	}
	return rrs
}

// serviceGiving finds the service of subdomain giving a record containing
// rdata.
func serviceGiving(t *testing.T, services map[happydns.Subdomain][]*happydns.Service, subdomain happydns.Subdomain, rdata string) *happydns.Service {
	t.Helper()
	for _, svc := range services[subdomain] {
		rrs, err := svc.Service.GetRecords(string(subdomain), 0, "example.com.")
		if err != nil {
			t.Fatal(err)
		}
		for _, rr := range rrs {
			if strings.Contains(rr.String(), rdata) {
				return svc
			}
		}
	}
	t.Fatalf("no service at %q gives %q", subdomain, rdata)
	return nil
}
