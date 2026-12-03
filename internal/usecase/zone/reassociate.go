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
	"cmp"
	"slices"
	"strings"

	"git.happydns.org/happyDomain/internal/helpers"
	intsvc "git.happydns.org/happyDomain/internal/serviceanalyzer"
	"git.happydns.org/happyDomain/model"
)

// serviceRData gives the owner name and RDATA of each record of svc, sorted,
// false when its body cannot give them (e.g. a legacy body without its
// record).
func serviceRData(svc *happydns.Service, origin string) (parts []string, ok bool) {
	records, err := svc.Service.GetRecords(svc.Domain, svc.Ttl, origin)
	if err != nil {
		return nil, false
	}

	for _, rr := range records {
		// Compare the records as published, their names, in the owner and
		// the RDATA, made absolute.
		rr = helpers.RecordAbsolute(helpers.CopyRecord(rr), origin, svc.Domain)
		// Keep the owner name and the RDATA, not the TTL: records that
		// differ only by their name (keys of several addresses on one
		// domain) belong to different services. DNS names are
		// case-insensitive: compare owners in lowercase.
		rdata := strings.TrimPrefix(rr.String(), rr.Header().String())
		parts = append(parts, strings.ToLower(rr.Header().Name)+" "+rdata)
	}
	slices.Sort(parts)
	return parts, true
}

// transferMetadata copies metadata fields from an old service to a new one
// and calls EnrichFromPrevious if the new service body implements MetadataEnricher.
func transferMetadata(oldSvc, newSvc *happydns.Service, origin string, defaultTTL uint32) {
	newSvc.Id = oldSvc.Id
	newSvc.UserComment = oldSvc.UserComment
	newSvc.OwnerId = oldSvc.OwnerId
	newSvc.Aliases = oldSvc.Aliases
	newSvc.PropagatedAt = oldSvc.PropagatedAt

	if oldSvc.Ttl != 0 {
		serviceTtl := oldSvc.Ttl
		newSvc.Ttl = serviceTtl

		// Adjust record TTLs in the new service body.
		// GetRecords returns pointers to the records stored in the service body,
		// so mutating them here mutates the stored records.
		records, err := newSvc.Service.GetRecords(newSvc.Domain, serviceTtl, origin)
		if err == nil {
			for _, rr := range records {
				hdrTtl := rr.Header().Ttl
				if hdrTtl == 0 {
					// Records with TTL 0 mean "use zone default". After transferring
					// a custom service TTL, 0 would mean "use service TTL" instead.
					// Set explicitly to defaultTTL to preserve original meaning.
					rr.Header().Ttl = defaultTTL
				} else if hdrTtl == serviceTtl {
					// Records matching the service TTL should inherit from it
					// rather than storing a redundant absolute value.
					rr.Header().Ttl = 0
				}
			}
		}
	}

	if enricher, ok := newSvc.Service.(happydns.MetadataEnricher); ok {
		enricher.EnrichFromPrevious(oldSvc.Service)
	}
}

// ServiceMatch tells what a new service continues among the old services.
type ServiceMatch struct {
	// Old is the old service the new one continues, nil for a service
	// added, or one of which the old service is unknown.
	Old *happydns.Service
	// Same tells that Old gives the same RDATA.
	Same bool
}

// MatchServices tells, for each new service, the old one it continues. On
// each subdomain and type, a new service continues first the old one giving
// the same records, then, round after round, the one its records are closest
// to (see closestPairs). An old service is continued by one new service at
// most, whatever the order of the services.
func MatchServices(oldServices, newServices map[happydns.Subdomain][]*happydns.Service, origin string) map[*happydns.Service]ServiceMatch {
	ret := map[*happydns.Service]ServiceMatch{}
	for dn, newSvcs := range newServices {
		oldByType := groupByType(oldServices[dn])
		for svcType, news := range groupByType(newSvcs) {
			matchServices(ret, oldByType[svcType], news, origin)
		}
	}
	return ret
}

// groupByType groups svcs by type. Services stored under the former name of
// a renamed service must still match, otherwise their metadata (id, user
// comment, aliases) would be lost on the first re-analysis.
func groupByType(svcs []*happydns.Service) map[string][]*happydns.Service {
	ret := map[string][]*happydns.Service{}
	for _, svc := range svcs {
		svcType := intsvc.CanonicalServiceType(svc.Type)
		ret[svcType] = append(ret[svcType], svc)
	}
	return ret
}

// serviceRecords is a service with the records serviceRData gives.
type serviceRecords struct {
	svc   *happydns.Service
	parts []string
	ok    bool
}

func withRecords(svcs []*happydns.Service, origin string) []serviceRecords {
	ret := make([]serviceRecords, len(svcs))
	for i, svc := range svcs {
		ret[i].svc = svc
		ret[i].parts, ret[i].ok = serviceRData(svc, origin)
	}
	return ret
}

