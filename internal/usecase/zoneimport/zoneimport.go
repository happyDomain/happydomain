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

// Package zoneimport applies the templates to the zones of the domains,
// merging their services with those of the zone or overwriting them.
package zoneimport

import (
	"time"

	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	"git.happydns.org/happyDomain/model"
)

// TemplateGetter finds a template the user can read.
type TemplateGetter interface {
	GetZoneTemplate(user *happydns.User, id happydns.Identifier) (*happydns.ZoneTemplate, error)
}

// EditableZoneActor runs an action on an editable zone of a domain, deriving
// one first when the zone given is already published.
type EditableZoneActor interface {
	ActionOnEditableZone(user *happydns.User, domain *happydns.Domain, zone *happydns.Zone, act func(*happydns.Zone) error) (*happydns.Zone, error)
}

// ZoneUpdater saves a zone.
type ZoneUpdater interface {
	UpdateZone(zone *happydns.Zone) error
}

// Service applies the templates to the zones of the domains.
type Service struct {
	validator serviceUC.Validator
	templates TemplateGetter
	zones     EditableZoneActor
	zoneStore ZoneUpdater

	// restrictionsOf is replaced by the tests, to try restrictions no
	// service declares.
	restrictionsOf func(svctype string) happydns.ServiceRestrictions
	nowFn          func() time.Time
}

var _ happydns.ZoneImportUsecase = (*Service)(nil)

// NewService builds the import service.
func NewService(validator serviceUC.Validator, templates TemplateGetter, zones EditableZoneActor, zoneStore ZoneUpdater) *Service {
	return &Service{
		validator:      validator,
		templates:      templates,
		zones:          zones,
		zoneStore:      zoneStore,
		restrictionsOf: registeredRestrictions,
		nowFn:          time.Now,
	}
}
