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

	"git.happydns.org/happyDomain/internal/helpers"
	"git.happydns.org/happyDomain/internal/usecase/service"
	"git.happydns.org/happyDomain/model"
)

// UpdateRecordUsecase handles replacing a single DNS record of an in-memory
// Zone by another one, keeping the service that owns it in place.
type UpdateRecordUsecase struct {
	addRecordUC           *AddRecordUsecase
	deleteRecordUC        *DeleteRecordUsecase
	serviceListRecordsUC  *service.ListRecordsUsecase
	serviceSearchRecordUC *service.SearchRecordUsecase
}

// NewUpdateRecordUsecase constructs an UpdateRecordUsecase. The add and
// delete use cases are used when the record moves to another subdomain.
func NewUpdateRecordUsecase(addRecordUC *AddRecordUsecase, deleteRecordUC *DeleteRecordUsecase, serviceListRecordsUC *service.ListRecordsUsecase, serviceSearchRecordUC *service.SearchRecordUsecase) *UpdateRecordUsecase {
	return &UpdateRecordUsecase{
		addRecordUC:           addRecordUC,
		deleteRecordUC:        deleteRecordUC,
		serviceListRecordsUC:  serviceListRecordsUC,
		serviceSearchRecordUC: serviceSearchRecordUC,
	}
}

// Update replaces oldRecord by newRecord in zone. The records of the service
// owning oldRecord are re-analysed with newRecord in its place, so that the
// service keeps its position and its metadata, even when its type changes
// (e.g. abstract.Origin). When newRecord lands on another subdomain, it is
// removed from its service and added among the services of its new name.
func (uc *UpdateRecordUsecase) Update(zone *happydns.Zone, origin string, oldRecord, newRecord happydns.Record) error {
	dn, svc, err := uc.serviceSearchRecordUC.Search(zone, origin, oldRecord)
	if err != nil {
		return err
	}
	if svc == nil {
		return fmt.Errorf("unable to update record: record not found")
	}

	oldAbs := helpers.RRAbsolute(helpers.CopyRecord(oldRecord), origin)
	newAbs := withServiceTTL(helpers.CopyRecord(newRecord), svc)
	newAbs.Header().Name = helpers.DomainFQDN(newAbs.Header().Name, origin)

	newsvcs, err := reanalyze(uc.serviceListRecordsUC, svc, origin, func(rrs []happydns.Record) ([]happydns.Record, error) {
		i, err := findRecord(rrs, oldAbs)
		if err != nil {
			return nil, err
		}
		rrs[i] = newAbs
		return rrs, nil
	})
	if err != nil {
		return err
	}

	for newdn := range newsvcs {
		if newdn != dn {
			// The record moves to another subdomain
			if err := uc.deleteRecordUC.Delete(zone, origin, oldRecord); err != nil {
				return err
			}
			return uc.addRecordUC.Add(zone, origin, newAbs)
		}
	}

	return replaceEdited(uc.serviceListRecordsUC, zone, origin, dn, svc, newsvcs[dn])
}

// withServiceTTL gives record, when it has no TTL, the TTL of svc: 0 when svc
// follows the default TTL of the zone.
func withServiceTTL(record happydns.Record, svc *happydns.Service) happydns.Record {
	if record.Header().Ttl == 0 {
		record.Header().Ttl = svc.Ttl
	}
	return record
}
