// This file is part of the happyDomain (R) project.
// Copyright (c) 2020-2025 happyDomain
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

package happydns_test

import (
	"testing"
	"time"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/model"
)

type mockServiceBody struct {
	nbResources int
	comment     string
}

func (m *mockServiceBody) GetNbResources() int {
	return m.nbResources
}

func (m *mockServiceBody) GenComment() string {
	return m.comment
}

func createTestZone() *happydns.Zone {
	authorID := happydns.Identifier{0x01, 0x02, 0x03}

	service1 := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Type:   "test.Service1",
			Id:     happydns.Identifier{0x10, 0x11, 0x12},
			Domain: "example.com",
		},
		Service: &mockServiceBody{nbResources: 1, comment: "service1"},
	}

	service2 := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Type:   "test.Service2",
			Id:     happydns.Identifier{0x20, 0x21, 0x22},
			Domain: "sub.example.com",
		},
		Service: &mockServiceBody{nbResources: 2, comment: "service2"},
	}

	service3 := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Type:   "test.Service3",
			Id:     happydns.Identifier{0x30, 0x31, 0x32},
			Domain: "example.com",
		},
		Service: &mockServiceBody{nbResources: 1, comment: "service3"},
	}

	return &happydns.Zone{
		ZoneMeta: happydns.ZoneMeta{
			Id:         happydns.Identifier{0xaa, 0xbb, 0xcc},
			IdAuthor:   authorID,
			DefaultTTL: 3600,
		},
		Services: map[happydns.Subdomain][]*happydns.Service{
			"":    {service1, service3},
			"sub": {service2},
		},
	}
}

func TestZoneDerivateNew(t *testing.T) {
	originalZone := createTestZone()
	originalZone.Partial = true
	originalTime := originalZone.LastModified

	time.Sleep(10 * time.Millisecond)

	newZone := originalZone.DerivateNew()

	if newZone == nil {
		t.Fatal("DerivateNew() returned nil")
	}

	if !newZone.ParentZone.Equals(originalZone.Id) {
		t.Errorf("DerivateNew().ParentZone = %v; want %v", newZone.ParentZone, originalZone.Id)
	}

	if !newZone.IdAuthor.Equals(originalZone.IdAuthor) {
		t.Errorf("DerivateNew().IdAuthor = %v; want %v", newZone.IdAuthor, originalZone.IdAuthor)
	}

	if newZone.DefaultTTL != originalZone.DefaultTTL {
		t.Errorf("DerivateNew().DefaultTTL = %d; want %d", newZone.DefaultTTL, originalZone.DefaultTTL)
	}

	// An edit leaves the zone as partial as it was discovered.
	if !newZone.Partial {
		t.Error("DerivateNew() of a partial zone is not partial")
	}

	if newZone.LastModified.Before(originalTime) || newZone.LastModified.Equal(originalTime) {
		t.Errorf("DerivateNew().LastModified should be after original, got %v (original: %v)", newZone.LastModified, originalTime)
	}

	if newZone.Services == nil {
		t.Fatal("DerivateNew().Services should not be nil")
	}

	if len(newZone.Services) != len(originalZone.Services) {
		t.Errorf("DerivateNew() services count = %d; want %d", len(newZone.Services), len(originalZone.Services))
	}

	for subdomain, services := range originalZone.Services {
		newServices, ok := newZone.Services[subdomain]
		if !ok {
			t.Errorf("DerivateNew() missing subdomain %q", subdomain)
			continue
		}

		if len(newServices) != len(services) {
			t.Errorf("DerivateNew() subdomain %q has %d services; want %d", subdomain, len(newServices), len(services))
		}

		for i, svc := range services {
			if !newServices[i].Id.Equals(svc.Id) {
				t.Errorf("DerivateNew() subdomain %q service %d id mismatch", subdomain, i)
			}
		}
	}

	if !newZone.Id.IsEmpty() {
		t.Error("DerivateNew().Id should be empty")
	}

	// Changing the lists of the new zone leaves those of the original.
	first := originalZone.Services[""][0]
	newZone.Services[""][0] = nil
	if originalZone.Services[""][0] != first {
		t.Error("DerivateNew() shares its lists of services with the original")
	}
}

