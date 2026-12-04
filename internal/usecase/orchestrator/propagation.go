// This file is part of the happyDomain (R) project.
// Copyright (c) 2020-2025 happyDomain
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

package orchestrator

import (
	"time"

	"github.com/miekg/dns"

	svc "git.happydns.org/happyDomain/internal/serviceanalyzer"
	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	"git.happydns.org/happyDomain/model"
)

// SetPropagationTimes stamps each changed or added service of newServices
// with the time resolvers stop serving the old records. Resolvers cache a
// name and type whole, so it waits for the longest TTL of the old services
// of that name and type, or the SOA negative cache TTL when there was none.
func SetPropagationTimes(
	newServices map[happydns.Subdomain][]*happydns.Service,
	providerRecords []happydns.Record,
	origin string,
	defaultTTL uint32,
	publishTime time.Time,
) {
	// Find SOA minimum TTL for negative cache duration (used for additions).
	negativeCacheTTL := defaultTTL
	for _, rr := range providerRecords {
		if rr.Header().Rrtype == dns.TypeSOA {
			if soa, ok := rr.(*dns.SOA); ok {
				negativeCacheTTL = soa.Minttl
			}
			break
		}
	}

	// Analyze provider records into old services for comparison.
	oldServices, oldDefaultTTL, err := svc.AnalyzeZone(origin, providerRecords)
	if err != nil {
		return
	}
	// Resolvers keep each record for its own TTL: a service is cached for
	// the longest TTL of its records.
	ttlOf := func(s *happydns.Service) (ttl uint32) {
		ttl = s.PublishedTTL(0, oldDefaultTTL)
		records, err := serviceUC.ListRecords(s, "", oldDefaultTTL)
		if err != nil {
			return
		}
		for _, rr := range records {
			ttl = max(ttl, rr.Header().Ttl)
		}
		return
	}

	// The longest TTL of the old services by subdomain and type.
	cachedTTL := map[happydns.Subdomain]map[string]uint32{}
	for dn, svcs := range oldServices {
		cachedTTL[dn] = map[string]uint32{}
		for _, s := range svcs {
			svcType := svc.CanonicalServiceType(s.Type)
			cachedTTL[dn][svcType] = max(cachedTTL[dn][svcType], ttlOf(s))
		}
	}

	matches := zoneUC.MatchServices(oldServices, newServices, origin)
	for dn, svcs := range newServices {
		for _, newSvc := range svcs {
			if matches[newSvc].Same {
				// Unchanged: don't touch PropagatedAt.
				continue
			}
			ttl, cached := cachedTTL[dn][svc.CanonicalServiceType(newSvc.Type)]
			if !cached {
				// Added: use SOA negative cache TTL.
				ttl = negativeCacheTTL
			}
			propagatedAt := publishTime.Add(time.Duration(ttl) * time.Second)
			newSvc.PropagatedAt = &propagatedAt
		}
	}
}
