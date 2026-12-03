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
	"bytes"
	"fmt"
	"slices"

	"github.com/miekg/dns"

	svc "git.happydns.org/happyDomain/internal/serviceanalyzer"
	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	"git.happydns.org/happyDomain/model"
)

func (s *Service) ApplyZoneTemplate(user *happydns.User, domain *happydns.Domain, zone *happydns.Zone, form happydns.ApplyZoneTemplateForm) (*happydns.Zone, error) {
	if form.Mode != happydns.ImportMerge && form.Mode != happydns.ImportOverwrite {
		return nil, happydns.ValidationError{Msg: fmt.Sprintf("Unknown way to apply a template: %q.", form.Mode)}
	}

	t, err := s.templates.GetZoneTemplate(user, form.TemplateId)
	if err != nil {
		return nil, err
	}

	services, err := serviceUC.CopyServices(s.validator, t.Services, domain.DomainName)
	if err != nil {
		return nil, err
	}
	return s.apply(user, domain, zone, services, t.DefaultTTL, form.Mode)
}

// apply merges or overwrites services into zone; it takes ownership of them.
// A service of the zone giving the same records as one applied stays, with
// its id and metadata. A service applied in place of a single one of its
// type on its name succeeds it (see succeed); the others come with ids of
// their own.
func (s *Service) apply(user *happydns.User, domain *happydns.Domain, zone *happydns.Zone, services map[happydns.Subdomain][]*happydns.Service, defaultTTL uint32, mode happydns.ImportMode) (*happydns.Zone, error) {
	// Services without TTL of their own followed the default TTL of their
	// source, which the zone may not share: pin it.
	if defaultTTL != zone.DefaultTTL {
		for _, svcs := range services {
			for _, svc := range svcs {
				if svc.Ttl == 0 {
					svc.Ttl = defaultTTL
				}
			}
		}
	}

	return s.zones.ActionOnEditableZone(user, domain, zone, func(z *happydns.Zone) error {
		previous := z.Services
		fingerprint := s.fingerprinter(domain.DomainName)
		zoneOrigin, zoneServices := splitOrigin(z.Services)
		addOrigin, addServices := splitOrigin(services)
		if mode == happydns.ImportOverwrite {
			z.Services = overwrite(zoneServices, addServices, fingerprint)
		} else {
			z.Services = s.merge(zoneServices, addServices, domain.DomainName, fingerprint)
		}
		if o := keepOrigin(zoneOrigin, addOrigin, fingerprint); o != nil {
			z.Services[o.subdomain] = append([]*happydns.Service{o.service}, z.Services[o.subdomain]...)
		}
		// Merged, the services gone are those replaced by a service applied.
		gone, added := removed(previous, z.Services), removed(z.Services, previous)
		for add, match := range zoneUC.MatchServices(gone, added, domain.DomainName) {
			// Not when it was propagated nor its owner: the records of
			// add were never published.
			if match.Old != nil {
				add.Continue(match.Old)
			}
		}
		return nil
	})
}

// removed lists the services of before not in after.
func removed(before, after map[happydns.Subdomain][]*happydns.Service) map[happydns.Subdomain][]*happydns.Service {
	ret := map[happydns.Subdomain][]*happydns.Service{}
	for subdomain, svcs := range before {
		for _, svc := range svcs {
			if !slices.Contains(after[subdomain], svc) {
				ret[subdomain] = append(ret[subdomain], svc)
			}
		}
	}
	return ret
}

// fingerprinter computes, once each, the fingerprints of the records of
// services under origin; nil for a service giving no valid records.
func (s *Service) fingerprinter(origin string) func(happydns.Subdomain, *happydns.Service) []byte {
	fingerprints := map[*happydns.Service][]byte{}
	return func(subdomain happydns.Subdomain, svc *happydns.Service) []byte {
		if h, ok := fingerprints[svc]; ok {
			return h
		}
		h, err := s.validator.Validate(svc.Service, subdomain, happydns.Origin(origin))
		if err != nil {
			h = nil
		}
		fingerprints[svc] = h
		return h
	}
}

