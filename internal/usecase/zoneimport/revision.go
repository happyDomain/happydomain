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

package zoneimport

import (
	"fmt"
	"log"
	"net/http"
	"time"

	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	"git.happydns.org/happyDomain/model"
)

// savedBeforeImport is the commit message of a draft committed before an
// import, unless it has one.
const savedBeforeImport = "Saved before an import"

// importIntoDomain runs act on a copy of the zone being edited of domain,
// an empty zone when it has none, and stores the result as the newest
// revision of the domain, committed with msg. That revision is not
// published: it is what the next publication will compare with the
// provider. When act succeeds and the zone being edited is a draft, the
// draft is committed first.
func (s *Service) importIntoDomain(user *happydns.User, domain *happydns.Domain, msg string, act func(zone *happydns.Zone) error) (*happydns.Zone, error) {
	var base *happydns.Zone
	zone := &happydns.Zone{
		ZoneMeta: happydns.ZoneMeta{IdAuthor: user.Id},
		Services: map[happydns.Subdomain][]*happydns.Service{},
	}
	if len(domain.ZoneHistory) > 0 {
		var err error
		base, err = s.zoneGetter.Get(domain.ZoneHistory[0])
		if err != nil {
			return nil, happydns.InternalError{
				Err:         fmt.Errorf("unable to load the zone %s to import into: %w", domain.ZoneHistory[0].String(), err),
				UserMessage: "Sorry, we are unable to read your zone.",
			}
		}
		zone = base.DerivateNew()
		zone.IdAuthor = user.Id
	}

	if err := act(zone); err != nil {
		return nil, err
	}

	now := time.Now()
	var saved *happydns.Zone
	if base != nil {
		var err error
		if saved, err = s.commitDraft(base, now); err != nil {
			return nil, err
		}
	}

	zone.LastModified = now
	zone.CommitDate = &now
	zone.CommitMsg = &msg
	if err := zoneUC.AddToHistory(s.zoneStore.CreateZone, s.domains, user, domain, zone); err != nil {
		return nil, err
	}

	entry := fmt.Sprintf("%s: zone %s.", msg, zone.Id.String())
	if saved != nil {
		entry = fmt.Sprintf("%s: zone %s, the draft before it kept as %s.", msg, zone.Id.String(), saved.Id.String())
	}
	if err := s.logs.AppendDomainLog(domain, happydns.NewDomainLog(user, happydns.LOG_INFO, entry)); err != nil {
		log.Printf("unable to log the import into %s: %s", domain.DomainName, err)
	}

	return zone, nil
}

// commitDraft commits base, the zone the import began from, when it is a
// draft, and returns it; it returns nil when the zone is already committed.
// The zone is read again from the storage: a commit another request made
// meanwhile is kept. A change another request made meanwhile would be
// missing from the import, derived from base: the import is refused, rather
// than leave it behind the new revision.
func (s *Service) commitDraft(base *happydns.Zone, now time.Time) (*happydns.Zone, error) {
	id := base.Id
	draft, err := s.zoneGetter.Get(id)
	if err != nil {
		return nil, happydns.InternalError{
			Err:         fmt.Errorf("unable to load the draft %s before an import: %w", id.String(), err),
			UserMessage: "Sorry, we are unable to save your zone before the import.",
		}
	}
	if !draft.LastModified.Equal(base.LastModified) {
		return nil, happydns.CustomError{
			Err:    fmt.Errorf("your zone was changed while it was imported into, please retry the import"),
			Status: http.StatusConflict,
		}
	}
	if !draft.IsDraft() {
		return nil, nil
	}

	draft.CommitDate = &now
	if draft.CommitMsg == nil || *draft.CommitMsg == "" {
		m := savedBeforeImport
		draft.CommitMsg = &m
	}
	if err := s.zoneStore.UpdateZone(draft); err != nil {
		return nil, happydns.InternalError{
			Err:         fmt.Errorf("unable to commit the draft %s before an import: %w", id.String(), err),
			UserMessage: "Sorry, we are unable to save your zone before the import.",
		}
	}
	return draft, nil
}
