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

	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	"git.happydns.org/happyDomain/model"
)

// UpdateServiceUsecase replaces an existing service within a zone in-place.
type UpdateServiceUsecase struct {
	validateService *serviceUC.ValidateServiceUsecase
}

// NewUpdateServiceUsecase creates an UpdateServiceUsecase with the given
// validation dependency.
func NewUpdateServiceUsecase(validateService *serviceUC.ValidateServiceUsecase) *UpdateServiceUsecase {
	return &UpdateServiceUsecase{
		validateService: validateService,
	}
}

// Update replaces the service identified by serviceid under subdomain in zone
// with newservice.  A validation error is returned when newservice produces
// no valid record or when the service cannot be found.
func (uc *UpdateServiceUsecase) Update(
	zone *happydns.Zone,
	subdomain happydns.Subdomain,
	origin happydns.Origin,
	serviceid happydns.Identifier,
	newservice *happydns.Service,
) error {
	if newservice.Service == nil {
		return happydns.ValidationError{Msg: "Unable to parse the given service."}
	}

	if _, err := uc.validateService.Validate(newservice.Service, subdomain, origin); err != nil {
		return err
	}

	err := zone.EraseService(subdomain, serviceid, newservice)
	if err != nil {
		return happydns.ValidationError{Msg: fmt.Sprintf("unable to delete service: %s", err.Error())}
	}

	return nil
}
