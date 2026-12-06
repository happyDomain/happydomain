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
	"fmt"
	"slices"

	intsvc "git.happydns.org/happyDomain/internal/serviceanalyzer"
	"git.happydns.org/happyDomain/internal/usecase/service"
	"git.happydns.org/happyDomain/model"
)

// reanalyze gives the services the records of svc make once edit changed
// them. edit is given the records of svc as published under origin, their
// names absolute; none is analysed when it leaves no record.
func reanalyze(lister *service.ListRecordsUsecase, svc *happydns.Service, origin string, edit func([]happydns.Record) ([]happydns.Record, error)) (map[happydns.Subdomain][]*happydns.Service, error) {
	rrs, err := lister.List(svc, origin, 0)
	if err != nil {
		return nil, err
	}

	rrs, err = edit(rrs)
	if err != nil {
		return nil, err
	}
	if len(rrs) == 0 {
		return nil, nil
	}

	newsvcs, _, err := intsvc.AnalyzeZone(origin, rrs)
	return newsvcs, err
}

// findRecord gives the index of record among rrs, both absolute, whatever
// their TTL.
func findRecord(rrs []happydns.Record, record happydns.Record) (int, error) {
	i := slices.IndexFunc(rrs, func(rr happydns.Record) bool {
		return service.SameRecord(rr, record)
	})
	if i < 0 {
		return -1, fmt.Errorf("unable to find record")
	}
	return i, nil
}

// replaceEdited puts newsvcs, the services an edited svc became, in place of
// svc among the services of dn (see replaceService). An edited Orphan may
// complete the other Orphans of dn into a service: they are re-analysed.
func replaceEdited(lister *service.ListRecordsUsecase, zone *happydns.Zone, origin string, dn happydns.Subdomain, svc *happydns.Service, newsvcs []*happydns.Service) error {
	replaceService(zone, dn, svc, newsvcs, origin)

	if isOrphan(svc) {
		return reanalyzeOrphans(lister, zone, origin, dn)
	}
	return nil
}

// replaceService puts newsvcs in place of svc among the services of dn, after
// giving them the metadata of svc. A single new service takes them whatever
// its type: it holds the records of svc, a type change (e.g. an origin losing
// its SOA) does not make it another service. Among several, the one holding
// most records of svc takes them.
func replaceService(zone *happydns.Zone, dn happydns.Subdomain, svc *happydns.Service, newsvcs []*happydns.Service, origin string) {
	switch len(newsvcs) {
	case 0:
	case 1:
		transferMetadata(svc, newsvcs[0], origin, 0)
	default:
		if heir := largestPart(svc, newsvcs, origin); heir != nil {
			transferMetadata(svc, heir, origin, 0)
		}
	}

	for i, s := range zone.Services[dn] {
		if s.Id.Equals(svc.Id) {
			zone.Services[dn] = append(zone.Services[dn][:i], append(newsvcs, zone.Services[dn][i+1:]...)...)
			break
		}
	}
}

// largestPart gives, among newsvcs, the first one holding the most records of
// svc, or else sharing the most of its owner names (see kinship), nil when
// none shares any.
func largestPart(svc *happydns.Service, newsvcs []*happydns.Service, origin string) (heir *happydns.Service) {
	oldParts, ok := serviceRData(svc, origin)
	if !ok {
		return nil
	}

	var best kinship
	for _, newSvc := range newsvcs {
		parts, _ := serviceRData(newSvc, origin)
		if shared := kinshipOf(oldParts, parts); shared.compare(best) > 0 {
			heir, best = newSvc, shared
		}
	}
	return heir
}
