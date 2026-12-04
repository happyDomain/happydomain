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

package hostedservice

import (
	"errors"
	"testing"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/usecase/hostedservice/hostedservicetest"
	happydns "git.happydns.org/happyDomain/model"
	"git.happydns.org/happyDomain/services/abstract"
)

func TestStripPrefix(t *testing.T) {
	for _, tc := range []struct {
		in       string
		prefixes []string
		want     string
		wantOK   bool
	}{
		{"mta-sts.example.com.", []string{"mta-sts."}, "example.com.", true},
		{"mta-sts.example.com", []string{"mta-sts."}, "example.com.", true},
		{"MTA-STS.example.com.", []string{"mta-sts."}, "example.com.", true},
		{"example.com.", []string{"mta-sts."}, "example.com.", false},
		// A domain that merely starts with the same letters is not a policy host.
		{"mta-stsx.example.com.", []string{"mta-sts."}, "mta-stsx.example.com.", false},
		{"autoconfig.example.com", []string{"autoconfig.", "autodiscover."}, "example.com.", true},
		{"autodiscover.example.com.", []string{"autoconfig.", "autodiscover."}, "example.com.", true},
		{"www.example.com", []string{"autoconfig.", "autodiscover."}, "www.example.com.", false},
	} {
		got, ok := StripPrefix(tc.in, tc.prefixes...)
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("StripPrefix(%q, %v) = (%q, %v); want (%q, %v)", tc.in, tc.prefixes, got, ok, tc.want, tc.wantOK)
		}
	}
}

// zoneWith builds a zone holding the given services at the apex.
func zoneWith(id byte, services ...happydns.ServiceBody) (*happydns.Zone, happydns.Identifier) {
	zoneID := happydns.Identifier{id}
	zone := &happydns.Zone{
		ZoneMeta: happydns.ZoneMeta{Id: zoneID},
		Services: map[happydns.Subdomain][]*happydns.Service{},
	}
	for _, s := range services {
		zone.Services[""] = append(zone.Services[""], &happydns.Service{Service: s})
	}
	return zone, zoneID
}

func TestFindService(t *testing.T) {
	want := &abstract.EmailAutoConfig{}
	other := &abstract.EmailAutoConfig{}

	zone1, id1 := zoneWith(1, &abstract.MTASTS{}, want)
	zone2, id2 := zoneWith(2, other)

	domains := &hostedservicetest.FakeDomains{ByName: map[string][]*happydns.Domain{
		"example.com.": {
			// Skipped: no zone published yet.
			{DomainName: "example.com."},
			// Skipped: its zone cannot be loaded.
			{DomainName: "example.com.", ZoneHistory: []happydns.Identifier{{0x99}}},
			{DomainName: "example.com.", ZoneHistory: []happydns.Identifier{id1}},
			{DomainName: "example.com.", ZoneHistory: []happydns.Identifier{id2}},
		},
		"onlympta.example.": {
			{DomainName: "onlympta.example.", ZoneHistory: []happydns.Identifier{id1}},
		},
	}}
	zones := &hostedservicetest.FakeZones{ByID: map[string]*happydns.Zone{
		id1.String(): zone1,
		id2.String(): zone2,
	}}
	store := NewStore(domains, zones)

	t.Run("first usable domain wins", func(t *testing.T) {
		got, _, err := FindService[*abstract.EmailAutoConfig](store, "example.com.")
		if err != nil {
			t.Fatalf("FindService: %v", err)
		}
		if got != want {
			t.Errorf("FindService returned %p; want the service of the first usable domain %p", got, want)
		}
	})

	t.Run("picks the requested type", func(t *testing.T) {
		if _, _, err := FindService[*abstract.MTASTS](store, "example.com."); err != nil {
			t.Errorf("FindService[MTASTS]: %v", err)
		}
	})

	t.Run("service of another type", func(t *testing.T) {
		zone, id := zoneWith(3, &abstract.MTASTS{})
		store := NewStore(
			&hostedservicetest.FakeDomains{ByName: map[string][]*happydns.Domain{"mta.example.": {{ZoneHistory: []happydns.Identifier{id}}}}},
			&hostedservicetest.FakeZones{ByID: map[string]*happydns.Zone{id.String(): zone}},
		)

		if _, _, err := FindService[*abstract.EmailAutoConfig](store, "mta.example."); !errors.Is(err, happydns.ErrNotFound) {
			t.Errorf("FindService error = %v; want ErrNotFound", err)
		}
	})

	t.Run("unknown domain", func(t *testing.T) {
		if _, _, err := FindService[*abstract.EmailAutoConfig](store, "unknown.example."); !errors.Is(err, happydns.ErrNotFound) {
			t.Errorf("FindService error = %v; want ErrNotFound", err)
		}
	})

	t.Run("storage error", func(t *testing.T) {
		boom := errors.New("storage is down")
		failing := NewStore(&hostedservicetest.FakeDomains{Err: boom}, zones)

		if _, _, err := FindService[*abstract.EmailAutoConfig](failing, "example.com."); !errors.Is(err, boom) {
			t.Errorf("FindService error = %v; want the storage error", err)
		}
	})
}

