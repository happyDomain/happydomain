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

package zoneimport

import (
	"github.com/miekg/dns"

	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	"git.happydns.org/happyDomain/model"
	"git.happydns.org/happyDomain/services/abstract"
)

// completeOrigin gives add, an origin applied to a zone, the parts of
// existing, the origin of the zone, it lacks: a lone NS keeps the SOA of the
// zone, a lone SOA its NS. The serial of the SOA applied, which tells nothing
// about the zone, is always the one of the zone. The parts taken are copied,
// existing may be shared with the published zone.
func completeOrigin(existing, add *happydns.Service) {
	soa, ns := originParts(add.Service)
	zoneSOA, zoneNS := originParts(existing.Service)
	if soa == nil && zoneSOA != nil {
		soa = dns.Copy(zoneSOA).(*dns.SOA)
	} else if soa != nil && zoneSOA != nil {
		soa.Serial = zoneSOA.Serial
	}
	if len(ns) == 0 {
		for _, rr := range zoneNS {
			ns = append(ns, dns.Copy(rr).(*dns.NS))
		}
	}

	if soa == nil {
		add.Type, add.Service = "abstract.NSOnlyOrigin", &abstract.NSOnlyOrigin{NameServers: ns}
	} else {
		add.Type, add.Service = "abstract.Origin", &abstract.Origin{SOA: soa, NameServers: ns}
	}
}

func originParts(body happydns.ServiceBody) (*dns.SOA, []*dns.NS) {
	switch o := body.(type) {
	case *abstract.Origin:
		return o.SOA, o.NameServers
	case *abstract.NSOnlyOrigin:
		return nil, o.NameServers
	}
	return nil, nil
}

// origin is the origin of a zone, with the name it is under: "" or "@".
type origin struct {
	subdomain happydns.Subdomain
	service   *happydns.Service
}

// splitOrigin separates the origin of services, nil when they have none,
// from the other services. A zone has a single origin: any other is left
// out.
func splitOrigin(services map[happydns.Subdomain][]*happydns.Service) (*origin, map[happydns.Subdomain][]*happydns.Service) {
	var o *origin
	others := map[happydns.Subdomain][]*happydns.Service{}
	for subdomain, svcs := range services {
		for _, s := range svcs {
			if !serviceUC.IsOrigin(subdomain, s) {
				others[subdomain] = append(others[subdomain], s)
			} else if o == nil {
				o = &origin{subdomain: subdomain, service: s}
			}
		}
	}
	return o, others
}

// keepOrigin is the origin of a zone once services are applied to it: the
// one applied, completed by the one of the zone (see completeOrigin), or
// else the one of the zone. The one of the zone stays when the one applied
// gives the same records.
func (im *importer) keepOrigin(zone, add *origin) *origin {
	switch {
	case add == nil:
		return zone
	case zone == nil:
		return add
	}
	completeOrigin(zone.service, add.service)
	if im.sameAs([]*happydns.Service{zone.service}, zone.subdomain, add.service) >= 0 {
		return zone
	}
	return add
}
