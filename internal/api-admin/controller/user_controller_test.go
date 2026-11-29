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
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	happydns "git.happydns.org/happyDomain/model"
)

// fakeUserCreator only implements the CreateUser part of the user usecase.
type fakeUserCreator struct {
	happydns.UserUsecase
	got happydns.UserInfo
	err error
}

func (f *fakeUserCreator) CreateUser(uinfo happydns.UserInfo) (*happydns.User, error) {
	f.got = uinfo
	if f.err != nil {
		return nil, f.err
	}
	return &happydns.User{Id: happydns.Identifier{1}, Email: uinfo.GetEmail(), Settings: *happydns.DefaultUserSettings()}, nil
}

func postNewUser(t *testing.T, uc *fakeUserCreator, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	NewUserController(uc, nil, nil, nil, nil, nil).NewUser(c)
	return w
}

// The admin form only sends an email: the server must create the account
// itself rather than require the read-only id it generates.
func TestAdminNewUserFromEmailOnly(t *testing.T) {
	uc := &fakeUserCreator{}
	w := postNewUser(t, uc, `{"email":"alice@example.com"}`)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", w.Code, w.Body.String())
	}
	if uc.got == nil || uc.got.GetEmail() != "alice@example.com" || len(uc.got.GetUserId()) != 0 || uc.got.JoinNewsletter() {
		t.Fatalf("CreateUser received %#v", uc.got)
	}

	var user happydns.User
	if err := json.Unmarshal(w.Body.Bytes(), &user); err != nil {
		t.Fatal(err)
	}
	if user.Email != "alice@example.com" || user.Id.IsEmpty() {
		t.Errorf("response = %+v", user)
	}
}

func TestAdminNewUserRejectsInvalidEmail(t *testing.T) {
	for _, body := range []string{`{}`, `{"email":""}`, `{"email":"not-an-email"}`} {
		uc := &fakeUserCreator{}
		w := postNewUser(t, uc, body)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", body, w.Code)
		}
		if uc.got != nil {
			t.Errorf("%s: CreateUser should not be called", body)
		}
	}
}

func TestAdminNewUserConflict(t *testing.T) {
	uc := &fakeUserCreator{err: happydns.ErrUserAlreadyExist}
	w := postNewUser(t, uc, `{"email":"alice@example.com"}`)
	if w.Code != http.StatusConflict {
		t.Errorf("status = %d, want 409, body %s", w.Code, w.Body.String())
	}
}
