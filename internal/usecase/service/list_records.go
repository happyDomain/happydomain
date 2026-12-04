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

package service

import (
	"fmt"
	"reflect"

	"git.happydns.org/happyDomain/internal/helpers"
	"git.happydns.org/happyDomain/model"
)

// ListRecords gives copies of the records of svc as published: their names
// made absolute from origin (left relative to the zone when origin is empty)
// and their TTL the one each is published at, defaultTTL being the default
// TTL of the zone.
func ListRecords(svc *happydns.Service, origin string, defaultTTL uint32) ([]happydns.Record, error) {
	records, err := svc.Service.GetRecords(svc.Domain, svc.PublishedTTL(0, defaultTTL), origin)
	if err != nil {
		return nil, fmt.Errorf("during %s generation: %w", reflect.TypeOf(svc.Service).Elem().Name(), err)
	}

	for i, record := range records {
		records[i] = helpers.RecordAbsolute(helpers.CopyRecord(record), origin, svc.Domain)

		records[i].Header().Ttl = svc.PublishedTTL(records[i].Header().Ttl, defaultTTL)
	}

	return records, nil
}
