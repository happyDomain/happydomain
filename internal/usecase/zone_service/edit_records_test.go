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

package zoneService_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/serviceanalyzer"
	"git.happydns.org/happyDomain/internal/storage"
	"git.happydns.org/happyDomain/internal/storage/inmemory"
	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	zoneServiceUC "git.happydns.org/happyDomain/internal/usecase/zone_service"
	"git.happydns.org/happyDomain/model"
	_ "git.happydns.org/happyDomain/services"
	_ "git.happydns.org/happyDomain/services/abstract"
)

const origin = "example.com."

const zoneFile = `$ORIGIN example.com.
$TTL 3600
@     IN SOA ns1.provider.net. hostmaster.example.com. 1 7200 3600 1209600 3600
@     IN NS  ns1.provider.net.
www   IN A   192.0.2.1
`

var alice = &happydns.User{Id: happydns.Identifier{0x01}, Email: "alice@example.org"}

// domains keeps the zone history of a domain as its storage holds it.
type domains struct {
	updates int
	history []happydns.Identifier
}

func (d *domains) Update(_ happydns.Identifier, _ *happydns.User, update func(*happydns.Domain)) error {
	domain := happydns.Domain{ZoneHistory: d.history}
	update(&domain)
	d.updates++
	d.history = domain.ZoneHistory
	return nil
}

type fixture struct {
	store   storage.Storage
	domains *domains
	uc      *zoneServiceUC.Service
	domain  *happydns.Domain
	zone    *happydns.Zone
}

func newFixture(t *testing.T, published bool) *fixture {
	t.Helper()
	store, err := inmemory.Instantiate()
	if err != nil {
		t.Fatal(err)
	}

	zp := dns.NewZoneParser(strings.NewReader(zoneFile), origin, "")
	var rrs []happydns.Record
	for rr, ok := zp.Next(); ok; rr, ok = zp.Next() {
		rrs = append(rrs, rr)
	}
	if err := zp.Err(); err != nil {
		t.Fatal(err)
	}
	services, ttl, err := serviceanalyzer.AnalyzeZone(origin, rrs)
	if err != nil {
		t.Fatal(err)
	}
	zone := &happydns.Zone{ZoneMeta: happydns.ZoneMeta{DefaultTTL: ttl}, Services: services}
	if published {
		now := time.Now()
		zone.Published = &now
	}
	if err := store.CreateZone(zone); err != nil {
		t.Fatal(err)
	}

	d := &domains{history: []happydns.Identifier{zone.Id}}
	zones := zoneUC.NewZoneUsecases(store, serviceUC.NewServiceUsecases())
	return &fixture{
		store:   store,
		domains: d,
		uc:      zoneServiceUC.NewZoneServiceUsecases(d, zones.CreateZoneUC, serviceUC.NewValidateServiceUsecase(), store, zones),
		domain:  &happydns.Domain{Id: happydns.Identifier{0x10}, Owner: alice.Id, DomainName: origin, ZoneHistory: []happydns.Identifier{zone.Id}},
		zone:    zone,
	}
}

// recordsOf lists the records of a zone, as text, sorted.
func recordsOf(t *testing.T, zone *happydns.Zone) []string {
	t.Helper()
	rrs := zoneUC.NewListRecordsUsecase().List(&happydns.Domain{DomainName: origin}, zone)
	var ret []string
	for _, rr := range rrs {
		ret = append(ret, strings.Join(strings.Fields(rr.String()), " "))
	}
	slices.Sort(ret)
	return ret
}

// stored reads the zone back from the storage.
func (f *fixture) stored(t *testing.T, id happydns.Identifier) []string {
	t.Helper()
	msg, err := f.store.GetZone(id)
	if err != nil {
		t.Fatal(err)
	}
	zone, err := zoneUC.ParseZone(msg)
	if err != nil {
		t.Fatal(err)
	}
	return recordsOf(t, zone)
}

func contains(records []string, part string) bool {
	return slices.ContainsFunc(records, func(r string) bool { return strings.Contains(r, part) })
}

func TestAddRecordsToZone(t *testing.T) {
	f := newFixture(t, false)

	zone, err := f.uc.AddRecordsToZone(alice, f.domain, f.zone, []string{"blog 3600 IN A 192.0.2.7", "blog.example.com. 3600 IN AAAA 2001:db8::7"})
	if err != nil {
		t.Fatal(err)
	}
	if !zone.Id.Equals(f.zone.Id) {
		t.Errorf("zone changed = %s, want the draft %s itself", zone.Id, f.zone.Id)
	}
	if f.domains.updates != 0 {
		t.Errorf("history of the domain changed for a draft: %v", f.domains.history)
	}
	got := f.stored(t, zone.Id)
	if !contains(got, "192.0.2.7") || !contains(got, "2001:db8::7") {
		t.Errorf("stored records = %v, want both added", got)
	}
}

func TestDeleteRecordsFromZone(t *testing.T) {
	f := newFixture(t, false)

	zone, err := f.uc.DeleteRecordsFromZone(alice, f.domain, f.zone, []string{"www IN A 192.0.2.1"})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.stored(t, zone.Id); contains(got, "192.0.2.1") {
		t.Errorf("stored records = %v, want www deleted", got)
	}
}

func TestUpdateZoneRecord(t *testing.T) {
	f := newFixture(t, false)

	zone, err := f.uc.UpdateZoneRecord(alice, f.domain, f.zone, happydns.UpdateRecordForm{OldRR: "www IN A 192.0.2.1", NewRR: "www 3600 IN A 192.0.2.2"})
	if err != nil {
		t.Fatal(err)
	}
	if got := f.stored(t, zone.Id); contains(got, "192.0.2.1") || !contains(got, "192.0.2.2") {
		t.Errorf("stored records = %v, want www updated", got)
	}
}

