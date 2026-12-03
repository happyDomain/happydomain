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
	"testing"

	"github.com/gin-gonic/gin"

	"git.happydns.org/happyDomain/model"
)

func TestRequireUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	context := func() (*httptest.ResponseRecorder, *gin.Context) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
		return w, c
	}

	alice := &happydns.User{Id: happydns.Identifier{0x01}}
	_, c := context()
	c.Set("LoggedUser", alice)
	if user, ok := requireUser(c, true); !ok || user != alice {
		t.Errorf("requireUser with a user logged in = %v, %v; want the user", user, ok)
	}

	w, c := context()
	if user, ok := requireUser(c, true); ok || user != nil || w.Code != http.StatusUnauthorized {
		t.Errorf("requireUser needing a user, without one = %v, %v, status %d; want refused with %d", user, ok, w.Code, http.StatusUnauthorized)
	}

	w, c = context()
	if user, ok := requireUser(c, false); !ok || user != nil || c.IsAborted() {
		t.Errorf("requireUser not needing a user, without one = %v, %v, status %d; want no user and the request going on", user, ok, w.Code)
	}
}
