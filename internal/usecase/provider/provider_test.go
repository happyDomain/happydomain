// This file is part of the happyDomain (R) project.
// Copyright (c) 2020-2025 happyDomain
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

package provider_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"

	"git.happydns.org/happyDomain/internal/forms"
	"git.happydns.org/happyDomain/internal/secret"
	"git.happydns.org/happyDomain/internal/storage"
	"git.happydns.org/happyDomain/internal/storage/inmemory"
	"git.happydns.org/happyDomain/internal/usecase/provider"
	"git.happydns.org/happyDomain/model"
	"git.happydns.org/happyDomain/providers"
)

var ctx = context.Background()

func createTestUser(t *testing.T, store storage.Storage, email string) *happydns.User {
	user := &happydns.User{
		Id:    happydns.Identifier([]byte("user-" + email)),
		Email: email,
	}
	if err := store.CreateOrUpdateUser(user); err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}
	return user
}

func createTestProviderMessage(t *testing.T, providerType string, comment string) *happydns.ProviderMessage {
	// A simple DDNS provider, as a client sends it: the key in clear, base64
	// encoded.
	providerJSON := []byte(`{"server":"127.0.0.1","keyname":"testkey","algorithm":"hmac-sha256","keyblob":"` + testKeyBlob + `"}`)

	return &happydns.ProviderMessage{
		ProviderMeta: happydns.ProviderMeta{
			Type:    providerType,
			Comment: comment,
		},
		Provider: providerJSON,
	}
}

// testKeyBlob is the base64 of "testkey".
const testKeyBlob = "dGVzdGtleQ=="

// mockValidator is a validator that always succeeds
type mockValidator struct{}

func (v *mockValidator) Validate(_ context.Context, p *happydns.Provider) error {
	return nil
}

func newTestService(t *testing.T) (*provider.Service, storage.Storage) {
	return newTestServiceWithValidator(t, &mockValidator{})
}

func newTestServiceWithValidator(t *testing.T, validator provider.ProviderValidator) (*provider.Service, storage.Storage) {
	db, _ := inmemory.Instantiate()
	return provider.NewService(db, validator, nil, nil, plaintextSecrets(t)), db
}

