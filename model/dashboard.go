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

package happydns

import (
	"time"
)

// DashboardDomain gathers, for one domain, the services of the requested
// types found in its last published zone.
type DashboardDomain struct {
	DomainId Identifier `json:"domain_id" swaggertype:"string" binding:"required"`
	Domain   string     `json:"domain" binding:"required"`

	// PublishedZoneId is the last published zone, absent when the domain
	// was never published.
	PublishedZoneId *Identifier `json:"published_zone_id,omitempty" swaggertype:"string"`
	PublishedAt     *time.Time  `json:"published_at,omitempty" format:"date-time"`

	// HasUnpublishedChanges is set when the current draft differs from the
	// published zone.
	HasUnpublishedChanges bool `json:"has_unpublished_changes" binding:"required"`

	Services []*DashboardService `json:"services" binding:"required"`
}

// DashboardService is a service of a published zone, with the latest result
// of each checker that ran on it.
type DashboardService struct {
	Subdomain Subdomain        `json:"subdomain" swaggertype:"string" binding:"required"`
	Service   *Service         `json:"service" binding:"required"`
	Checks    []DashboardCheck `json:"checks,omitempty"`
}

// DashboardCheck is the latest finished execution of a checker on a service.
type DashboardCheck struct {
	CheckerId   string     `json:"checker_id" binding:"required"`
	Status      Status     `json:"status" binding:"required"`
	ExecutionId Identifier `json:"execution_id" swaggertype:"string" binding:"required"`
	EndedAt     *time.Time `json:"ended_at,omitempty" format:"date-time"`
}

// DashboardUsecase lists services across all the domains of a user.
type DashboardUsecase interface {
	// ListServices returns, for every domain of the user, the services of
	// the given types found in its last published zone.
	ListServices(user *User, types []string) ([]*DashboardDomain, error)
}
