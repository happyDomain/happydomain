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

package abstract_test

import (
	"testing"

	happydns "git.happydns.org/happyDomain/model"
	"git.happydns.org/happyDomain/services/abstract"
)

func namedMTASTS() *abstract.MTASTS {
	return &abstract.MTASTS{
		Mode:        "enforce",
		MX:          []string{"mail.example.com"},
		Record:      mkTXT("_mta-sts", "v=STSv1; id=1"),
		PolicyCNAME: mkCNAME("mta-sts", "happydomain.example.com."),
	}
}

func namedEmailAutoConfig() *abstract.EmailAutoConfig {
	return &abstract.EmailAutoConfig{
		IncomingSRV:       mkSRV("_imaps._tcp", 993, "imap.example.com."),
		OutgoingSRV:       mkSRV("_submissions._tcp", 465, "smtp.example.com."),
		AutoconfigCNAME:   mkCNAME("autoconfig", "happydomain.example.com."),
		AutodiscoverCNAME: mkCNAME("autodiscover", "happydomain.example.com."),
		AutodiscoverSRV:   mkSRV("_autodiscover._tcp", 443, "happydomain.example.com."),
	}
}

// The records of these services never sit on the subdomain of the service:
// one with no owner name is refused rather than published there.
func TestValidate_RefusesUnnamedRecords(t *testing.T) {
	unnamed := map[string]happydns.ServiceValidator{}

	for name, unname := range map[string]func(*abstract.MTASTS){
		"MTA-STS TXT":   func(s *abstract.MTASTS) { s.Record.Hdr.Name = "" },
		"MTA-STS CNAME": func(s *abstract.MTASTS) { s.PolicyCNAME.Hdr.Name = "" },
	} {
		s := namedMTASTS()
		unname(s)
		unnamed[name] = s
	}

	for name, unname := range map[string]func(*abstract.EmailAutoConfig){
		"incoming SRV":       func(s *abstract.EmailAutoConfig) { s.IncomingSRV.Hdr.Name = "" },
		"outgoing SRV":       func(s *abstract.EmailAutoConfig) { s.OutgoingSRV.Hdr.Name = "" },
		"autoconfig CNAME":   func(s *abstract.EmailAutoConfig) { s.AutoconfigCNAME.Hdr.Name = "" },
		"autodiscover CNAME": func(s *abstract.EmailAutoConfig) { s.AutodiscoverCNAME.Hdr.Name = "" },
		"autodiscover SRV":   func(s *abstract.EmailAutoConfig) { s.AutodiscoverSRV.Hdr.Name = "" },
	} {
		s := namedEmailAutoConfig()
		unname(s)
		unnamed[name] = s
	}

	bimi := withRecord(hostedBIMI([]byte(testLogo), nil), "example.com")
	bimi.Record.Hdr.Name = ""
	unnamed["BIMI TXT"] = bimi

	bimiCNAME := withRecord(hostedBIMI([]byte(testLogo), nil), "example.com")
	bimiCNAME.HostCNAME.Hdr.Name = ""
	unnamed["BIMI CNAME"] = bimiCNAME

	// Without a logo the TXT is not checked, its name is.
	unnamed["BIMI TXT, no logo"] = &abstract.BIMI{Record: mkTXT("", "v=BIMI1; l=https://elsewhere.example.net/logo.svg")}

	for name, s := range unnamed {
		if err := s.Validate("", "example.com."); err == nil {
			t.Errorf("%s: Validate accepts a record with no owner name", name)
		}
	}
}

func TestValidate_AcceptsNamedRecords(t *testing.T) {
	for name, s := range map[string]happydns.ServiceValidator{
		"MTA-STS":         namedMTASTS(),
		"MTA-STS, empty":  &abstract.MTASTS{Mode: "none"},
		"EmailAutoConfig": namedEmailAutoConfig(),
		"BIMI":            withRecord(hostedBIMI([]byte(testLogo), nil), "example.com"),
	} {
		if err := s.Validate("", "example.com."); err != nil {
			t.Errorf("%s: Validate: %v", name, err)
		}
	}
}

// "@" names the subdomain of the service as an empty name does: a record
// named so is refused too.
func TestValidate_RefusesApexNamedRecords(t *testing.T) {
	mtasts := namedMTASTS()
	mtasts.Record.Hdr.Name = "@"

	autoconfig := namedEmailAutoConfig()
	autoconfig.IncomingSRV.Hdr.Name = "@"

	bimi := withRecord(hostedBIMI([]byte(testLogo), nil), "example.com")
	bimi.Record.Hdr.Name = "@"

	for name, s := range map[string]happydns.ServiceValidator{
		"MTA-STS TXT":  mtasts,
		"incoming SRV": autoconfig,
		"BIMI TXT":     bimi,
	} {
		if err := s.Validate("", "example.com."); err == nil {
			t.Errorf("%s: Validate accepts a record named \"@\"", name)
		}
	}
}
