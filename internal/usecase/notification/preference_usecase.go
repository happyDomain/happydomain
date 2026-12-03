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

package notification

import (
	"fmt"
	"slices"
	"time"

	"git.happydns.org/happyDomain/model"
)

// PreferenceUsecase lets a user manage their notification preferences.
type PreferenceUsecase struct {
	store    NotificationPreferenceStorage
	channels NotificationChannelStorage
}

func NewPreferenceUsecase(store NotificationPreferenceStorage, channels NotificationChannelStorage) *PreferenceUsecase {
	return &PreferenceUsecase{store: store, channels: channels}
}

// ListPreferences lists the preferences of user, never nil.
func (u *PreferenceUsecase) ListPreferences(user *happydns.User) ([]*happydns.NotificationPreference, error) {
	prefs, err := u.store.ListPreferencesByUser(user.Id)
	if err != nil {
		return nil, err
	}
	if prefs == nil {
		prefs = []*happydns.NotificationPreference{}
	}
	return prefs, nil
}

// CreatePreference stores pref as a new preference of user.
func (u *PreferenceUsecase) CreatePreference(user *happydns.User, pref *happydns.NotificationPreference) (*happydns.NotificationPreference, error) {
	pref.UserId = user.Id

	if err := u.check(pref, nil); err != nil {
		return nil, err
	}
	if err := u.store.CreatePreference(pref); err != nil {
		return nil, err
	}
	return pref, nil
}

// UpdatePreference changes the preference id of user with apply, which gets
// a copy of the stored preference. Its identity cannot be changed.
func (u *PreferenceUsecase) UpdatePreference(user *happydns.User, id happydns.Identifier, apply func(*happydns.NotificationPreference) error) (*happydns.NotificationPreference, error) {
	existing, err := u.GetPreference(user, id)
	if err != nil {
		return nil, err
	}

	pref := existing.Clone()
	if err := apply(pref); err != nil {
		return nil, err
	}
	pref.Id = existing.Id
	pref.UserId = existing.UserId

	if err := u.check(pref, existing.ChannelIds); err != nil {
		return nil, err
	}
	if err := u.store.UpdatePreference(pref); err != nil {
		return nil, err
	}
	return pref, nil
}

// DeletePreference deletes the preference id of user.
func (u *PreferenceUsecase) DeletePreference(user *happydns.User, id happydns.Identifier) error {
	if _, err := u.GetPreference(user, id); err != nil {
		return err
	}
	return u.store.DeletePreference(id)
}

// GetPreference reads the preference id, which must be of user.
func (u *PreferenceUsecase) GetPreference(user *happydns.User, id happydns.Identifier) (*happydns.NotificationPreference, error) {
	pref, err := u.store.GetPreference(id)
	if err != nil {
		return nil, err
	}
	if !pref.UserId.Equals(user.Id) {
		return nil, happydns.ErrNotificationPreferenceNotFound
	}
	return pref, nil
}

// check refuses with a happydns.ValidationError a preference that could not
// apply as its user expects. Channels in listed are already stored.
func (u *PreferenceUsecase) check(pref *happydns.NotificationPreference, listed []happydns.Identifier) error {
	if err := checkQuietHours(pref); err != nil {
		return err
	}
	return u.checkAddedChannels(pref, listed)
}

// checkQuietHours refuses a preference the scheduler could not evaluate.
func checkQuietHours(p *happydns.NotificationPreference) error {
	if p.QuietStart != nil && (*p.QuietStart < 0 || *p.QuietStart > 23) {
		return happydns.ValidationError{Msg: "quietStart must be between 0 and 23"}
	}
	if p.QuietEnd != nil && (*p.QuietEnd < 0 || *p.QuietEnd > 23) {
		return happydns.ValidationError{Msg: "quietEnd must be between 0 and 23"}
	}
	if p.Timezone != "" {
		if _, err := time.LoadLocation(p.Timezone); err != nil {
			return happydns.ValidationError{Msg: fmt.Sprintf("timezone %q is not a valid IANA name", p.Timezone)}
		}
	}
	return nil
}

// checkAddedChannels refuses a channel the user does not have, to which the
// preference would never send. Channels already listed are skipped: the
// interface sends back the ones it hides, and a stale reference must not
// block editing.
func (u *PreferenceUsecase) checkAddedChannels(pref *happydns.NotificationPreference, listed []happydns.Identifier) error {
	if !slices.ContainsFunc(pref.ChannelIds, func(id happydns.Identifier) bool { return !slices.ContainsFunc(listed, id.Equals) }) {
		return nil
	}

	channels, err := u.channels.ListChannelsByUser(pref.UserId)
	if err != nil {
		return err
	}

	for _, id := range pref.ChannelIds {
		if slices.ContainsFunc(listed, id.Equals) {
			continue
		}
		if !slices.ContainsFunc(channels, func(ch *happydns.NotificationChannel) bool { return ch.Id.Equals(id) }) {
			return happydns.ValidationError{Msg: fmt.Sprintf("unknown notification channel %q", id.String())}
		}
	}
	return nil
}

const (
	// DefaultHistoryLimit is how many records the history lists when no
	// limit is asked.
	DefaultHistoryLimit = 50

	// MaxHistoryLimit keeps an unbounded request from exhausting memory.
	MaxHistoryLimit = 500
)

// HistoryUsecase lists the notifications sent to a user.
type HistoryUsecase struct {
	records NotificationRecordStorage
}

func NewHistoryUsecase(records NotificationRecordStorage) *HistoryUsecase {
	return &HistoryUsecase{records: records}
}

// ListHistory lists the latest notifications of user, at most limit of them:
// DefaultHistoryLimit when it is not positive, never more than
// MaxHistoryLimit. The list is never nil.
func (u *HistoryUsecase) ListHistory(user *happydns.User, limit int) ([]*happydns.NotificationRecord, error) {
	if limit <= 0 {
		limit = DefaultHistoryLimit
	}
	limit = min(limit, MaxHistoryLimit)

	records, err := u.records.ListRecordsByUser(user.Id, limit)
	if err != nil {
		return nil, err
	}
	if records == nil {
		records = []*happydns.NotificationRecord{}
	}
	return records, nil
}
