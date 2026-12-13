// This file is part of the happyDomain (R) project.
// Copyright (c) 2026 happyDomain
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

	"github.com/gin-gonic/gin"

	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	"git.happydns.org/happyDomain/model"
)

// exportZone runs ExportZone on an empty zone of example.com, with query.
func exportZone(t *testing.T, query string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)

	zc := &ZoneController{zoneService: &zoneUC.Service{ListRecordsUC: zoneUC.NewListRecordsUsecase()}}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/export"+query, nil)
	c.Set("domain", &happydns.Domain{DomainName: "example.com."})
	c.Set("zone", &happydns.Zone{ZoneMeta: happydns.ZoneMeta{DefaultTTL: 3600}, Services: map[happydns.Subdomain][]*happydns.Service{}})
	zc.ExportZone(c)
	return w
}

// The export is text, in the format asked, absolute when none is.
func TestExportZoneFormats(t *testing.T) {
	for _, query := range []string{"", "?format=absolute", "?format=relative", "?format=bind"} {
		w := exportZone(t, query)
		if w.Code != http.StatusOK {
			t.Errorf("%q: status %d (%s), want 200", query, w.Code, w.Body.String())
		}
		if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
			t.Errorf("%q: content type %q, want text/plain", query, ct)
		}
	}

	if body := exportZone(t, "?format=bind").Body.String(); !strings.HasPrefix(body, "$ORIGIN example.com.\n$TTL 3600\n") {
		t.Errorf("unexpected BIND export: %q", body)
	}
}

func TestExportZoneRefusesUnknownFormat(t *testing.T) {
	if w := exportZone(t, "?format=bogus"); w.Code != http.StatusBadRequest {
		t.Errorf("status %d (%s), want 400", w.Code, w.Body.String())
	}
}
