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
	"fmt"

	"git.happydns.org/happyDomain/internal/helpers"
	intsvc "git.happydns.org/happyDomain/internal/serviceanalyzer"
	"git.happydns.org/happyDomain/internal/usecase/service"
	"git.happydns.org/happyDomain/model"
	svcs "git.happydns.org/happyDomain/services"
)

// DeleteRecordUsecase handles removing a single DNS record from an in-memory
// Zone, re-analysing the affected service to keep the zone consistent and
// promoting orphan records to proper services when possible.
type DeleteRecordUsecase struct {
	serviceListRecordsUC  *service.ListRecordsUsecase
	serviceSearchRecordUC *service.SearchRecordUsecase
}

// NewDeleteRecordUsecase constructs a DeleteRecordUsecase with the given
// service record-listing and record-search dependencies.
func NewDeleteRecordUsecase(serviceListRecordsUC *service.ListRecordsUsecase, serviceSearchRecordUC *service.SearchRecordUsecase) *DeleteRecordUsecase {
	return &DeleteRecordUsecase{
		serviceListRecordsUC:  serviceListRecordsUC,
		serviceSearchRecordUC: serviceSearchRecordUC,
	}
}

// withServiceTTL gives record, when it has no TTL, the TTL of svc: 0 when svc
// follows the default TTL of the zone.
func withServiceTTL(record happydns.Record, svc *happydns.Service) happydns.Record {
	if record.Header().Ttl == 0 {
		record.Header().Ttl = svc.Ttl
	}
	return record
}

func (uc *DeleteRecordUsecase) delete(zone *happydns.Zone, origin string, record happydns.Record, svc *happydns.Service, dn happydns.Subdomain) error {
	// Export service related records
	svc_rrs, err := uc.serviceListRecordsUC.List(svc, origin, 0)
	if err != nil {
		return err
	}

	record = helpers.RRAbsolute(helpers.CopyRecord(record), origin)

	// Drop given record
	rr_found := false
	for i, svc_rr := range svc_rrs {
		if service.SameRecord(svc_rr, record) {
			svc_rrs = append(svc_rrs[:i], svc_rrs[i+1:]...)
			rr_found = true
			break
		}
	}

	if !rr_found {
		return fmt.Errorf("unable to find record")
	}

	var newsvc map[happydns.Subdomain][]*happydns.Service

	if len(svc_rrs) > 0 {
		// Recreate the service
		newsvc, _, err = intsvc.AnalyzeZone(origin, svc_rrs)
		if err != nil {
			return err
		}

	}

	// Register in zone
	replaceService(zone, dn, svc, newsvc[dn], origin)

	return nil
}

// Delete locates the service that owns record in zone, removes the record from
// it, and re-analyses the remaining records to rebuild the service. If the
// owning service is an Orphan, remaining orphan records are re-analysed to
// promote any newly recognisable services.
func (uc *DeleteRecordUsecase) Delete(zone *happydns.Zone, origin string, record happydns.Record) error {
	dn, svc, err := uc.serviceSearchRecordUC.Search(zone, origin, record)
	if err != nil {
		return err
	}
	if svc == nil {
		return fmt.Errorf("unable to delete record: record not found")
	}

	err = uc.delete(zone, origin, record, svc, dn)
	if err != nil {
		return err
	}

	if isOrphan(svc) {
		err = uc.ReanalyzeOrphan(zone, origin, dn)
		if err != nil {
			return err
		}
	}

	return nil
}

// isOrphan tells whether svc is an Orphan, holding a record no service
// recognised.
func isOrphan(svc *happydns.Service) bool {
	_, ok := svc.Service.(*svcs.Orphan)
	return ok
}

// ReanalyzeOrphan re-analyses the records of all the Orphans of dn, and puts
// the services found in place of these Orphans, each on its own subdomain. An
// Orphan the analysis leaves an orphan is kept as it was.
func (uc *DeleteRecordUsecase) ReanalyzeOrphan(zone *happydns.Zone, origin string, dn happydns.Subdomain) error {
	var orphans, others []*happydns.Service
	var records []happydns.Record

	for _, svc := range zone.Services[dn] {
		if !isOrphan(svc) {
			others = append(others, svc)
			continue
		}

		svc_rrs, err := uc.serviceListRecordsUC.List(svc, origin, 0)
		if err != nil {
			return err
		}

		orphans = append(orphans, svc)
		records = append(records, svc_rrs...)
	}

	if len(records) == 0 {
		return nil
	}

	newsvcs, _, err := intsvc.AnalyzeZone(origin, records)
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
