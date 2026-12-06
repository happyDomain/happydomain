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
	"github.com/miekg/dns"
)

// ZoneOrigin is implemented by the service bodies holding the origin of a
// zone, the records of its apex it cannot do without: its SOA, when the
// provider gives one, and its NS.
type ZoneOrigin interface {
	ServiceBody

	// OriginRecords gives the SOA of the zone, nil when it has none, and
	// its NS records.
	OriginRecords() (*dns.SOA, []*dns.NS)
}

// IsOrigin tells whether s, under subdomain, is the origin of its zone.
func IsOrigin(subdomain Subdomain, s *Service) bool {
	if subdomain.Normalize() != "" {
		return false
	}
	_, ok := s.Service.(ZoneOrigin)
	return ok
}

// WithoutOrigin gives services but for the origin of their zone. The origin
// belongs to the domain and its provider: a template made from a zone or a
// zone file leaves it out, and so does a zone applied to another domain.
func WithoutOrigin(services map[Subdomain][]*Service) map[Subdomain][]*Service {
	ret := map[Subdomain][]*Service{}
	for subdomain, svcs := range services {
		for _, s := range svcs {
			if !IsOrigin(subdomain, s) {
				ret[subdomain] = append(ret[subdomain], s)
			}
		}
	}
	return ret
}