func TestIsManaged(t *testing.T) {
	hostedPolicy := &abstract.MTASTS{PolicyCNAME: &dns.CNAME{
		Hdr:    dns.RR_Header{Name: "mta-sts", Rrtype: dns.TypeCNAME, Class: dns.ClassINET},
		Target: "happydomain.example.com.",
	}}

	store := func(name string, service happydns.ServiceBody) Store {
		domains, zones := hostedservicetest.NewStore(t, name, service)
		return NewStore(domains, zones)
	}

	t.Run("service without a hosted notion", func(t *testing.T) {
		got, err := IsManaged[*abstract.EmailAutoConfig](store("example.com.", &abstract.EmailAutoConfig{}), "autoconfig.example.com.", "autoconfig.")
		if err != nil || !got {
			t.Errorf("IsManaged = (%v, %v); want (true, nil)", got, err)
		}
	})

	t.Run("hosted service", func(t *testing.T) {
		got, err := IsManaged[*abstract.MTASTS](store("example.com.", hostedPolicy), "mta-sts.example.com.", "mta-sts.")
		if err != nil || !got {
			t.Errorf("IsManaged = (%v, %v); want (true, nil)", got, err)
		}
	})

	t.Run("service configured for the DNS half only", func(t *testing.T) {
		got, err := IsManaged[*abstract.MTASTS](store("example.com.", &abstract.MTASTS{}), "mta-sts.example.com.", "mta-sts.")
		if err != nil || got {
			t.Errorf("IsManaged = (%v, %v); want (false, nil)", got, err)
		}
	})

	t.Run("name outside the prefixes", func(t *testing.T) {
		got, err := IsManaged[*abstract.MTASTS](store("example.com.", hostedPolicy), "example.com.", "mta-sts.")
		if err != nil || got {
			t.Errorf("IsManaged = (%v, %v); want (false, nil)", got, err)
		}
	})

	t.Run("unknown domain", func(t *testing.T) {
		got, err := IsManaged[*abstract.MTASTS](store("example.com.", hostedPolicy), "mta-sts.unknown.example.", "mta-sts.")
		if err != nil || got {
			t.Errorf("IsManaged = (%v, %v); want (false, nil)", got, err)
		}
	})

	t.Run("storage error", func(t *testing.T) {
		boom := errors.New("storage is down")
		_, zones := hostedservicetest.NewStore(t, "example.com.", hostedPolicy)
		failing := NewStore(&hostedservicetest.FakeDomains{Err: boom}, zones)

		got, err := IsManaged[*abstract.MTASTS](failing, "mta-sts.example.com.", "mta-sts.")
		if !errors.Is(err, boom) || got {
			t.Errorf("IsManaged = (%v, %v); want (false, the storage error)", got, err)
		}
	})
}

// storeWithZones wires one domain per key of zones, each owning a zone that
// holds the given services at their subdomain.
func storeWithZones(zones map[string]map[happydns.Subdomain]happydns.ServiceBody) Store {
	domains := &hostedservicetest.FakeDomains{ByName: map[string][]*happydns.Domain{}}
	fakeZones := &hostedservicetest.FakeZones{ByID: map[string]*happydns.Zone{}}

	var n byte
	for name, services := range zones {
		n++
		zoneID := happydns.Identifier{0x40 + n}
		zone := &happydns.Zone{
			ZoneMeta: happydns.ZoneMeta{Id: zoneID},
			Services: map[happydns.Subdomain][]*happydns.Service{},
		}
		for sub, s := range services {
			zone.Services[sub] = append(zone.Services[sub], &happydns.Service{Service: s})
		}
		domains.ByName[name] = []*happydns.Domain{{DomainName: name, ZoneHistory: []happydns.Identifier{zoneID}}}
		fakeZones.ByID[zoneID.String()] = zone
	}

	return NewStore(domains, fakeZones)
}

