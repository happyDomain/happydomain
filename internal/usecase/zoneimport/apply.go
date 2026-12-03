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
	"crypto/sha1"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/helpers"
	svc "git.happydns.org/happyDomain/internal/serviceanalyzer"
	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	"git.happydns.org/happyDomain/model"
)

// defaultZoneTTL is the default TTL of the first zone of a domain made from
// a source telling none.
const defaultZoneTTL = 3600

func (s *Service) ApplyZoneTemplate(user *happydns.User, domain *happydns.Domain, t *happydns.ZoneTemplate, mode happydns.ImportMode) (*happydns.Zone, error) {
	return s.apply(user, domain, t.Services, t.DefaultTTL, mode, fmt.Sprintf("template %q", t.Name))
}

func (s *Service) ApplyZone(user *happydns.User, domain *happydns.Domain, sourceDomain *happydns.Domain, source *happydns.Zone, mode happydns.ImportMode) (*happydns.Zone, error) {
	if sourceDomain.Id.Equals(domain.Id) {
		return nil, happydns.ValidationError{Msg: "A domain cannot be applied to itself."}
	}

	// The origin belongs to the source domain and its provider.
	return s.apply(user, domain, serviceUC.WithoutOrigin(source.Services), source.DefaultTTL, mode, "the zone of "+strings.TrimSuffix(sourceDomain.DomainName, "."))
}

func (s *Service) ApplyZoneFile(user *happydns.User, domain *happydns.Domain, zoneFile io.Reader, fileName string, mode happydns.ImportMode) (*happydns.Zone, error) {
	services, defaultTTL, err := svc.AnalyzeZoneFile(zoneFile, domain.DomainName, fmt.Sprintf("the domain %s", domain.DomainName))
	if err != nil {
		return nil, err
	}

	what := "a zone file"
	if fileName != "" {
		what = fmt.Sprintf("the file %q", fileName)
	}
	return s.apply(user, domain, services, defaultTTL, mode, what)
}

