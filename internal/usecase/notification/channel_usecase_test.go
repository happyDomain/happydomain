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
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"git.happydns.org/happyDomain/internal/netguard"
	notifPkg "git.happydns.org/happyDomain/internal/notifier"
	"git.happydns.org/happyDomain/internal/secret"
	"git.happydns.org/happyDomain/internal/storage"
	"git.happydns.org/happyDomain/internal/storage/inmemory"
	notifUC "git.happydns.org/happyDomain/internal/usecase/notification"
	"git.happydns.org/happyDomain/model"
)

// newChannelUsecase returns a usecase sealing the secrets of webhooks with an
// instance key, over an in-memory storage, and that storage.
func newChannelUsecase(t *testing.T) (*notifUC.ChannelUsecase, storage.Storage) {
	t.Helper()
	db, err := inmemory.Instantiate()
	if err != nil {
		t.Fatal(err)
	}
	h, _ := secret.GenerateInstanceKeyset()
	key, _ := secret.NewInstanceKey(h)
	secrets, err := secret.NewManager(secret.Config{Policy: secret.PolicyInstance, InstanceKey: key, Safes: db})
	if err != nil {
		t.Fatal(err)
	}

	// Allow the documentation address, so that the destination check does
	// not depend on a resolver.
	guard, err := netguard.New("outbound", "-outbound-allowed-target", []string{"192.0.2.10"})
	if err != nil {
		t.Fatal(err)
	}
	registry := notifPkg.NewRegistry(secrets)
	registry.Register(notifPkg.Adapt(notifPkg.NewWebhookSender("https://happydomain.example", guard), guard))
	// Another type, for an update changing it to be refused.
	registry.Register(notifPkg.Adapt(notifPkg.NewEmailSender(nil, "https://happydomain.example"), nil))

	return notifUC.NewChannelUsecase(db, db, registry), db
}

var (
	owner    = &happydns.User{Id: happydns.Identifier{0x01}, Email: "owner@example.com"}
	stranger = &happydns.User{Id: happydns.Identifier{0x02}, Email: "stranger@example.com"}
)

// createWebhook creates through uc a webhook of owner holding a secret.
func createWebhook(t *testing.T, uc *notifUC.ChannelUsecase) *happydns.NotificationChannel {
	t.Helper()
	ch, err := uc.CreateChannel(context.Background(), owner, &happydns.NotificationChannel{
		Type:    notifPkg.ChannelTypeWebhook,
		Name:    "hook",
		Enabled: true,
		Config:  json.RawMessage(`{"url":"https://192.0.2.10/a/rather/long/path/to/the/hook","secret":"s3cr3t"}`),
	})
	if err != nil {
		t.Fatalf("CreateChannel: %v", err)
	}
	return ch
}

// setBody returns an update decoding body onto the channel, as the API does.
func setBody(body string) func(*happydns.NotificationChannel) error {
	return func(ch *happydns.NotificationChannel) error {
		return json.Unmarshal([]byte(body), ch)
	}
}

func TestCreateChannelSealsSecretAndChoosesId(t *testing.T) {
	uc, db := newChannelUsecase(t)

	taken := happydns.Identifier{0x42}
	if err := db.CreateChannel(&happydns.NotificationChannel{Id: taken, UserId: stranger.Id, Type: notifPkg.ChannelTypeWebhook, Name: "victim", Config: json.RawMessage(`{}`)}); err != nil {
		t.Fatal(err)
	}

	created, err := uc.CreateChannel(context.Background(), owner, &happydns.NotificationChannel{
		Id:     taken,
		UserId: stranger.Id,
		Type:   notifPkg.ChannelTypeWebhook,
		Config: json.RawMessage(`{"url":"https://192.0.2.10/hook","secret":"s3cr3t"}`),
	})
	if err != nil {
		t.Fatalf("CreateChannel: %v", err)
	}
	if created.Id.Equals(taken) || !created.UserId.Equals(owner.Id) {
		t.Errorf("created %s of %s, want a new identifier and the owner", created.Id, created.UserId)
	}
	if strings.Contains(string(created.Config), "s3cr3t") {
		t.Errorf("returned config %s, want the secret withheld", created.Config)
	}

	stored, err := db.GetChannel(created.Id)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(stored.Config), "s3cr3t") || !strings.Contains(string(stored.Config), `"secret":"hds:1:`) {
		t.Errorf("stored config %s, want the secret sealed", stored.Config)
	}
	if victim, err := db.GetChannel(taken); err != nil || victim.Name != "victim" || !victim.UserId.Equals(stranger.Id) {
		t.Errorf("victim channel = %+v, %v; want it untouched", victim, err)
	}
}

