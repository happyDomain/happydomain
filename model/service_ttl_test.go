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

// ttlBody stores A records with the given TTLs.
type ttlBody struct {
	Records []*dns.A
}

func (b *ttlBody) GetNbResources() int { return len(b.Records) }
func (b *ttlBody) GenComment() string  { return "" }
func (b *ttlBody) GetRecords(string, uint32, string) ([]happydns.Record, error) {
	rrs := make([]happydns.Record, len(b.Records))
	for i, rr := range b.Records {
		rrs[i] = rr
	}
	return rrs, nil
}

func ttlService(ttl uint32, recordTTLs ...uint32) (*happydns.Service, *ttlBody) {
	body := &ttlBody{}
	for _, t := range recordTTLs {
		body.Records = append(body.Records, &dns.A{Hdr: dns.RR_Header{Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: t}})
	}
	return &happydns.Service{Service: body, ServiceMeta: happydns.ServiceMeta{Ttl: ttl}}, body
}

func storedTTLs(body *ttlBody) (ret []uint32) {
	for _, rr := range body.Records {
		ret = append(ret, rr.Hdr.Ttl)
	}
	return
}

func publishedTTLs(svc *happydns.Service, body *ttlBody, defaultTTL uint32) (ret []uint32) {
	for _, rr := range body.Records {
		ret = append(ret, svc.PublishedTTL(rr.Hdr.Ttl, defaultTTL))
	}
	return
}

// SetTTL changes the TTL a service follows, every record staying published
// at the TTL it was: the records at the new TTL follow it, the others keep
// their own.
func TestServiceSetTTL(t *testing.T) {
	tests := []struct {
		name       string
		svcTTL     uint32
		records    []uint32
		defaultTTL uint32
		setTTL     uint32
		wantStored []uint32
	}{
		{
			name:       "from the default TTL to its own",
			svcTTL:     0,
			records:    []uint32{0, 300, 60},
			defaultTTL: 3600,
			setTTL:     300,
			wantStored: []uint32{3600, 0, 60},
		},
		{
			name:       "from its own TTL to the default one",
			svcTTL:     300,
			records:    []uint32{0, 3600, 60},
			defaultTTL: 3600,
			setTTL:     0,
			wantStored: []uint32{300, 0, 60},
		},
		{
			name:       "to the default TTL given explicitly",
			svcTTL:     300,
			records:    []uint32{0, 3600},
			defaultTTL: 3600,
			setTTL:     3600,
			wantStored: []uint32{300, 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, body := ttlService(tt.svcTTL, tt.records...)
			before := publishedTTLs(svc, body, tt.defaultTTL)

			svc.SetTTL(tt.setTTL, tt.defaultTTL)

			if svc.Ttl != tt.setTTL {
				t.Errorf("service TTL = %d; want %d", svc.Ttl, tt.setTTL)
			}
			if got := storedTTLs(body); !slices.Equal(got, tt.wantStored) {
				t.Errorf("stored TTLs = %v; want %v", got, tt.wantStored)
			}
			if got := publishedTTLs(svc, body, tt.defaultTTL); !slices.Equal(got, before) {
				t.Errorf("published TTLs = %v; want them unchanged, %v", got, before)
			}
		})
	}
}

// With no default TTL known (an edit), a record following the service keeps
// following it.
func TestServiceSetTTLUnknownDefault(t *testing.T) {
	svc, body := ttlService(0, 0, 60)

	svc.SetTTL(300, 0)

	if got, want := storedTTLs(body), []uint32{0, 60}; !slices.Equal(got, want) {
		t.Errorf("stored TTLs = %v; want %v", got, want)
	}
}
