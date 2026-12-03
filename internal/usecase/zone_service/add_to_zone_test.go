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

package zoneService_test

import (
	"testing"

	"github.com/miekg/dns"

	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	zoneServiceUC "git.happydns.org/happyDomain/internal/usecase/zone_service"
	"git.happydns.org/happyDomain/model"
	svcs "git.happydns.org/happyDomain/services"
)

func txtService(txt string) *happydns.Service {
	return &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{Type: "svcs.TXT"},
		Service: &svcs.TXT{Record: &happydns.TXT{
			Hdr: dns.RR_Header{Name: "www", Rrtype: dns.TypeTXT, Class: dns.ClassINET},
			Txt: txt,
		}},
	}
}

// A service of the zone keeps its id when its records change: a service
// added afterwards, giving its former records, must not take that id.
func TestAddServiceNeverSharesAnId(t *testing.T) {
	uc := zoneServiceUC.NewAddToZoneUsecase(serviceUC.NewValidateServiceUsecase())
	zone := &happydns.Zone{Services: map[happydns.Subdomain][]*happydns.Service{}}

	if err := uc.AddService(zone, "www", "example.com.", txtService("v=1")); err != nil {
		t.Fatal(err)
	}
	zone.Services["www"][0].Service = txtService("v=2").Service

	if err := uc.AddService(zone, "www", "example.com.", txtService("v=1")); err != nil {
		t.Fatal(err)
	}
	if a, b := zone.Services["www"][0].Id, zone.Services["www"][1].Id; a.Equals(b) {
		t.Errorf("the two services share the id %s", a)
	}
}