func TestZoneIsDraft(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		name string
		meta happydns.ZoneMeta
		want bool
	}{
		{"draft", happydns.ZoneMeta{}, true},
		{"committed", happydns.ZoneMeta{CommitDate: &now}, false},
		{"published", happydns.ZoneMeta{Published: &now}, false},
	} {
		if got := (&happydns.Zone{ZoneMeta: tc.meta}).IsDraft(); got != tc.want {
			t.Errorf("%s: IsDraft() = %v; want %v", tc.name, got, tc.want)
		}
	}
}

func TestZoneFindService(t *testing.T) {
	zone := createTestZone()

	tests := []struct {
		name              string
		serviceId         happydns.Identifier
		expectedSubdomain happydns.Subdomain
		expectFound       bool
	}{
		{
			name:              "find service in root",
			serviceId:         happydns.Identifier{0x10, 0x11, 0x12},
			expectedSubdomain: "",
			expectFound:       true,
		},
		{
			name:              "find service in subdomain",
			serviceId:         happydns.Identifier{0x20, 0x21, 0x22},
			expectedSubdomain: "sub",
			expectFound:       true,
		},
		{
			name:              "find second service in root",
			serviceId:         happydns.Identifier{0x30, 0x31, 0x32},
			expectedSubdomain: "",
			expectFound:       true,
		},
		{
			name:        "service not found",
			serviceId:   happydns.Identifier{0xff, 0xff, 0xff},
			expectFound: false,
		},
		{
			name:        "empty service id",
			serviceId:   happydns.Identifier{},
			expectFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			subdomain, service := zone.FindService(tt.serviceId)

			if tt.expectFound {
				if service == nil {
					t.Fatalf("FindService() expected to find service but got nil")
				}
				if subdomain != tt.expectedSubdomain {
					t.Errorf("FindService() subdomain = %q; want %q", subdomain, tt.expectedSubdomain)
				}
				if !service.Id.Equals(tt.serviceId) {
					t.Errorf("FindService() service.Id = %v; want %v", service.Id, tt.serviceId)
				}
			} else {
				if service != nil {
					t.Errorf("FindService() expected nil but found service: %v", service)
				}
			}
		})
	}
}

func TestZoneFindSubdomainService(t *testing.T) {
	zone := createTestZone()

	tests := []struct {
		name          string
		subdomain     happydns.Subdomain
		serviceId     happydns.Identifier
		expectedIndex int
		expectFound   bool
	}{
		{
			name:          "find first service in root",
			subdomain:     "",
			serviceId:     happydns.Identifier{0x10, 0x11, 0x12},
			expectedIndex: 0,
			expectFound:   true,
		},
		{
			name:          "find second service in root",
			subdomain:     "",
			serviceId:     happydns.Identifier{0x30, 0x31, 0x32},
			expectedIndex: 1,
			expectFound:   true,
		},
		{
			name:          "find service in subdomain",
			subdomain:     "sub",
			serviceId:     happydns.Identifier{0x20, 0x21, 0x22},
			expectedIndex: 0,
			expectFound:   true,
		},
		{
			name:          "@ alias for root subdomain",
			subdomain:     "@",
			serviceId:     happydns.Identifier{0x10, 0x11, 0x12},
			expectedIndex: 0,
			expectFound:   true,
		},
		{
			name:        "service not in subdomain",
			subdomain:   "sub",
			serviceId:   happydns.Identifier{0x10, 0x11, 0x12},
			expectFound: false,
		},
		{
			name:        "nonexistent subdomain",
			subdomain:   "nonexistent",
			serviceId:   happydns.Identifier{0x10, 0x11, 0x12},
			expectFound: false,
		},
		{
			name:        "nonexistent service",
			subdomain:   "",
			serviceId:   happydns.Identifier{0xff, 0xff, 0xff},
			expectFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			index, service := zone.FindSubdomainService(tt.subdomain, tt.serviceId)

			if tt.expectFound {
				if service == nil {
					t.Fatalf("FindSubdomainService() expected to find service but got nil")
				}
				if index != tt.expectedIndex {
					t.Errorf("FindSubdomainService() index = %d; want %d", index, tt.expectedIndex)
				}
				if !service.Id.Equals(tt.serviceId) {
					t.Errorf("FindSubdomainService() service.Id = %v; want %v", service.Id, tt.serviceId)
				}
			} else {
				if service != nil {
					t.Errorf("FindSubdomainService() expected nil but found service: %v", service)
				}
				if index != -1 {
					t.Errorf("FindSubdomainService() index = %d; want -1", index)
				}
			}
		})
	}
}

