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

package zone

import (
	"slices"

	"git.happydns.org/happyDomain/internal/helpers"
	intsvc "git.happydns.org/happyDomain/internal/serviceanalyzer"
	"git.happydns.org/happyDomain/internal/usecase/service"
	"git.happydns.org/happyDomain/model"
	svcs "git.happydns.org/happyDomain/services"
)

// DeleteRecordUsecase handles removing DNS records from an in-memory
// Zone, re-analysing the affected services to keep the zone consistent and
// promoting orphan records to proper services when possible.
type DeleteRecordUsecase struct {
	serviceSearchRecordUC *service.SearchRecordUsecase
}

// NewDeleteRecordUsecase constructs a DeleteRecordUsecase with the given
// record-search dependency.
func NewDeleteRecordUsecase(serviceSearchRecordUC *service.SearchRecordUsecase) *DeleteRecordUsecase {
	return &DeleteRecordUsecase{
		serviceSearchRecordUC: serviceSearchRecordUC,
	}
}

// Delete removes records from zone, one after the other, stopping at the
// first error.
func (uc *DeleteRecordUsecase) Delete(zone *happydns.Zone, origin string, records ...happydns.Record) error {
	for _, record := range records {
		if err := uc.deleteOne(zone, origin, record); err != nil {
			return err
		}
	}
	return nil
}

// deleteOne locates the service that owns record in zone, removes the record from
// it, and re-analyses the remaining records to rebuild the service. If the
// owning service is an Orphan, remaining orphan records are re-analysed to
// promote any newly recognisable services.
func (uc *DeleteRecordUsecase) deleteOne(zone *happydns.Zone, origin string, record happydns.Record) error {
	dn, svc := uc.serviceSearchRecordUC.Search(zone, origin, record)
	if svc == nil {
		return happydns.NotFoundError{Msg: "Unable to delete the record: it is not in the zone."}
	}

	record = helpers.RRAbsolute(helpers.CopyRecord(record), origin)
	newsvcs, err := reanalyze(svc, origin, func(rrs []happydns.Record) ([]happydns.Record, error) {
		i, err := findRecord(rrs, record)
		if err != nil {
			return nil, err
		}
		return slices.Delete(rrs, i, i+1), nil
	})
	if err != nil {
		return err
	}

	return replaceEdited(zone, origin, dn, svc, newsvcs[dn])
}

// isOrphan tells whether svc is an Orphan, holding a record no service
// recognised.
func isOrphan(svc *happydns.Service) bool {
	_, ok := svc.Service.(*svcs.Orphan)
	return ok
}

// reanalyzeOrphans re-analyses the records of all the Orphans of dn, and puts
// the services found in place of these Orphans, each on its own subdomain. An
// Orphan the analysis leaves an orphan is kept as it was.
func reanalyzeOrphans(zone *happydns.Zone, origin string, dn happydns.Subdomain) error {
	var orphans, others []*happydns.Service
	var records []happydns.Record

	for _, svc := range zone.Services[dn] {
		if !isOrphan(svc) {
			others = append(others, svc)
			continue
		}

		svc_rrs := service.ListRecords(svc, origin, 0)

		orphans = append(orphans, svc)
		records = append(records, svc_rrs...)
	}

	if len(records) == 0 {
		return nil
	}

	newsvcs, err := intsvc.AnalyzeRecords(origin, records)
	if err != nil {
		return err
	}

	// The analysis covers every record of the orphans: its services replace
	// them all.
	zone.Services[dn] = others
	for newdn, nsvcs := range newsvcs {
		for _, nsvc := range nsvcs {
			if isOrphan(nsvc) {
				if orphan := sameOrphan(orphans, nsvc); orphan != nil {
					nsvc = orphan
				}
			}

			zone.Services[newdn] = append(zone.Services[newdn], nsvc)
		}
	}

	return nil
}

// sameOrphan gives, among orphans, the one holding the record of orphan, nil
// when none does.
func sameOrphan(orphans []*happydns.Service, orphan *happydns.Service) *happydns.Service {
	record := orphan.Service.(*svcs.Orphan).Record
	for _, svc := range orphans {
		if service.SameRecord(svc.Service.(*svcs.Orphan).Record, record) {
			return svc
		}
	}

	return nil
}
