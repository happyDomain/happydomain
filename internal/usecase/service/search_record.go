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
	"strings"

	"git.happydns.org/happyDomain/internal/helpers"
	"git.happydns.org/happyDomain/model"
)

// SearchRecordUsecase locates the Service and subdomain that own a given DNS
// record within a Zone.
type SearchRecordUsecase struct {
	serviceListRecordsUC *ListRecordsUsecase
}

// NewSearchRecordUsecase returns a SearchRecordUsecase backed by the provided
// ListRecordsUsecase.
func NewSearchRecordUsecase(serviceListRecordsUC *ListRecordsUsecase) *SearchRecordUsecase {
	return &SearchRecordUsecase{
		serviceListRecordsUC: serviceListRecordsUC,
	}
}

// ExistsInService reports whether record, relative to origin, is produced by
// svc.  Two records are considered equal when their name, type, class, and
// RDATA all match.
func (uc *SearchRecordUsecase) ExistsInService(svc *happydns.Service, origin string, record happydns.Record) (bool, error) {
	records, err := uc.serviceListRecordsUC.List(svc, origin, 0)
	if err != nil {
		return false, err
	}

	if origin != "" {
		record = helpers.RRAbsolute(helpers.CopyRecord(record), origin)
	}

	for _, rr := range records {
		if SameRecord(record, rr) {
			return true, nil
		}
	}

	return false, nil
}

// SameRecord reports whether a and b are the same record: same name, type,
// class, and RDATA, whatever their TTL.
func SameRecord(a, b happydns.Record) bool {
	return a.Header().Name == b.Header().Name &&
		a.Header().Rrtype == b.Header().Rrtype &&
		a.Header().Class == b.Header().Class &&
		strings.TrimPrefix(a.String(), a.Header().String()) == strings.TrimPrefix(b.String(), b.Header().String())
}

// Search scans every subdomain in zone and returns the first subdomain and
// Service that produce record.  Returns an empty subdomain and nil service
// when no match is found.
func (uc *SearchRecordUsecase) Search(zone *happydns.Zone, origin string, record happydns.Record) (happydns.Subdomain, *happydns.Service, error) {
	for dn, _ := range zone.Services {
		svc, err := uc.SearchInSubdomain(zone, origin, dn, record)
		if err != nil || svc != nil {
			return dn, svc, err
		}
	}

	return "", nil, nil
}

// SearchInSubdomain looks for record among the services attached to subdomain
// in zone.  Returns nil when subdomain does not exist or no service matches.
func (uc *SearchRecordUsecase) SearchInSubdomain(zone *happydns.Zone, origin string, subdomain happydns.Subdomain, record happydns.Record) (*happydns.Service, error) {
	services, ok := zone.Services[subdomain]
	if !ok {
		return nil, nil
	}

	for _, svc := range services {
		exists, err := uc.ExistsInService(svc, origin, record)
		if err != nil || exists {
			return svc, err
		}
	}

	return nil, nil
}
