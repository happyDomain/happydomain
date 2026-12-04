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
	"testing"
	"time"

	"git.happydns.org/happyDomain/internal/storage/inmemory"
	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	"git.happydns.org/happyDomain/model"
)

// A zone changed is dated as changed: an import tells by its date whether a
// draft was changed meanwhile.
func TestUpdateDatesTheChange(t *testing.T) {
	store, err := inmemory.Instantiate()
	if err != nil {
		t.Fatal(err)
	}
	before := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	zone := &happydns.Zone{
		ZoneMeta: happydns.ZoneMeta{LastModified: before},
		Services: map[happydns.Subdomain][]*happydns.Service{},
	}
	if err := store.CreateZone(zone); err != nil {
		t.Fatal(err)
	}

	getZone := zoneUC.NewGetZoneUsecase(store)
	if err := zoneUC.NewUpdateZoneUsease(store, getZone).Update(zone.Id, func(z *happydns.Zone) {
		z.DefaultTTL = 300
	}); err != nil {
		t.Fatal(err)
	}

	saved, err := getZone.Get(zone.Id)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.LastModified.After(before) {
		t.Errorf("zone changed last modified at %s, want after %s", saved.LastModified, before)
	}
}
