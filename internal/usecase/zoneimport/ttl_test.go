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

package zoneimport_test

import (
	"strings"
	"testing"

	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	"git.happydns.org/happyDomain/model"
)

// deployed are the TTLs the records of subdomain are deployed with, by
// record, without their TTL.
func deployed(t *testing.T, zone *happydns.Zone, subdomain happydns.Subdomain) map[string]uint32 {
	t.Helper()
	ret := map[string]uint32{}
	for _, svc := range zone.Services[subdomain] {
		rrs := serviceUC.ListRecords(svc, "target.org.", zone.DefaultTTL)
		for _, rr := range rrs {
			ttl := rr.Header().Ttl
			rr.Header().Ttl = 0
			if _, ok := ret[rr.String()]; ok {
				t.Errorf("%s deployed twice", rr)
			}
			ret[rr.String()] = ttl
		}
	}
	return ret
}

func ttlOf(t *testing.T, records map[string]uint32, part string) uint32 {
	t.Helper()
	for rr, ttl := range records {
		if strings.Contains(rr, part) {
			return ttl
		}
	}
	t.Fatalf("no record with %q in %v", part, records)
	return 0
}

var importModes = []happydns.ImportMode{happydns.ImportMerge, happydns.ImportOverwrite}

// Records giving the same data as those of the zone at another TTL bring
// their TTL, once, in the service of the zone.
func TestApplyTTLChangeWins(t *testing.T) {
	for _, mode := range importModes {
		t.Run(string(mode), func(t *testing.T) {
			f := newFixture(t)
			domain, zone := f.newZone(t, "target.org.", targetZone)
			id := zone.Services["www"][0].Id

			zone, err := f.uc.ApplyZoneFile(alice, domain, strings.NewReader(`$TTL 3600
shop  IN A   203.0.113.5
shop  IN AAAA 2001:db8::5
www   300 IN A 198.51.100.1
`), "", mode)
			if err != nil {
				t.Fatal(err)
			}
			if got := ttlOf(t, deployed(t, zone, "www"), "198.51.100.1"); got != 300 {
				t.Errorf("www deployed at %d, want 300", got)
			}
			if len(zone.Services["www"]) != 1 || !zone.Services["www"][0].Id.Equals(id) {
				t.Errorf("services of www = %v, want the one of the zone, id %s", zone.Services["www"], id)
			}
		})
	}
}

// A record at another TTL than the rest of its service brings it too.
func TestApplyRecordTTLChangeWins(t *testing.T) {
	for _, mode := range importModes {
		t.Run(string(mode), func(t *testing.T) {
			f := newFixture(t)
			domain, zone := f.newZone(t, "target.org.", targetZone+"mixed IN A 192.0.2.4\nmixed 60 IN AAAA 2001:db8::4\n")

			zone, err := f.uc.ApplyZoneFile(alice, domain, strings.NewReader(`$TTL 3600
shop  IN A   203.0.113.5
mixed IN A   192.0.2.4
mixed 120 IN AAAA 2001:db8::4
`), "", mode)
			if err != nil {
				t.Fatal(err)
			}
			records := deployed(t, zone, "mixed")
			if got := ttlOf(t, records, "2001:db8::4"); got != 120 {
				t.Errorf("AAAA of mixed deployed at %d, want 120", got)
			}
			if got := ttlOf(t, records, "192.0.2.4"); got != 3600 {
				t.Errorf("A of mixed deployed at %d, want 3600", got)
			}
		})
	}
}

// Records giving the same data at the same TTL leave the service of the
// zone as it was.
func TestApplySameTTLKeepsTheService(t *testing.T) {
	for _, mode := range importModes {
		t.Run(string(mode), func(t *testing.T) {
			f := newFixture(t)
			domain, zone := f.newZone(t, "target.org.", targetZone)
			id := zone.Services["www"][0].Id

			zone, err := f.uc.ApplyZoneFile(alice, domain, strings.NewReader("$TTL 3600\nwww IN A 198.51.100.1\n"), "", mode)
			if err != nil {
				t.Fatal(err)
			}
			if len(zone.Services["www"]) != 1 || !zone.Services["www"][0].Id.Equals(id) || zone.Services["www"][0].Ttl != 0 {
				t.Errorf("services of www = %v, want the one of the zone, id %s", zone.Services["www"], id)
			}
		})
	}
}

// Overwritten, the zone takes the default TTL of the file; its records keep
// the TTL they have in the file.
func TestApplyOverwriteTakesTheDefaultTTL(t *testing.T) {
	f := newFixture(t)
	domain, _ := f.newZone(t, "target.org.", targetZone)

	zone, err := f.uc.ApplyZoneFile(alice, domain, strings.NewReader(`$TTL 300
www   IN A   198.51.100.1
blog  IN A   198.51.100.2
shop  3600 IN A 203.0.113.5
`), "", happydns.ImportOverwrite)
	if err != nil {
		t.Fatal(err)
	}
	if zone.DefaultTTL != 300 {
		t.Errorf("default TTL = %d, want 300, the one of the file", zone.DefaultTTL)
	}
	for subdomain, want := range map[happydns.Subdomain]uint32{"www": 300, "blog": 300, "shop": 3600} {
		if got := ttlOf(t, deployed(t, zone, subdomain), "IN"); got != want {
			t.Errorf("%s deployed at %d, want %d", subdomain, got, want)
		}
	}
	if got := zone.Services["www"][0].Ttl; got != 0 {
		t.Errorf("TTL of the service of www = %d, want 0: it follows the default TTL", got)
	}
}

// Merged, the zone keeps its default TTL; the records of the file keep the
// TTL they have in the file.
func TestApplyMergeKeepsTheDefaultTTL(t *testing.T) {
	f := newFixture(t)
	domain, _ := f.newZone(t, "target.org.", targetZone)

	zone, err := f.uc.ApplyZoneFile(alice, domain, strings.NewReader("$TTL 300\nshop IN A 203.0.113.5\nshop IN AAAA 2001:db8::5\n"), "", happydns.ImportMerge)
	if err != nil {
		t.Fatal(err)
	}
	if zone.DefaultTTL != 3600 {
		t.Errorf("default TTL = %d, want 3600, the one of the zone", zone.DefaultTTL)
	}
	if got := ttlOf(t, deployed(t, zone, "shop"), "203.0.113.5"); got != 300 {
		t.Errorf("shop deployed at %d, want 300", got)
	}
	if got := ttlOf(t, deployed(t, zone, "www"), "198.51.100.1"); got != 3600 {
		t.Errorf("www deployed at %d, want 3600", got)
	}
}

// The first zone of a domain made from a source with no default TTL takes
// the usual one.
func TestApplyFirstZoneWithoutDefaultTTL(t *testing.T) {
	f := newFixture(t)
	tpl := f.template(t, alice, "mail")
	tpl.DefaultTTL = 0
	domain := &happydns.Domain{Id: happydns.Identifier("target.org."), Owner: alice.Id, DomainName: "target.org."}

	zone, err := f.uc.ApplyZoneTemplate(alice, domain, tpl, happydns.ImportMerge)
	if err != nil {
		t.Fatal(err)
	}
	if zone.DefaultTTL != 3600 {
		t.Errorf("default TTL of the first zone = %d, want 3600", zone.DefaultTTL)
	}
}
