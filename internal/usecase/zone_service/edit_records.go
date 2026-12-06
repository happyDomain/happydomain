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

package zoneService

import (
	"git.happydns.org/happyDomain/internal/helpers"
	"git.happydns.org/happyDomain/model"
)

// EditRecordsUsecase edits the records of a zone, given as text relative to
// its domain. ActionOnEditableZone saves the zone changed.
type EditRecordsUsecase struct {
	records happydns.RecordEditor
}

// NewEditRecordsUsecase creates an EditRecordsUsecase.
func NewEditRecordsUsecase(records happydns.RecordEditor) *EditRecordsUsecase {
	return &EditRecordsUsecase{
		records: records,
	}
}

// ParseRecord reads a record given as text, relative to the domain, and
// refuses one out of it.
func (uc *EditRecordsUsecase) ParseRecord(domain *happydns.Domain, record string) (happydns.Record, error) {
	return helpers.ReadRecord(record, domain.DomainName, withinDomain(domain))
}

// ParseRecords reads all the records given, refusing an empty list.
func (uc *EditRecordsUsecase) ParseRecords(domain *happydns.Domain, records []string) ([]happydns.Record, error) {
	if len(records) == 0 {
		return nil, happydns.ValidationError{Msg: "No record given."}
	}

	return helpers.ReadRecords(records, domain.DomainName, withinDomain(domain))
}

// withinDomain names the domain in the errors of a record out of it.
func withinDomain(domain *happydns.Domain) string {
	return "the domain " + domain.DomainName
}

// Add adds the records to zone.
func (uc *EditRecordsUsecase) Add(domain *happydns.Domain, zone *happydns.Zone, rrs []happydns.Record) error {
	return uc.records.AddRecords(zone, domain.DomainName, rrs...)
}

// Delete removes the records from zone.
func (uc *EditRecordsUsecase) Delete(domain *happydns.Domain, zone *happydns.Zone, rrs []happydns.Record) error {
	return uc.records.DeleteRecords(zone, domain.DomainName, rrs...)
}

// Update replaces oldRR by newRR in zone.
func (uc *EditRecordsUsecase) Update(domain *happydns.Domain, zone *happydns.Zone, oldRR, newRR happydns.Record) error {
	return uc.records.UpdateRecord(zone, domain.DomainName, oldRR, newRR)
}