// sameAs is the index in svcs of a service of the type of add giving the
// same records, or -1.
func sameAs(svcs []*happydns.Service, subdomain happydns.Subdomain, add *happydns.Service, fingerprint func(happydns.Subdomain, *happydns.Service) []byte) int {
	h := fingerprint(subdomain, add)
	if h == nil {
		return -1
	}
	return slices.IndexFunc(svcs, func(existing *happydns.Service) bool {
		return existing.Type == add.Type && bytes.Equal(fingerprint(subdomain, existing), h)
	})
}

// overwrite replaces the services of zone by those of the template. A
// service of the zone giving the same records as one of the template stays
// in its place.
func overwrite(zone, template map[happydns.Subdomain][]*happydns.Service, fingerprint func(happydns.Subdomain, *happydns.Service) []byte) map[happydns.Subdomain][]*happydns.Service {
	ret := map[happydns.Subdomain][]*happydns.Service{}
	for subdomain, svcs := range template {
		candidates := slices.Clone(zone[subdomain])
		for _, add := range svcs {
			if i := sameAs(candidates, subdomain, add, fingerprint); i >= 0 {
				add = candidates[i]
				candidates = slices.Delete(candidates, i, i+1)
			}
			ret[subdomain] = append(ret[subdomain], add)
		}
	}
	return ret
}

// merge adds the services of the template to those of zone, without
// changing the slices of zone, which a derived zone shares with the
// published one. A service of the template already in the zone is not added
// again; any other replaces, on its name, the services of the zone:
//   - of its type, when there is only one of its type per name;
//   - of a type it cannot stand next to, or that cannot stand next to it;
//   - all of its name, when it has to be alone there, as a CNAME;
//   - the one alone there, unless it can stand next to it.
func (s *Service) merge(zone, template map[happydns.Subdomain][]*happydns.Service, origin string, fingerprint func(happydns.Subdomain, *happydns.Service) []byte) map[happydns.Subdomain][]*happydns.Service {
	ret := map[happydns.Subdomain][]*happydns.Service{}
	for subdomain, svcs := range zone {
		ret[subdomain] = slices.Clone(svcs)
	}
	cname := cnameFinder(origin)

	for subdomain, svcs := range template {
		current := ret[subdomain]
		for _, add := range svcs {
			if sameAs(current, subdomain, add, fingerprint) >= 0 {
				continue
			}

			addR := s.restrictionsOf(add.Type)
			addAlone := addR.Alone || cname(subdomain, add)
			current = slices.DeleteFunc(current, func(existing *happydns.Service) bool {
				existingR := s.restrictionsOf(existing.Type)
				switch {
				case existing.Type == add.Type && addR.Single:
					return true
				case slices.Contains(addR.ExclusiveRR, existing.Type) || slices.Contains(existingR.ExclusiveRR, add.Type):
					return true
				case addAlone && !existingR.NearAlone:
					return true
				case (existingR.Alone || cname(subdomain, existing)) && !addR.NearAlone:
					return true
				}
				return false
			})
			current = append(current, add)
		}
		ret[subdomain] = current
	}
	return ret
}

// registeredRestrictions are the restrictions the type of service declares.
func registeredRestrictions(svctype string) happydns.ServiceRestrictions {
	if s, ok := (*svc.ListServices())[svc.CanonicalServiceType(svctype)]; ok {
		return s.Infos.Restrictions
	}
	return happydns.ServiceRestrictions{}
}

// cnameFinder tells, reading the records of each service once, whether a
// service under origin puts a CNAME on its subdomain.
func cnameFinder(origin string) func(happydns.Subdomain, *happydns.Service) bool {
	cnames := map[*happydns.Service]bool{}
	return func(subdomain happydns.Subdomain, svc *happydns.Service) bool {
		if v, ok := cnames[svc]; ok {
			return v
		}
		v := isCNAME(subdomain, svc)
		cnames[svc] = v
		return v
	}
}

// isCNAME tells whether the service puts a CNAME on its subdomain, which
// leaves no room for other records there.
func isCNAME(subdomain happydns.Subdomain, svc *happydns.Service) bool {
	if subdomain == "" || svc.Service == nil {
		return false
	}
	rrs := happydns.ServiceRecords(svc.Service)
	// The records of a service are named relative to its subdomain: "" or
	// "@" is the subdomain itself.
	for _, rr := range rrs {
		if rr.Header().Rrtype == dns.TypeCNAME && (rr.Header().Name == "" || rr.Header().Name == "@") {
			return true
		}
	}
	return false
}