func TestZoneEraseService(t *testing.T) {
	zone := createTestZone()
	serviceId := happydns.Identifier{0x20, 0x21, 0x22}

	subdomain := happydns.Subdomain("sub")
	originalCount := len(zone.Services[subdomain])

	err := zone.EraseService(subdomain, serviceId, nil)
	if err != nil {
		t.Fatalf("EraseService() error = %v", err)
	}

	if _, ok := zone.Services[subdomain]; ok {
		t.Error("EraseService() should have removed the subdomain when last service was deleted")
	}

	if originalCount != 1 {
		t.Errorf("Test assumption failed: expected 1 service in subdomain, got %d", originalCount)
	}
}

func TestZoneEraseServiceNotFound(t *testing.T) {
	zone := createTestZone()
	serviceId := happydns.Identifier{0xff, 0xff, 0xff}

	err := zone.EraseService("", serviceId, nil)
	if err == nil {
		t.Error("EraseService() expected error for non-existent service")
	}
}

func TestZoneEraseServiceAtRoot(t *testing.T) {
	zone := createTestZone()
	serviceId := happydns.Identifier{0x10, 0x11, 0x12}

	newService := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{Type: "test.NewService", Id: serviceId},
		Service:     &mockServiceBody{nbResources: 5},
	}

	if err := zone.EraseService("@", serviceId, newService); err != nil {
		t.Fatalf("EraseService(\"@\") error = %v", err)
	}
	if _, service := zone.FindSubdomainService("", serviceId); service == nil || service.Type != "test.NewService" {
		t.Errorf("EraseService(\"@\") did not replace the root service: %v", service)
	}
	if _, ok := zone.Services["@"]; ok {
		t.Error(`EraseService("@") created a "@" subdomain`)
	}

	if err := zone.EraseServiceWithoutMeta("@", serviceId, &mockServiceBody{nbResources: 7}); err != nil {
		t.Fatalf("EraseServiceWithoutMeta(\"@\") error = %v", err)
	}

	if err := zone.EraseService("@", serviceId, nil); err != nil {
		t.Fatalf("EraseService(\"@\", nil) error = %v", err)
	}
	if _, service := zone.FindSubdomainService("", serviceId); service != nil {
		t.Error(`EraseService("@", nil) did not remove the root service`)
	}
}

func TestZoneEraseServiceWithReplacement(t *testing.T) {
	zone := createTestZone()
	serviceId := happydns.Identifier{0x10, 0x11, 0x12}

	newService := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Type:   "test.NewService",
			Id:     serviceId,
			Domain: "example.com",
		},
		Service: &mockServiceBody{nbResources: 5, comment: "new service"},
	}

	err := zone.EraseService("", serviceId, newService)
	if err != nil {
		t.Fatalf("EraseService() error = %v", err)
	}

	_, service := zone.FindSubdomainService("", serviceId)
	if service == nil {
		t.Fatal("EraseService() should have replaced the service, not deleted it")
	}

	if service.Type != "test.NewService" {
		t.Errorf("EraseService() service.Type = %q; want %q", service.Type, "test.NewService")
	}

	if service.Service.GetNbResources() != 5 {
		t.Errorf("EraseService() service.GetNbResources() = %d; want 5", service.Service.GetNbResources())
	}

	if service.Service.GenComment() != "new service" {
		t.Errorf("EraseService() service.GenComment() = %q; want %q", service.Service.GenComment(), "new service")
	}
}

func TestZoneEraseServiceMultipleServices(t *testing.T) {
	zone := createTestZone()
	serviceId := happydns.Identifier{0x10, 0x11, 0x12}

	originalCount := len(zone.Services[""])

	err := zone.EraseService("", serviceId, nil)
	if err != nil {
		t.Fatalf("EraseService() error = %v", err)
	}

	if len(zone.Services[""]) != originalCount-1 {
		t.Errorf("EraseService() service count = %d; want %d", len(zone.Services[""]), originalCount-1)
	}

	_, service := zone.FindSubdomainService("", serviceId)
	if service != nil {
		t.Error("EraseService() service should have been deleted")
	}
}

