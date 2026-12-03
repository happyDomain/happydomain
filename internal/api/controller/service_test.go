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

	"git.happydns.org/happyDomain/internal/api/middleware"
	happydns "git.happydns.org/happyDomain/model"
	svcs "git.happydns.org/happyDomain/services"
)

// removeRecorder records the services the routes ask to remove.
type removeRecorder struct {
	happydns.ZoneServiceUsecase
	removed happydns.Identifier
}

func (r *removeRecorder) RemoveServiceFromZone(_ *happydns.User, _ *happydns.Domain, zone *happydns.Zone, _ happydns.Subdomain, serviceid happydns.Identifier) (*happydns.Zone, error) {
	r.removed = serviceid
	return zone, nil
}

// newUserServiceRouter mounts the service routes as the user API does, with
// the subdomain in the path, on a zone holding one service in www.
func newUserServiceRouter(zs happydns.ZoneServiceUsecase) *gin.Engine {
	gin.SetMode(gin.TestMode)

	domain := &happydns.Domain{Id: happydns.Identifier{9}, DomainName: "example.org."}
	zone := &happydns.Zone{
		Services: map[happydns.Subdomain][]*happydns.Service{
			"www": {{
				ServiceMeta: happydns.ServiceMeta{Type: "svcs.Alias", Id: happydns.Identifier{1, 2, 3, 4}, Domain: "www"},
				Service:     &svcs.Alias{},
			}},
		},
	}

	sc := NewServiceController(zs)

	r := gin.New()
	g := r.Group("/zone/z/:subdomain", func(c *gin.Context) {
		c.Set("domain", domain)
		c.Set("zone", zone)
		c.Next()
	}, middleware.SubdomainHandler)
	sg := g.Group("/services/:serviceid", middleware.ServiceIdHandler(nil))
	sg.GET("", sc.GetZoneService)
	sg.DELETE("", sc.DeleteZoneService)
	return r
}

func TestUserZoneServiceNotFound(t *testing.T) {
	zs := &removeRecorder{}
	r := newUserServiceRouter(zs)

	knownID, unknownID := happydns.Identifier{1, 2, 3, 4}, happydns.Identifier{5, 6, 7, 8}
	known, unknown := knownID.String(), unknownID.String()

	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/zone/z/www/services/" + known, http.StatusOK},
		{http.MethodGet, "/zone/z/www/services/" + unknown, http.StatusNotFound},
		// The service exists, but not under this subdomain.
		{http.MethodGet, "/zone/z/mail/services/" + known, http.StatusNotFound},
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.want {
			t.Errorf("%s %s: status %d, want %d (body %s)", tc.method, tc.path, w.Code, tc.want, w.Body.String())
		}
	}
}
