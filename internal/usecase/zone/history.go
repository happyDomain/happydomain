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

package zone

import (
	"fmt"

	"git.happydns.org/happyDomain/model"
)

// DomainUpdater changes a domain.
type DomainUpdater interface {
	Update(domainID happydns.Identifier, user *happydns.User, updateFn func(*happydns.Domain)) error
}

// AddToHistory stores zone with create and puts it at the head of the
// history of domain, as its zone being edited.
func AddToHistory(create func(*happydns.Zone) error, domains DomainUpdater, user *happydns.User, domain *happydns.Domain, zone *happydns.Zone) error {
	if err := create(zone); err != nil {
		return happydns.InternalError{
			Err:         fmt.Errorf("unable to create a zone of %s: %w", domain.DomainName, err),
			UserMessage: "Sorry, we are unable to create your zone.",
		}
	}

	// The history is the one stored, not the one of domain: another request
	// may have added a revision since domain was loaded.
	var history []happydns.Identifier
	if err := domains.Update(domain.Id, user, func(dn *happydns.Domain) {
		dn.ZoneHistory = append([]happydns.Identifier{zone.Id}, dn.ZoneHistory...)
		history = dn.ZoneHistory
	}); err != nil {
		return happydns.InternalError{
			Err:         fmt.Errorf("unable to add the zone %s to the history of %s: %w", zone.Id.String(), domain.DomainName, err),
			UserMessage: "Sorry, we are unable to create your zone.",
		}
	}
	domain.ZoneHistory = history
	return nil
}
