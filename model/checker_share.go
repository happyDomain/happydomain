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

// CHECK_SHARE_ID_LEN is the length, in bytes, of a check share identifier.
// Anyone holding the identifier can read the shared report, so it is twice
// as long as a regular Identifier to stay out of reach of guessing.
const CHECK_SHARE_ID_LEN = 32

// CheckShare grants read-only, unauthenticated access to one execution report.
type CheckShare struct {
	// Id is the secret token carried by the share link.
	Id Identifier `json:"id" swaggertype:"string" binding:"required" readonly:"true"`

	// ExecutionId is the shared execution.
	ExecutionId Identifier `json:"executionId" swaggertype:"string" binding:"required" readonly:"true"`

	// UserId is the user who created the share.
	UserId Identifier `json:"userId" swaggertype:"string" binding:"required" readonly:"true"`

	// DomainName, Subdomain and ServiceType describe the checked target, as
	// they were when the share was created, so that a reader knows what the
	// report is about without disclosing internal identifiers.
	DomainName  string `json:"domainName,omitempty" readonly:"true"`
	Subdomain   string `json:"subdomain,omitempty" readonly:"true"`
	ServiceType string `json:"serviceType,omitempty" readonly:"true"`

	CreatedAt time.Time `json:"createdAt" binding:"required" readonly:"true" format:"date-time"`
	ExpiresAt time.Time `json:"expiresAt" binding:"required" readonly:"true" format:"date-time"`
}

// IsExpired tells whether the share can no longer be used at the given time.
func (s *CheckShare) IsExpired(now time.Time) bool {
	return !now.Before(s.ExpiresAt)
}

// CheckShareLink is returned to the owner when a share is created.
type CheckShareLink struct {
	Id        string    `json:"id" binding:"required"`
	ExpiresAt time.Time `json:"expiresAt" binding:"required" format:"date-time"`
}

// SharedCheck is what an anonymous reader gets for a share link: the
// execution, stripped of the identifiers pointing into the owner's account,
// and the definition of the checker that produced it.
type SharedCheck struct {
	Execution   *Execution         `json:"execution" binding:"required"`
	Checker     *CheckerDefinition `json:"checker" binding:"required"`
	DomainName  string             `json:"domainName,omitempty"`
	Subdomain   string             `json:"subdomain,omitempty"`
	ServiceType string             `json:"serviceType,omitempty"`
	ExpiresAt   time.Time          `json:"expiresAt" binding:"required" format:"date-time"`
}
