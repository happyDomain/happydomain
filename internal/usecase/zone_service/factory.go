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

// Package zoneService implements the use cases for managing DNS services
// within a zone.  A "service" in happyDomain is a logical grouping of related
// DNS records under a subdomain.  The package provides:
//
//   - AddToZoneUsecase – validates and appends a new service to a zone.
//   - DeleteFromZoneUsecase – removes a service from a zone by ID.
//   - UpdateServiceUsecase – replaces a service in-place within a zone.
//   - ActionOnDomainUsecase – ensures mutations always target an editable
//     (non-committed) zone snapshot, creating a derivative zone when needed,
//     and saves the zone changed.
//
// Records are changed through the same guard, by the record use cases of the
// zone package.
//
// The Service facade exposes all of the above through a unified API consumed
// by the HTTP handler layer.
package zoneService

import (
	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	"git.happydns.org/happyDomain/model"
)

// Service is the facade that composes all zone-service use cases and exposes
// them through a unified API consumed by the HTTP handler layer.
type Service struct {
	ActionOnDomainUC *ActionOnDomainUsecase
	AddToZoneUC      *AddToZoneUsecase
	DeleteFromZoneUC *DeleteFromZoneUsecase
	UpdateServiceUC  *UpdateServiceUsecase

	records happydns.RecordEditor
}

// NewZoneServiceUsecases wires up and returns a fully initialized Service.
func NewZoneServiceUsecases(
	domainUpdater DomainUpdater,
	zoneCreator *zoneUC.CreateZoneUsecase,
	validateService *serviceUC.ValidateServiceUsecase,
	store serviceUC.ZoneUpdaterStorage,
	records happydns.RecordEditor,
) *Service {
	return &Service{
		ActionOnDomainUC: NewActionOnDomainUsecase(domainUpdater, zoneCreator, store),
		AddToZoneUC:      NewAddToZoneUsecase(validateService),
		DeleteFromZoneUC: NewDeleteFromZoneUsecase(),
		UpdateServiceUC:  NewUpdateServiceUsecase(validateService),
		records:          records,
	}
}

// ActionOnEditableZone delegates to ActionOnDomainUsecase.ActionOnEditableZone.
func (s *Service) ActionOnEditableZone(
	user *happydns.User,
	domain *happydns.Domain,
	zone *happydns.Zone,
	act func(zone *happydns.Zone) error,
) (*happydns.Zone, error) {
	return s.ActionOnDomainUC.ActionOnEditableZone(user, domain, zone, act)
}

// AddServiceToZone ensures the zone is editable then delegates to AddToZoneUsecase.AddService.
func (s *Service) AddServiceToZone(
	user *happydns.User,
	domain *happydns.Domain,
	zone *happydns.Zone,
	subdomain happydns.Subdomain,
	origin happydns.Origin,
	service *happydns.Service,
) (*happydns.Zone, error) {
	return s.ActionOnDomainUC.ActionOnEditableZone(user, domain, zone, func(z *happydns.Zone) error {
		return s.AddToZoneUC.AddService(z, subdomain, origin, service)
	})
}

// checkServiceExists answers a NotFoundError when the zone holds no service
// serviceID under subdomain, before any zone gets derived for the action.
func checkServiceExists(zone *happydns.Zone, subdomain happydns.Subdomain, serviceID happydns.Identifier) error {
	if _, svc := zone.FindSubdomainService(subdomain, serviceID); svc == nil {
		return happydns.NotFoundError{Msg: "Service not found"}
	}
	return nil
}

// RemoveServiceFromZone ensures the zone is editable then delegates to DeleteFromZoneUsecase.DeleteService.
func (s *Service) RemoveServiceFromZone(
	user *happydns.User,
	domain *happydns.Domain,
	zone *happydns.Zone,
	subdomain happydns.Subdomain,
	serviceID happydns.Identifier,
) (*happydns.Zone, error) {
	if err := checkServiceExists(zone, subdomain, serviceID); err != nil {
		return nil, err
	}

	return s.ActionOnDomainUC.ActionOnEditableZone(user, domain, zone, func(z *happydns.Zone) error {
		return s.DeleteFromZoneUC.DeleteService(z, subdomain, serviceID)
	})
}

// UpdateZoneService ensures the zone is editable then delegates to UpdateServiceUsecase.Update.
func (s *Service) UpdateZoneService(
	user *happydns.User,
	domain *happydns.Domain,
	zone *happydns.Zone,
	subdomain happydns.Subdomain,
	origin happydns.Origin,
	serviceID happydns.Identifier,
	service *happydns.Service,
) (*happydns.Zone, error) {
	if err := checkServiceExists(zone, subdomain, serviceID); err != nil {
		return nil, err
	}

	return s.ActionOnDomainUC.ActionOnEditableZone(user, domain, zone, func(z *happydns.Zone) error {
		return s.UpdateServiceUC.Update(z, subdomain, origin, serviceID, service)
	})
}

// AddRecordsToZone ensures the zone is editable then adds records to it.
func (s *Service) AddRecordsToZone(
	user *happydns.User,
	domain *happydns.Domain,
	zone *happydns.Zone,
	records []happydns.Record,
) (*happydns.Zone, error) {
	return s.changeRecords(user, domain, zone, records, s.records.AddRecord)
}

// DeleteRecordsFromZone ensures the zone is editable then deletes records from it.
func (s *Service) DeleteRecordsFromZone(
	user *happydns.User,
	domain *happydns.Domain,
	zone *happydns.Zone,
	records []happydns.Record,
) (*happydns.Zone, error) {
	return s.changeRecords(user, domain, zone, records, s.records.DeleteRecord)
}

// UpdateZoneRecord ensures the zone is editable then replaces oldRecord with newRecord.
func (s *Service) UpdateZoneRecord(
	user *happydns.User,
	domain *happydns.Domain,
	zone *happydns.Zone,
	oldRecord, newRecord happydns.Record,
) (*happydns.Zone, error) {
	return s.ActionOnDomainUC.ActionOnEditableZone(user, domain, zone, func(z *happydns.Zone) error {
		return s.records.UpdateRecord(z, domain.DomainName, oldRecord, newRecord)
	})
}

// changeRecords ensures the zone is editable then applies change to each
// record.
func (s *Service) changeRecords(
	user *happydns.User,
	domain *happydns.Domain,
	zone *happydns.Zone,
	records []happydns.Record,
	change func(*happydns.Zone, string, happydns.Record) error,
) (*happydns.Zone, error) {
	return s.ActionOnDomainUC.ActionOnEditableZone(user, domain, zone, func(z *happydns.Zone) error {
		for _, rr := range records {
			if err := change(z, domain.DomainName, rr); err != nil {
				return err
			}
		}
		return nil
	})
}
