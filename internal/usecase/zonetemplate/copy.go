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

package zonetemplate

import (
	"encoding/json"
	"fmt"

	"github.com/miekg/dns"

	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	"git.happydns.org/happyDomain/model"
	"git.happydns.org/happyDomain/services/abstract"
)

// originTypes are the services holding the SOA and the NS records of the
// apex of a zone. They belong to the domain and its provider, so a template
// made from a zone or a zone file leaves them out; one added to a template
// afterwards replaces the origin of the zones it is applied to.
var originTypes = []string{"abstract.Origin", "abstract.NSOnlyOrigin"}

func isOrigin(subdomain happydns.Subdomain, s *happydns.Service) bool {
	if subdomain.Normalize() != "" {
		return false
	}
	for _, t := range originTypes {
		if s.Type == t {
			return true
		}
	}
	return false
}

// completeOrigin gives add, an origin applied to a zone, the parts of
// existing, the origin of the zone, it lacks: a lone NS keeps the SOA of the
// zone, a lone SOA its NS. The parts taken are copied, existing may be shared
// with the published zone.
func completeOrigin(existing, add *happydns.Service) {
	soa, ns := originParts(add.Service)
	zoneSOA, zoneNS := originParts(existing.Service)
	if soa == nil && zoneSOA != nil {
		soa = dns.Copy(zoneSOA).(*dns.SOA)
	}
	if len(ns) == 0 {
		for _, rr := range zoneNS {
			ns = append(ns, dns.Copy(rr).(*dns.NS))
		}
	}

	if soa == nil {
		add.Type, add.Service = "abstract.NSOnlyOrigin", &abstract.NSOnlyOrigin{NameServers: ns}
	} else {
		add.Type, add.Service = "abstract.Origin", &abstract.Origin{SOA: soa, NameServers: ns}
	}
}

func originParts(body happydns.ServiceBody) (*dns.SOA, []*dns.NS) {
	switch o := body.(type) {
	case *abstract.Origin:
		return o.SOA, o.NameServers
	case *abstract.NSOnlyOrigin:
		return nil, o.NameServers
	}
	return nil, nil
}

// origin is the origin of a zone, with the name it is under: "" or "@".
type origin struct {
	subdomain happydns.Subdomain
	service   *happydns.Service
}

// splitOrigin separates the origin of services, nil when they have none,
// from the other services. A zone has a single origin: any other is left
// out.
func splitOrigin(services map[happydns.Subdomain][]*happydns.Service) (*origin, map[happydns.Subdomain][]*happydns.Service) {
	var o *origin
	others := map[happydns.Subdomain][]*happydns.Service{}
	for subdomain, svcs := range services {
		for _, s := range svcs {
			if !isOrigin(subdomain, s) {
				others[subdomain] = append(others[subdomain], s)
			} else if o == nil {
				o = &origin{subdomain: subdomain, service: s}
			}
		}
	}
	return o, others
}

// keepOrigin is the origin of a zone once services are applied to it: the
// one applied, completed by the one of the zone, or else the one of the
// zone. The one of the zone stays when the one applied gives the same
// records.
func keepOrigin(zone, add *origin, fingerprint func(happydns.Subdomain, *happydns.Service) []byte) *origin {
	switch {
	case add == nil:
		return zone
	case zone == nil:
		return add
	}
	completeOrigin(zone.service, add.service)
	if sameAs([]*happydns.Service{zone.service}, zone.subdomain, add.service, fingerprint) >= 0 {
		return zone
	}
	return add
}

// withoutOrigin is services but for the origin of the zone.
func withoutOrigin(services map[happydns.Subdomain][]*happydns.Service) map[happydns.Subdomain][]*happydns.Service {
	_, others := splitOrigin(services)
	return others
}

func parseServices(msgs map[happydns.Subdomain][]*happydns.ServiceMessage) (map[happydns.Subdomain][]*happydns.Service, error) {
	services := map[happydns.Subdomain][]*happydns.Service{}
	for subdomain, svcs := range msgs {
		for _, msg := range svcs {
			s, err := serviceUC.ParseService(msg)
			if err != nil {
				return nil, fmt.Errorf("under %q, unable to parse service %s: %w", subdomain, msg.Type, err)
			}
			services[subdomain] = append(services[subdomain], s)
		}
	}
	return services, nil
}

// copyServices makes a deep copy of services for origin. The names of the
// services are relative to their origin: copied as they are, they name the
// domain they are applied to. Each copy is checked to give records under
// origin, and gets an id of its own.
func (s *Service) copyServices(services map[happydns.Subdomain][]*happydns.Service, origin string) (map[happydns.Subdomain][]*happydns.Service, error) {
	ret := map[happydns.Subdomain][]*happydns.Service{}
	for subdomain, svcs := range services {
		for _, orig := range svcs {
			c, err := s.copyService(subdomain, orig, origin)
			if err != nil {
				return nil, err
			}
			ret[subdomain] = append(ret[subdomain], c)
		}
	}
	return ret, nil
}

func (s *Service) copyService(subdomain happydns.Subdomain, orig *happydns.Service, origin string) (*happydns.Service, error) {
	raw, err := json.Marshal(orig)
	if err != nil {
		return nil, happydns.InternalError{Err: fmt.Errorf("unable to copy the service %s under %q: %w", orig.Type, subdomain, err), UserMessage: "Sorry, we are unable to copy the services."}
	}

	var msg happydns.ServiceMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		return nil, happydns.InternalError{Err: fmt.Errorf("unable to copy the service %s under %q: %w", orig.Type, subdomain, err), UserMessage: "Sorry, we are unable to copy the services."}
	}
	// A copy has never been published, and belongs to where it goes.
	msg.PropagatedAt = nil
	msg.OwnerId = nil

	c, err := serviceUC.ParseService(&msg)
	if err != nil {
		return nil, happydns.InternalError{Err: fmt.Errorf("unable to copy the service %s under %q: %w", orig.Type, subdomain, err), UserMessage: "Sorry, we are unable to copy the services."}
	}

	if err := s.identify(subdomain, c, origin); err != nil {
		return nil, err
	}
	return c, nil
}

// identify checks that service gives records under origin, and gives it an
// id of its own: an id of the fingerprint of its records could already be
// the one of another service, kept after its records changed.
func (s *Service) identify(subdomain happydns.Subdomain, service *happydns.Service, origin string) error {
	if service.Service == nil {
		return happydns.ValidationError{Msg: "Unable to parse the given service."}
	}

	if _, err := s.validator.Validate(service.Service, subdomain, happydns.Origin(origin)); err != nil {
		return happydns.ValidationError{Msg: fmt.Sprintf("The service %s of %s is invalid: %s", service.Type, displaySubdomain(subdomain), err.Error())}
	}

	id, err := happydns.NewRandomIdentifier()
	if err != nil {
		return happydns.InternalError{Err: fmt.Errorf("unable to identify the service %s under %q: %w", service.Type, subdomain, err), UserMessage: "Sorry, we are unable to copy the services."}
	}
	service.Id = id
	service.Domain = string(subdomain)
	return nil
}

func displaySubdomain(subdomain happydns.Subdomain) string {
	if subdomain == "" {
		return "the apex"
	}
	return fmt.Sprintf("%q", string(subdomain))
}