func TestCreateChannelRefusesInvalidConfig(t *testing.T) {
	for name, config := range map[string]string{
		"sealed value": `{"url":"https://192.0.2.10/hook","secret":"hds:1:AQ:c2VhbGVk"}`,
		"placeholder":  `{"url":"https://192.0.2.10/hook","secret":"` + happydns.RedactedSecret + `"}`,
		"no url":       `{}`,
		"refused host": `{"url":"https://198.51.100.7/hook"}`,
	} {
		t.Run(name, func(t *testing.T) {
			uc, db := newChannelUsecase(t)
			_, err := uc.CreateChannel(context.Background(), owner, &happydns.NotificationChannel{
				Type:   notifPkg.ChannelTypeWebhook,
				Config: json.RawMessage(config),
			})
			if err == nil {
				t.Fatal("CreateChannel succeeded")
			}
			if chs, _ := db.ListChannelsByUser(owner.Id); len(chs) != 0 {
				t.Errorf("%d channels stored", len(chs))
			}
		})
	}
}

// What the client chose is theirs to fix: the error says so.
// The placeholder with no stored value behind it is one, though it is
// reported as a secret that does not open.
func TestCreateChannelInvalidConfigIsTheUsers(t *testing.T) {
	for name, secretValue := range map[string]string{
		"sealed value": "hds:1:AQ:c2VhbGVk",
		"placeholder":  happydns.RedactedSecret,
	} {
		t.Run(name, func(t *testing.T) {
			uc, _ := newChannelUsecase(t)
			_, err := uc.CreateChannel(context.Background(), owner, &happydns.NotificationChannel{
				Type:   notifPkg.ChannelTypeWebhook,
				Config: json.RawMessage(`{"url":"https://192.0.2.10/hook","secret":"` + secretValue + `"}`),
			})
			var invalid notifUC.InvalidChannelError
			if !errors.As(err, &invalid) || invalid.HTTPStatus() != http.StatusBadRequest {
				t.Errorf("CreateChannel = %v, want an InvalidChannelError", err)
			}
		})
	}
}

func TestUpdateChannelKeepsStoredSecret(t *testing.T) {
	uc, db := newChannelUsecase(t)
	created := createWebhook(t, uc)
	before, _ := db.GetChannel(created.Id)

	// Without config: the stored one, sealed secret included, is kept.
	updated, err := uc.UpdateChannel(context.Background(), owner, created.Id, setBody(`{"name":"renamed"}`))
	if err != nil {
		t.Fatalf("UpdateChannel: %v", err)
	}
	if updated.Name != "renamed" || strings.Contains(string(updated.Config), "s3cr3t") {
		t.Errorf("returned %s %s, want renamed and the secret withheld", updated.Name, updated.Config)
	}
	stored, _ := db.GetChannel(created.Id)
	if stored.Name != "renamed" || string(stored.Config) != string(before.Config) {
		t.Errorf("stored %s %s, want renamed and the config as it was", stored.Name, stored.Config)
	}

	// A shorter config without the secret: the secret is carried forward.
	if _, err := uc.UpdateChannel(context.Background(), owner, created.Id, setBody(`{"config":{"url":"https://192.0.2.10/h"}}`)); err != nil {
		t.Fatalf("UpdateChannel(shorter config): %v", err)
	}
	stored, _ = db.GetChannel(created.Id)
	var cfg map[string]any
	if err := json.Unmarshal(stored.Config, &cfg); err != nil {
		t.Fatalf("stored config %s: %v", stored.Config, err)
	}
	if cfg["url"] != "https://192.0.2.10/h" || !strings.HasPrefix(cfg["secret"].(string), "hds:1:") {
		t.Errorf("stored config %s, want the new URL and the secret kept sealed", stored.Config)
	}
}

// The identity of the channel is not the client's to change.
func TestUpdateChannelKeepsIdentity(t *testing.T) {
	uc, db := newChannelUsecase(t)
	created := createWebhook(t, uc)

	updated, err := uc.UpdateChannel(context.Background(), owner, created.Id, func(ch *happydns.NotificationChannel) error {
		ch.Id = happydns.Identifier{0x99}
		ch.UserId = stranger.Id
		return nil
	})
	if err != nil {
		t.Fatalf("UpdateChannel: %v", err)
	}
	if !updated.Id.Equals(created.Id) || !updated.UserId.Equals(owner.Id) {
		t.Errorf("updated %s of %s, want the identity kept", updated.Id, updated.UserId)
	}
	if _, err := db.GetChannel(happydns.Identifier{0x99}); !errors.Is(err, happydns.ErrNotificationChannelNotFound) {
		t.Errorf("GetChannel(client id) = %v, want nothing stored there", err)
	}
}

func TestUpdateChannelRefusals(t *testing.T) {
	for name, tc := range map[string]struct {
		body string
		is   error
	}{
		"type change":  {`{"type":"email","config":{"url":"https://192.0.2.10/other","secret":"replaced"}}`, notifPkg.ErrChannelTypeChanged},
		"sealed value": {`{"config":{"url":"https://192.0.2.10/hook","secret":"hds:1:AQ:c2VhbGVk"}}`, nil},
		"refused host": {`{"config":{"url":"https://198.51.100.7/hook"}}`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			uc, db := newChannelUsecase(t)
			created := createWebhook(t, uc)
			before, _ := db.GetChannel(created.Id)

			_, err := uc.UpdateChannel(context.Background(), owner, created.Id, setBody(tc.body))
			var invalid notifUC.InvalidChannelError
			if !errors.As(err, &invalid) {
				t.Fatalf("UpdateChannel = %v, want an InvalidChannelError", err)
			}
			if tc.is != nil && !errors.Is(err, tc.is) {
				t.Errorf("UpdateChannel = %v, want %v", err, tc.is)
			}

			stored, _ := db.GetChannel(created.Id)
			if stored.Type != before.Type || string(stored.Config) != string(before.Config) {
				t.Errorf("stored %s %s, want it unchanged", stored.Type, stored.Config)
			}
		})
	}
}

