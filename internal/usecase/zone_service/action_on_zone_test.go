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
	"testing"
	"time"

	"git.happydns.org/happyDomain/internal/storage"
	"git.happydns.org/happyDomain/internal/storage/inmemory"
	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	zoneServiceUC "git.happydns.org/happyDomain/internal/usecase/zone_service"
	"git.happydns.org/happyDomain/model"
)

// history keeps the zone history stored for the domain, which the use case
// updates.
type history struct {
	saved []happydns.Identifier
}

func (h *history) Update(_ happydns.Identifier, _ *happydns.User, update func(*happydns.Domain)) error {
	domain := happydns.Domain{ZoneHistory: h.saved}
	update(&domain)
	h.saved = domain.ZoneHistory
	return nil
}

// newAction stores a zone, published or not, as the only one of a domain.
func newAction(t *testing.T, published bool) (*zoneServiceUC.ActionOnDomainUsecase, storage.Storage, *history, *happydns.Domain, *happydns.Zone) {
	t.Helper()
	store, err := inmemory.Instantiate()
	if err != nil {
		t.Fatal(err)
	}

	zone := &happydns.Zone{Services: map[happydns.Subdomain][]*happydns.Service{}}
	if published {
		now := time.Now()
		zone.CommitDate = &now
		zone.Published = &now
	}
	if err := store.CreateZone(zone); err != nil {
		t.Fatal(err)
	}

	h := &history{saved: []happydns.Identifier{zone.Id}}
	uc := zoneServiceUC.NewActionOnDomainUsecase(h, zoneUC.NewCreateZoneUsecase(store), store)
	domain := &happydns.Domain{ZoneHistory: []happydns.Identifier{zone.Id}}
	return uc, store, h, domain, zone
}

// changeZone changes the zone in a way the storage keeps.
func changeZone(z *happydns.Zone) error {
	z.Services["www"] = []*happydns.Service{{ServiceMeta: happydns.ServiceMeta{Comment: "changed"}}}
	return nil
}

func changed(t *testing.T, store storage.Storage, id happydns.Identifier) bool {
	t.Helper()
	msg, err := store.GetZone(id)
	if err != nil {
		t.Fatal(err)
	}
	_, ok := msg.Services["www"]
	return ok
}

func TestActionOnEditableZoneSavesDraft(t *testing.T) {
	uc, store, h, domain, zone := newAction(t, false)

	got, err := uc.ActionOnEditableZone(nil, domain, zone, changeZone)
	if err != nil {
		t.Fatal(err)
	}

	if !got.Id.Equals(zone.Id) {
		t.Errorf("a zone was derived from a draft: got %s, want %s", got.Id, zone.Id)
	}
	if len(h.saved) != 1 {
		t.Errorf("history changed to %v", h.saved)
	}
	if !changed(t, store, zone.Id) {
		t.Error("the change of the draft was not saved")
	}
}

func TestActionOnEditableZoneUpdatesLastModified(t *testing.T) {
	uc, store, _, domain, zone := newAction(t, false)
	before := time.Now()

	if _, err := uc.ActionOnEditableZone(nil, domain, zone, changeZone); err != nil {
		t.Fatal(err)
	}

	msg, err := store.GetZone(zone.Id)
	if err != nil {
		t.Fatal(err)
	}
	if msg.LastModified.Before(before) {
		t.Errorf("LastModified = %s, want after %s", msg.LastModified, before)
	}
}

func TestActionOnEditableZoneDerivesPublishedZone(t *testing.T) {
	uc, store, h, domain, zone := newAction(t, true)

	got, err := uc.ActionOnEditableZone(nil, domain, zone, changeZone)
	if err != nil {
		t.Fatal(err)
	}

	if got.Id.Equals(zone.Id) || got.ParentZone == nil || !got.ParentZone.Equals(zone.Id) {
		t.Errorf("zone changed = %s, parent %v; want a zone derived from %s", got.Id, got.ParentZone, zone.Id)
	}
	if len(h.saved) != 2 || !h.saved[0].Equals(got.Id) || !h.saved[1].Equals(zone.Id) {
		t.Errorf("history = %v, want [%s %s]", h.saved, got.Id, zone.Id)
	}
	if !changed(t, store, got.Id) {
		t.Error("the change of the derived zone was not saved")
	}
	if changed(t, store, zone.Id) {
		t.Error("the published zone was changed")
	}
}

func TestActionOnEditableZoneFailingDerivesNothing(t *testing.T) {
	uc, _, h, domain, zone := newAction(t, true)
	fail := errors.New("no such record")

	_, err := uc.ActionOnEditableZone(nil, domain, zone, func(z *happydns.Zone) error {
		return fail
	})

	if !errors.Is(err, fail) {
		t.Errorf("err = %v, want %v", err, fail)
	}
	if len(h.saved) != 1 || len(domain.ZoneHistory) != 1 {
		t.Errorf("history changed to %v, %v", h.saved, domain.ZoneHistory)
	}
}

// A draft another request derived meanwhile stays in the history: the new
// one goes in front of the history stored, not of the one read before.
func TestActionOnEditableZoneKeepsConcurrentDraft(t *testing.T) {
	uc, _, h, domain, zone := newAction(t, true)
	other := happydns.Identifier{0x42}
	h.saved = []happydns.Identifier{other, zone.Id}

	got, err := uc.ActionOnEditableZone(nil, domain, zone, changeZone)
	if err != nil {
		t.Fatal(err)
	}

	if len(h.saved) != 3 || !h.saved[0].Equals(got.Id) || !h.saved[1].Equals(other) || !h.saved[2].Equals(zone.Id) {
		t.Errorf("history = %v, want [%s %s %s]", h.saved, got.Id, other, zone.Id)
	}
}
