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
	"testing"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/model"
)

// countingRR counts the reads of its header, made each time the records of
// its service are read.
type countingRR struct {
	*dns.A
	calls *int
}

func (rr countingRR) Header() *dns.RR_Header {
	*rr.calls++
	return rr.A.Header()
}

// countingBody stores a countingRR.
type countingBody struct {
	Record *countingRR
}

func (b countingBody) GetNbResources() int { return 1 }
func (b countingBody) GenComment() string  { return "" }

// noFingerprint gives no service a fingerprint: none is the same as another.
type noFingerprint struct{}

func (noFingerprint) Validate(happydns.ServiceBody, happydns.Subdomain, happydns.Origin) ([]byte, error) {
	return nil, nil
}

// merge reads the records of each service once, not once for each service
// of the template met.
func TestMergeReadsTheRecordsOnce(t *testing.T) {
	const n = 20
	calls := 0
	s := &Service{
		validator:      noFingerprint{},
		restrictionsOf: func(string) happydns.ServiceRestrictions { return happydns.ServiceRestrictions{} },
	}

	services := func(svctype string) []*happydns.Service {
		var ret []*happydns.Service
		for range n {
			ret = append(ret, &happydns.Service{ServiceMeta: happydns.ServiceMeta{Type: svctype}, Service: countingBody{&countingRR{A: &dns.A{Hdr: dns.RR_Header{Rrtype: dns.TypeA}}, calls: &calls}}})
		}
		return ret
	}
	zone := map[happydns.Subdomain][]*happydns.Service{"www": services("existing")}
	template := map[happydns.Subdomain][]*happydns.Service{"www": services("added")}

	s.merge(zone, template, "example.com.", s.fingerprinter("example.com."))
	if calls > 2*n {
		t.Errorf("merge of %d services into %d read the records %d times, want at most once each", n, n, calls)
	}
}
