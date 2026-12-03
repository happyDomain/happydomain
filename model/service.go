// This file is part of the happyDomain (R) project.
// Copyright (c) 2020-2024 happyDomain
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

package happydns

import (
	"cmp"
	"encoding/json"
	"slices"
	"time"
)

type Service struct {
	ServiceMeta
	Service ServiceBody `json:"Service"`
}

func (msg *Service) Meta() *ServiceMeta {
	return &msg.ServiceMeta
}

// Continue gives the service the identity of old, which it replaces: its id,
// so that what refers to it, such as the configuration of its checkers,
// follows, the comment and aliases of the user, and what its body does not
// give (see MetadataEnricher). Its owner, TTL and when it was propagated are
// left to the caller.
func (msg *Service) Continue(old *Service) {
	msg.Id = old.Id
	msg.UserComment = old.UserComment
	msg.Aliases = slices.Clone(old.Aliases)
	if enricher, ok := msg.Service.(MetadataEnricher); ok {
		enricher.EnrichFromPrevious(old.Service)
	}
}

// MarshalJSON computes Comment and NbResources from Service just before
// serialization so that these derived fields are always fresh.
func (s *Service) MarshalJSON() ([]byte, error) {
	if s.Service != nil {
		s.Comment, s.NbResources = safeGenDerived(s.Service)
	}

	type serviceAlias Service
	return json.Marshal((*serviceAlias)(s))
}

// safeGenDerived calls GenComment/GetNbResources but tolerates a panic from
// a service body whose inner pointers are nil (e.g. data parsed from a
// truncated/legacy backup payload), so that persisting the surrounding zone
// still succeeds.
func safeGenDerived(b ServiceBody) (comment string, nb int) {
	defer func() { _ = recover() }()
	return b.GenComment(), b.GetNbResources()
}

// ServiceBody represents a service provided by one or more DNS record.
//
// A body stores exactly the records it publishes (see ServiceRecords), in its
// fields encoding/json serializes, their owners relative to the subdomain the
// service sits on: empty for the subdomain itself. An optional record, in a
// field tagged omitempty, is nil when left unfilled, never a stub (see
// DropStubRecords).
type ServiceBody interface {
	// GetNbResources get the number of main Resources contains in the Service.
	GetNbResources() int

	// GenComment sum up the content of the Service, in a small usefull string.
	GenComment() string
}

// ServiceValidator is implemented by ServiceBody types that check their
// content against where they sit, which their records do not tell. Validate
// is called before the service is saved; its error is shown to the user.
type ServiceValidator interface {
	// Validate checks the body for the service on domain, relative to
	// origin as a Subdomain is (empty for origin itself, never a FQDN):
	// use helpers.DomainFQDN(domain, origin) to get the full name.
	Validate(domain, origin string) error
}

// MetadataEnricher is implemented by ServiceBody types that store fields
// not derivable from DNS records alone. After re-analysis, or when a service
// applied to a zone replaces one, EnrichFromPrevious is called on the new
// service body with the previous instance of the same type. It fills only
// the fields the new body lacks: one applied from a template brings its own.
type MetadataEnricher interface {
	EnrichFromPrevious(old ServiceBody)
}

// PublishedTTL gives the TTL a record of s stored with ttl is published at:
// its own, else the TTL of s, else defaultTTL, the default TTL of the zone.
func (s *Service) PublishedTTL(ttl, defaultTTL uint32) uint32 {
	return cmp.Or(ttl, s.Ttl, defaultTTL)
}

// SetTTL makes s follow ttl, 0 being defaultTTL, the default TTL of the
// zone, while each record stays published at the TTL it was: a record at
// the new TTL follows it, any other keeps its own. With defaultTTL 0
// (unknown, an edit), a record following s keeps following it.
func (s *Service) SetTTL(ttl, defaultTTL uint32) {
	follow := cmp.Or(ttl, defaultTTL)
	EachRecord(s.Service, func(rr Record) {
		published := s.PublishedTTL(rr.Header().Ttl, defaultTTL)
		if published == follow {
			published = 0
		}
		rr.Header().Ttl = published
	})
	s.Ttl = ttl
}

// SPFContributor is implemented by services that contribute SPF directives.
// When multiple services implement this interface for the same domain, their
// directives are merged into a single SPF TXT record (RFC 7208 requires
// exactly one SPF record per domain).
type SPFContributor interface {
	// GetSPFDirectives returns the SPF directives this service contributes
	// (e.g. "include:_spf.google.com", "ip4:203.0.113.0/24").
	// The "v=spf1" prefix and "all" mechanism must NOT be included.
	GetSPFDirectives() []string

	// GetSPFAllPolicy returns the desired "all" policy (e.g. "~all", "-all").
	// Return "" if the service has no opinion; the default is "~all".
	GetSPFAllPolicy() string
}

// ServiceMeta holds the metadata associated to a Service.
type ServiceMeta struct {
	// Type is the string representation of the Service's type.
	Type string `json:"_svctype" binding:"required" readonly:"true"`

	// Id is the Service's identifier.
	Id Identifier `json:"_id,omitempty" swaggertype:"string" readonly:"true"`

	// OwnerId is the User's identifier for the current Service.
	OwnerId Identifier `json:"_ownerid,omitempty" swaggertype:"string"`

	// Domain contains the abstract domain where this Service relates.
	Domain string `json:"_domain" validate:"required"`

	// Ttl contains the specific TTL for the underlying Resources.
	Ttl uint32 `json:"_ttl" validate:"required"`

	// Comment is a string that helps user to distinguish the Service.
	Comment string `json:"_comment,omitempty"`

	// UserComment is a supplementary string defined by the user to
	// distinguish the Service.
	UserComment string `json:"_mycomment,omitempty"`

	// Aliases exposes the aliases defined on this Service.
	Aliases []string `json:"_aliases,omitempty"`

	// NbResources holds the number of Resources stored inside this Service.
	NbResources int `json:"_tmp_hint_nb" validate:"required"`

	// PropagatedAt is the estimated time at which the last published changes
	// for this service will be fully propagated (old cached records expired).
	PropagatedAt *time.Time `json:"_propagated_at,omitempty" format:"date-time"`
}

// ServiceCombined combined ServiceMeta + Service
type ServiceMessage struct {
	ServiceMeta
	Service json.RawMessage `json:"Service" swaggertype:"object"`
}

func (msg *ServiceMessage) Meta() *ServiceMeta {
	return &msg.ServiceMeta
}

type ServiceRecord struct {
	Type   string `json:"type"`
	String string `json:"str"`
	RR     Record `json:"rr,omitempty"`
}

type ServiceUsecase interface {
	ValidateService(ServiceBody, Subdomain, Origin) ([]byte, error)
}
