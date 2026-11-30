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

package zonegit

import (
	"log"
	"slices"
	"strings"
	"sync"

	"git.happydns.org/happyDomain/internal/gitserve"
	"git.happydns.org/happyDomain/model"
	"git.happydns.org/happyDomain/services/abstract"
)

// cacheSize is how many repositories stay built in memory. A clone asks
// for the same repository twice in a row, and fetches come by bursts.
const cacheSize = 32

// ZoneGetter loads the zones of the history, and renders them.
type ZoneGetter interface {
	GetZone(happydns.Identifier) (*happydns.Zone, error)
	FlattenZoneFile(*happydns.Domain, *happydns.Zone) (string, error)
}

// UserGetter finds the authors of the revisions.
type UserGetter interface {
	GetUser(happydns.Identifier) (*happydns.User, error)
}

// Usecase builds the git repository of the history of a domain.
type Usecase struct {
	zones ZoneGetter
	users UserGetter

	mu    sync.Mutex
	cache map[string]*gitserve.Repository
	order []string
}

func NewUsecase(zones ZoneGetter, users UserGetter) *Usecase {
	return &Usecase{
		zones: zones,
		users: users,
		cache: map[string]*gitserve.Repository{},
	}
}

// Repository returns the repository of the history of domain.
//
// Revisions are immutable once committed, and every change to the history
// changes the list of zones of the domain: that list is the cache key.
func (u *Usecase) Repository(domain *happydns.Domain) (*gitserve.Repository, error) {
	ids := make([]string, len(domain.ZoneHistory))
	for i, id := range domain.ZoneHistory {
		ids[i] = id.String()
	}
	key := domain.DomainName + "|" + strings.Join(ids, ",")

	u.mu.Lock()
	repo, ok := u.cache[key]
	u.mu.Unlock()
	if ok {
		return repo, nil
	}

	repo, err := u.build(domain)
	if err != nil {
		return nil, err
	}

	u.mu.Lock()
	defer u.mu.Unlock()
	if _, ok := u.cache[key]; !ok {
		u.cache[key] = repo
		u.order = append(u.order, key)
		if len(u.order) > cacheSize {
			delete(u.cache, u.order[0])
			u.order = u.order[1:]
		}
	}
	return repo, nil
}

func (u *Usecase) build(domain *happydns.Domain) (*gitserve.Repository, error) {
	emails := map[string]string{}

	// The history lists the newest zone first; the repository wants the
	// oldest first.
	history := slices.Clone(domain.ZoneHistory)
	slices.Reverse(history)

	var revisions []Revision
	for _, id := range history {
		zone, err := u.zones.GetZone(id)
		if err != nil {
			log.Printf("%s: zone %s of the history skipped from the git repository: %s", domain.DomainName, id.String(), err)
			continue
		}

		// The draft is still being edited: it is not part of the history
		// until it is committed.
		if zone.CommitDate == nil {
			continue
		}

		content, err := u.zones.FlattenZoneFile(domain, zone)
		if err != nil {
			return nil, err
		}

		author := zone.IdAuthor.String()
		email, ok := emails[author]
		if !ok {
			if user, err := u.users.GetUser(zone.IdAuthor); err == nil {
				email = user.Email
			}
			emails[author] = email
		}

		message := ""
		if zone.CommitMsg != nil {
			message = *zone.CommitMsg
		}

		revisions = append(revisions, Revision{
			ZoneId:      zone.Id.String(),
			AuthorEmail: email,
			Date:        *zone.CommitDate,
			Message:     message,
			Content:     content,
			Published:   zone.Published,
			Serial:      soaSerial(zone),
		})
	}

	return Build(FileName(domain), revisions)
}

// FileName is the name of the zone file in the repository of domain.
func FileName(domain *happydns.Domain) string {
	return strings.TrimSuffix(domain.DomainName, ".") + ".zone"
}

// soaSerial is the serial of the SOA at the apex of zone, 0 without one.
func soaSerial(zone *happydns.Zone) uint32 {
	for _, svc := range zone.Services[""] {
		if origin, ok := svc.Service.(*abstract.Origin); ok && origin.SOA != nil {
			return origin.SOA.Serial
		}
	}
	return 0
}
