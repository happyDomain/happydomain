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

package abstract_test

import (
	"testing"

	"github.com/miekg/dns"

	happydns "git.happydns.org/happyDomain/model"
	"git.happydns.org/happyDomain/services/abstract"
)

// The origin of a zone cannot be removed from it, with or without its SOA.
func TestOriginIsMandatory(t *testing.T) {
	ns := []*dns.NS{{Hdr: dns.RR_Header{Rrtype: dns.TypeNS, Class: dns.ClassINET}, Ns: "ns1.example.net."}}
	for name, body := range map[string]happydns.ServiceBody{
		"abstract.Origin":       &abstract.Origin{SOA: &dns.SOA{Hdr: dns.RR_Header{Rrtype: dns.TypeSOA, Class: dns.ClassINET}, Ns: "ns1.example.net.", Mbox: "hostmaster.example.com."}, NameServers: ns},
		"abstract.NSOnlyOrigin": &abstract.NSOnlyOrigin{NameServers: ns},
	} {
		id := happydns.Identifier{1}
		zone := &happydns.Zone{Services: map[happydns.Subdomain][]*happydns.Service{
			"": {{ServiceMeta: happydns.ServiceMeta{Id: id, Type: name}, Service: body}},
		}}

		if err := zone.EraseService("", id, nil); err == nil {
			t.Errorf("EraseService() of the %s of the zone = nil error; want it refused", name)
		}
		if len(zone.Services[""]) != 1 {
			t.Errorf("the %s of the zone was removed", name)
		}
	}
}
