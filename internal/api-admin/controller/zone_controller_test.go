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

	"github.com/gin-gonic/gin"

	happydns "git.happydns.org/happyDomain/model"
	svcs "git.happydns.org/happyDomain/services"
	_ "git.happydns.org/happyDomain/services/abstract"
)

// zoneRecorder keeps the zones the admin routes create or update.
type zoneRecorder struct {
	happydns.ZoneUsecase
	created *happydns.Zone
	updated *happydns.Zone
}

func (z *zoneRecorder) CreateZone(zone *happydns.Zone) error {
	z.created = zone
	return nil
}

func (z *zoneRecorder) UpdateZone(id happydns.Identifier, updateFn func(*happydns.Zone)) error {
	z.updated = &happydns.Zone{ZoneMeta: happydns.ZoneMeta{Id: id}}
	updateFn(z.updated)
	return nil
}

var zoneServiceID = happydns.Identifier{3, 1, 4, 1}

// zoneBody is a whole zone, as the admin API returns it, holding one service.
func zoneBody(serviceID happydns.Identifier) string {
	return zoneBodyWith(`,"services":{"www":[` + aliasService(serviceID, "target.example.org.") + `]}`)
}

// zoneBodyWith is the metadata of a whole zone, followed by rest.
func zoneBodyWith(rest string) string {
	id := happydns.Identifier{7}
	author := happydns.Identifier{8}
	return `{"id":"` + id.String() + `","id_author":"` + author.String() + `","default_ttl":3600,` +
		`"last_modified":"2026-12-04T10:00:00Z"` + rest + `}`
}

func aliasService(serviceID happydns.Identifier, target string) string {
	return `{"_svctype":"svcs.Alias","_id":"` + serviceID.String() + `","_domain":"www","_ttl":3600,` +
		`"Service":{"cname":{"Hdr":{"Name":"www","Rrtype":5,"Class":1,"Ttl":3600},"Target":"` + target + `"}}}`
}

func serveZone(handler gin.HandlerFunc, method, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Handle(method, "/zones/z", func(c *gin.Context) {
		c.Set("zone", &happydns.Zone{ZoneMeta: happydns.ZoneMeta{Id: happydns.Identifier{7}}})
		c.Next()
	}, handler)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(method, "/zones/z", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}

// checkAlias fails unless zone holds the service of zoneBody, parsed.
func checkAlias(t *testing.T, zone *happydns.Zone) {
	t.Helper()

	if zone == nil {
		t.Fatal("the usecase was not reached")
	}
	if len(zone.Services["www"]) != 1 {
		t.Fatalf("services = %v, want one under www", zone.Services)
	}
	if _, ok := zone.Services["www"][0].Service.(*svcs.Alias); !ok {
		t.Errorf("service body = %T, want *svcs.Alias", zone.Services["www"][0].Service)
	}
}

func TestAdminUpdateZoneWithServices(t *testing.T) {
	zs := &zoneRecorder{}
	zc := NewZoneController(nil, zs, nil)

	if w := serveZone(zc.UpdateZone, http.MethodPut, zoneBody(zoneServiceID)); w.Code != http.StatusOK {
		t.Fatalf("PUT: status %d, body %s", w.Code, w.Body.String())
	}
	checkAlias(t, zs.updated)
	if !zs.updated.Id.Equals(happydns.Identifier{7}) {
		t.Errorf("zone id = %s, want the one of the route", zs.updated.Id)
	}

	for name, body := range map[string]string{
		"invalid JSON":     `{"services":`,
		"without services": zoneBodyWith(""),
		"a null service":   zoneBodyWith(`,"services":{"www":[null]}`),
		// Saved, it would make the zone fail to load: "bogus" is not one of
		// the choices of incomingAuth.
		"an invalid service value": zoneBodyWith(`,"services":{"autoconfig":[` +
			`{"_svctype":"abstract.EmailAutoConfig","_id":"` + zoneServiceID.String() + `","_domain":"autoconfig","_ttl":3600,` +
			`"Service":{"incomingAuth":"bogus"}}]}`),
	} {
		zs.updated = nil
		if w := serveZone(zc.UpdateZone, http.MethodPut, body); w.Code != http.StatusBadRequest {
			t.Errorf("PUT %s: status %d, want 400 (body %s)", name, w.Code, w.Body.String())
		}
		if zs.updated != nil {
			t.Errorf("PUT %s reached the usecase", name)
		}
	}
}

func TestAdminAddZoneWithServices(t *testing.T) {
	zs := &zoneRecorder{}
	zc := NewZoneController(nil, zs, nil)

	if w := serveZone(zc.AddZone, http.MethodPost, zoneBody(zoneServiceID)); w.Code != http.StatusOK {
		t.Fatalf("POST: status %d, body %s", w.Code, w.Body.String())
	}
	checkAlias(t, zs.created)
}