func TestZoneEraseServiceWithoutMeta(t *testing.T) {
	zone := createTestZone()
	serviceId := happydns.Identifier{0x10, 0x11, 0x12}

	newServiceBody := &mockServiceBody{nbResources: 7, comment: "updated service"}

	err := zone.EraseServiceWithoutMeta("", serviceId, newServiceBody)
	if err != nil {
		t.Fatalf("EraseServiceWithoutMeta() error = %v", err)
	}

	_, service := zone.FindSubdomainService("", serviceId)
	if service == nil {
		t.Fatal("EraseServiceWithoutMeta() service should exist")
	}

	if !service.Id.Equals(serviceId) {
		t.Error("EraseServiceWithoutMeta() should preserve service ID")
	}

	if service.Service.GetNbResources() != 7 {
		t.Errorf("EraseServiceWithoutMeta() service.GetNbResources() = %d; want 7", service.Service.GetNbResources())
	}

	if service.Service.GenComment() != "updated service" {
		t.Errorf("EraseServiceWithoutMeta() service.GenComment() = %q; want %q", service.Service.GenComment(), "updated service")
	}
}

// mockOriginBody stands for the origin of a zone.
type mockOriginBody struct {
	mockServiceBody
}

func (m *mockOriginBody) OriginRecords() (*dns.SOA, []*dns.NS) {
	return nil, nil
}

func TestZoneEraseServiceOriginProtection(t *testing.T) {
	zone := createTestZone()

	originService := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Type:   "abstract.Origin",
			Id:     happydns.Identifier{0x99, 0x99, 0x99},
			Domain: "",
		},
		Service: &mockOriginBody{mockServiceBody{nbResources: 1, comment: "origin"}},
	}

	zone.Services[""] = []*happydns.Service{originService}

	err := zone.EraseService("", originService.Id, nil)
	if err == nil {
		t.Error("EraseService() should return error when trying to delete Origin service")
	}

	_, service := zone.FindSubdomainService("", originService.Id)
	if service == nil {
		t.Error("Origin service should not have been deleted")
	}
}

// RemoveService removes the origin too, which EraseService refuses, and
// takes "@" for the apex.
func TestZoneRemoveService(t *testing.T) {
	zone := createTestZone()

	originService := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{
			Type: "abstract.Origin",
			Id:   happydns.Identifier{0x99, 0x99, 0x99},
		},
		Service: &mockOriginBody{mockServiceBody{nbResources: 1, comment: "origin"}},
	}
	zone.Services[""] = []*happydns.Service{originService}

	if err := zone.RemoveService("@", originService.Id); err != nil {
		t.Fatalf("RemoveService(origin) error = %v", err)
	}
	if _, ok := zone.Services[""]; ok {
		t.Error("RemoveService() should have removed the apex once empty")
	}

	if err := zone.RemoveService("sub", happydns.Identifier{0xff, 0xff, 0xff}); err == nil {
		t.Error("RemoveService() expected error for non-existent service")
	}
}

// EraseService takes "@" for the apex, as FindSubdomainService does.
func TestZoneEraseServiceAtApex(t *testing.T) {
	zone := createTestZone()

	service := &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{Type: "svcs.TXT", Id: happydns.Identifier{0x98}},
		Service:     &mockServiceBody{nbResources: 1, comment: "txt"},
	}
	zone.Services[""] = append(zone.Services[""], service)
	before := len(zone.Services[""])

	if err := zone.EraseService("@", service.Id, nil); err != nil {
		t.Fatalf("EraseService(@) error = %v", err)
	}
	if got := len(zone.Services[""]); got != before-1 {
		t.Errorf("apex has %d services after EraseService(@), want %d", got, before-1)
	}
}

func TestParseZoneExportFormat(t *testing.T) {
	for name, want := range map[string]happydns.ZoneExportFormat{
		"":         happydns.ZoneExportAbsolute,
		"absolute": happydns.ZoneExportAbsolute,
		"relative": happydns.ZoneExportRelative,
		"bind":     happydns.ZoneExportBind,
	} {
		if got, err := happydns.ParseZoneExportFormat(name); err != nil || got != want {
			t.Errorf("ParseZoneExportFormat(%q) = %q, %v; want %q", name, got, err, want)
		}
	}

	for _, name := range []string{"bogus", "BIND", "json"} {
		if _, err := happydns.ParseZoneExportFormat(name); err == nil {
			t.Errorf("ParseZoneExportFormat(%q) should fail", name)
		}
	}
}
