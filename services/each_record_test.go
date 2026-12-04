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
	"testing"

	"git.happydns.org/happyDomain/model"
)

// EachRecord reaches every record GetRecords gives, so that a TTL changed by
// Service.SetTTL is the one each service publishes.
func TestEachRecordReachesTheRecordsGiven(t *testing.T) {
	const origin = "example.com."

	ttls := func(svc *happydns.Service) (ret []uint32) {
		rrs, err := svc.Service.GetRecords(svc.Domain, svc.Ttl, origin)
		if err != nil {
			t.Fatalf("GetRecords of %s: %v", svc.Type, err)
		}
		for _, rr := range rrs {
			ret = append(ret, rr.Header().Ttl)
		}
		return
	}

	for _, svc := range analyzeAllServices(t, origin) {
		before := ttls(svc)
		happydns.EachRecord(svc.Service, func(rr happydns.Record) { rr.Header().Ttl += 42 })
		after := ttls(svc)

		if len(after) != len(before) {
			t.Errorf("%s on %q: %d records after, %d before", svc.Type, svc.Domain, len(after), len(before))
			continue
		}
		for i := range before {
			if after[i] != before[i]+42 {
				t.Errorf("%s on %q: TTL of record %d = %d, want %d", svc.Type, svc.Domain, i, after[i], before[i]+42)
			}
		}
	}
}
