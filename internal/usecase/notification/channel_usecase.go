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
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	notifPkg "git.happydns.org/happyDomain/internal/notifier"
	"git.happydns.org/happyDomain/internal/secret"
	"git.happydns.org/happyDomain/model"
)

// InvalidChannelError marks an error the channel owner has to fix, so that
// its reason can be shown to them.
type InvalidChannelError struct {
	Err error
}

func (err InvalidChannelError) Error() string {
	return err.Err.Error()
}

func (err InvalidChannelError) Unwrap() error {
	return err.Err
}

func (err InvalidChannelError) ToErrorResponse() happydns.ErrorResponse {
	return happydns.ErrorResponse{Message: err.Err.Error()}
}

func (err InvalidChannelError) HTTPStatus() int {
	return http.StatusBadRequest
}

// ChannelUsecase lets a user manage their notification channels. Channels it
// returns have their stored secrets redacted.
type ChannelUsecase struct {
	store    NotificationChannelStorage
	prefs    NotificationPreferenceStorage
	registry *notifPkg.Registry
}

func NewChannelUsecase(store NotificationChannelStorage, prefs NotificationPreferenceStorage, registry *notifPkg.Registry) *ChannelUsecase {
	return &ChannelUsecase{store: store, prefs: prefs, registry: registry}
}

// ChannelTypes lists the types of channel a user may create.
func (u *ChannelUsecase) ChannelTypes() []happydns.NotificationChannelType {
	return u.registry.Types()
}

// ListChannels lists the channels of user.
func (u *ChannelUsecase) ListChannels(user *happydns.User) ([]*happydns.NotificationChannel, error) {
	channels, err := u.store.ListChannelsByUser(user.Id)
	if err != nil {
		return nil, err
	}
	return u.registry.RedactChannels(channels)
}

// GetChannel reads the channel id, which must be of user. Its secrets are
// not redacted: ShowChannel is for answering its owner.
func (u *ChannelUsecase) GetChannel(user *happydns.User, id happydns.Identifier) (*happydns.NotificationChannel, error) {
	ch, err := u.store.GetChannel(id)
	if err != nil {
		return nil, err
	}
	// Not found, rather than forbidden: whether a channel of someone else
	// exists is not told.
	if !ch.UserId.Equals(user.Id) {
		return nil, happydns.ErrNotificationChannelNotFound
	}
	return ch, nil
}

// ShowChannel returns the channel id of user as its owner sees it.
func (u *ChannelUsecase) ShowChannel(user *happydns.User, id happydns.Identifier) (*happydns.NotificationChannel, error) {
	ch, err := u.GetChannel(user, id)
	if err != nil {
		return nil, err
	}
	return u.registry.RedactChannel(ch)
}

// CreateChannel stores ch as a new channel of user. Its secrets are sealed
// into the keystore the context names, or where new secrets go.
func (u *ChannelUsecase) CreateChannel(ctx context.Context, user *happydns.User, ch *happydns.NotificationChannel) (*happydns.NotificationChannel, error) {
	ch.UserId = user.Id

	// Never the client's choice: secrets are sealed bound to it.
	id, err := happydns.NewRandomIdentifier()
	if err != nil {
		return nil, err
	}
	ch.Id = id

	if err := u.registry.CheckIncomingChannel(ch); err != nil {
		return nil, InvalidChannelError{err}
	}
	if err := u.accept(ctx, ch); err != nil {
		return nil, err
	}
	if err := u.registry.SealChannelConfig(ctx, ch, secret.KeystoreFromContext(ctx)); err != nil {
		return nil, err
	}
	if err := u.store.CreateChannel(ch); err != nil {
		return nil, err
	}

	return u.registry.RedactChannel(ch)
}

// UpdateChannel changes the channel id of user with apply, which gets a copy
// of the stored channel. Its identity cannot be changed.
func (u *ChannelUsecase) UpdateChannel(ctx context.Context, user *happydns.User, id happydns.Identifier, apply func(*happydns.NotificationChannel) error) (*happydns.NotificationChannel, error) {
	// Held from read to write, so a concurrent reseal is not undone by stale
	// values.
	defer LockChannel(id)()

	existing, err := u.GetChannel(user, id)
	if err != nil {
		return nil, err
	}

	// Not a shallow copy: decoding reuses the slices it finds, and the merge
	// below still reads existing.
	ch := existing.Clone()
	if err := apply(ch); err != nil {
		return nil, err
	}
	ch.Id = existing.Id
	ch.UserId = existing.UserId

	// An unchanged config holds sealed values, which the check refuses.
	if !bytes.Equal(ch.Config, existing.Config) {
		if err := u.registry.CheckIncomingChannel(ch); err != nil {
			return nil, InvalidChannelError{err}
		}
	}

	// Carry forward stored secrets so a GET then PUT round trip does not
	// wipe them. A type change is refused: each type reads its own config.
	merged, err := u.registry.MergeChannelForUpdate(existing, ch)
	if err != nil {
		return nil, InvalidChannelError{err}
	}
	ch.Config = merged

	if err := u.accept(ctx, ch); err != nil {
		return nil, err
	}

	// The update may replace any secret of the stored config.
	current, _ := u.registry.ChannelSafes(existing)
	if err := u.registry.SealChannelConfig(ctx, ch, secret.KeystoreFromContext(ctx), current...); err != nil {
		return nil, err
	}
	if err := u.store.UpdateChannel(ch); err != nil {
		return nil, err
	}

	return u.registry.RedactChannel(ch)
}

// DeleteChannel deletes the channel id of user. It is refused while a
// preference lists it: a preference whose only channel is gone would silently
// send nothing.
func (u *ChannelUsecase) DeleteChannel(user *happydns.User, id happydns.Identifier) error {
	if _, err := u.GetChannel(user, id); err != nil {
		return err
	}

	prefs, err := u.prefs.ListPreferencesByUser(user.Id)
	if err != nil {
		return err
	}
	if n := countPreferencesUsing(prefs, id); n > 0 {
		return happydns.CustomError{
			Err:    fmt.Errorf("This channel is used by %d notification preference(s): remove it from them first.", n),
			Status: http.StatusConflict,
		}
	}

	defer LockChannel(id)()
	return u.store.DeleteChannel(id)
}

// accept checks the config of ch before it is stored. Stored secrets that do
// not open are not the user's to fix, unless one is the placeholder sent with
// no stored value behind it.
func (u *ChannelUsecase) accept(ctx context.Context, ch *happydns.NotificationChannel) error {
	_, err := u.registry.AcceptChannelConfig(ctx, ch)
	if err == nil || (errors.Is(err, notifPkg.ErrChannelSecretsUnavailable) && !errors.Is(err, secret.ErrRedactedSecret)) {
		return err
	}
	return InvalidChannelError{err}
}

// countPreferencesUsing returns how many of prefs list the channel id.
// Preferences listing no channel send to all of them and are not counted.
func countPreferencesUsing(prefs []*happydns.NotificationPreference, id happydns.Identifier) (n int) {
	for _, p := range prefs {
		if slices.ContainsFunc(p.ChannelIds, id.Equals) {
			n++
		}
	}
	return
}
