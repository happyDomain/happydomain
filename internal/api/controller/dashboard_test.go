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
	"slices"
	"testing"

	"github.com/gin-gonic/gin"

	"git.happydns.org/happyDomain/model"
)

type stubDashboardUsecase struct {
	gotTypes []string
}

func (s *stubDashboardUsecase) ListServices(user *happydns.User, types []string) ([]*happydns.DashboardDomain, error) {
	s.gotTypes = types
	return []*happydns.DashboardDomain{{Domain: "a.org.", Services: []*happydns.DashboardService{}}}, nil
}

func dashboardRequest(user *happydns.User, url string) (*httptest.ResponseRecorder, *gin.Context) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", url, nil)
	if user != nil {
		c.Set("LoggedUser", user)
	}
	return w, c
}

func TestListDashboardServices(t *testing.T) {
	gin.SetMode(gin.TestMode)
	uc := &stubDashboardUsecase{}
	dc := NewDashboardController(uc)

	w, c := dashboardRequest(&happydns.User{}, "/dashboard/services?type=svcs.DMARC&type=svcs.SPF")
	dc.ListDashboardServices(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status %d (%s)", w.Code, w.Body.String())
	}
	if !slices.Equal(uc.gotTypes, []string{"svcs.DMARC", "svcs.SPF"}) {
		t.Errorf("types = %v", uc.gotTypes)
	}
	var got []happydns.DashboardDomain
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Domain != "a.org." {
		t.Errorf("unexpected body %s", w.Body.String())
	}
}

func TestListDashboardServices_NoType(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w, c := dashboardRequest(&happydns.User{}, "/dashboard/services")
	NewDashboardController(&stubDashboardUsecase{}).ListDashboardServices(c)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status %d, want 400", w.Code)
	}
}

func TestListDashboardServices_Unauthenticated(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w, c := dashboardRequest(nil, "/dashboard/services?type=svcs.DMARC")
	NewDashboardController(&stubDashboardUsecase{}).ListDashboardServices(c)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("status %d, want 401", w.Code)
	}
}
