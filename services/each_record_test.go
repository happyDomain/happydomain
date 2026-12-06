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

package svcs_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	intsvc "git.happydns.org/happyDomain/internal/serviceanalyzer"
	"git.happydns.org/happyDomain/internal/usecase"
	"git.happydns.org/happyDomain/internal/usecase/service"
	"git.happydns.org/happyDomain/model"
)

// eachRecord collects the records EachRecord gives.
func eachRecord(body happydns.ServiceBody) (ret []happydns.Record) {
	happydns.EachRecord(body, func(rr happydns.Record) { ret = append(ret, rr) })
	return
}

// checkStoredIsPublished fails when ServiceRecords does not give exactly the
// records body stores, whatever their order.
func checkStoredIsPublished(t *testing.T, what string, body happydns.ServiceBody) {
	t.Helper()

	published := happydns.ServiceRecords(body)
	stored := eachRecord(body)
	if len(published) != len(stored) || slices.ContainsFunc(published, func(rr happydns.Record) bool { return !slices.Contains(stored, rr) }) {
		t.Errorf("%s: ServiceRecords gives %v, the body stores %v", what, published, stored)
	}
}

// Analyzed services store exactly the records they publish.
func TestAnalyzedServicesStoreWhatTheyPublish(t *testing.T) {
	for _, svc := range analyzeAllServices(t, "example.com.") {
		checkStoredIsPublished(t, svc.Type+" on "+svc.Domain, svc.Service)
	}
}

// optionalStubs gives the stubs body stores in its fields tagged omitempty,
// the optional records.
func optionalStubs(body happydns.ServiceBody) (ret []happydns.Record) {
	v := reflect.ValueOf(body).Elem()
	for i := 0; i < v.NumField(); i++ {
		if !happydns.IsOmitEmpty(v.Type().Field(i)) {
			continue
		}
		happydns.EachRecord(v.Field(i).Interface(), func(rr happydns.Record) {
			if happydns.IsStubRecord(rr) {
				ret = append(ret, rr)
			}
		})
	}
	return
}

// initializedServices gives each service type as InitializeService hands it
// to the editor of a new service.
func initializedServices(t *testing.T) map[string]any {
	t.Helper()

	specs := usecase.NewServiceSpecsUsecase()
	ret := map[string]any{}
	for name, svc := range *intsvc.ListServices() {
		body, err := specs.InitializeService(reflect.TypeOf(svc.Creator()).Elem())
		if err != nil {
			t.Fatalf("%s: InitializeService: %v", name, err)
		}
		ret[name] = body
	}
	return ret
}

// A new service is given no stub for its optional records: the editor adds
// them when they are filled in.
func TestInitializedServicesHaveNoOptionalStub(t *testing.T) {
	for name, body := range initializedServices(t) {
		if stubs := optionalStubs(body.(happydns.ServiceBody)); len(stubs) > 0 {
			t.Errorf("%s: InitializeService gives the stubs %v", name, stubs)
		}
	}
}

// A new service is given its required records, the ones its fields not tagged
// omitempty hold by pointer, for the editor to fill in.
func TestInitializedServicesHaveTheirRequiredRecords(t *testing.T) {
	recordType := reflect.TypeFor[happydns.Record]()
	for name, body := range initializedServices(t) {
		v := reflect.ValueOf(body).Elem()
		for i := 0; i < v.NumField(); i++ {
			sf := v.Type().Field(i)
			if !sf.IsExported() || sf.Type.Kind() != reflect.Pointer || !sf.Type.Implements(recordType) || happydns.IsOmitEmpty(sf) {
				continue
			}
			if v.Field(i).IsNil() {
				t.Errorf("%s: InitializeService leaves the required record %s nil", name, sf.Name)
			}
		}
	}
}

// A service as the editor sends it back with optional records it allocated
// and left unfilled stores none of them.
func TestSubmittedServicesStoreNoStub(t *testing.T) {
	for name, body := range initializedServices(t) {
		v := reflect.ValueOf(body).Elem()
		for i := 0; i < v.NumField(); i++ {
			sf := v.Type().Field(i)
			if sf.Type.Kind() == reflect.Pointer && happydns.IsOmitEmpty(sf) && v.Field(i).IsNil() {
				// What the editor allocates: a record with its header only.
				v.Field(i).Set(reflect.New(sf.Type.Elem()))
			}
		}
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("%s: Marshal: %v", name, err)
		}

		submitted, err := service.ParseSubmittedService(&happydns.ServiceMessage{
			ServiceMeta: happydns.ServiceMeta{Type: name},
			Service:     raw,
		})
		if err != nil {
			t.Fatalf("%s: ParseSubmittedService %s: %v", name, raw, err)
		}

		if stubs := optionalStubs(submitted.Service); len(stubs) > 0 {
			t.Errorf("%s: the stubs %v are still stored", name, stubs)
		}
	}
}
