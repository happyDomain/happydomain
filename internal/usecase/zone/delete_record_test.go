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

package zone_test

import (
	"strings"
	"testing"

	"git.happydns.org/happyDomain/internal/helpers"
	intsvc "git.happydns.org/happyDomain/internal/serviceanalyzer"
	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	"git.happydns.org/happyDomain/model"
	_ "git.happydns.org/happyDomain/services/providers/google"
)

func newDeleteRecordUsecase() *zoneUC.DeleteRecordUsecase {
	list := serviceUC.NewListRecordsUsecase()
	return zoneUC.NewDeleteRecordUsecase(list, serviceUC.NewSearchRecordUsecase(list))
}

// zoneRecords gives every record the services of zone publish.
func zoneRecords(t *testing.T, zone *happydns.Zone) string {
	t.Helper()

	var lines []string
	for _, services := range zone.Services {
		for _, svc := range services {
			lines = append(lines, recordsOfService(t, svc))
		}
	}
	return strings.Join(lines, "\n")
}

// Deleting one of two orphan records leaves the other one once.
func Test_DeleteOrphanRecord(t *testing.T) {
	zone := analyzedZone(t,
		"misc 3600 IN HINFO \"a\" \"b\"",
		"misc 3600 IN HINFO \"c\" \"d\"",
	)
	if len(servicesOfType(zone.Services["misc"], "svcs.Orphan")) == 0 {
		t.Fatalf("expected orphans on misc, got %v", zone.Services["misc"])
	}

	err := newDeleteRecordUsecase().Delete(zone, updateOrigin, mustRelativeRR(t, "misc IN HINFO \"a\" \"b\""))
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	got := zoneRecords(t, zone)
	if strings.Count(got, "HINFO") != 1 || !strings.Contains(got, "\"c\" \"d\"") {
		t.Errorf("records of the zone:\n%s\nwant HINFO \"c\" \"d\" once", got)
	}
}

// A record is deleted when sent with the TTL it is published at, although it
// is stored without one as it follows the default TTL of the zone.
func Test_DeleteRecordPublishedTTL(t *testing.T) {
	zone := analyzedZone(t,
		"www 3600 IN A 192.0.2.1",
		"www 3600 IN AAAA 2001:db8::1",
	)

	err := newDeleteRecordUsecase().Delete(zone, updateOrigin, mustRelativeRR(t, "www 3600 IN AAAA 2001:db8::1"))
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	if got := zoneRecords(t, zone); strings.Contains(got, "AAAA") {
		t.Errorf("AAAA still there:\n%s", got)
	}
}

// legacyOrphan adds to dn an Orphan holding record, as a zone stored before
// the analyzer recognised it would, and returns it.
func legacyOrphan(t *testing.T, zone *happydns.Zone, dn happydns.Subdomain, record string) *happydns.Service {
	t.Helper()

	rr, err := helpers.ParseRecord(record, updateOrigin)
	if err != nil {
		t.Fatalf("ParseRecord(%q): %v", record, err)
	}
	id, err := happydns.NewRandomIdentifier()
	if err != nil {
		t.Fatalf("NewRandomIdentifier: %v", err)
	}

	domain := helpers.DomainJoin(string(dn), updateOrigin)
	orphan := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{Type: "svcs.Orphan", Id: id, Domain: string(dn)},
		Service:     intsvc.OrphanCreator(helpers.RRRelativeSubdomain(rr, updateOrigin, domain)),
	}
	zone.Services[dn] = append(zone.Services[dn], orphan)
	return orphan
}

func serviceTypes(zone *happydns.Zone) map[happydns.Subdomain][]string {
	types := map[happydns.Subdomain][]string{}
	for dn, services := range zone.Services {
		for _, svc := range services {
			types[dn] = append(types[dn], svc.Type)
		}
	}
	return types
}

// Orphans promoted to a service the analyzer rewrites the records of (an SPF
// losing the directive GSuite claims) leave their orphans.
func Test_DeleteOrphanPromotesRewrittenRecords(t *testing.T) {
	zone := analyzedZone(t,
		"@ 3600 IN HINFO \"a\" \"b\"",
		"@ 3600 IN HINFO \"c\" \"d\"",
	)
	legacyOrphan(t, zone, "", "@ 3600 IN MX 1 aspmx.l.google.com.")
	legacyOrphan(t, zone, "", "@ 3600 IN TXT \"v=spf1 include:_spf.google.com include:spf.example.net ~all\"")

	err := newDeleteRecordUsecase().Delete(zone, updateOrigin, mustRelativeRR(t, "@ IN HINFO \"a\" \"b\""))
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	if n := len(servicesOfType(zone.Services[""], "svcs.Orphan")); n != 1 {
		t.Errorf("services of the apex: %v, want the HINFO orphan only", serviceTypes(zone)[""])
	}
	if n := len(servicesOfType(zone.Services[""], "svcs.SPF")); n != 1 {
		t.Errorf("services of the apex: %v, want one SPF", serviceTypes(zone)[""])
	}
	got := zoneRecords(t, zone)
	if strings.Contains(got, "\"a\" \"b\"") || strings.Count(got, "aspmx.l.google.com.") != 1 || strings.Count(got, "\"c\" \"d\"") != 1 {
		t.Errorf("records of the zone:\n%s", got)
	}
}

// Orphans promoted to a service registered on a parent domain (XMPP for its
// SRV records) leave their orphans, on the subdomain they were on.
func Test_DeleteOrphanPromotesToParent(t *testing.T) {
	zone := &happydns.Zone{Services: map[happydns.Subdomain][]*happydns.Service{}}
	legacyOrphan(t, zone, "_xmpp-client._tcp", "_xmpp-client._tcp 3600 IN SRV 5 0 5222 xmpp1.example.com.")
	legacyOrphan(t, zone, "_xmpp-client._tcp", "_xmpp-client._tcp 3600 IN SRV 5 0 5222 xmpp2.example.com.")

	err := newDeleteRecordUsecase().Delete(zone, updateOrigin, mustRelativeRR(t, "_xmpp-client._tcp 3600 IN SRV 5 0 5222 xmpp1.example.com."))
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	if len(zone.Services["_xmpp-client._tcp"]) != 0 || len(zone.Services[""]) != 1 || zone.Services[""][0].Type == "svcs.Orphan" {
		t.Errorf("services of the zone: %v, want the remaining SRV in a service of the apex", serviceTypes(zone))
	}
	got := zoneRecords(t, zone)
	if strings.Contains(got, "xmpp1") || strings.Count(got, "xmpp2.example.com.") != 1 {
		t.Errorf("records of the zone:\n%s", got)
	}
}

// An orphan the reanalysis leaves an orphan keeps its identifier and comment.
func Test_DeleteOrphanKeepsRemainingOrphans(t *testing.T) {
	zone := &happydns.Zone{Services: map[happydns.Subdomain][]*happydns.Service{}}
	legacyOrphan(t, zone, "misc", "misc 3600 IN HINFO \"a\" \"b\"")
	kept := legacyOrphan(t, zone, "misc", "misc 3600 IN HINFO \"c\" \"d\"")
	kept.UserComment = "kept"

	err := newDeleteRecordUsecase().Delete(zone, updateOrigin, mustRelativeRR(t, "misc 3600 IN HINFO \"a\" \"b\""))
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	if len(zone.Services["misc"]) != 1 || zone.Services["misc"][0] != kept || kept.UserComment != "kept" {
		t.Errorf("services of misc: %v, want the orphan of HINFO \"c\" \"d\" as it was", zone.Services["misc"])
	}
}
