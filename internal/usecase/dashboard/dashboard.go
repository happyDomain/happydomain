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

// Package dashboard lists services across all the domains of a user, for a
// read-only overview.
package dashboard

import (
	"log"
	"slices"
	"sort"
	"strings"
	"time"

	svc "git.happydns.org/happyDomain/internal/serviceanalyzer"
	"git.happydns.org/happyDomain/model"
)

// DomainLister lists the domains of a user.
type DomainLister interface {
	ListUserDomains(*happydns.User) ([]*happydns.Domain, error)
}

// ZoneReader loads zones and compares them.
type ZoneReader interface {
	GetZone(happydns.Identifier) (*happydns.Zone, error)
	GetZoneMeta(happydns.Identifier) (*happydns.ZoneMeta, error)
	DiffZones(*happydns.Domain, *happydns.Zone, happydns.Identifier) ([]*happydns.Correction, error)
}

// ExecutionLister gives the latest checker executions of each service of a
// user, keyed by service id then checker id.
type ExecutionLister interface {
	LatestServiceExecutions(happydns.Identifier) (map[string]map[string]*happydns.Execution, error)
}

// Usecase implements happydns.DashboardUsecase.
type Usecase struct {
	domains DomainLister
	zones   ZoneReader
	execs   ExecutionLister
}

// NewUsecase builds the dashboard usecase. execs may be nil when checkers
// are disabled: services then come without checks.
func NewUsecase(domains DomainLister, zones ZoneReader, execs ExecutionLister) *Usecase {
	return &Usecase{domains: domains, zones: zones, execs: execs}
}

// ListServices returns, for every domain of the user, the services of the
// given types found in its last published zone.
func (uc *Usecase) ListServices(user *happydns.User, types []string) ([]*happydns.DashboardDomain, error) {
	domains, err := uc.domains.ListUserDomains(user)
	if err != nil {
		return nil, err
	}

	wanted := map[string]bool{}
	for _, t := range types {
		wanted[svc.CanonicalServiceType(t)] = true
	}

	var latest map[string]map[string]*happydns.Execution
	if uc.execs != nil {
		latest, err = uc.execs.LatestServiceExecutions(user.Id)
		if err != nil {
			log.Printf("dashboard: unable to list executions of %s: %s", user.Id.String(), err)
		}
	}

	ret := make([]*happydns.DashboardDomain, 0, len(domains))
	for _, domain := range domains {
		ret = append(ret, uc.domainServices(domain, wanted, latest))
	}
	return ret, nil
}

func (uc *Usecase) domainServices(domain *happydns.Domain, wanted map[string]bool, latest map[string]map[string]*happydns.Execution) *happydns.DashboardDomain {
	dd := &happydns.DashboardDomain{
		DomainId: domain.Id,
		Domain:   domain.DomainName,
		Services: []*happydns.DashboardService{},
	}

	publishedId, publishedAt := uc.lastPublished(domain)
	if publishedId == nil {
		return dd
	}
	dd.PublishedZoneId = publishedId
	dd.PublishedAt = publishedAt

	zone, err := uc.zones.GetZone(*publishedId)
	if err != nil {
		log.Printf("dashboard: unable to load zone %s of %s: %s", publishedId.String(), domain.DomainName, err)
		return dd
	}

	dd.HasUnpublishedChanges = uc.hasUnpublishedChanges(domain, *publishedId)

	subdomains := make([]happydns.Subdomain, 0, len(zone.Services))
	for sub := range zone.Services {
		subdomains = append(subdomains, sub)
	}
	sort.Slice(subdomains, func(i, j int) bool { return subdomains[i] < subdomains[j] })

	for _, sub := range subdomains {
		for _, s := range zone.Services[sub] {
			if !wanted[svc.CanonicalServiceType(s.Type)] {
				continue
			}
			dd.Services = append(dd.Services, &happydns.DashboardService{
				Subdomain: sub,
				Service:   s,
				Checks:    checksOf(latest[s.Id.String()]),
			})
		}
	}

	return dd
}

// lastPublished returns the newest zone of the history that was published,
// with its publication date.
func (uc *Usecase) lastPublished(domain *happydns.Domain) (*happydns.Identifier, *time.Time) {
	for _, id := range domain.ZoneHistory {
		meta, err := uc.zones.GetZoneMeta(id)
		if err != nil {
			log.Printf("dashboard: unable to load zone meta %s of %s: %s", id.String(), domain.DomainName, err)
			continue
		}
		if meta.Published != nil {
			return &id, meta.Published
		}
	}
	return nil, nil
}

// hasUnpublishedChanges tells whether the current draft differs from the
// published zone.
func (uc *Usecase) hasUnpublishedChanges(domain *happydns.Domain, publishedId happydns.Identifier) bool {
	if len(domain.ZoneHistory) == 0 || domain.ZoneHistory[0].Equals(publishedId) {
		return false
	}

	wip, err := uc.zones.GetZone(domain.ZoneHistory[0])
	if err != nil {
		log.Printf("dashboard: unable to load draft of %s: %s", domain.DomainName, err)
		return false
	}

	corrections, err := uc.zones.DiffZones(domain, wip, publishedId)
	if err != nil {
		log.Printf("dashboard: unable to diff draft of %s: %s", domain.DomainName, err)
		return false
	}
	return len(corrections) > 0
}

// checksOf turns the latest executions of a service into checks, sorted by
// checker id.
func checksOf(byChecker map[string]*happydns.Execution) []happydns.DashboardCheck {
	if len(byChecker) == 0 {
		return nil
	}

	checks := make([]happydns.DashboardCheck, 0, len(byChecker))
	for checkerId, exec := range byChecker {
		checks = append(checks, happydns.DashboardCheck{
			CheckerId:   checkerId,
			Status:      exec.Result.Status,
			ExecutionId: exec.Id,
			EndedAt:     exec.EndedAt,
		})
	}
	slices.SortFunc(checks, func(a, b happydns.DashboardCheck) int {
		return strings.Compare(a.CheckerId, b.CheckerId)
	})
	return checks
}
