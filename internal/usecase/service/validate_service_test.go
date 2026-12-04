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

package service_test

import (
	"errors"
	"testing"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/usecase/service"
	"git.happydns.org/happyDomain/model"
	svcs "git.happydns.org/happyDomain/services"
)

func TestValidate_RefusesEmptyRDataName(t *testing.T) {
	alias := &svcs.Alias{Record: &dns.CNAME{Hdr: dns.RR_Header{Rrtype: dns.TypeCNAME, Class: dns.ClassINET}}}

	_, err := service.NewValidateServiceUsecase().Validate(alias, "www", "example.com.")
	if err == nil {
		t.Fatal("a CNAME without target must be refused")
	}

	var verr happydns.ValidationError
	if !errors.As(err, &verr) {
		t.Errorf("expected a ValidationError, got %T: %s", err, err)
	}
}

func TestValidate_AcceptsFilledRDataName(t *testing.T) {
	alias := &svcs.Alias{Record: &dns.CNAME{Hdr: dns.RR_Header{Rrtype: dns.TypeCNAME, Class: dns.ClassINET}, Target: "web"}}

	if _, err := service.NewValidateServiceUsecase().Validate(alias, "www", "example.com."); err != nil {
		t.Errorf("a CNAME with a target must be accepted, got %s", err)
	}
}

// checkedBody gives no record, and is refused by its own check.
type checkedBody struct {
	domain, origin string
}

func (b *checkedBody) GetNbResources() int { return 0 }
func (b *checkedBody) GenComment() string  { return "" }
func (b *checkedBody) GetRecords(string, uint32, string) ([]happydns.Record, error) {
	return nil, nil
}
func (b *checkedBody) Validate(domain, origin string) error {
	b.domain, b.origin = domain, origin
	return errors.New("the check refuses it")
}

// The check of a service comes first, with its own message, and answers as a
// ValidationError.
func TestValidate_CallsTheServiceValidator(t *testing.T) {
	body := &checkedBody{}

	_, err := service.NewValidateServiceUsecase().Validate(body, "www", "example.com.")

	var verr happydns.ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("expected a ValidationError, got %T: %v", err, err)
	}
	if verr.Msg != "the check refuses it" {
		t.Errorf("message = %q; want the one of the check", verr.Msg)
	}
	if body.domain != "www" || body.origin != "example.com." {
		t.Errorf("Validate(%q, %q); want the subdomain and the origin", body.domain, body.origin)
	}
}
