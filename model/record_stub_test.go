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

package happydns

import (
	"net"
	"testing"

	"github.com/miekg/dns"
)

func TestIsStubRecord(t *testing.T) {
	for what, tc := range map[string]struct {
		rr   Record
		stub bool
	}{
		"empty TXT":              {&TXT{}, true},
		"named TXT without text": {&TXT{Hdr: dns.RR_Header{Name: "_mta-sts", Rrtype: dns.TypeTXT}}, true},
		"TXT at the subdomain":   {&TXT{Txt: "v=spf1 -all"}, false},
		"A without address":      {&dns.A{Hdr: dns.RR_Header{Rrtype: dns.TypeA, Ttl: 300}}, true},
		"A at the subdomain":     {&dns.A{A: net.IPv4(192, 0, 2, 1)}, false},
		"CNAME without target":   {&dns.CNAME{Hdr: dns.RR_Header{Name: "autoconfig"}}, true},
		"SRV with only a port":   {&dns.SRV{Port: 993}, false},
		"nil record":             {(*dns.A)(nil), false},
	} {
		if got := IsStubRecord(tc.rr); got != tc.stub {
			t.Errorf("%s: IsStubRecord = %v; want %v", what, got, tc.stub)
		}
	}
}

type stubBody struct {
	Filled   *TXT                  `json:",omitempty"`
	Stub     *TXT                  `json:"stub,omitempty"`
	Required *TXT                  `json:"txt"`
	Any      Record                `json:",omitempty"`
	List     []*dns.A              `json:",omitempty"`
	Records  map[string]*dns.CNAME `json:",omitempty"`
	Nested   *struct {
		Stub *dns.AAAA `json:",omitempty"`
	}
	Hidden *TXT `json:"-"`
}

func (*stubBody) GetNbResources() int { return 0 }
func (*stubBody) GenComment() string  { return "" }

func TestDropStubRecords(t *testing.T) {
	filled := &TXT{Txt: "hello"}
	a := &dns.A{A: net.IPv4(192, 0, 2, 1)}
	cname := &dns.CNAME{Target: "example.com."}
	body := &stubBody{
		Filled:   filled,
		Stub:     &TXT{Hdr: dns.RR_Header{Name: "_bimi"}},
		Required: &TXT{},
		Any:      &dns.A{},
		List:     []*dns.A{{}, a, {}},
		Records:  map[string]*dns.CNAME{"stub": {}, "kept": cname},
		Nested: &struct {
			Stub *dns.AAAA `json:",omitempty"`
		}{Stub: &dns.AAAA{}},
		Hidden: &TXT{},
	}

	DropStubRecords(body)

	if body.Filled != filled {
		t.Errorf("Filled = %v; want it kept", body.Filled)
	}
	if body.Stub != nil {
		t.Errorf("Stub = %v; want nil", body.Stub)
	}
	if body.Required == nil {
		t.Errorf("Required dropped; a record not tagged omitempty is required")
	}
	if body.Any != nil {
		t.Errorf("Any = %v; want nil", body.Any)
	}
	if len(body.List) != 1 || body.List[0] != a {
		t.Errorf("List = %v; want only %v", body.List, a)
	}
	if len(body.Records) != 1 || body.Records["kept"] != cname {
		t.Errorf("Records = %v; want only kept", body.Records)
	}
	if body.Nested.Stub != nil {
		t.Errorf("Nested.Stub = %v; want nil", body.Nested.Stub)
	}
	if body.Hidden == nil {
		t.Errorf("Hidden dropped; a field encoding/json skips is not the body's")
	}
}

func TestDropStubRecordsSlice(t *testing.T) {
	a := &dns.A{A: net.IPv4(192, 0, 2, 1)}
	b := &dns.A{A: net.IPv4(192, 0, 2, 2)}

	body := &stubBody{List: []*dns.A{a, {}, b, {}}}
	DropStubRecords(body)
	if len(body.List) != 2 || body.List[0] != a || body.List[1] != b {
		t.Errorf("List = %v; want [%v %v]", body.List, a, b)
	}

	list := []*dns.A{a, b}
	body = &stubBody{List: list}
	DropStubRecords(body)
	if len(body.List) != 2 || &body.List[0] != &list[0] {
		t.Errorf("List = %v; want the same slice, left as is", body.List)
	}
}
