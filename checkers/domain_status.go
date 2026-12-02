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

package checkers

import (
	"time"

	"git.happydns.org/happyDomain/internal/dnschecker"
	"git.happydns.org/happyDomain/model"
)

// The domain_status checker watches the EPP statuses of a domain: the lock
// statuses it must carry, and the hold under which it leaves the DNS.
func init() {
	dnschecker.RegisterChecker(&happydns.CheckerDefinition{
		ID:   "domain_status",
		Name: "Domain Status",
		Availability: happydns.CheckerAvailability{
			ApplyToDomain: true,
		},
		ObservationKeys: []happydns.ObservationKey{ObservationKeyWhois},
		Options: happydns.CheckerOptionsDocumentation{
			DomainOpts: []happydns.CheckerOptionDocumentation{
				{
					Id:       "domainName",
					Type:     "string",
					AutoFill: happydns.AutoFillDomainName,
					Hide:     true,
				},
				{
					Id:          "requiredStatuses",
					Type:        "string",
					Label:       "Required lock statuses",
					Description: "Comma-separated list of EPP status codes that must be present on the domain (e.g. clientTransferProhibited, clientUpdateProhibited, clientDeleteProhibited).",
					Default:     defaultRequiredLockStatuses,
					Placeholder: defaultRequiredLockStatuses,
				},
				{
					Id:          "holdStatuses",
					Type:        "string",
					Label:       "Hold statuses",
					Description: "Comma-separated list of EPP status codes that put the domain on hold. Leave empty to use clientHold and serverHold.",
					Placeholder: defaultHoldStatuses,
				},
			},
		},
		Rules: []happydns.CheckRule{
			&domainLockRule{},
			&domainHoldRule{},
		},
		Interval: &happydns.CheckIntervalSpec{
			Min:     1 * time.Hour,
			Max:     7 * 24 * time.Hour,
			Default: 24 * time.Hour,
		},
	})
}
