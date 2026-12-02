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
	"time"

	"github.com/gin-gonic/gin"

	checkerUC "git.happydns.org/happyDomain/internal/usecase/checker"
	"git.happydns.org/happyDomain/model"
)

// sharedRouter mounts the public share routes the way route.go does, with
// no session middleware at all.
func sharedRouter(cc *CheckerController) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	g := r.Group("/api/shared/checks/:shareId", cc.SharedCheckHandler)
	g.GET("", cc.GetSharedCheck)
	g.GET("/results", cc.GetSharedCheckResults)
	return r
}

func TestSharedCheck_ServesReportWithoutAccountIdentifiers(t *testing.T) {
	cc, store := newTestControllerWithStorage(nil)
	cc.SetShareUsecase(checkerUC.NewCheckShareUsecase(store, store))
	checkerID := registerTestChecker()

	uid, _ := happydns.NewRandomIdentifier()
	did, _ := happydns.NewRandomIdentifier()
	planID, _ := happydns.NewRandomIdentifier()
	target := happydns.CheckTarget{UserId: uid.String(), DomainId: did.String()}
	exec := &happydns.Execution{
		CheckerID: checkerID,
		PlanID:    &planID,
		Target:    target,
		Trigger:   happydns.TriggerInfo{Type: happydns.TriggerSchedule, PlanID: &planID},
		StartedAt: time.Now(),
		Status:    happydns.ExecutionDone,
	}
	if err := store.CreateExecution(exec); err != nil {
		t.Fatal(err)
	}
	share, err := cc.shareUC.ShareExecution(target, exec.Id, happydns.CheckShare{DomainName: "example.com."})
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	sharedRouter(cc).ServeHTTP(w, httptest.NewRequest("GET", "/api/shared/checks/"+share.Id.String(), nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}

	body := w.Body.String()
	for _, secret := range []string{uid.String(), did.String(), planID.String(), share.Id.String()} {
		if strings.Contains(body, secret) {
			t.Errorf("response discloses %q: %s", secret, body)
		}
	}

	var got happydns.SharedCheck
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.DomainName != "example.com." || got.Checker == nil || got.Checker.ID != checkerID {
		t.Errorf("unexpected response: %s", body)
	}
	if cc := w.Header().Get("Cache-Control"); !strings.Contains(cc, "no-store") {
		t.Errorf("Cache-Control = %q, want no-store", cc)
	}
}

func TestSharedCheck_UnknownOrMalformedIsNotFound(t *testing.T) {
	cc, store := newTestControllerWithStorage(nil)
	cc.SetShareUsecase(checkerUC.NewCheckShareUsecase(store, store))
	r := sharedRouter(cc)

	unknown := make(happydns.Identifier, happydns.CHECK_SHARE_ID_LEN)
	for _, id := range []string{unknown.String(), "not*base64", "AAAA"} {
		for _, path := range []string{"", "/results"} {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest("GET", "/api/shared/checks/"+id+path, nil))
			if w.Code != http.StatusNotFound {
				t.Errorf("%s%s: status = %d, want 404", id, path, w.Code)
			}
		}
	}
}
