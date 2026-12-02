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

package zoneService

import (
	"fmt"
	"time"

	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	"git.happydns.org/happyDomain/model"
)

// DomainUpdater is an interface for updating domains.
type DomainUpdater interface {
	Update(domainID happydns.Identifier, user *happydns.User, updateFn func(*happydns.Domain)) error
}

// ActionOnDomainUsecase ensures that any mutation is performed against an
// editable (non-committed, non-published) zone, and saves it.  When the
// target zone has already been committed or published, the action runs on a
// new zone derived from it, a leaf branching off it in the history, so that
// the historical record is never altered.
type ActionOnDomainUsecase struct {
	domainUpdater DomainUpdater
	zoneCreator   *zoneUC.CreateZoneUsecase
	zoneUpdater   serviceUC.ZoneUpdaterStorage
}

// NewActionOnDomainUsecase creates an ActionOnDomainUsecase with the given
// domain updater, zone creator and zone updater dependencies.
func NewActionOnDomainUsecase(domainUpdater DomainUpdater, zoneCreator *zoneUC.CreateZoneUsecase, zoneUpdater serviceUC.ZoneUpdaterStorage) *ActionOnDomainUsecase {
	return &ActionOnDomainUsecase{
		domainUpdater: domainUpdater,
		zoneCreator:   zoneCreator,
		zoneUpdater:   zoneUpdater,
	}
}

// ActionOnEditableZone executes act against an editable zone, then saves
// that zone.  If zone is already committed or published, act runs on a new
// derivative zone instead, which is stored and prepended to the domain's
// history only once act succeeded.  The zone that was actually mutated is
// returned together with any error.
func (uc *ActionOnDomainUsecase) ActionOnEditableZone(
	user *happydns.User,
	domain *happydns.Domain,
	zone *happydns.Zone,
	act func(zone *happydns.Zone) error,
) (*happydns.Zone, error) {
	if zone.CommitDate == nil && zone.Published == nil {
		if err := act(zone); err != nil {
			return nil, err
		}
		zone.LastModified = time.Now()

		if err := uc.zoneUpdater.UpdateZone(zone); err != nil {
			return nil, happydns.InternalError{
				Err:         fmt.Errorf("unable to UpdateZone in ActionOnEditableZone: %w", err),
				UserMessage: "Sorry, we are currently unable to update your zone. Please retry later.",
			}
		}

		return zone, nil
	}

	newZone := zone.DerivateNew()

	if err := act(newZone); err != nil {
		return nil, err
	}
	newZone.LastModified = time.Now()

	if err := uc.zoneCreator.Create(newZone); err != nil {
		return nil, happydns.InternalError{
			Err:         fmt.Errorf("unable to CreateZone in ActionOnEditableZone: %w", err),
			UserMessage: "Sorry, we are unable to create your zone.",
		}
	}

	// Added to the history stored, not to the one read with the request: a
	// draft another request derived meanwhile must stay in it.
	err := uc.domainUpdater.Update(domain.Id, user, func(dn *happydns.Domain) {
		dn.ZoneHistory = append([]happydns.Identifier{newZone.Id}, dn.ZoneHistory...)
		domain.ZoneHistory = dn.ZoneHistory
	})
	if err != nil {
		return nil, happydns.InternalError{
			Err:         fmt.Errorf("unable to UpdateDomain in ActionOnEditableZone: %w", err),
			UserMessage: "Sorry, we are unable to create your zone.",
		}
	}

	return newZone, nil
}
