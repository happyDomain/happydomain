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

package happydns_test

import (
	"slices"
	"testing"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/model"
)

type visitedEmbedded struct {
	Embedded *dns.A
}

// visitedBody stores records in every shape a service body uses.
type visitedBody struct {
	visitedEmbedded
	Ptr       *dns.A
	Nil       *dns.A
	Slice     []*dns.TXT
	Map       map[string]*dns.CNAME
	Interface happydns.Record
	Nested    *struct{ Deep []*dns.MX }
	hidden    *dns.A
	Skipped   *dns.A `json:"-"`
}

func a(ttl uint32) *dns.A { return &dns.A{Hdr: dns.RR_Header{Rrtype: dns.TypeA, Ttl: ttl}} }

func newVisitedBody() *visitedBody {
	return &visitedBody{
		visitedEmbedded: visitedEmbedded{Embedded: a(1)},
		Ptr:             a(2),
		Slice:           []*dns.TXT{{Hdr: dns.RR_Header{Ttl: 3}}, {Hdr: dns.RR_Header{Ttl: 4}}},
		Map:             map[string]*dns.CNAME{"x": {Hdr: dns.RR_Header{Ttl: 5}}},
		Interface:       a(6),
		Nested:          &struct{ Deep []*dns.MX }{Deep: []*dns.MX{{Hdr: dns.RR_Header{Ttl: 7}}}},
		hidden:          a(8),
		Skipped:         a(9),
	}
}

// EachRecord reaches the records stored through pointers, interfaces,
// exported and embedded fields, slices and maps, but not unexported fields
// nor the ones encoding/json skips.
func TestEachRecord(t *testing.T) {
	var got []uint32
	happydns.EachRecord(newVisitedBody(), func(rr happydns.Record) {
		got = append(got, rr.Header().Ttl)
	})
	slices.Sort(got)

	if want := []uint32{1, 2, 3, 4, 5, 6, 7}; !slices.Equal(got, want) {
		t.Errorf("visited TTLs = %v; want %v", got, want)
	}
}

// valueBody stores its records by value, in a field and in a slice.
type valueBody struct {
	Field dns.A
	Slice []dns.TXT
}

// EachRecord gives the records a body stores by value, themselves: changing
// them changes the body.
func TestEachRecordByValue(t *testing.T) {
	body := &valueBody{Field: *a(1), Slice: []dns.TXT{{Hdr: dns.RR_Header{Ttl: 2}}}}

	happydns.EachRecord(body, func(rr happydns.Record) { rr.Header().Ttl += 10 })

	if body.Field.Hdr.Ttl != 11 || body.Slice[0].Hdr.Ttl != 12 {
		t.Errorf("TTLs = %d, %d; want 11, 12", body.Field.Hdr.Ttl, body.Slice[0].Hdr.Ttl)
	}
}

// EachRecord gives the records of a map in an order its keys fix.
func TestEachRecordMapInOrder(t *testing.T) {
	body := &struct{ Map map[string]*dns.A }{Map: map[string]*dns.A{}}
	for i, key := range []string{"e", "b", "d", "a", "c", "f", "h", "g"} {
		body.Map[key] = a(uint32(i))
	}

	for run := 0; run < 20; run++ {
		var got []uint32
		happydns.EachRecord(body, func(rr happydns.Record) { got = append(got, rr.Header().Ttl) })
		if want := []uint32{3, 1, 4, 2, 0, 5, 7, 6}; !slices.Equal(got, want) {
			t.Fatalf("visited TTLs = %v; want %v, the order of the keys", got, want)
		}
	}
}