// matchServices fills ret for news, services of one subdomain and type, from
// olds, the old services of the same.
func matchServices(ret map[*happydns.Service]ServiceMatch, oldSvcs, newSvcs []*happydns.Service, origin string) {
	olds, news := withRecords(oldSvcs, origin), withRecords(newSvcs, origin)

	// The same records first: they tell identical services apart, which
	// closestPairs leaves tied.
	news = slices.DeleteFunc(news, func(n serviceRecords) bool {
		i := slices.IndexFunc(olds, func(o serviceRecords) bool {
			return o.ok && n.ok && slices.Equal(o.parts, n.parts)
		})
		if i < 0 {
			return false
		}
		ret[n.svc] = ServiceMatch{Old: olds[i].svc, Same: true}
		olds = slices.Delete(olds, i, i+1)
		return true
	})

	// Pairing some services can untie the others: go on until no pair is
	// left.
	for {
		pairs := closestPairs(olds, news)
		if len(pairs) == 0 {
			break
		}
		for i, j := range pairs {
			ret[news[j].svc] = ServiceMatch{Old: olds[i].svc}
			olds[i].svc, news[j].svc = nil, nil
		}
		paired := func(s serviceRecords) bool { return s.svc == nil }
		olds, news = slices.DeleteFunc(olds, paired), slices.DeleteFunc(news, paired)
	}

	for _, n := range news {
		ret[n.svc] = ServiceMatch{}
	}
}

// closestPairs pairs an old and a new service when the records of each share
// the most with the other's, more than with any other service: first the
// same records, then the same owner names (a key rotated on the name of its
// address). It gives the index of the new service by the one of the old.
//
// A single old and a single new service are paired even when nothing ties
// them: the records do not tell a service changed from one deleted and
// another added, and a changed service must keep its id and comment.
func closestPairs(olds, news []serviceRecords) map[int]int {
	scores := make([][]kinship, len(olds))
	for i := range olds {
		scores[i] = make([]kinship, len(news))
		for j := range news {
			scores[i][j] = kinshipOf(olds[i].parts, news[j].parts)
		}
	}

	pairs := map[int]int{}
	for i := range olds {
		j := uniqueBest(len(news), func(j int) kinship { return scores[i][j] })
		if j >= 0 && uniqueBest(len(olds), func(i int) kinship { return scores[i][j] }) == i {
			pairs[i] = j
		}
	}
	return pairs
}

// uniqueBest gives the index of the single greatest score, -1 when there is
// none or a tie.
func uniqueBest(n int, score func(int) kinship) int {
	best, tie := -1, false
	var bestScore kinship
	for k := range n {
		s := score(k)
		c := 1
		if best >= 0 {
			c = s.compare(bestScore)
		}
		switch {
		case c > 0:
			best, bestScore, tie = k, s, false
		case c == 0:
			tie = true
		}
	}
	if tie {
		return -1
	}
	return best
}

// kinship tells what the records of two services share: records whole (owner
// name and RDATA), and owner names; each record counts once.
type kinship struct{ records, owners int }

// compare weighs a record shared whole over any number of records sharing
// only their owner name.
func (k kinship) compare(o kinship) int {
	return cmp.Or(cmp.Compare(k.records, o.records), cmp.Compare(k.owners, o.owners))
}

func kinshipOf(a, b []string) (k kinship) {
	parts := map[string]int{}
	owners := map[string]int{}
	for _, part := range a {
		parts[part]++
		owner, _, _ := strings.Cut(part, " ")
		owners[owner]++
	}
	for _, part := range b {
		if parts[part] > 0 {
			parts[part]--
			k.records++
		}
		if owner, _, _ := strings.Cut(part, " "); owners[owner] > 0 {
			owners[owner]--
			k.owners++
		}
	}
	return
}

// ReassociateMetadata transfers metadata from old services to new services
// after a zone re-analysis, from each old service to the new one continuing
// it (see MatchServices). It returns the new services continuing no old one.
func ReassociateMetadata(oldServices, newServices map[happydns.Subdomain][]*happydns.Service, origin string, defaultTTL uint32) (unmatched map[happydns.Subdomain][]*happydns.Service) {
	matches := MatchServices(oldServices, newServices, origin)
	unmatched = map[happydns.Subdomain][]*happydns.Service{}
	for dn, newSvcs := range newServices {
		for _, newSvc := range newSvcs {
			if old := matches[newSvc].Old; old != nil {
				transferMetadata(old, newSvc, origin, defaultTTL)
			} else {
				unmatched[dn] = append(unmatched[dn], newSvc)
			}
		}
	}
	return unmatched
}

// ReassociatePublished transfers metadata to published from wip. The
// services wip misses (unapplied corrections, ties) are matched against
// previous instead, but take the metadata of the wip service of the same id,
// so that a deleted service does not come back, a wip edit wins and no id is
// given twice.
func ReassociatePublished(wip, previous, published map[happydns.Subdomain][]*happydns.Service, origin string, defaultTTL uint32) {
	unmatched := ReassociateMetadata(wip, published, origin, defaultTTL)
	if len(unmatched) == 0 || len(previous) == 0 {
		return
	}

	// The WIP services no published service continues yet, by id.
	left := map[string]*happydns.Service{}
	for _, svcs := range wip {
		for _, s := range svcs {
			if s.Id != nil {
				left[s.Id.String()] = s
			}
		}
	}
	for _, svcs := range published {
		for _, s := range svcs {
			if s.Id != nil {
				delete(left, s.Id.String())
			}
		}
	}

	candidates := map[happydns.Subdomain][]*happydns.Service{}
	for dn, svcs := range previous {
		for _, s := range svcs {
			if s.Id != nil && left[s.Id.String()] != nil {
				candidates[dn] = append(candidates[dn], s)
			}
		}
	}

	for newSvc, match := range MatchServices(candidates, unmatched, origin) {
		if match.Old != nil {
			transferMetadata(left[match.Old.Id.String()], newSvc, origin, defaultTTL)
		}
	}
}