// The service must be the one of the requested name: a service configured on
// a subdomain does not apply to the apex, nor the other way around.
func TestFindService_Subdomain(t *testing.T) {
	apex := &abstract.MTASTS{}
	sub := &abstract.MTASTS{}
	store := storeWithZones(map[string]map[happydns.Subdomain]happydns.ServiceBody{
		"example.com.": {"": apex, "sub": sub},
	})

	for fqdn, want := range map[string]*abstract.MTASTS{
		"example.com.":       apex,
		"sub.example.com.":   sub,
		"SUB.example.com":    sub,
		"other.example.com.": nil,
		"a.sub.example.com.": nil,
		"com.":               nil,
		".":                  nil,
		"":                   nil,
	} {
		got, _, err := FindService[*abstract.MTASTS](store, fqdn)
		if want == nil {
			if !errors.Is(err, happydns.ErrNotFound) {
				t.Errorf("FindService(%q) = (%p, %v); want ErrNotFound", fqdn, got, err)
			}
			continue
		}
		if err != nil || got != want {
			t.Errorf("FindService(%q) = (%p, %v); want %p", fqdn, got, err, want)
		}
	}

	t.Run("deeper subdomain", func(t *testing.T) {
		deep := &abstract.MTASTS{}
		store := storeWithZones(map[string]map[happydns.Subdomain]happydns.ServiceBody{
			"example.com.": {"a.sub": deep},
		})

		if got, _, err := FindService[*abstract.MTASTS](store, "a.sub.example.com."); err != nil || got != deep {
			t.Errorf("FindService = (%p, %v); want %p", got, err, deep)
		}
	})

	// The apex must not borrow the service of a subdomain: the Caddy hook would
	// then authorise a certificate for the apex host.
	t.Run("only a subdomain carries it", func(t *testing.T) {
		store := storeWithZones(map[string]map[happydns.Subdomain]happydns.ServiceBody{
			"example.com.": {"sub": &abstract.MTASTS{}},
		})

		if _, _, err := FindService[*abstract.MTASTS](store, "example.com."); !errors.Is(err, happydns.ErrNotFound) {
			t.Errorf("FindService(apex) error = %v; want ErrNotFound", err)
		}
		if managed, err := IsManaged[*abstract.MTASTS](store, "mta-sts.example.com.", "mta-sts."); err != nil || managed {
			t.Errorf("IsManaged(mta-sts.<apex>) = (%v, %v); want (false, nil)", managed, err)
		}
	})
}

// A subdomain registered as a domain of its own takes precedence over the
// same name inside its parent's zone, and only a missing service lets the
// lookup fall back to the parent.
func TestFindService_ClosestDomain(t *testing.T) {
	inParent := &abstract.MTASTS{}
	inChild := &abstract.MTASTS{}

	t.Run("closest wins", func(t *testing.T) {
		store := storeWithZones(map[string]map[happydns.Subdomain]happydns.ServiceBody{
			"example.com.":     {"sub": inParent},
			"sub.example.com.": {"": inChild},
		})

		if got, _, err := FindService[*abstract.MTASTS](store, "sub.example.com."); err != nil || got != inChild {
			t.Errorf("FindService = (%p, %v); want the registered domain's %p", got, err, inChild)
		}
	})

	t.Run("falls back to the parent", func(t *testing.T) {
		store := storeWithZones(map[string]map[happydns.Subdomain]happydns.ServiceBody{
			"example.com.":     {"sub": inParent},
			"sub.example.com.": {"": &abstract.EmailAutoConfig{}},
		})

		if got, _, err := FindService[*abstract.MTASTS](store, "sub.example.com."); err != nil || got != inParent {
			t.Errorf("FindService = (%p, %v); want the parent's %p", got, err, inParent)
		}
	})
}

// The lookup only moves on to the parent when the closer name is unknown: any
// other storage error must surface instead of being masked by a parent match.
func TestFindService_ParentStorageError(t *testing.T) {
	boom := errors.New("storage is down")
	store := storeWithZones(map[string]map[happydns.Subdomain]happydns.ServiceBody{
		"example.com.": {"sub": &abstract.MTASTS{}},
	})
	store.Domains.(*hostedservicetest.FakeDomains).ErrByName = map[string]error{"example.com.": boom}

	if _, _, err := FindService[*abstract.MTASTS](store, "sub.example.com."); !errors.Is(err, boom) {
		t.Errorf("FindService error = %v; want the storage error", err)
	}
}

