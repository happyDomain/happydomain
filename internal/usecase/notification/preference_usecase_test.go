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

package notification_test

import (
	"errors"
	"testing"

	"git.happydns.org/happyDomain/internal/storage"
	"git.happydns.org/happyDomain/internal/storage/inmemory"
	notifUC "git.happydns.org/happyDomain/internal/usecase/notification"
	"git.happydns.org/happyDomain/model"
)

func newPreferenceUsecase(t *testing.T) (*notifUC.PreferenceUsecase, storage.Storage) {
	t.Helper()
	db, err := inmemory.Instantiate()
	if err != nil {
		t.Fatal(err)
	}
	return notifUC.NewPreferenceUsecase(db, db), db
}

// storeChannel stores a channel of user, as is.
func storeChannel(t *testing.T, db storage.Storage, user *happydns.User) happydns.Identifier {
	t.Helper()
	ch := &happydns.NotificationChannel{UserId: user.Id, Type: "webhook"}
	if err := db.CreateChannel(ch); err != nil {
		t.Fatal(err)
	}
	return ch.Id
}

func hour(h int) *int { return &h }

func isValidationError(err error) bool {
	return errors.As(err, new(happydns.ValidationError))
}

func TestCreatePreference(t *testing.T) {
	uc, db := newPreferenceUsecase(t)
	mine := storeChannel(t, db, owner)

	pref, err := uc.CreatePreference(owner, &happydns.NotificationPreference{
		UserId:     stranger.Id,
		ChannelIds: []happydns.Identifier{mine},
		QuietStart: hour(22),
		QuietEnd:   hour(7),
		Timezone:   "Europe/Paris",
	})
	if err != nil {
		t.Fatalf("CreatePreference: %v", err)
	}
	if !pref.UserId.Equals(owner.Id) || pref.Id.IsEmpty() {
		t.Errorf("created %s of %s, want an identifier and the owner", pref.Id, pref.UserId)
	}
	if stored, err := db.GetPreference(pref.Id); err != nil || !stored.UserId.Equals(owner.Id) {
		t.Errorf("stored = %+v, %v", stored, err)
	}
}

func TestCreatePreferenceRefusals(t *testing.T) {
	uc, db := newPreferenceUsecase(t)
	theirs := storeChannel(t, db, stranger)

	for name, pref := range map[string]*happydns.NotificationPreference{
		"channel of another user": {ChannelIds: []happydns.Identifier{theirs}},
		"unknown channel":         {ChannelIds: []happydns.Identifier{{0x77}}},
		"quietStart too large":    {QuietStart: hour(24)},
		"quietStart negative":     {QuietStart: hour(-1)},
		"quietEnd too large":      {QuietEnd: hour(24)},
		"unknown timezone":        {Timezone: "Mars/Olympus_Mons"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := uc.CreatePreference(owner, pref); !isValidationError(err) {
				t.Errorf("CreatePreference = %v, want a ValidationError", err)
			}
		})
	}
	if prefs, _ := db.ListPreferencesByUser(owner.Id); len(prefs) != 0 {
		t.Errorf("%d preferences stored", len(prefs))
	}
}

// A channel the stored preference lists stays, even gone: the interface
// sends back the ones it does not show. A channel added must be the user's.
func TestUpdatePreferenceChannels(t *testing.T) {
	uc, db := newPreferenceUsecase(t)
	mine := storeChannel(t, db, owner)
	theirs := storeChannel(t, db, stranger)
	stale := happydns.Identifier{0x66}

	existing := &happydns.NotificationPreference{UserId: owner.Id, ChannelIds: []happydns.Identifier{stale}}
	if err := db.CreatePreference(existing); err != nil {
		t.Fatal(err)
	}

	updated, err := uc.UpdatePreference(owner, existing.Id, func(p *happydns.NotificationPreference) error {
		p.ChannelIds = append(p.ChannelIds, mine)
		return nil
	})
	if err != nil {
		t.Fatalf("UpdatePreference(adding mine, keeping stale): %v", err)
	}
	if len(updated.ChannelIds) != 2 {
		t.Errorf("channels = %v, want the stale one and mine", updated.ChannelIds)
	}

	_, err = uc.UpdatePreference(owner, existing.Id, func(p *happydns.NotificationPreference) error {
		p.ChannelIds = append(p.ChannelIds, theirs)
		return nil
	})
	if !isValidationError(err) {
		t.Errorf("UpdatePreference(adding theirs) = %v, want a ValidationError", err)
	}
	if stored, _ := db.GetPreference(existing.Id); len(stored.ChannelIds) != 2 {
		t.Errorf("stored channels = %v, want the refused one left out", stored.ChannelIds)
	}
}