// apply merges or overwrites services into the zone being edited of domain,
// as a new revision of it; it works on a copy of them. A service of the zone
// giving the same records as one applied stays, with its id and metadata. A
// service applied in place of a single one of its type on its name succeeds
// it (see succeed); the others come with ids of their own. what tells in
// the commit message where the services come from.
func (s *Service) apply(user *happydns.User, domain *happydns.Domain, services map[happydns.Subdomain][]*happydns.Service, defaultTTL uint32, mode happydns.ImportMode, what string) (*happydns.Zone, error) {
	var msg string
	switch mode {
	case happydns.ImportMerge:
		msg = "Merged " + what
	case happydns.ImportOverwrite:
		msg = "Imported " + what
	default:
		return nil, happydns.ValidationError{Msg: fmt.Sprintf("Unknown way to apply services to a zone: %q.", mode)}
	}
	if len(domain.ZoneHistory) == 0 {
		// Nothing to merge into nor to replace: the zone starts here.
		msg = "Created the zone from " + what
	}

	services, err := serviceUC.CopyServices(s.validator, services, domain.DomainName)
	if err != nil {
		return nil, err
	}

	return s.importIntoDomain(user, domain, msg, func(z *happydns.Zone) error {
		// The first zone of a domain, or one overwritten, takes the
		// default TTL of its source; the first one has one in any case.
		if defaultTTL != 0 && (len(domain.ZoneHistory) == 0 || mode == happydns.ImportOverwrite) {
			z.DefaultTTL = defaultTTL
		} else if len(domain.ZoneHistory) == 0 {
			z.DefaultTTL = defaultZoneTTL
		}
		// Services without TTL of their own followed the default TTL of
		// their source, which the zone may not share: pin it.
		if defaultTTL != 0 && defaultTTL != z.DefaultTTL {
			for _, svcs := range services {
				for _, svc := range svcs {
					if svc.Ttl == 0 {
						svc.Ttl = defaultTTL
					}
				}
			}
		}

		previous := z.Services
		im := s.importer(domain.DomainName)
		zoneOrigin, zoneServices := splitOrigin(z.Services)
		addOrigin, addServices := splitOrigin(services)
		if mode == happydns.ImportOverwrite {
			z.Services = im.overwrite(zoneServices, addServices)
			// The zone now holds what was applied, not what a provider
			// may have missed.
			z.Partial = false
		} else {
			z.Services = im.merge(zoneServices, addServices)
		}
		if o := im.keepOrigin(zoneOrigin, addOrigin); o != nil {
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

// importer applies services to a zone under origin, reading the records of
// each service once.
type importer struct {
	*Service
	origin       string
	fingerprints map[*happydns.Service]fingerprint
}

// fingerprint tells apart the records of a service: by their data, and by
// their TTLs, the one of the service first. It also tells whether the
// service puts a CNAME on its subdomain, which leaves no room for other
// records there.
type fingerprint struct {
	data  []byte
	ttls  []uint32
	cname bool
}

func (s *Service) importer(origin string) *importer {
	return &importer{
		Service:      s,
		origin:       origin,
		fingerprints: map[*happydns.Service]fingerprint{},
	}
}

// fingerprint is the fingerprint of the records of svc, read once; with no
// data for a service giving no valid records.
func (im *importer) fingerprint(subdomain happydns.Subdomain, svc *happydns.Service) fingerprint {
	if fp, ok := im.fingerprints[svc]; ok {
		return fp
	}
	var fp fingerprint
	if svc.Service != nil {
		fp = im.fingerprintOf(subdomain, svc, happydns.ServiceRecords(svc.Service))
	}
	im.fingerprints[svc] = fp
	return fp
}

func (im *importer) fingerprintOf(subdomain happydns.Subdomain, svc *happydns.Service, rrs []happydns.Record) (fp fingerprint) {
	hash := sha1.New()
	fp.ttls = []uint32{svc.Ttl}
	for _, rr := range rrs {
		// The records of a service are named relative to its subdomain:
		// "" or "@" is the subdomain itself.
		if subdomain != "" && rr.Header().Rrtype == dns.TypeCNAME && (rr.Header().Name == "" || rr.Header().Name == "@") {
			fp.cname = true
		}
		rr = helpers.CopyRecord(rr)
		fp.ttls = append(fp.ttls, rr.Header().Ttl)
		rr.Header().Ttl = 0
		io.WriteString(hash, rr.String())
	}
	if len(rrs) > 0 {
		if err := im.validator.Validate(svc.Service, subdomain, happydns.Origin(im.origin)); err == nil {
			fp.data = hash.Sum(nil)
		}
	}
	return
}

// cname tells whether svc puts a CNAME on its subdomain.
func (im *importer) cname(subdomain happydns.Subdomain, svc *happydns.Service) bool {
	return im.fingerprint(subdomain, svc).cname
}

// sameData is the index in svcs of a service of the type of add giving the
// same records, whatever their TTLs, or -1; and whether their TTLs are the
// same too.
func (im *importer) sameData(svcs []*happydns.Service, subdomain happydns.Subdomain, add *happydns.Service) (int, bool) {
	fp := im.fingerprint(subdomain, add)
	if fp.data == nil {
		return -1, false
	}
	i := slices.IndexFunc(svcs, func(existing *happydns.Service) bool {
		return existing.Type == add.Type && bytes.Equal(im.fingerprint(subdomain, existing).data, fp.data)
	})
	return i, i >= 0 && slices.Equal(im.fingerprint(subdomain, svcs[i]).ttls, fp.ttls)
}

// sameAs is the index in svcs of a service of the type of add giving the
// same records, at the same TTLs, or -1.
func (im *importer) sameAs(svcs []*happydns.Service, subdomain happydns.Subdomain, add *happydns.Service) int {
	if i, sameTTL := im.sameData(svcs, subdomain, add); sameTTL {
		return i
	}
	return -1
}

// overwrite replaces the services of zone by those of the template. A
// service of the zone giving the same records, at the same TTLs, as one of
// the template stays in its place.
func (im *importer) overwrite(zone, template map[happydns.Subdomain][]*happydns.Service) map[happydns.Subdomain][]*happydns.Service {
	ret := map[happydns.Subdomain][]*happydns.Service{}
	for subdomain, svcs := range template {
		candidates := slices.Clone(zone[subdomain])
		for _, add := range svcs {
			if i := im.sameAs(candidates, subdomain, add); i >= 0 {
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
//   - giving the same records at other TTLs;
//   - of its type, when there is only one of its type per name;
//   - of a type it cannot stand next to, or that cannot stand next to it;
//   - all of its name, when it has to be alone there, as a CNAME;
//   - the one alone there, unless it can stand next to it.
func (im *importer) merge(zone, template map[happydns.Subdomain][]*happydns.Service) map[happydns.Subdomain][]*happydns.Service {
	ret := map[happydns.Subdomain][]*happydns.Service{}
	for subdomain, svcs := range zone {
		ret[subdomain] = slices.Clone(svcs)
	}

	for subdomain, svcs := range template {
		current := ret[subdomain]
		for _, add := range svcs {
			i, sameTTL := im.sameData(current, subdomain, add)
			if sameTTL {
				continue
			} else if i >= 0 {
				current = slices.Delete(current, i, i+1)
			}

			addR := im.restrictionsOf(add.Type)
			addAlone := addR.Alone || im.cname(subdomain, add)
			current = slices.DeleteFunc(current, func(existing *happydns.Service) bool {
				existingR := im.restrictionsOf(existing.Type)
				switch {
				case existing.Type == add.Type && addR.Single:
					return true
				case slices.Contains(addR.ExclusiveRR, existing.Type) || slices.Contains(existingR.ExclusiveRR, add.Type):
					return true
				case addAlone && !existingR.NearAlone:
					return true
				case (existingR.Alone || im.cname(subdomain, existing)) && !addR.NearAlone:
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
