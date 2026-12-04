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

package zone

import (
	"cmp"
	"slices"
	"testing"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/model"
)

// ttlService is a service at TTL ttl, with an A record at each of
// recordTTLs.
func ttlService(ttl uint32, recordTTLs ...uint32) *happydns.Service {
	body := &testMultiService{}
	for i, rrTTL := range recordTTLs {
		body.Records = append(body.Records, &dns.A{Hdr: dns.RR_Header{Name: "", Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: rrTTL}, A: []byte{192, 0, 2, byte(i + 1)}})
	}
	return &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{Id: makeIdentifier(1), Type: "svcs.testMultiService", Domain: "www", Ttl: ttl},
		Service:     body,
	}
}

// storedTTLs are the TTLs the records of svc store.
func storedTTLs(svc *happydns.Service) (ret []uint32) {
	for _, rr := range svc.Service.(*testMultiService).Records {
		ret = append(ret, rr.Hdr.Ttl)
	}
	return
}

// publishedTTLs are the TTLs the records of svc are published at.
func publishedTTLs(svc *happydns.Service, defaultTTL uint32) (ret []uint32) {
	for _, ttl := range storedTTLs(svc) {
		ret = append(ret, cmp.Or(ttl, svc.Ttl, defaultTTL))
	}
	return
}

// The TTL of a service the user gave is kept while records are still
// published at it; otherwise the TTL the analysis found stands. The TTL each
// record is published at never changes.
func TestTransferMetadata_TTL(t *testing.T) {
	for _, tc := range []struct {
		name       string
		defaultTTL uint32
		oldTTL     uint32
		newTTL     uint32
		records    []uint32
		wantTTL    uint32
		wantStored []uint32
	}{
		{"still published", 3600, 300, 300, []uint32{0, 0}, 300, []uint32{0, 0}},
		{"changed elsewhere", 3600, 300, 600, []uint32{0, 0}, 600, []uint32{0, 0}},
		{"partly changed", 3600, 300, 600, []uint32{300, 0}, 300, []uint32{0, 600}},
		{"back to the default", 3600, 300, 0, []uint32{0}, 0, []uint32{0}},
		{"at the default, on purpose", 3600, 3600, 0, []uint32{0, 0}, 3600, []uint32{0, 0}},
		{"followed the default", 3600, 0, 600, []uint32{0}, 600, []uint32{0}},
		// An edit does not know the default TTL: a record without TTL
		// follows the service.
		{"edit", 0, 300, 0, []uint32{300, 0}, 300, []uint32{0, 0}},
		{"edit leaving the TTL", 0, 300, 0, []uint32{600}, 0, []uint32{600}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			oldSvc := ttlService(tc.oldTTL)
			newSvc := ttlService(tc.newTTL, tc.records...)
			published := publishedTTLs(newSvc, tc.defaultTTL)

			transferMetadata(oldSvc, newSvc, "example.com.", tc.defaultTTL)

			if newSvc.Ttl != tc.wantTTL {
				t.Errorf("TTL of the service = %d, want %d", newSvc.Ttl, tc.wantTTL)
			}
			if got := storedTTLs(newSvc); !slices.Equal(got, tc.wantStored) {
				t.Errorf("TTLs of the records = %v, want %v", got, tc.wantStored)
			}
			if tc.defaultTTL != 0 {
				if got := publishedTTLs(newSvc, tc.defaultTTL); !slices.Equal(got, published) {
					t.Errorf("published TTLs = %v, want %v as before", got, published)
				}
			}
		})
	}
}
