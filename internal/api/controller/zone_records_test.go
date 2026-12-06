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
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	zoneServiceUC "git.happydns.org/happyDomain/internal/usecase/zone_service"
	"git.happydns.org/happyDomain/model"
)

// sendRecords runs handler on body, sent as JSON, for the zone of example.com.
func sendRecords(t *testing.T, handler gin.HandlerFunc, body any) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)

	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(raw))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set("domain", &happydns.Domain{DomainName: "example.com."})
	c.Set("zone", &happydns.Zone{Services: map[happydns.Subdomain][]*happydns.Service{}})
	handler(c)
	return w
}

// noEdit fails every edit: a record wrongly accepted is answered with an
// error instead of a panic on a missing dependency.
type noEdit struct{}

func (noEdit) AddRecords(*happydns.Zone, string, ...happydns.Record) error {
	return errors.New("the zone must not be edited")
}

func (noEdit) DeleteRecords(*happydns.Zone, string, ...happydns.Record) error {
	return errors.New("the zone must not be edited")
}

func (noEdit) UpdateRecord(*happydns.Zone, string, happydns.Record, happydns.Record) error {
	return errors.New("the zone must not be edited")
}

// A record of another domain, even one ending as the domain does, is
// refused before the zone is touched: made relative, it would name a
// subdomain. A text holding no record is a mistake of the user.
func TestZoneRecordsRefuseRecordsOutsideTheDomain(t *testing.T) {
	zc := &ZoneController{zoneServiceService: zoneServiceUC.NewZoneServiceUsecases(nil, nil, nil, nil, noEdit{})}
	for _, record := range []string{
		"www.badexample.com. 3600 IN A 192.0.2.1",
		"badexample.com. 3600 IN A 192.0.2.1",
		"www.example.org. 3600 IN A 192.0.2.1",
		"",
		"; nothing",
	} {
		if w := sendRecords(t, zc.AddRecords, []string{record}); w.Code != http.StatusBadRequest {
			t.Errorf("add %q: status %d (%s), want 400", record, w.Code, w.Body.String())
		}
		if w := sendRecords(t, zc.DeleteRecords, []string{record}); w.Code != http.StatusBadRequest {
			t.Errorf("delete %q: status %d (%s), want 400", record, w.Code, w.Body.String())
		}
		form := happydns.UpdateRecordForm{OldRR: "www.example.com. 3600 IN A 192.0.2.2", NewRR: record}
		if w := sendRecords(t, zc.UpdateRecord, form); w.Code != http.StatusBadRequest {
			t.Errorf("update to %q: status %d (%s), want 400", record, w.Code, w.Body.String())
		}
	}
}

// A text holding no record is answered 400, not 500.
func TestParseRecordsRefusesNoRecord(t *testing.T) {
	rc := &RecordController{}
	for _, text := range []string{"", "; nothing"} {
		if w := sendRecords(t, rc.ParseRecords, text); w.Code != http.StatusBadRequest {
			t.Errorf("parse %q: status %d (%s), want 400", text, w.Code, w.Body.String())
		}
	}
}
