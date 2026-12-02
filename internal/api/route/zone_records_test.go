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

package route

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/serviceanalyzer"
	"git.happydns.org/happyDomain/internal/storage/inmemory"
	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	zoneServiceUC "git.happydns.org/happyDomain/internal/usecase/zone_service"
	"git.happydns.org/happyDomain/model"
)

// The record routes never change a published zone: they change a draft
// derived from it, and answer with that draft.
func TestRecordRoutesDerivePublishedZone(t *testing.T) {
	gin.SetMode(gin.TestMode)

	for _, tc := range []struct {
		method, path string
		body         any
	}{
		{http.MethodPost, "/records", []string{"mail 3600 IN A 192.0.2.2"}},
		{http.MethodPost, "/records/delete", []string{"www 3600 IN A 192.0.2.1"}},
		{http.MethodPatch, "/records", happydns.UpdateRecordForm{OldRR: "www 3600 IN A 192.0.2.1", NewRR: "www 3600 IN A 192.0.2.9"}},
	} {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			store, err := inmemory.Instantiate()
			if err != nil {
				t.Fatal(err)
			}
			services := serviceUC.NewServiceUsecases()
			zones := zoneUC.NewZoneUsecases(store, services)

			rr, err := dns.NewRR("www.target.org. 3600 IN A 192.0.2.1")
			if err != nil {
				t.Fatal(err)
			}
			svcs, ttl, err := serviceanalyzer.AnalyzeZone("target.org.", []happydns.Record{rr})
			if err != nil {
				t.Fatal(err)
			}
			now := time.Now()
			published := &happydns.Zone{ZoneMeta: happydns.ZoneMeta{DefaultTTL: ttl, CommitDate: &now, Published: &now}, Services: svcs}
			if err := store.CreateZone(published); err != nil {
				t.Fatal(err)
			}
			domain := &happydns.Domain{DomainName: "target.org.", ZoneHistory: []happydns.Identifier{published.Id}}
			if err := store.CreateDomain(domain); err != nil {
				t.Fatal(err)
			}
			before, err := store.GetZone(published.Id)
			if err != nil {
				t.Fatal(err)
			}

			router := gin.New()
			group := router.Group("/domains/:domain", func(c *gin.Context) {
				dn, _ := store.GetDomain(domain.Id)
				c.Set("LoggedUser", &happydns.User{})
				c.Set("domain", dn)
			})
			DeclareZoneRoutes(group, zones, nil, nil, zoneServiceUC.NewZoneServiceUsecases(storedDomainUpdater{store}, zones.CreateZoneUC, services.ValidateServiceUC, store, zones), nil, nil, nil)

			raw, _ := json.Marshal(tc.body)
			req := httptest.NewRequest(tc.method, "/domains/"+domain.Id.String()+"/zone/"+published.Id.String()+tc.path, bytes.NewReader(raw))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				t.Fatalf("status %d (%s)", w.Code, w.Body.String())
			}

			var got happydns.ZoneMeta
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got.Id.Equals(published.Id) {
				t.Error("the published zone was changed in place")
			}
			if dn, _ := store.GetDomain(domain.Id); len(dn.ZoneHistory) != 2 || !dn.ZoneHistory[0].Equals(got.Id) {
				t.Errorf("history = %v, want the draft %s first", dn.ZoneHistory, got.Id)
			}
			after, _ := store.GetZone(published.Id)
			if b, a := mustJSON(t, before.Services), mustJSON(t, after.Services); !bytes.Equal(a, b) {
				t.Error("the services of the published zone changed")
			}
		})
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// storedDomainUpdater updates the domains of the storage.
type storedDomainUpdater struct {
	store interface {
		GetDomain(happydns.Identifier) (*happydns.Domain, error)
		UpdateDomain(*happydns.Domain) error
	}
}

func (d storedDomainUpdater) Update(id happydns.Identifier, _ *happydns.User, updateFn func(*happydns.Domain)) error {
	domain, err := d.store.GetDomain(id)
	if err != nil {
		return err
	}
	updateFn(domain)
	return d.store.UpdateDomain(domain)
}
