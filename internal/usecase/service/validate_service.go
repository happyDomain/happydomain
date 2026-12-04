// This file is part of the happyDomain (R) project.
// Copyright (c) 2020-2025 happyDomain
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
	"crypto/sha1"
	"fmt"
	"io"
	"strings"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/helpers"
	"git.happydns.org/happyDomain/model"
)

// ValidateServiceUsecase verifies that a ServiceBody can produce at least one
// DNS record and computes a SHA-1 fingerprint of the resulting RDATA.
type ValidateServiceUsecase struct{}

// NewValidateServiceUsecase returns a new ValidateServiceUsecase.
func NewValidateServiceUsecase() *ValidateServiceUsecase {
	return &ValidateServiceUsecase{}
}

// Validate runs the check of svc, when it is a happydns.ServiceValidator,
// then calls svc.GetRecords with the given subdomain and origin.  It
// returns an error when no records are generated, otherwise it returns a
// SHA-1 hash of all record strings concatenated — suitable for change
// detection on the client side.
func (uc *ValidateServiceUsecase) Validate(svc happydns.ServiceBody, subdomain happydns.Subdomain, origin happydns.Origin) ([]byte, error) {
	if validator, ok := svc.(happydns.ServiceValidator); ok {
		if err := validator.Validate(string(subdomain), string(origin)); err != nil {
			return nil, happydns.ValidationError{Msg: err.Error()}
		}
	}

	rrs, err := svc.GetRecords(string(subdomain), 0, string(origin))
	if err != nil {
		return nil, fmt.Errorf("unable to retrieve records: %w", err)
	}

	if len(rrs) == 0 {
		return nil, fmt.Errorf("no record can be generated from your service.")
	}

	for _, rr := range rrs {
		if fields := helpers.EmptyRDataNames(rr); len(fields) > 0 {
			return nil, happydns.ValidationError{Msg: fmt.Sprintf("the %s record has no %s.", dns.TypeToString[rr.Header().Rrtype], strings.Join(fields, ", "))}
		}
	}

	hash := sha1.New()
	for _, rr := range rrs {
		io.WriteString(hash, rr.String())
	}

	return hash.Sum(nil), nil
}
