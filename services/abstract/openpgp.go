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

package abstract

import (
	"fmt"
	"strings"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/helpers"
	svc "git.happydns.org/happyDomain/internal/serviceanalyzer"
	"git.happydns.org/happyDomain/model"
)

type OpenPGP struct {
	Username string          `json:"username,omitempty"`
	Record   *dns.OPENPGPKEY `json:"openpgpkey"`
}

func (s *OpenPGP) GetNbResources() int {
	return 1
}

func (s *OpenPGP) GenComment() string {
	return fmt.Sprintf("%s", s.Username)
}

func (s *OpenPGP) EnrichFromPrevious(old happydns.ServiceBody) {
	if prev, ok := old.(*OpenPGP); ok && s.Username == "" && s.Record != nil && usernameNames(prev.Username, s.Record.Hdr.Name) {
		s.Username = prev.Username
	}
}

func (s *OpenPGP) GetRecords(domain string, ttl uint32, origin string) ([]happydns.Record, error) {
	if s.Record == nil {
		return nil, fmt.Errorf("no OPENPGPKEY record defined")
	}

	return []happydns.Record{s.Record}, nil
}

// Validate checks that the hash of the username prefixes the name of the
// record: the key sits on the domain of the address.
func (s *OpenPGP) Validate(domain, origin string) error {
	if s.Record != nil && s.Username != "" && !usernameNames(s.Username, s.Record.Hdr.Name) {
		return fmt.Errorf("the record is not named after the username %q", s.Username)
	}
	return nil
}

// usernameNames tells whether the hash of username is the first label of
// name: a username given to a record named for another would make it
// refused.
func usernameNames(username, name string) bool {
	identifier := helpers.EmailIdentifier(username)
	label, _, _ := strings.Cut(name, ".")
	// DNS names are case-insensitive, the hex of the hash as well.
	return username != "" && strings.EqualFold(label, identifier)
}

type SMimeCert struct {
	Username string      `json:"username,omitempty"`
	Record   *dns.SMIMEA `json:"smimea"`
}

func (s *SMimeCert) GetNbResources() int {
	return 1
}

func (s *SMimeCert) GenComment() string {
	return fmt.Sprintf("%s", s.Username)
}

func (s *SMimeCert) EnrichFromPrevious(old happydns.ServiceBody) {
	if prev, ok := old.(*SMimeCert); ok && s.Username == "" && s.Record != nil && usernameNames(prev.Username, s.Record.Hdr.Name) {
		s.Username = prev.Username
	}
}

func (s *SMimeCert) GetRecords(domain string, ttl uint32, origin string) ([]happydns.Record, error) {
	if s.Record == nil {
		return nil, fmt.Errorf("no SMIMEA record defined")
	}

	return []happydns.Record{s.Record}, nil
}

func (s *SMimeCert) Validate(domain, origin string) error {
	if s.Record != nil && s.Username != "" && !usernameNames(s.Username, s.Record.Hdr.Name) {
		return fmt.Errorf("the record is not named after the username %q", s.Username)
	}
	return nil
}

func openpgpkey_analyze(a *svc.Analyzer) (err error) {
	for _, record := range a.SearchRR(svc.AnalyzerRecordFilter{Type: dns.TypeOPENPGPKEY, Contains: "._openpgpkey."}) {
		if record.Header().Rrtype == dns.TypeOPENPGPKEY {
			domain := record.Header().Name
			domain = domain[strings.Index(domain, "._openpgpkey")+13:]

			err = a.UseRR(
				record,
				domain,
				&OpenPGP{
					Record: helpers.RRRelativeSubdomain(record, a.GetOrigin(), domain).(*dns.OPENPGPKEY),
				},
			)
			if err != nil {
				return
			}
		}
	}
	return
}

func smimea_analyze(a *svc.Analyzer) (err error) {
	for _, record := range a.SearchRR(svc.AnalyzerRecordFilter{Type: dns.TypeSMIMEA, Contains: "._smimecert."}) {
		if record.Header().Rrtype == dns.TypeSMIMEA {
			domain := record.Header().Name
			domain = domain[strings.Index(domain, "._smimecert")+12:]

			err = a.UseRR(
				record,
				domain,
				&SMimeCert{
					Record: helpers.RRRelativeSubdomain(record, a.GetOrigin(), domain).(*dns.SMIMEA),
				},
			)
			if err != nil {
				return
			}
		}
	}

	return nil
}

func init() {
	svc.RegisterService(
		func() happydns.ServiceBody {
			return &OpenPGP{}
		},
		openpgpkey_analyze,
		happydns.ServiceInfos{
			Name:        "PGP Key",
			Family:      happydns.SERVICE_FAMILY_ABSTRACT,
			Categories: []string{
				"email",
			},
			RecordTypes: []uint16{
				dns.TypeOPENPGPKEY,
			},
			Restrictions: happydns.ServiceRestrictions{
				NearAlone: true,
				NeedTypes: []uint16{
					dns.TypeOPENPGPKEY,
				},
			},
		},
		1,
	)
	svc.RegisterService(
		func() happydns.ServiceBody {
			return &SMimeCert{}
		},
		smimea_analyze,
		happydns.ServiceInfos{
			Name:        "SMimeCert",
			Family:      happydns.SERVICE_FAMILY_ABSTRACT,
			Categories: []string{
				"email",
			},
			RecordTypes: []uint16{
				dns.TypeSMIMEA,
			},
			Restrictions: happydns.ServiceRestrictions{
				NearAlone: true,
				NeedTypes: []uint16{
					dns.TypeSMIMEA,
				},
			},
		},
		1,
	)
}
