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

package zoneService

import (
	"errors"
	"testing"
	"time"

	happydns "git.happydns.org/happyDomain/model"
)

// TestUnknownServiceDerivesNoZone checks that acting on a service the zone
// does not hold answers NotFoundError before deriving a new zone from a
// published one: the zone creator and domain updater are nil, so reaching
// them would panic.
func TestUnknownServiceDerivesNoZone(t *testing.T) {
	published := time.Now()
	zone := &happydns.Zone{
		ZoneMeta: happydns.ZoneMeta{Published: &published},
		Services: map[happydns.Subdomain][]*happydns.Service{
			"": {{ServiceMeta: happydns.ServiceMeta{Id: happydns.Identifier{1}}}},
		},
	}
	uc := NewZoneServiceUsecases(nil, nil, nil, nil, nil)
	unknown := happydns.Identifier{2}

	var nf happydns.NotFoundError

	if _, err := uc.RemoveServiceFromZone(nil, &happydns.Domain{}, zone, "", unknown); !errors.As(err, &nf) {
		t.Errorf("RemoveServiceFromZone(unknown) error = %v, want a NotFoundError", err)
	}
	if _, err := uc.UpdateZoneService(nil, &happydns.Domain{}, zone, "@", "example.org.", unknown, &happydns.Service{}); !errors.As(err, &nf) {
		t.Errorf("UpdateZoneService(unknown) error = %v, want a NotFoundError", err)
	}
	// The service exists, but not under this subdomain.
	if _, err := uc.UpdateZoneService(nil, &happydns.Domain{}, zone, "www", "example.org.", happydns.Identifier{1}, &happydns.Service{}); !errors.As(err, &nf) {
		t.Errorf("UpdateZoneService(other subdomain) error = %v, want a NotFoundError", err)
	}
}
