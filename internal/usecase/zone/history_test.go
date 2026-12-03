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

package zone

import (
	"testing"

	"git.happydns.org/happyDomain/model"
)

// storedDomain keeps a domain as its storage holds it.
type storedDomain struct {
	domain happydns.Domain
}

func (s *storedDomain) Update(_ happydns.Identifier, _ *happydns.User, update func(*happydns.Domain)) error {
	update(&s.domain)
	return nil
}

// A revision added to the history by another request, after domain was
// loaded, stays in the history.
func TestAddToHistoryKeepsARevisionAddedMeanwhile(t *testing.T) {
	a, other := happydns.Identifier{0x0a}, happydns.Identifier{0x0b}
	domain := &happydns.Domain{Id: happydns.Identifier{0x10}, DomainName: "example.com.", ZoneHistory: []happydns.Identifier{a}}
	stored := &storedDomain{domain: happydns.Domain{Id: domain.Id, DomainName: domain.DomainName, ZoneHistory: []happydns.Identifier{other, a}}}

	zone := &happydns.Zone{}
	create := func(z *happydns.Zone) error {
		z.Id = happydns.Identifier{0x0c}
		return nil
	}
	if err := AddToHistory(create, stored, &happydns.User{}, domain, zone); err != nil {
		t.Fatal(err)
	}

	want := []happydns.Identifier{zone.Id, other, a}
	for _, got := range [][]happydns.Identifier{stored.domain.ZoneHistory, domain.ZoneHistory} {
		if len(got) != len(want) {
			t.Fatalf("history = %v, want %v", got, want)
		}
		for i := range want {
			if !got[i].Equals(want[i]) {
				t.Fatalf("history = %v, want %v", got, want)
			}
		}
	}
}
