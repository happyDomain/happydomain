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

	"git.happydns.org/happyDomain/internal/api/middleware"
	happydns "git.happydns.org/happyDomain/model"
	svcs "git.happydns.org/happyDomain/services"
)

// fakeZoneServiceUsecase records the calls the admin service routes make.
type fakeZoneServiceUsecase struct {
	happydns.ZoneServiceUsecase

	updatedSubdomain happydns.Subdomain
	updatedID        happydns.Identifier
	updated          *happydns.Service
	removedSubdomain happydns.Subdomain
	removedID        happydns.Identifier
}

func (f *fakeZoneServiceUsecase) UpdateZoneService(_ *happydns.User, _ *happydns.Domain, zone *happydns.Zone, subdomain happydns.Subdomain, _ happydns.Origin, serviceid happydns.Identifier, svc *happydns.Service) (*happydns.Zone, error) {
	f.updatedSubdomain = subdomain
	f.updatedID = serviceid
	f.updated = svc
	return zone, nil
}

func (f *fakeZoneServiceUsecase) RemoveServiceFromZone(_ *happydns.User, _ *happydns.Domain, zone *happydns.Zone, subdomain happydns.Subdomain, serviceid happydns.Identifier) (*happydns.Zone, error) {
	f.removedSubdomain = subdomain
	f.removedID = serviceid
	return zone, nil
}

var (
	adminServiceID = happydns.Identifier{1, 2, 3, 4}
	otherServiceID = happydns.Identifier{5, 6, 7, 8}
)

// newAdminServiceRouter mounts the admin service routes as the admin API
// does, with no subdomain in the path, on a zone holding one service in www.
func newAdminServiceRouter(zs happydns.ZoneServiceUsecase) *gin.Engine {
	gin.SetMode(gin.TestMode)

	domain := &happydns.Domain{Id: happydns.Identifier{9}, DomainName: "example.org."}
	zone := &happydns.Zone{
		Services: map[happydns.Subdomain][]*happydns.Service{
			"www": {{
				ServiceMeta: happydns.ServiceMeta{Type: "svcs.Alias", Id: adminServiceID, Domain: "www"},
				Service:     &svcs.Alias{},
			}},
		},
	}

	sc := NewServiceController(zs)

	r := gin.New()
	g := r.Group("/zones/z", func(c *gin.Context) {
		c.Set("domain", domain)
		c.Set("zone", zone)
		c.Next()
	})
	sg := g.Group("/services/:serviceid", middleware.ServiceIdHandler(nil), middleware.ServiceSubdomainHandler)
	sg.GET("", sc.GetZoneService)
	sg.PUT("", sc.UpdateZoneService)
	sg.DELETE("", sc.DeleteZoneService)
	return r
}

func serveAdminService(r *gin.Engine, method string, id happydns.Identifier, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(method, "/zones/z/services/"+id.String(), strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}

func aliasBody(id happydns.Identifier) string {
	return aliasBodyIn(id, "www")
}

func aliasBodyIn(id happydns.Identifier, subdomain string) string {
	return `{"_svctype":"svcs.Alias","_id":"` + id.String() + `","_domain":"` + subdomain + `","_ttl":3600,` +
		`"Service":{"cname":{"Hdr":{"Name":"www","Rrtype":5,"Class":1,"Ttl":3600},"Target":"target.example.org."}}}`
}

func TestAdminGetZoneService(t *testing.T) {
	r := newAdminServiceRouter(nil)

	if w := serveAdminService(r, http.MethodGet, adminServiceID, ""); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"_domain":"www"`) {
		t.Errorf("GET existing service: status %d, body %s", w.Code, w.Body.String())
	}
	if w := serveAdminService(r, http.MethodGet, otherServiceID, ""); w.Code != http.StatusNotFound {
		t.Errorf("GET unknown service: status %d, want 404", w.Code)
	}
}

func TestAdminUpdateZoneService(t *testing.T) {
	zs := &fakeZoneServiceUsecase{}
	r := newAdminServiceRouter(zs)

	if w := serveAdminService(r, http.MethodPut, adminServiceID, aliasBody(otherServiceID)); w.Code != http.StatusBadRequest {
		t.Errorf("PUT with a mismatching id: status %d, want 400 (body %s)", w.Code, w.Body.String())
	}
	if zs.updatedID != nil {
		t.Errorf("PUT with a mismatching id reached the usecase")
	}

	// The route located the service: a body naming another subdomain, or "@",
	// cannot move it.
	for _, bodySubdomain := range []string{"www", "mail", "@", "www.example.org."} {
		zs.updated = nil
		if w := serveAdminService(r, http.MethodPut, adminServiceID, aliasBodyIn(adminServiceID, bodySubdomain)); w.Code != http.StatusOK {
			t.Fatalf("PUT with _domain %q: status %d, body %s", bodySubdomain, w.Code, w.Body.String())
		}
		if !zs.updatedID.Equals(adminServiceID) || zs.updatedSubdomain != "www" || zs.updated == nil || zs.updated.Domain != "www" {
			t.Errorf("PUT with _domain %q: UpdateZoneService got %s in %q (service %+v), want %s in www", bodySubdomain, zs.updatedID, zs.updatedSubdomain, zs.updated, adminServiceID)
		}
	}

	if w := serveAdminService(r, http.MethodPut, otherServiceID, aliasBody(otherServiceID)); w.Code != http.StatusNotFound {
		t.Errorf("PUT unknown service: status %d, want 404", w.Code)
	}
}

func TestAdminDeleteZoneService(t *testing.T) {
	zs := &fakeZoneServiceUsecase{}
	r := newAdminServiceRouter(zs)

	if w := serveAdminService(r, http.MethodDelete, otherServiceID, ""); w.Code != http.StatusNotFound {
		t.Errorf("DELETE unknown service: status %d, want 404", w.Code)
	}
	if zs.removedID != nil {
		t.Errorf("DELETE of an unknown service reached the usecase")
	}

	if w := serveAdminService(r, http.MethodDelete, adminServiceID, ""); w.Code != http.StatusOK {
		t.Fatalf("DELETE: status %d, body %s", w.Code, w.Body.String())
	}
	if !zs.removedID.Equals(adminServiceID) || zs.removedSubdomain != "www" {
		t.Errorf("RemoveServiceFromZone got %s in %q, want %s in www", zs.removedID, zs.removedSubdomain, adminServiceID)
	}
}