// What the update fails with is returned as it is, and nothing is stored.
func TestUpdateChannelApplyError(t *testing.T) {
	uc, db := newChannelUsecase(t)
	created := createWebhook(t, uc)

	bad := errors.New("malformed body")
	_, err := uc.UpdateChannel(context.Background(), owner, created.Id, func(ch *happydns.NotificationChannel) error {
		ch.Name = "half applied"
		return bad
	})
	if !errors.Is(err, bad) {
		t.Fatalf("UpdateChannel = %v, want %v", err, bad)
	}
	if stored, _ := db.GetChannel(created.Id); stored.Name != "hook" {
		t.Errorf("stored name %q, want it unchanged", stored.Name)
	}
}

// The channel of another user is not found, whether it is read, updated or
// deleted, and stays as it was.
func TestChannelOfAnotherUser(t *testing.T) {
	uc, db := newChannelUsecase(t)
	created := createWebhook(t, uc)

	if _, err := uc.GetChannel(stranger, created.Id); !errors.Is(err, happydns.ErrNotificationChannelNotFound) {
		t.Errorf("GetChannel by a stranger = %v, want not found", err)
	}
	if _, err := uc.ShowChannel(stranger, created.Id); !errors.Is(err, happydns.ErrNotificationChannelNotFound) {
		t.Errorf("ShowChannel by a stranger = %v, want not found", err)
	}

	if _, err := uc.UpdateChannel(context.Background(), stranger, created.Id, setBody(`{"name":"taken"}`)); !errors.Is(err, happydns.ErrNotificationChannelNotFound) {
		t.Errorf("UpdateChannel by a stranger = %v, want not found", err)
	}
	if err := uc.DeleteChannel(stranger, created.Id); !errors.Is(err, happydns.ErrNotificationChannelNotFound) {
		t.Errorf("DeleteChannel by a stranger = %v, want not found", err)
	}
	if stored, err := db.GetChannel(created.Id); err != nil || stored.Name != "hook" {
		t.Errorf("stored = %+v, %v; want it untouched", stored, err)
	}
}

func TestUpdateChannelNotFound(t *testing.T) {
	uc, _ := newChannelUsecase(t)
	if _, err := uc.UpdateChannel(context.Background(), owner, happydns.Identifier{0x77}, setBody(`{}`)); !errors.Is(err, happydns.ErrNotificationChannelNotFound) {
		t.Errorf("UpdateChannel = %v, want not found", err)
	}
}

func TestListChannelsWithholdsSecrets(t *testing.T) {
	uc, _ := newChannelUsecase(t)

	empty, err := uc.ListChannels(owner)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("ListChannels = %v, %v; want an empty list, not nil", empty, err)
	}

	createWebhook(t, uc)
	chs, err := uc.ListChannels(owner)
	if err != nil || len(chs) != 1 {
		t.Fatalf("ListChannels = %v, %v", chs, err)
	}
	if strings.Contains(string(chs[0].Config), "hds:1:") || strings.Contains(string(chs[0].Config), "s3cr3t") {
		t.Errorf("listed config %s, want the secret withheld", chs[0].Config)
	}
	if others, _ := uc.ListChannels(stranger); len(others) != 0 {
		t.Errorf("stranger lists %d channels", len(others))
	}
}

// A preference listing only this channel would send nothing once it is
// gone: the deletion is refused while one lists it.
func TestDeleteChannelUsedByPreference(t *testing.T) {
	uc, db := newChannelUsecase(t)
	created := createWebhook(t, uc)

	pref := &happydns.NotificationPreference{UserId: owner.Id, ChannelIds: []happydns.Identifier{created.Id}}
	if err := db.CreatePreference(pref); err != nil {
		t.Fatal(err)
	}

	err := uc.DeleteChannel(owner, created.Id)
	var he happydns.HTTPError
	if !errors.As(err, &he) || he.HTTPStatus() != http.StatusConflict {
		t.Fatalf("DeleteChannel = %v, want a conflict", err)
	}
	if _, err := db.GetChannel(created.Id); err != nil {
		t.Errorf("GetChannel = %v, want the channel kept", err)
	}

	if err := db.DeletePreference(pref.Id); err != nil {
		t.Fatal(err)
	}
	if err := uc.DeleteChannel(owner, created.Id); err != nil {
		t.Fatalf("DeleteChannel unused = %v", err)
	}
	if _, err := db.GetChannel(created.Id); !errors.Is(err, happydns.ErrNotificationChannelNotFound) {
		t.Errorf("GetChannel = %v, want the channel gone", err)
	}
}
