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
	"context"
	"testing"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/model"
	svcs "git.happydns.org/happyDomain/services"
)

func txtService(id, txt, comment string) *happydns.Service {
	return &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Id:          happydns.Identifier([]byte(id)),
			Type:        "svcs.TXT",
			Domain:      "www",
			UserComment: comment,
		},
		Service: &svcs.TXT{Record: &happydns.TXT{
			Hdr: dns.RR_Header{Name: "", Rrtype: dns.TypeTXT, Class: dns.ClassINET, Ttl: 3600},
			Txt: txt,
		}},
	}
}

// A service added in the WIP zone keeps its metadata in the snapshot, even
// when the previous published zone holds a service the WIP zone deleted.
func TestApply_WIPMetadataWinsOverPreviousZone(t *testing.T) {
	storage := newInMemoryZoneStorage()

	prevZoneID := happydns.Identifier([]byte("prev-zone"))
	storage.zones[prevZoneID.String()] = &happydns.Zone{
		ZoneMeta: happydns.ZoneMeta{Id: prevZoneID, DefaultTTL: 3600},
		Services: map[happydns.Subdomain][]*happydns.Service{
			"www": {txtService("svc-a", "a", ""), txtService("svc-b", "b", "deleted")},
		},
	}

	wipZoneID := happydns.Identifier([]byte("wip-zone"))
	wipZone := &happydns.Zone{
		ZoneMeta: happydns.ZoneMeta{Id: wipZoneID, DefaultTTL: 3600},
		Services: map[happydns.Subdomain][]*happydns.Service{
			"www": {txtService("svc-a", "a", ""), txtService("svc-c", "c", "added")},
		},
	}
	storage.zones[wipZoneID.String()] = wipZone

	domain := &happydns.Domain{
		Id:          happydns.Identifier([]byte("test-domain")),
		ProviderId:  happydns.Identifier([]byte("test-provider")),
		DomainName:  "example.com.",
		ZoneHistory: []happydns.Identifier{wipZoneID, prevZoneID},
	}

	// The provider already gives the records of the WIP zone.
	var records []happydns.Record
	for _, txt := range []string{"a", "c"} {
		records = append(records, &dns.TXT{
			Hdr: dns.RR_Header{Name: "www.example.com.", Rrtype: dns.TypeTXT, Class: dns.ClassINET, Ttl: 3600},
			Txt: []string{txt},
		})
	}

	uc := buildTestApplier(
		&mockProviderGetter{provider: &happydns.Provider{ProviderMeta: happydns.ProviderMeta{Type: "NoSuchProvider"}}},
		&mockZoneCorrector{},
		&mockZoneRetriever{records: records},
		&mockDomainUpdater{domain: domain},
		storage,
	)

	snapshot, err := uc.Apply(context.Background(), &happydns.User{Id: happydns.Identifier([]byte("test-user"))}, domain, wipZone, &happydns.ApplyZoneForm{CommitMsg: "deploy"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	found := false
	for _, s := range snapshot.Services["www"] {
		txt := s.Service.(*svcs.TXT).Record.Txt
		want := map[string]string{"a": "svc-a", "c": "svc-c"}[txt]
		if !s.Id.Equals(happydns.Identifier([]byte(want))) {
			t.Errorf("snapshot service %q: id %q, want %q", txt, s.Id, want)
		}
		if txt == "c" {
			found = true
			if s.UserComment != "added" {
				t.Errorf("snapshot service %q: comment %q, want %q", txt, s.UserComment, "added")
			}
		}
	}
	if !found {
		t.Errorf("snapshot services %+v: the added service is missing", snapshot.Services["www"])
	}
}

// A service the WIP zone already continued does not give its id a second
// time, through the previous published zone, to a service the provider
// still holds.
func TestApply_PreviousZoneDoesNotReuseWIPIds(t *testing.T) {
	storage := newInMemoryZoneStorage()

	prevZoneID := happydns.Identifier([]byte("prev-zone"))
	storage.zones[prevZoneID.String()] = &happydns.Zone{
		ZoneMeta: happydns.ZoneMeta{Id: prevZoneID, DefaultTTL: 3600},
		Services: map[happydns.Subdomain][]*happydns.Service{
			"www": {txtService("svc-a", "a", "")},
		},
	}

	wipZoneID := happydns.Identifier([]byte("wip-zone"))
	wipZone := &happydns.Zone{
		ZoneMeta: happydns.ZoneMeta{Id: wipZoneID, DefaultTTL: 3600},
		Services: map[happydns.Subdomain][]*happydns.Service{
			"www": {txtService("svc-a", "a2", "")},
		},
	}
	storage.zones[wipZoneID.String()] = wipZone

	domain := &happydns.Domain{
		Id:          happydns.Identifier([]byte("test-domain")),
		ProviderId:  happydns.Identifier([]byte("test-provider")),
		DomainName:  "example.com.",
		ZoneHistory: []happydns.Identifier{wipZoneID, prevZoneID},
	}

	// The provider holds a2 and b, a record the WIP zone does not have,
	// and no correction is applied, so b stays published.
	var records []happydns.Record
	for _, txt := range []string{"a2", "b"} {
		records = append(records, &dns.TXT{
			Hdr: dns.RR_Header{Name: "www.example.com.", Rrtype: dns.TypeTXT, Class: dns.ClassINET, Ttl: 3600},
			Txt: []string{txt},
		})
	}

	uc := buildTestApplier(
		&mockProviderGetter{provider: &happydns.Provider{ProviderMeta: happydns.ProviderMeta{Type: "NoSuchProvider"}}},
		&mockZoneCorrector{},
		&mockZoneRetriever{records: records},
		&mockDomainUpdater{domain: domain},
		storage,
	)

	snapshot, err := uc.Apply(context.Background(), &happydns.User{Id: happydns.Identifier([]byte("test-user"))}, domain, wipZone, &happydns.ApplyZoneForm{CommitMsg: "deploy"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(snapshot.Services["www"]) != 2 {
		t.Fatalf("snapshot services %+v: want 2", snapshot.Services["www"])
	}
	for _, s := range snapshot.Services["www"] {
		txt := s.Service.(*svcs.TXT).Record.Txt
		isA := s.Id.Equals(happydns.Identifier([]byte("svc-a")))
		if txt == "a2" && !isA {
			t.Errorf("snapshot service %q: id %q, want %q", txt, s.Id, "svc-a")
		}
		if txt == "b" && isA {
			t.Errorf("snapshot service %q: got the id %q already given to a2", txt, s.Id)
		}
	}
}

// applyWith publishes wip, child of prev, over a provider giving the TXT
// records txts on www, and returns the snapshot.
func applyWith(t *testing.T, prev, wip map[happydns.Subdomain][]*happydns.Service, txts ...string) *happydns.Zone {
	t.Helper()
	storage := newInMemoryZoneStorage()

	prevZoneID := happydns.Identifier([]byte("prev-zone"))
	storage.zones[prevZoneID.String()] = &happydns.Zone{
		ZoneMeta: happydns.ZoneMeta{Id: prevZoneID, DefaultTTL: 3600},
		Services: prev,
	}

	wipZoneID := happydns.Identifier([]byte("wip-zone"))
	wipZone := &happydns.Zone{
		ZoneMeta: happydns.ZoneMeta{Id: wipZoneID, DefaultTTL: 3600, ParentZone: &prevZoneID},
		Services: wip,
	}
	storage.zones[wipZoneID.String()] = wipZone

	domain := &happydns.Domain{
		Id:          happydns.Identifier([]byte("test-domain")),
		ProviderId:  happydns.Identifier([]byte("test-provider")),
		DomainName:  "example.com.",
		ZoneHistory: []happydns.Identifier{wipZoneID, prevZoneID},
	}

	var records []happydns.Record
	for _, txt := range txts {
		records = append(records, &dns.TXT{
			Hdr: dns.RR_Header{Name: "www.example.com.", Rrtype: dns.TypeTXT, Class: dns.ClassINET, Ttl: 3600},
			Txt: []string{txt},
		})
	}

	uc := buildTestApplier(
		&mockProviderGetter{provider: &happydns.Provider{ProviderMeta: happydns.ProviderMeta{Type: "NoSuchProvider"}}},
		&mockZoneCorrector{},
		&mockZoneRetriever{records: records},
		&mockDomainUpdater{domain: domain},
		storage,
	)

	snapshot, err := uc.Apply(context.Background(), &happydns.User{Id: happydns.Identifier([]byte("test-user"))}, domain, wipZone, &happydns.ApplyZoneForm{CommitMsg: "deploy"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return snapshot
}

// A service the WIP zone deleted gives neither its id nor its comment to a
// record the provider holds on the same name.
func TestApply_PreviousZoneDoesNotReviveDeletedServices(t *testing.T) {
	snapshot := applyWith(t,
		map[happydns.Subdomain][]*happydns.Service{"www": {txtService("svc-s", "old", "old verification")}},
		map[happydns.Subdomain][]*happydns.Service{},
		"provider",
	)

	if len(snapshot.Services["www"]) != 1 {
		t.Fatalf("snapshot services %+v: want 1", snapshot.Services["www"])
	}
	s := snapshot.Services["www"][0]
	if s.Id.Equals(happydns.Identifier([]byte("svc-s"))) || s.UserComment != "" {
		t.Errorf("snapshot service: id %q, comment %q, those of the deleted service", s.Id, s.UserComment)
	}
}

// The previous published zone still tells apart the services the WIP zone
// edited and the provider did not change, which the WIP zone leaves tied.
func TestApply_PreviousZoneTellsTiedServicesApart(t *testing.T) {
	snapshot := applyWith(t,
		map[happydns.Subdomain][]*happydns.Service{"www": {txtService("svc-a", "a", "first"), txtService("svc-b", "b", "second")}},
		map[happydns.Subdomain][]*happydns.Service{"www": {txtService("svc-a", "a2", "first"), txtService("svc-b", "b2", "second")}},
		"a", "b",
	)

	for _, s := range snapshot.Services["www"] {
		txt := s.Service.(*svcs.TXT).Record.Txt
		want := map[string]string{"a": "svc-a", "b": "svc-b"}[txt]
		if !s.Id.Equals(happydns.Identifier([]byte(want))) {
			t.Errorf("snapshot service %q: id %q, want %q", txt, s.Id, want)
		}
	}
}

// A service the previous published zone ties to a record gets the metadata
// the WIP zone gives it, not the one it had when published.
func TestApply_PreviousZoneGivesTheMetadataOfTheWIPZone(t *testing.T) {
	snapshot := applyWith(t,
		map[happydns.Subdomain][]*happydns.Service{"www": {txtService("svc-a", "a", "first"), txtService("svc-b", "b", "second")}},
		map[happydns.Subdomain][]*happydns.Service{"www": {txtService("svc-a", "a2", "first edited"), txtService("svc-b", "b2", "second edited")}},
		"a", "b",
	)

	for _, s := range snapshot.Services["www"] {
		txt := s.Service.(*svcs.TXT).Record.Txt
		want := map[string]string{"a": "first edited", "b": "second edited"}[txt]
		if s.UserComment != want {
			t.Errorf("snapshot service %q: comment %q, want %q", txt, s.UserComment, want)
		}
	}
}
