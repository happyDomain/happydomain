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

package controller

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"git.happydns.org/happyDomain/internal/usecase/authuser"
	happydns "git.happydns.org/happyDomain/model"
)

// fakeAuthUserStore only implements the UpdateAuthUser part of the storage.
type fakeAuthUserStore struct {
	authuser.AuthUserStorage
	got *happydns.UserAuth
}

func (f *fakeAuthUserStore) UpdateAuthUser(user *happydns.UserAuth) error {
	f.got = user
	return nil
}

func patchAuthUser(t *testing.T, store *fakeAuthUserStore, existing *happydns.UserAuth, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPatch, "/auth/x", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set("authuser", existing)
	NewAuthUserController(nil, store).PatchAuthUser(c)
	return w
}

// A partial body must only change the fields it carries: the "Mark Email as
// Unverified" button sends only emailVerification, and used to wipe the
// password and creation date.
func TestAdminUpdateAuthUserKeepsAbsentFields(t *testing.T) {
	created := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	verified := time.Date(2024, 2, 3, 4, 5, 6, 0, time.UTC)
	existing := &happydns.UserAuth{
		Id:                happydns.Identifier{1, 2, 3},
		Email:             "alice@example.com",
		EmailVerification: &verified,
		Password:          []byte("hash"),
		CreatedAt:         created,
		AllowCommercials:  true,
	}

	store := &fakeAuthUserStore{}
	w := patchAuthUser(t, store, existing, `{"emailVerification":null}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", w.Code, w.Body.String())
	}

	got := store.got
	if got == nil {
		t.Fatal("UpdateAuthUser was not called")
	}
	if got.EmailVerification != nil {
		t.Errorf("EmailVerification = %v, want nil", got.EmailVerification)
	}
	if !got.Id.Equals(existing.Id) || got.Email != existing.Email || string(got.Password) != "hash" || !got.CreatedAt.Equal(created) || !got.AllowCommercials {
		t.Errorf("absent fields were not kept: %+v", got)
	}
}