func TestUpdatePreferenceKeepsIdentity(t *testing.T) {
	uc, db := newPreferenceUsecase(t)
	existing := &happydns.NotificationPreference{UserId: owner.Id}
	if err := db.CreatePreference(existing); err != nil {
		t.Fatal(err)
	}

	updated, err := uc.UpdatePreference(owner, existing.Id, func(p *happydns.NotificationPreference) error {
		p.Id = happydns.Identifier{0x99}
		p.UserId = stranger.Id
		p.QuietStart = hour(5)
		return nil
	})
	if err != nil {
		t.Fatalf("UpdatePreference: %v", err)
	}
	if !updated.Id.Equals(existing.Id) || !updated.UserId.Equals(owner.Id) || *updated.QuietStart != 5 {
		t.Errorf("updated = %+v, want the identity kept and quietStart changed", updated)
	}
}

func TestUpdatePreferenceRefusals(t *testing.T) {
	uc, db := newPreferenceUsecase(t)
	existing := &happydns.NotificationPreference{UserId: owner.Id, QuietStart: hour(22)}
	if err := db.CreatePreference(existing); err != nil {
		t.Fatal(err)
	}

	if _, err := uc.UpdatePreference(owner, existing.Id, func(p *happydns.NotificationPreference) error {
		p.QuietStart = hour(25)
		return nil
	}); !isValidationError(err) {
		t.Errorf("UpdatePreference(quietStart 25) = %v, want a ValidationError", err)
	}

	bad := errors.New("malformed body")
	if _, err := uc.UpdatePreference(owner, existing.Id, func(p *happydns.NotificationPreference) error {
		p.QuietStart = hour(3)
		return bad
	}); !errors.Is(err, bad) {
		t.Errorf("UpdatePreference(apply error) = %v, want %v", err, bad)
	}

	if _, err := uc.UpdatePreference(stranger, existing.Id, func(p *happydns.NotificationPreference) error { return nil }); !errors.Is(err, happydns.ErrNotificationPreferenceNotFound) {
		t.Errorf("UpdatePreference by a stranger = %v, want not found", err)
	}

	if stored, _ := db.GetPreference(existing.Id); *stored.QuietStart != 22 {
		t.Errorf("stored quietStart = %d, want it unchanged", *stored.QuietStart)
	}
}

func TestDeletePreference(t *testing.T) {
	uc, db := newPreferenceUsecase(t)
	existing := &happydns.NotificationPreference{UserId: owner.Id}
	if err := db.CreatePreference(existing); err != nil {
		t.Fatal(err)
	}

	if _, err := uc.GetPreference(stranger, existing.Id); !errors.Is(err, happydns.ErrNotificationPreferenceNotFound) {
		t.Errorf("GetPreference by a stranger = %v, want not found", err)
	}
	if err := uc.DeletePreference(stranger, existing.Id); !errors.Is(err, happydns.ErrNotificationPreferenceNotFound) {
		t.Errorf("DeletePreference by a stranger = %v, want not found", err)
	}
	if err := uc.DeletePreference(owner, existing.Id); err != nil {
		t.Fatalf("DeletePreference: %v", err)
	}
	if _, err := db.GetPreference(existing.Id); !errors.Is(err, happydns.ErrNotificationPreferenceNotFound) {
		t.Errorf("GetPreference = %v, want it gone", err)
	}
}

func TestListPreferencesNeverNil(t *testing.T) {
	uc, _ := newPreferenceUsecase(t)
	prefs, err := uc.ListPreferences(owner)
	if err != nil || prefs == nil {
		t.Errorf("ListPreferences = %v, %v; want an empty list, not nil", prefs, err)
	}
}

// recordLimits remembers the limits the history is listed with.
type recordLimits struct {
	notifUC.NotificationRecordStorage
	limits []int
}

func (r *recordLimits) ListRecordsByUser(userId happydns.Identifier, limit int) ([]*happydns.NotificationRecord, error) {
	r.limits = append(r.limits, limit)
	return nil, nil
}

func TestListHistoryLimit(t *testing.T) {
	store := &recordLimits{}
	uc := notifUC.NewHistoryUsecase(store)

	for _, limit := range []int{0, -3, 10, 500, 501, 1 << 30} {
		records, err := uc.ListHistory(owner, limit)
		if err != nil || records == nil {
			t.Errorf("ListHistory(%d) = %v, %v; want an empty list, not nil", limit, records, err)
		}
	}
	want := []int{50, 50, 10, 500, 500, 500}
	for i, got := range store.limits {
		if got != want[i] {
			t.Errorf("limit %d listed with %d, want %d", i, got, want[i])
		}
	}
}
