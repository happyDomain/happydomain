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

	"git.happydns.org/happyDomain/model"
	"git.happydns.org/happyDomain/providers"
)

// Prepare hands over the records whose provider settings change, for the user
// to be warned even when the number of corrections matches the selection.
func TestPrepare_ReportsSettingsChanges(t *testing.T) {
	provider := &happydns.Provider{
		ProviderMeta: happydns.ProviderMeta{Type: "DDNSServer"},
		Provider:     &providers.DDNSServer{},
	}

	storage := newInMemoryZoneStorage()
	wipZoneID := happydns.Identifier([]byte("wip-zone"))
	wipZone := &happydns.Zone{
		ZoneMeta: happydns.ZoneMeta{Id: wipZoneID, DefaultTTL: 3600},
		Services: map[happydns.Subdomain][]*happydns.Service{},
	}
	storage.zones[wipZoneID.String()] = wipZone

	domain := &happydns.Domain{
		Id:          happydns.Identifier([]byte("test-domain")),
		ProviderId:  happydns.Identifier([]byte("test-provider")),
		DomainName:  "example.com.",
		ZoneHistory: []happydns.Identifier{wipZoneID},
	}

	change := &happydns.SettingsChange{
		Name:        "www.example.com",
		Type:        "A",
		Data:        "192.0.2.99",
		OldSettings: "proxy=true",
		NewSettings: "proxy=false",
	}

	uc := buildTestApplier(
		&mockProviderGetter{provider: provider},
		&mockZoneCorrector{
			corrections:     []*happydns.Correction{{Msg: "± MODIFY www.example.com A"}},
			nbDiff:          1,
			settingsChanges: []*happydns.SettingsChange{change},
		},
		&mockZoneRetriever{},
		&mockDomainUpdater{domain: domain},
		storage,
	)
	user := &happydns.User{Id: happydns.Identifier([]byte("test-user"))}

	resp, err := uc.Prepare(context.Background(), user, domain, wipZone, &happydns.PrepareZoneForm{})
	if err != nil {
		t.Fatalf("Prepare() returned an error: %s", err)
	}

	if len(resp.SettingsChanges) != 1 || *resp.SettingsChanges[0] != *change {
		t.Errorf("Prepare() SettingsChanges = %v; want [%v]", resp.SettingsChanges, change)
	}
}
