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

package service

import (
	"encoding/json"
	"fmt"

	"git.happydns.org/happyDomain/model"
)

// Validator checks that a service gives records, and fingerprints them.
type Validator interface {
	Validate(svc happydns.ServiceBody, subdomain happydns.Subdomain, origin happydns.Origin) ([]byte, error)
}

// originTypes are the services holding the SOA and the NS records of the
// apex of a zone. They belong to the domain and its provider, so a template
// made from a zone or a zone file leaves them out; one added to a template
// afterwards replaces the origin of the zones it is applied to.
var originTypes = []string{"abstract.Origin", "abstract.NSOnlyOrigin"}

// IsOrigin tells whether s, under subdomain, is the origin of a zone.
func IsOrigin(subdomain happydns.Subdomain, s *happydns.Service) bool {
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

// WithoutOrigin is services but for the origin of the zone.
func WithoutOrigin(services map[happydns.Subdomain][]*happydns.Service) map[happydns.Subdomain][]*happydns.Service {
	ret := map[happydns.Subdomain][]*happydns.Service{}
	for subdomain, svcs := range services {
		for _, s := range svcs {
			if !IsOrigin(subdomain, s) {
				ret[subdomain] = append(ret[subdomain], s)
			}
		}
	}
	return ret
}

// CopyServices makes a deep copy of services for origin. The names of the
// services are relative to their origin: copied as they are, they name the
// domain they are applied to. Each copy is checked to give records under
// origin, and gets an id of its own.
func CopyServices(validator Validator, services map[happydns.Subdomain][]*happydns.Service, origin string) (map[happydns.Subdomain][]*happydns.Service, error) {
	ret := map[happydns.Subdomain][]*happydns.Service{}
	for subdomain, svcs := range services {
		for _, orig := range svcs {
			c, err := copyService(validator, subdomain, orig, origin)
			if err != nil {
				return nil, err
			}
			ret[subdomain] = append(ret[subdomain], c)
		}
	}
	return ret, nil
}

func copyService(validator Validator, subdomain happydns.Subdomain, orig *happydns.Service, origin string) (*happydns.Service, error) {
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

	c, err := ParseService(&msg)
	if err != nil {
		return nil, happydns.InternalError{Err: fmt.Errorf("unable to copy the service %s under %q: %w", orig.Type, subdomain, err), UserMessage: "Sorry, we are unable to copy the services."}
	}

	if err := Identify(validator, subdomain, c, origin); err != nil {
		return nil, err
	}
	return c, nil
}

// Identify checks that service gives records under origin, and gives it an
// id of its own: an id of the fingerprint of its records could already be
// the one of another service, kept after its records changed.
func Identify(validator Validator, subdomain happydns.Subdomain, service *happydns.Service, origin string) error {
	if service.Service == nil {
		return happydns.ValidationError{Msg: "Unable to parse the given service."}
	}

	if _, err := validator.Validate(service.Service, subdomain, happydns.Origin(origin)); err != nil {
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
