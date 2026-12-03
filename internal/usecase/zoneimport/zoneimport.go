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

// Package zoneimport imports services into the zone of a domain, from a
// template, the zone of another domain or a zone file, merging them with
// those of the zone or overwriting them.
package zoneimport

import (
	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	"git.happydns.org/happyDomain/model"
)

// ZoneStorage stores zones.
type ZoneStorage interface {
	CreateZone(zone *happydns.Zone) error
	UpdateZone(zone *happydns.Zone) error
}

// ZoneGetter loads a zone.
type ZoneGetter interface {
	Get(zoneID happydns.Identifier) (*happydns.Zone, error)
}

// DomainLogAppender appends an entry to the logs of a domain.
type DomainLogAppender interface {
	AppendDomainLog(domain *happydns.Domain, entry *happydns.DomainLog) error
}

// Service imports services into the zones of the domains, as new revisions
// of them, never changing the zone being edited: a draft is committed
// first, so that what it held stays in the history.
type Service struct {
	validator  serviceUC.Validator
	domains    zoneUC.DomainUpdater
	zoneStore  ZoneStorage
	zoneGetter ZoneGetter
	logs       DomainLogAppender

	// restrictionsOf is replaced by the tests, to try restrictions no
	// service declares.
	restrictionsOf func(svctype string) happydns.ServiceRestrictions
}

var _ happydns.ZoneImportUsecase = (*Service)(nil)

// NewService builds the import service.
func NewService(validator serviceUC.Validator, domains zoneUC.DomainUpdater, zoneStore ZoneStorage, zoneGetter ZoneGetter, logs DomainLogAppender) *Service {
	return &Service{
		validator:      validator,
		domains:        domains,
		zoneStore:      zoneStore,
		zoneGetter:     zoneGetter,
		logs:           logs,
		restrictionsOf: registeredRestrictions,
	}
}