// The live DNS records refer to the last published zone: until the work in
// progress one is applied, its services must still be found.
func TestFindServices_PublishedZone(t *testing.T) {
	wip := &abstract.MTASTS{}
	published := &abstract.MTASTS{}
	older := &abstract.MTASTS{}

	wipZone, wipID := zoneWith(1, wip)
	pubZone, pubID := zoneWith(2, published)
	oldZone, oldID := zoneWith(3, older)

	store := func(history ...happydns.Identifier) Store {
		return NewStore(
			&hostedservicetest.FakeDomains{ByName: map[string][]*happydns.Domain{
				"example.com.": {{DomainName: "example.com.", ZoneHistory: history}},
			}},
			&hostedservicetest.FakeZones{ByID: map[string]*happydns.Zone{
				wipID.String(): wipZone,
				pubID.String(): pubZone,
				oldID.String(): oldZone,
			}},
		)
	}

	t.Run("work in progress first, then last published", func(t *testing.T) {
		got, _, err := FindServices[*abstract.MTASTS](store(wipID, pubID, oldID), "example.com.")
		if err != nil {
			t.Fatalf("FindServices: %v", err)
		}
		if len(got) != 2 || got[0] != wip || got[1] != published {
			t.Errorf("FindServices = %v; want [wip, published]", got)
		}
	})

	t.Run("nothing published yet", func(t *testing.T) {
		got, _, err := FindServices[*abstract.MTASTS](store(wipID), "example.com.")
		if err != nil || len(got) != 1 || got[0] != wip {
			t.Errorf("FindServices = (%v, %v); want [wip]", got, err)
		}
	})

	t.Run("published zone cannot be loaded", func(t *testing.T) {
		got, _, err := FindServices[*abstract.MTASTS](store(wipID, happydns.Identifier{0x99}), "example.com.")
		if err != nil || len(got) != 1 || got[0] != wip {
			t.Errorf("FindServices = (%v, %v); want [wip]", got, err)
		}
	})

	t.Run("service only in the published zone", func(t *testing.T) {
		bare, bareID := zoneWith(4)
		s := store(bareID, pubID)
		s.Zones.(*hostedservicetest.FakeZones).ByID[bareID.String()] = bare

		got, _, err := FindServices[*abstract.MTASTS](s, "example.com.")
		if err != nil || len(got) != 1 || got[0] != published {
			t.Errorf("FindServices = (%v, %v); want [published]", got, err)
		}
	})

	t.Run("FindService keeps returning the work in progress one", func(t *testing.T) {
		got, _, err := FindService[*abstract.MTASTS](store(wipID, pubID), "example.com.")
		if err != nil || got != wip {
			t.Errorf("FindService = (%p, %v); want %p", got, err, wip)
		}
	})

	t.Run("unknown domain", func(t *testing.T) {
		if _, _, err := FindServices[*abstract.MTASTS](store(wipID), "unknown.example."); !errors.Is(err, happydns.ErrNotFound) {
			t.Errorf("FindServices error = %v; want ErrNotFound", err)
		}
	})
}

// The lookup tells where it found the service: the zone it comes from, so
// that the names its records store, relative, can be made full again.
func TestFindService_Location(t *testing.T) {
	store := storeWithZones(map[string]map[happydns.Subdomain]happydns.ServiceBody{
		"example.com.":     {"": &abstract.MTASTS{}, "a.sub": &abstract.MTASTS{}},
		"own.example.com.": {"": &abstract.MTASTS{}},
	})

	for fqdn, want := range map[string]Location{
		"example.com.":       {Origin: "example.com."},
		"A.sub.example.com.": {Origin: "example.com."},
		"own.example.com":    {Origin: "own.example.com."},
	} {
		_, got, err := FindService[*abstract.MTASTS](store, fqdn)
		if err != nil || got != want {
			t.Errorf("FindService(%q) location = (%+v, %v); want %+v", fqdn, got, err, want)
		}
		if _, got, err := FindServices[*abstract.MTASTS](store, fqdn); err != nil || got != want {
			t.Errorf("FindServices(%q) location = (%+v, %v); want %+v", fqdn, got, err, want)
		}
	}
}