func Test_CreateProvider(t *testing.T) {
	providerService, db := newTestService(t)

	user := createTestUser(t, db, "test@example.com")
	msg := createTestProviderMessage(t, "DDNSServer", "Test DDNS Provider")

	p, err := providerService.CreateProvider(ctx, user, msg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(p.Id) == 0 {
		t.Error("expected provider ID to be set")
	}
	if !p.Owner.Equals(user.Id) {
		t.Errorf("expected provider owner to be %v, got %v", user.Id, p.Owner)
	}
	if p.Comment != "Test DDNS Provider" {
		t.Errorf("expected comment 'Test DDNS Provider', got %s", p.Comment)
	}

	// Verify provider is stored in database
	stored, err := db.GetProvider(p.Id)
	if err != nil {
		t.Fatalf("expected stored provider, got error: %v", err)
	}
	if stored.Comment != "Test DDNS Provider" {
		t.Errorf("expected stored comment to be 'Test DDNS Provider', got %s", stored.Comment)
	}
}

func Test_GetUserProvider(t *testing.T) {
	providerService, db := newTestService(t)

	user := createTestUser(t, db, "test@example.com")

	// Create a provider
	msg := createTestProviderMessage(t, "DDNSServer", "Test Provider")
	createdProvider, err := providerService.CreateProvider(ctx, user, msg)
	if err != nil {
		t.Fatalf("unexpected error creating provider: %v", err)
	}

	// Retrieve the provider
	retrievedProvider, err := providerService.GetUserProvider(ctx, user, createdProvider.Id)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !retrievedProvider.Id.Equals(createdProvider.Id) {
		t.Errorf("expected provider ID %s, got %s", createdProvider.Id, retrievedProvider.Id)
	}
	if retrievedProvider.Comment != "Test Provider" {
		t.Errorf("expected comment 'Test Provider', got %s", retrievedProvider.Comment)
	}
}

func Test_GetUserProvider_WrongUser(t *testing.T) {
	providerService, db := newTestService(t)

	user1 := createTestUser(t, db, "user1@example.com")
	user2 := createTestUser(t, db, "user2@example.com")

	// Create a provider for user1
	msg := createTestProviderMessage(t, "DDNSServer", "User1 Provider")
	createdProvider, err := providerService.CreateProvider(ctx, user1, msg)
	if err != nil {
		t.Fatalf("unexpected error creating provider: %v", err)
	}

	// Try to retrieve the provider as user2
	_, err = providerService.GetUserProvider(ctx, user2, createdProvider.Id)
	if err == nil {
		t.Error("expected error when retrieving another user's provider")
	}
	if err != happydns.ErrProviderNotFound {
		t.Errorf("expected ErrProviderNotFound, got %v", err)
	}
}

func Test_GetUserProvider_NotFound(t *testing.T) {
	providerService, db := newTestService(t)

	user := createTestUser(t, db, "test@example.com")

	nonexistentID := happydns.Identifier([]byte("nonexistent-id"))
	_, err := providerService.GetUserProvider(ctx, user, nonexistentID)
	if err == nil {
		t.Error("expected error when retrieving nonexistent provider")
	}
	if err != happydns.ErrProviderNotFound {
		t.Errorf("expected ErrProviderNotFound, got %v", err)
	}
}

func Test_GetUserProviderMeta(t *testing.T) {
	providerService, db := newTestService(t)

	user := createTestUser(t, db, "test@example.com")

	// Create a provider
	msg := createTestProviderMessage(t, "DDNSServer", "Test Provider Meta")
	createdProvider, err := providerService.CreateProvider(ctx, user, msg)
	if err != nil {
		t.Fatalf("unexpected error creating provider: %v", err)
	}

	// Retrieve the provider metadata
	meta, err := providerService.GetUserProviderMeta(ctx, user, createdProvider.Id)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !meta.Id.Equals(createdProvider.Id) {
		t.Errorf("expected meta ID %s, got %s", createdProvider.Id, meta.Id)
	}
	if meta.Comment != "Test Provider Meta" {
		t.Errorf("expected comment 'Test Provider Meta', got %s", meta.Comment)
	}
}

func Test_ListUserProviders(t *testing.T) {
	providerService, db := newTestService(t)

	user := createTestUser(t, db, "test@example.com")

	// Create multiple providers
	_, err := providerService.CreateProvider(ctx, user, createTestProviderMessage(t, "DDNSServer", "Provider 1"))
	if err != nil {
		t.Fatalf("unexpected error creating provider 1: %v", err)
	}
	_, err = providerService.CreateProvider(ctx, user, createTestProviderMessage(t, "DDNSServer", "Provider 2"))
	if err != nil {
		t.Fatalf("unexpected error creating provider 2: %v", err)
	}
	_, err = providerService.CreateProvider(ctx, user, createTestProviderMessage(t, "DDNSServer", "Provider 3"))
	if err != nil {
		t.Fatalf("unexpected error creating provider 3: %v", err)
	}

	// List providers
	providers, err := providerService.ListUserProviders(ctx, user)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(providers) != 3 {
		t.Errorf("expected 3 providers, got %d", len(providers))
	}
}

func Test_ListUserProviders_MultipleUsers(t *testing.T) {
	providerService, db := newTestService(t)

	user1 := createTestUser(t, db, "user1@example.com")
	user2 := createTestUser(t, db, "user2@example.com")

	// Create providers for user1
	_, err := providerService.CreateProvider(ctx, user1, createTestProviderMessage(t, "DDNSServer", "User1 Provider 1"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_, err = providerService.CreateProvider(ctx, user1, createTestProviderMessage(t, "DDNSServer", "User1 Provider 2"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Create provider for user2
	_, err = providerService.CreateProvider(ctx, user2, createTestProviderMessage(t, "DDNSServer", "User2 Provider 1"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// List providers for user1
	user1Providers, err := providerService.ListUserProviders(ctx, user1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(user1Providers) != 2 {
		t.Errorf("expected 2 providers for user1, got %d", len(user1Providers))
	}

	// List providers for user2
	user2Providers, err := providerService.ListUserProviders(ctx, user2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(user2Providers) != 1 {
		t.Errorf("expected 1 provider for user2, got %d", len(user2Providers))
	}
}

func Test_UpdateProvider(t *testing.T) {
	providerService, db := newTestService(t)

	user := createTestUser(t, db, "test@example.com")

	// Create a provider
	msg := createTestProviderMessage(t, "DDNSServer", "Original comment")
	createdProvider, err := providerService.CreateProvider(ctx, user, msg)
	if err != nil {
		t.Fatalf("unexpected error creating provider: %v", err)
	}

	// Update the provider
	err = providerService.UpdateProvider(ctx, createdProvider.Id, user, func(p *happydns.Provider) {
		p.Comment = "Updated comment"
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify the provider was updated
	updated, err := providerService.GetUserProvider(ctx, user, createdProvider.Id)
	if err != nil {
		t.Fatalf("unexpected error retrieving updated provider: %v", err)
	}
	if updated.Comment != "Updated comment" {
		t.Errorf("expected comment 'Updated comment', got %s", updated.Comment)
	}
}

func Test_UpdateProvider_PreventIdChange(t *testing.T) {
	providerService, db := newTestService(t)

	user := createTestUser(t, db, "test@example.com")

	// Create a provider
	msg := createTestProviderMessage(t, "DDNSServer", "Test Provider")
	createdProvider, err := providerService.CreateProvider(ctx, user, msg)
	if err != nil {
		t.Fatalf("unexpected error creating provider: %v", err)
	}

	// Try to change the provider ID
	newID := happydns.Identifier([]byte("new-provider-id"))
	err = providerService.UpdateProvider(ctx, createdProvider.Id, user, func(p *happydns.Provider) {
		p.Id = newID
	})
	if err == nil {
		t.Error("expected error when trying to change provider ID")
	}
	if _, ok := err.(happydns.ValidationError); !ok {
		t.Errorf("expected ValidationError, got: %T", err)
	}
}

func Test_UpdateProvider_WrongUser(t *testing.T) {
	providerService, db := newTestService(t)

	user1 := createTestUser(t, db, "user1@example.com")
	user2 := createTestUser(t, db, "user2@example.com")

	// Create a provider for user1
	msg := createTestProviderMessage(t, "DDNSServer", "User1 Provider")
	createdProvider, err := providerService.CreateProvider(ctx, user1, msg)
	if err != nil {
		t.Fatalf("unexpected error creating provider: %v", err)
	}

	// Try to update the provider as user2
	err = providerService.UpdateProvider(ctx, createdProvider.Id, user2, func(p *happydns.Provider) {
		p.Comment = "Hijacked"
	})
	if err == nil {
		t.Error("expected error when updating another user's provider")
	}
}

func Test_DeleteProvider(t *testing.T) {
	providerService, db := newTestService(t)

	user := createTestUser(t, db, "test@example.com")

	// Create a provider
	msg := createTestProviderMessage(t, "DDNSServer", "Test Provider")
	createdProvider, err := providerService.CreateProvider(ctx, user, msg)
	if err != nil {
		t.Fatalf("unexpected error creating provider: %v", err)
	}

	// Delete the provider
	err = providerService.DeleteProvider(ctx, user, createdProvider.Id)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify the provider was deleted
	_, err = providerService.GetUserProvider(ctx, user, createdProvider.Id)
	if err == nil {
		t.Error("expected error when retrieving deleted provider")
	}
	if err != happydns.ErrProviderNotFound {
		t.Errorf("expected ErrProviderNotFound, got %v", err)
	}
}

func Test_DeleteProvider_WrongUser(t *testing.T) {
	providerService, db := newTestService(t)

	user1 := createTestUser(t, db, "user1@example.com")
	user2 := createTestUser(t, db, "user2@example.com")

	// Create a provider for user1
	msg := createTestProviderMessage(t, "DDNSServer", "User1 Provider")
	createdProvider, err := providerService.CreateProvider(ctx, user1, msg)
	if err != nil {
		t.Fatalf("unexpected error creating provider: %v", err)
	}

	// Try to delete the provider as user2
	err = providerService.DeleteProvider(ctx, user2, createdProvider.Id)
	if err == nil {
		t.Error("expected error when deleting another user's provider")
	}
	if err != happydns.ErrProviderNotFound {
		t.Errorf("expected ErrProviderNotFound, got %v", err)
	}

	// Verify the provider still exists for user1
	_, err = providerService.GetUserProvider(ctx, user1, createdProvider.Id)
	if err != nil {
		t.Errorf("provider should still exist for user1, got error: %v", err)
	}
}

func Test_ParseProvider(t *testing.T) {
	msg := createTestProviderMessage(t, "DDNSServer", "Test Parse")

	p, err := provider.ParseProvider(msg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if p.Comment != "Test Parse" {
		t.Errorf("expected comment 'Test Parse', got %s", p.Comment)
	}
	if p.Type != "DDNSServer" {
		t.Errorf("expected type 'DDNSServer', got %s", p.Type)
	}
	if p.Provider == nil {
		t.Error("expected provider to be instantiated")
	}
}

func Test_ParseProvider_InvalidType(t *testing.T) {
	msg := &happydns.ProviderMessage{
		ProviderMeta: happydns.ProviderMeta{
			Type: "NonExistentProvider",
		},
		Provider: json.RawMessage(`{}`),
	}

	_, err := provider.ParseProvider(msg)
	if err == nil {
		t.Error("expected error when parsing invalid provider type")
	}
}

func Test_RestrictedService_CreateProvider_Disabled(t *testing.T) {
	db, _ := inmemory.Instantiate()
	config := &happydns.Options{
		DisableProviders: true,
	}
	providerService := provider.NewRestrictedService(config, db, nil, plaintextSecrets(t))

	user := createTestUser(t, db, "test@example.com")
	msg := createTestProviderMessage(t, "DDNSServer", "Test Provider")

	_, err := providerService.CreateProvider(ctx, user, msg)
	if err == nil {
		t.Error("expected error when creating provider with DisableProviders=true")
	}
	if _, ok := err.(happydns.ForbiddenError); !ok {
		t.Errorf("expected ForbiddenError, got: %T", err)
	}
}

func Test_RestrictedService_UpdateProvider_Disabled(t *testing.T) {
	db, _ := inmemory.Instantiate()

	// First create a provider without restrictions
	unrestricted := provider.NewService(db, &mockValidator{}, nil, nil, plaintextSecrets(t))
	user := createTestUser(t, db, "test@example.com")
	msg := createTestProviderMessage(t, "DDNSServer", "Test Provider")
	createdProvider, err := unrestricted.CreateProvider(ctx, user, msg)
	if err != nil {
		t.Fatalf("unexpected error creating provider: %v", err)
	}

	// Now try to update with restricted service
	config := &happydns.Options{
		DisableProviders: true,
	}
	restrictedService := provider.NewRestrictedService(config, db, nil, plaintextSecrets(t))

	err = restrictedService.UpdateProvider(ctx, createdProvider.Id, user, func(p *happydns.Provider) {
		p.Comment = "Updated"
	})
	if err == nil {
		t.Error("expected error when updating provider with DisableProviders=true")
	}
	if _, ok := err.(happydns.ForbiddenError); !ok {
		t.Errorf("expected ForbiddenError, got: %T", err)
	}
}

func Test_RestrictedService_DeleteProvider_Disabled(t *testing.T) {
	db, _ := inmemory.Instantiate()

	// First create a provider without restrictions
	unrestricted := provider.NewService(db, &mockValidator{}, nil, nil, plaintextSecrets(t))
	user := createTestUser(t, db, "test@example.com")
	msg := createTestProviderMessage(t, "DDNSServer", "Test Provider")
	createdProvider, err := unrestricted.CreateProvider(ctx, user, msg)
	if err != nil {
		t.Fatalf("unexpected error creating provider: %v", err)
	}

	// Now try to delete with restricted service
	config := &happydns.Options{
		DisableProviders: true,
	}
	restrictedService := provider.NewRestrictedService(config, db, nil, plaintextSecrets(t))

	err = restrictedService.DeleteProvider(ctx, user, createdProvider.Id)
	if err == nil {
		t.Error("expected error when deleting provider with DisableProviders=true")
	}
	if _, ok := err.(happydns.ForbiddenError); !ok {
		t.Errorf("expected ForbiddenError, got: %T", err)
	}
}

// readBackAsClient reproduces what the user API hands a browser: the stored
// provider, redacted, serialised, and parsed back into the message the client
// will submit again.
func readBackAsClient(t *testing.T, p *happydns.Provider) *happydns.ProviderMessage {
	t.Helper()

	forms.RedactSecrets(p.Provider)

	msg, err := p.ToMessage()
	if err != nil {
		t.Fatalf("failed to serialise provider: %v", err)
	}

	if !bytes.Contains(msg.Provider, []byte(happydns.RedactedSecret)) {
		t.Fatalf("redacted body carries no sentinel: %s", msg.Provider)
	}
	if bytes.Contains(msg.Provider, []byte(testKeyBlob)) {
		t.Fatalf("redacted body still carries the key material: %s", msg.Provider)
	}

	return &msg
}

// The round-trip a browser performs on every provider edit: read the redacted
// provider, submit it back, and expect the stored credential to survive.
func Test_UpdateProvider_RedactedRoundTripKeepsSecret(t *testing.T) {
	providerService, db := newTestService(t)

	user := createTestUser(t, db, "roundtrip@example.com")
	created, err := providerService.CreateProvider(ctx, user, createTestProviderMessage(t, "DDNSServer", "Test Provider"))
	if err != nil {
		t.Fatalf("unexpected error creating provider: %v", err)
	}

	stored, err := providerService.GetUserProvider(ctx, user, created.Id)
	if err != nil {
		t.Fatalf("unexpected error reading provider: %v", err)
	}

	msg := readBackAsClient(t, stored)
	msg.Comment = "Renamed"

	if _, err := providerService.UpdateProviderFromMessage(ctx, created.Id, user, msg); err != nil {
		t.Fatalf("unexpected error updating provider: %v", err)
	}

	updated, err := providerService.GetUserProvider(ctx, user, created.Id)
	if err != nil {
		t.Fatalf("unexpected error re-reading provider: %v", err)
	}

	body, ok := updated.Provider.(*providers.DDNSServer)
	if !ok {
		t.Fatalf("unexpected provider body type %T", updated.Provider)
	}

	if body.KeyBlob.Reveal() != testKeyBlob {
		t.Errorf("KeyBlob = %q, want the stored key material carried forward", body.KeyBlob.Reveal())
	}
	if updated.Comment != "Renamed" {
		t.Errorf("Comment = %q, want the submitted change applied", updated.Comment)
	}
}

// A user who does type a new credential must have it stored.
func Test_UpdateProvider_NewSecretWins(t *testing.T) {
	providerService, db := newTestService(t)

	user := createTestUser(t, db, "newsecret@example.com")
	created, err := providerService.CreateProvider(ctx, user, createTestProviderMessage(t, "DDNSServer", "Test Provider"))
	if err != nil {
		t.Fatalf("unexpected error creating provider: %v", err)
	}

	stored, err := providerService.GetUserProvider(ctx, user, created.Id)
	if err != nil {
		t.Fatalf("unexpected error reading provider: %v", err)
	}

	msg := readBackAsClient(t, stored)

	var submitted providers.DDNSServer
	if err := json.Unmarshal(msg.Provider, &submitted); err != nil {
		t.Fatalf("failed to decode submitted body: %v", err)
	}
	submitted.KeyBlob = happydns.NewSecret("cm90YXRlZA==")
	if msg.Provider, err = secret.MarshalIncoming(&submitted); err != nil {
		t.Fatalf("failed to encode submitted body: %v", err)
	}

	if _, err := providerService.UpdateProviderFromMessage(ctx, created.Id, user, msg); err != nil {
		t.Fatalf("unexpected error updating provider: %v", err)
	}

	updated, err := providerService.GetUserProvider(ctx, user, created.Id)
	if err != nil {
		t.Fatalf("unexpected error re-reading provider: %v", err)
	}

	body := updated.Provider.(*providers.DDNSServer)
	if body.KeyBlob.Reveal() != "cm90YXRlZA==" {
		t.Errorf("KeyBlob = %q, want the newly submitted value", body.KeyBlob.Reveal())
	}
}

// An update gives back the provider as written: its callers answer with it
// rather than read it again.
func Test_UpdateProviderFromMessage_ReturnsTheWrittenProvider(t *testing.T) {
	providerService, db := newTestService(t)

	user := createTestUser(t, db, "returned@example.com")
	created, err := providerService.CreateProvider(ctx, user, createTestProviderMessage(t, "DDNSServer", "Test Provider"))
	if err != nil {
		t.Fatalf("unexpected error creating provider: %v", err)
	}

	msg := createTestProviderMessage(t, "DDNSServer", "Renamed")
	var submitted providers.DDNSServer
	if err := json.Unmarshal(msg.Provider, &submitted); err != nil {
		t.Fatalf("failed to decode submitted body: %v", err)
	}
	submitted.KeyBlob = happydns.NewSecret("cm90YXRlZA==")
	if msg.Provider, err = secret.MarshalIncoming(&submitted); err != nil {
		t.Fatalf("failed to encode submitted body: %v", err)
	}

	updated, err := providerService.UpdateProviderFromMessage(ctx, created.Id, user, msg)
	if err != nil {
		t.Fatalf("unexpected error updating provider: %v", err)
	}

	if !updated.Id.Equals(created.Id) || !updated.Owner.Equals(user.Id) || updated.Comment != "Renamed" {
		t.Errorf("returned meta = %+v, want the updated provider", updated.ProviderMeta)
	}

	stored, err := providerService.GetUserProvider(ctx, user, created.Id)
	if err != nil {
		t.Fatalf("unexpected error re-reading provider: %v", err)
	}
	got := updated.Provider.(*providers.DDNSServer)
	want := stored.Provider.(*providers.DDNSServer)
	if got.Server != want.Server || got.KeyBlob.Reveal() != want.KeyBlob.Reveal() {
		t.Errorf("returned body = %+v, want what is stored: %+v", got, want)
	}
	if got.KeyBlob.Reveal() != "cm90YXRlZA==" {
		t.Errorf("returned KeyBlob = %q, want the submitted credential", got.KeyBlob.Reveal())
	}
}

// Nothing is stored at creation time, so the sentinel must not be taken for a
// credential: it has to reach storage cleared.
func Test_CreateProvider_ClearsSentinel(t *testing.T) {
	providerService, db := newTestService(t)

	user := createTestUser(t, db, "sentinel@example.com")

	msg := createTestProviderMessage(t, "DDNSServer", "Test Provider")
	var body providers.DDNSServer
	if err := json.Unmarshal(msg.Provider, &body); err != nil {
		t.Fatalf("failed to decode body: %v", err)
	}
	body.KeyBlob.Redact()
	raw, err := json.Marshal(&body)
	if err != nil {
		t.Fatalf("failed to encode body: %v", err)
	}
	msg.Provider = raw

	created, err := providerService.CreateProvider(ctx, user, msg)
	if err != nil {
		t.Fatalf("unexpected error creating provider: %v", err)
	}

	if blob := created.Provider.(*providers.DDNSServer).KeyBlob; !blob.IsEmpty() {
		t.Errorf("KeyBlob = %v, want it cleared rather than the placeholder stored", blob)
	}
}

// idRecordingStorage remembers the identifier a provider carries when it
// reaches the storage.
type idRecordingStorage struct {
	storage.Storage
	createdWith happydns.Identifier
}

func (s *idRecordingStorage) CreateProvider(p *happydns.Provider) error {
	s.createdWith = append(happydns.Identifier(nil), p.Id...)
	return s.Storage.CreateProvider(p)
}

func Test_CreateProviderAssignsIdBeforeStoring(t *testing.T) {
	db, _ := inmemory.Instantiate()
	rec := &idRecordingStorage{Storage: db}
	providerService := provider.NewService(rec, &mockValidator{}, nil, nil, plaintextSecrets(t))

	user := createTestUser(t, db, "test@example.com")
	msg := createTestProviderMessage(t, "DDNSServer", "Test DDNS Provider")

	p, err := providerService.CreateProvider(ctx, user, msg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if rec.createdWith.IsEmpty() {
		t.Fatal("the provider reached the storage without an identifier")
	}
	if !rec.createdWith.Equals(p.Id) {
		t.Errorf("stored under %s, returned %s", rec.createdWith.String(), p.Id.String())
	}
}

func Test_CreateProviderIgnoresClientId(t *testing.T) {
	providerService, db := newTestService(t)

	user := createTestUser(t, db, "test@example.com")
	first, err := providerService.CreateProvider(ctx, user, createTestProviderMessage(t, "DDNSServer", "first"))
	if err != nil {
		t.Fatal(err)
	}

	// A client naming an identifier, here one already taken, must not choose
	// where its provider is stored.
	msg := createTestProviderMessage(t, "DDNSServer", "second")
	msg.Id = first.Id

	second, err := providerService.CreateProvider(ctx, user, msg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if second.Id.Equals(first.Id) {
		t.Fatal("the client-supplied identifier was used")
	}

	stored, err := db.GetProvider(first.Id)
	if err != nil || stored.Comment != "first" {
		t.Errorf("first provider = %v, %v; want it untouched", stored, err)
	}
}

// switchValidator succeeds until locked is set, then meets a keystore its
// owner has not unlocked.
type switchValidator struct{ locked bool }

func (v *switchValidator) Validate(_ context.Context, _ *happydns.Provider) error {
	if v.locked {
		return happydns.KeystoreLockedError{KeystoreLock: happydns.KeystoreLock{Ref: "passphrase"}}
	}
	return nil
}

// A locked keystore met while validating an update reaches the API as it is,
// to ask its owner to unlock it.
func Test_UpdateProvider_KeystoreLockedPassesThrough(t *testing.T) {
	v := &switchValidator{}
	providerService, db := newTestServiceWithValidator(t, v)
	user := createTestUser(t, db, "locked-update@example.com")

	created, err := providerService.CreateProvider(ctx, user, createTestProviderMessage(t, "DDNSServer", "Original"))
	if err != nil {
		t.Fatalf("CreateProvider: %v", err)
	}

	v.locked = true
	err = providerService.UpdateProvider(ctx, created.Id, user, func(p *happydns.Provider) {
		p.Comment = "Updated"
	})
	if !errors.Is(err, happydns.ErrKeystoreLocked) {
		t.Fatalf("UpdateProvider() = %T %v, want the KeystoreLockedError", err, err)
	}
	var validation happydns.ValidationError
	if errors.As(err, &validation) {
		t.Errorf("UpdateProvider() = %v, want no ValidationError", err)
	}
}

func Test_ClearUserProviders(t *testing.T) {
	providerService, db := newTestService(t)

	user1 := createTestUser(t, db, "user1@example.com")
	user2 := createTestUser(t, db, "user2@example.com")

	for _, name := range []string{"First", "Second"} {
		if _, err := providerService.CreateProvider(ctx, user1, createTestProviderMessage(t, "DDNSServer", name)); err != nil {
			t.Fatalf("unexpected error creating provider: %v", err)
		}
	}
	kept, err := providerService.CreateProvider(ctx, user2, createTestProviderMessage(t, "DDNSServer", "Kept"))
	if err != nil {
		t.Fatalf("unexpected error creating provider: %v", err)
	}

	if err := providerService.ClearUserProviders(user1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	left, err := providerService.ListUserProviders(ctx, user1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(left) != 0 {
		t.Errorf("expected no provider left for user1, got %d", len(left))
	}

	// The providers of other users are untouched.
	if _, err := providerService.GetUserProvider(ctx, user2, kept.Id); err != nil {
		t.Errorf("provider of user2 should be kept, got %v", err)
	}
}

// failingDeleteStorage cannot delete providers.
type failingDeleteStorage struct {
	storage.Storage
}

func (s *failingDeleteStorage) DeleteProvider(happydns.Identifier) error {
	return errors.New("database is locked")
}

// A storage failure is the server's fault, not the caller's.
func Test_ClearUserProviders_StorageFailureIsInternal(t *testing.T) {
	db, _ := inmemory.Instantiate()
	providerService := provider.NewService(&failingDeleteStorage{Storage: db}, &mockValidator{}, nil, nil, plaintextSecrets(t))

	user := createTestUser(t, db, "user1@example.com")
	if _, err := providerService.CreateProvider(ctx, user, createTestProviderMessage(t, "DDNSServer", "First")); err != nil {
		t.Fatalf("unexpected error creating provider: %v", err)
	}

	err := providerService.ClearUserProviders(user)
	var ie happydns.InternalError
	if !errors.As(err, &ie) {
		t.Errorf("ClearUserProviders() = %v, want an InternalError", err)
	}
}
