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

package service_test

import (
	"strings"
	"testing"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/serviceanalyzer"
	"git.happydns.org/happyDomain/internal/usecase/service"
	"git.happydns.org/happyDomain/model"
	_ "git.happydns.org/happyDomain/services"
	_ "git.happydns.org/happyDomain/services/abstract"
)

// recordBody is a service giving one record, as stored.
type recordBody struct {
	rr happydns.Record
}

func (b *recordBody) GetNbResources() int { return 1 }
func (b *recordBody) GenComment() string  { return "" }
func (b *recordBody) GetRecords(domain string, ttl uint32, origin string) ([]happydns.Record, error) {
	return []happydns.Record{b.rr}, nil
}

func deployedTTL(t *testing.T, recordTTL, serviceTTL, zoneTTL uint32) uint32 {
	t.Helper()
	rr, err := dns.NewRR("www.example.com. 0 IN A 192.0.2.1")
	if err != nil {
		t.Fatal(err)
	}
	rr.Header().Ttl = recordTTL
	svc := &happydns.Service{Service: &recordBody{rr}, ServiceMeta: happydns.ServiceMeta{Domain: "www", Ttl: serviceTTL}}
	records, err := service.NewListRecordsUsecase().List(svc, "example.com.", zoneTTL)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	return records[0].Header().Ttl
}

// A record is deployed with its own TTL, else the one of its service, else
// the default one of its zone.
func TestListRecordsTTLPrecedence(t *testing.T) {
	for _, tc := range []struct {
		record, service, zone, want uint32
	}{
		{60, 300, 3600, 60},
		{0, 300, 3600, 300},
		{0, 0, 3600, 3600},
	} {
		if got := deployedTTL(t, tc.record, tc.service, tc.zone); got != tc.want {
			t.Errorf("record %d, service %d, zone %d: deployed at %d, want %d", tc.record, tc.service, tc.zone, got, tc.want)
		}
	}
}

// After an analysis, changing the default TTL of the zone changes the TTL
// of the records that were at the default one, and only of them.
func TestListRecordsFollowANewDefaultTTL(t *testing.T) {
	zp := dns.NewZoneParser(strings.NewReader("$TTL 3600\nwww IN A 192.0.2.1\nmail IN A 192.0.2.2\nfast 300 IN A 192.0.2.3\n"), "example.com.", "")
	var rrs []happydns.Record
	for rr, ok := zp.Next(); ok; rr, ok = zp.Next() {
		rrs = append(rrs, rr)
	}
	svcs, _, err := serviceanalyzer.AnalyzeZone("example.com.", rrs)
	if err != nil {
		t.Fatalf("AnalyzeZone: %v", err)
	}

	uc := service.NewListRecordsUsecase()
	for subdomain, want := range map[happydns.Subdomain]uint32{"www": 600, "mail": 600, "fast": 300} {
		records, err := uc.List(svcs[subdomain][0], "example.com.", 600)
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		for _, rr := range records {
			if rr.Header().Ttl != want {
				t.Errorf("%s deployed at %d, want %d", subdomain, rr.Header().Ttl, want)
			}
		}
	}
}
