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

	"git.happydns.org/happyDomain/model"
)

// DeleteFromZoneUsecase removes a service from a zone by its identifier.
type DeleteFromZoneUsecase struct{}

// NewDeleteFromZoneUsecase creates a DeleteFromZoneUsecase.
func NewDeleteFromZoneUsecase() *DeleteFromZoneUsecase {
	return &DeleteFromZoneUsecase{}
}

// DeleteService erases the service identified by serviceid from subdomain
// within zone.  A validation error is returned when the service cannot be
// found.
func (uc *DeleteFromZoneUsecase) DeleteService(zone *happydns.Zone, subdomain happydns.Subdomain, serviceid happydns.Identifier) error {
	err := zone.EraseService(subdomain, serviceid, nil)
	if err != nil {
		return happydns.ValidationError{Msg: fmt.Sprintf("unable to delete service: %s", err.Error())}
	}

	return nil
}
