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

// AddToZoneUsecase validates a new service and appends it to a zone.
type AddToZoneUsecase struct {
	validateService *serviceUC.ValidateServiceUsecase
}

// NewAddToZoneUsecase creates an AddToZoneUsecase with the given validation
// dependency.
func NewAddToZoneUsecase(validateService *serviceUC.ValidateServiceUsecase) *AddToZoneUsecase {
	return &AddToZoneUsecase{
		validateService: validateService,
	}
}

// AddService validates service, gives it an id of its own, and appends it to
// zone under subdomain: an id of the fingerprint of its records could already
// be the one of another service, kept after its records changed.  An error is
// returned when validation fails.
func (uc *AddToZoneUsecase) AddService(
	zone *happydns.Zone,
	subdomain happydns.Subdomain,
	origin happydns.Origin,
	service *happydns.Service,
) error {
	if service.Service == nil {
		return happydns.ValidationError{Msg: "Unable to parse the given service."}
	}

	subdomain = subdomain.Normalize()

	if _, err := uc.validateService.Validate(service.Service, subdomain, origin); err != nil {
		return err
	}

	id, err := happydns.NewRandomIdentifier()
	if err != nil {
		return happydns.InternalError{Err: fmt.Errorf("unable to identify the service %s under %q: %w", service.Type, subdomain, err), UserMessage: "Sorry, we are currently unable to update your zone. Please retry later."}
	}
	service.Id = id
	service.Domain = string(subdomain)

	zone.Services[subdomain] = append(zone.Services[subdomain], service)

	return nil
}
