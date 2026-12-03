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

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	happydns "git.happydns.org/happyDomain/model"
)

// unreachableZoneUsecase fails the test when a zone is loaded.
type unreachableZoneUsecase struct {
	happydns.ZoneUsecase
	t *testing.T
}

func (u unreachableZoneUsecase) LoadZoneFromId(*happydns.Domain, happydns.Identifier) (*happydns.Zone, error) {
	u.t.Error("a zone was loaded for a malformed identifier")
	return nil, happydns.ErrZoneNotFound
}

func TestZoneHandlerMalformedId(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.GET("/zones/:zoneid", func(c *gin.Context) {
		c.Set("domain", &happydns.Domain{})
		c.Next()
	}, ZoneHandler(unreachableZoneUsecase{t: t}), func(c *gin.Context) {
		t.Error("the handler ran for a malformed identifier")
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/zones/not-an-id!", nil))
	if w.Code != http.StatusBadRequest {
		t.Errorf("status %d, want 400 (body %s)", w.Code, w.Body.String())
	}
}
