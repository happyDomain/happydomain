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

package orchestrator_test

import (
	"testing"
	"time"

	"git.happydns.org/happyDomain/internal/serviceanalyzer"
	"git.happydns.org/happyDomain/internal/usecase/orchestrator"
	"git.happydns.org/happyDomain/model"
	_ "git.happydns.org/happyDomain/services"
)

const propagationOrigin = `@ 3600 IN SOA ns1.example.com. admin.example.com. 1 7200 3600 1209600 120
@ 3600 IN NS ns1.example.com.
`

// Resolvers cache a name and type whole: an unchanged service beside a
// changed one must not shorten the wait of the latter.
func TestSetPropagationTimes(t *testing.T) {
	provider := parseRecords(t, propagationOrigin+`www 600 IN A 192.0.2.1
same 600 IN A 192.0.2.2
svc 300 IN HTTPS 1 . alpn=h2
svc 900 IN HTTPS 2 . alpn=h3
split 300 IN HTTPS 1 . alpn=h2
split 900 IN HTTPS 2 . alpn=h2
kin 86400 IN HTTPS 1 . alpn=h2
kin 300 IN HTTPS 2 . alpn=h2
kin 300 IN HTTPS 3 . alpn=h2
beside 300 IN HTTPS 1 . alpn=h2
mail 300 IN MX 10 a
mail 86400 IN MX 20 b
`)
	newServices, ttl, err := serviceanalyzer.AnalyzeZone("example.com.", parseRecords(t, propagationOrigin+`www 600 IN A 192.0.2.9
same 600 IN A 192.0.2.2
added 600 IN A 192.0.2.3
svc 300 IN HTTPS 1 . alpn=h2
svc 900 IN HTTPS 3 . alpn=h3
split 600 IN HTTPS 1 . alpn=h3
kin 86400 IN HTTPS 1 . alpn=h2
kin 300 IN HTTPS 4 . alpn=h3
kin 300 IN HTTPS 5 . alpn=h3
beside 300 IN HTTPS 1 . alpn=h2
beside 300 IN HTTPS 2 . alpn=h3
mail 300 IN MX 10 a
mail 86400 IN MX 30 c
`))
	if err != nil {
		t.Fatal(err)
	}

	publish := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	orchestrator.SetPropagationTimes(newServices, provider, "example.com.", ttl, publish)

	at := func(seconds int) *time.Time {
		t := publish.Add(time.Duration(seconds) * time.Second)
		return &t
	}
	for _, tc := range []struct {
		name      string
		subdomain happydns.Subdomain
		rdata     string
		want      *time.Time
	}{
		{"changed", "www", "192.0.2.9", at(600)},
		{"unchanged", "same", "192.0.2.2", nil},
		{"added", "added", "192.0.2.3", at(120)},
		{"unchanged among several", "svc", "h2", nil},
		{"changed among several", "svc", "h3", at(900)},
		{"changed from one of several", "split", "h3", at(900)},
		{"changed beside an unchanged one", "kin", "4 .", at(86400)},
		{"unchanged beside an added one", "beside", "h2", nil},
		{"added beside an unchanged one", "beside", "h3", at(300)},
		// Resolvers keep each record for its own TTL, the longest of the
		// service even when it follows the default.
		{"changed, with a record over the default", "mail", "30 c", at(86400)},
	} {
		svc := serviceGiving(t, newServices, tc.subdomain, tc.rdata)
		got := svc.PropagatedAt
		if (got == nil) != (tc.want == nil) || (got != nil && !got.Equal(*tc.want)) {
			t.Errorf("%s: propagated at %v, want %v", tc.name, got, tc.want)
		}
	}
}