// A published zone is never changed: the records go to a zone derived from
// it, put first in the history of the domain.
func TestEditRecordsOfAPublishedZone(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(f *fixture) (*happydns.Zone, error)
	}{
		{"add", func(f *fixture) (*happydns.Zone, error) {
			return f.uc.AddRecordsToZone(alice, f.domain, f.zone, []string{"blog 3600 IN A 192.0.2.7"})
		}},
		{"delete", func(f *fixture) (*happydns.Zone, error) {
			return f.uc.DeleteRecordsFromZone(alice, f.domain, f.zone, []string{"www IN A 192.0.2.1"})
		}},
		{"update", func(f *fixture) (*happydns.Zone, error) {
			return f.uc.UpdateZoneRecord(alice, f.domain, f.zone, happydns.UpdateRecordForm{OldRR: "www IN A 192.0.2.1", NewRR: "www 3600 IN A 192.0.2.2"})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, true)
			before := f.stored(t, f.zone.Id)

			zone, err := tc.edit(f)
			if err != nil {
				t.Fatal(err)
			}
			if zone.Id.Equals(f.zone.Id) || zone.ParentZone == nil || !zone.ParentZone.Equals(f.zone.Id) {
				t.Errorf("zone changed = %s, parent %v; want a zone derived from %s", zone.Id, zone.ParentZone, f.zone.Id)
			}
			if len(f.domains.history) != 2 || !f.domains.history[0].Equals(zone.Id) {
				t.Errorf("history of the domain = %v, want the derived zone first", f.domains.history)
			}
			if after := f.stored(t, f.zone.Id); !slices.Equal(after, before) {
				t.Errorf("published zone changed:\n%s\nwant:\n%s", strings.Join(after, "\n"), strings.Join(before, "\n"))
			}
			if derived := f.stored(t, zone.Id); slices.Equal(derived, before) {
				t.Errorf("derived zone = %v, want the edit saved in it", derived)
			}
		})
	}
}

// A request that does not read whole is refused before anything happens: no
// zone is derived from a published one, nothing is written.
func TestEditRecordsRefusesInvalidInput(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(f *fixture) (*happydns.Zone, error)
	}{
		{"no record", func(f *fixture) (*happydns.Zone, error) {
			return f.uc.AddRecordsToZone(alice, f.domain, f.zone, nil)
		}},
		{"syntax error after a valid record", func(f *fixture) (*happydns.Zone, error) {
			return f.uc.AddRecordsToZone(alice, f.domain, f.zone, []string{"blog 3600 IN A 192.0.2.7", "mail 3600 IN A not-an-ip"})
		}},
		{"empty record", func(f *fixture) (*happydns.Zone, error) {
			return f.uc.AddRecordsToZone(alice, f.domain, f.zone, []string{""})
		}},
		{"add out of the domain", func(f *fixture) (*happydns.Zone, error) {
			return f.uc.AddRecordsToZone(alice, f.domain, f.zone, []string{"www.example.org. 3600 IN A 192.0.2.7"})
		}},
		{"add to a domain sharing a suffix", func(f *fixture) (*happydns.Zone, error) {
			return f.uc.AddRecordsToZone(alice, f.domain, f.zone, []string{"badexample.com. 3600 IN A 192.0.2.7"})
		}},
		{"delete out of the domain", func(f *fixture) (*happydns.Zone, error) {
			return f.uc.DeleteRecordsFromZone(alice, f.domain, f.zone, []string{"www.example.org. 3600 IN A 192.0.2.1"})
		}},
		{"update to out of the domain", func(f *fixture) (*happydns.Zone, error) {
			return f.uc.UpdateZoneRecord(alice, f.domain, f.zone, happydns.UpdateRecordForm{OldRR: "www IN A 192.0.2.1", NewRR: "www.example.org. 3600 IN A 192.0.2.1"})
		}},
		{"update from out of the domain", func(f *fixture) (*happydns.Zone, error) {
			return f.uc.UpdateZoneRecord(alice, f.domain, f.zone, happydns.UpdateRecordForm{OldRR: "www.example.org. 3600 IN A 192.0.2.1", NewRR: "www 3600 IN A 192.0.2.1"})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, true)
			before := f.stored(t, f.zone.Id)

			if _, err := tc.edit(f); !errors.As(err, new(happydns.ValidationError)) {
				t.Fatalf("got %v, want a ValidationError", err)
			}
			if f.domains.updates != 0 {
				t.Errorf("history of the domain changed: %v, want no zone derived", f.domains.history)
			}
			if after := f.stored(t, f.zone.Id); !slices.Equal(after, before) {
				t.Errorf("zone changed:\n%s", strings.Join(after, "\n"))
			}
		})
	}
}

// A record missing from the zone stops the edit before it is saved, the
// records deleted before it included.
func TestDeleteRecordsFromZoneNotFound(t *testing.T) {
	f := newFixture(t, false)
	before := f.stored(t, f.zone.Id)

	_, err := f.uc.DeleteRecordsFromZone(alice, f.domain, f.zone, []string{"www IN A 192.0.2.1", "www IN A 192.0.2.99"})
	if !errors.As(err, new(happydns.NotFoundError)) {
		t.Fatalf("got %v, want a NotFoundError", err)
	}
	if after := f.stored(t, f.zone.Id); !slices.Equal(after, before) {
		t.Errorf("zone saved after a failure:\n%s", strings.Join(after, "\n"))
	}
}
