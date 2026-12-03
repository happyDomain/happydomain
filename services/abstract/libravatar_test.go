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
	"sort"
	"testing"

	"github.com/miekg/dns"

	intsvc "git.happydns.org/happyDomain/internal/serviceanalyzer"
	"git.happydns.org/happyDomain/model"
	"git.happydns.org/happyDomain/services/abstract"
)

// analyzeLibravatar runs the zone analysis and returns the Libravatar
// services found, by subdomain.
func analyzeLibravatar(t *testing.T, zone ...string) map[happydns.Subdomain][]*abstract.LibravatarServer {
	t.Helper()

	records := make([]happydns.Record, len(zone))
	for i, s := range zone {
		rr, err := dns.NewRR(s)
		if err != nil {
			t.Fatalf("dns.NewRR(%q): %s", s, err)
		}
		records[i] = rr
	}

	services, _, err := intsvc.AnalyzeZone("example.com.", records)
	if err != nil {
		t.Fatalf("AnalyzeZone: %s", err)
	}

	found := map[happydns.Subdomain][]*abstract.LibravatarServer{}
	for dn, svcs := range services {
		for _, svc := range svcs {
			if lv, ok := svc.Service.(*abstract.LibravatarServer); ok {
				found[dn] = append(found[dn], lv)
			}
		}
	}
	return found
}

func srvStrings(lv *abstract.LibravatarServer) []string {
	ret := make([]string, len(lv.Records))
	for i, srv := range lv.Records {
		ret[i] = srv.Hdr.Name + " " + srv.Target
	}
	sort.Strings(ret)
	return ret
}

// The owner names are stored relative to the subdomain the service is
// attached to, like every other service, and the targets relative to the
// zone.
func TestLibravatarStoredNames(t *testing.T) {
	found := analyzeLibravatar(t,
		"_avatars._tcp.example.com. 3600 IN SRV 0 0 80 avatars.example.com.",
		"_avatars-sec._tcp.sub.example.com. 3600 IN SRV 0 0 443 avatars.example.com.",
	)

	want := map[happydns.Subdomain][]string{
		"":    {"_avatars._tcp avatars"},
		"sub": {"_avatars-sec._tcp avatars"},
	}

	if len(found) != len(want) {
		t.Fatalf("got Libravatar services on %d subdomains, want %d: %v", len(found), len(want), found)
	}
	for dn, records := range want {
		if len(found[dn]) != 1 {
			t.Fatalf("subdomain %q: got %d Libravatar services, want 1", dn, len(found[dn]))
		}
		got := srvStrings(found[dn][0])
		if len(got) != len(records) {
			t.Fatalf("subdomain %q: got records %v, want %v", dn, got, records)
		}
		for i := range records {
			if got[i] != records[i] {
				t.Errorf("subdomain %q: got record %q, want %q", dn, got[i], records[i])
			}
		}
	}
}

// The plain and the secure records of a subdomain belong to the same
// service, while two subdomains using the same avatar server each get their
// own.
func TestLibravatarGroupsBySubdomain(t *testing.T) {
	found := analyzeLibravatar(t,
		"_avatars._tcp.sub.example.com. 3600 IN SRV 0 0 80 avatars.example.org.",
		"_avatars-sec._tcp.sub.example.com. 3600 IN SRV 0 0 443 avatars.example.org.",
		"_avatars-sec._tcp.other.example.com. 3600 IN SRV 0 0 443 avatars.example.org.",
	)

	if len(found["sub"]) != 1 || len(found["sub"][0].Records) != 2 {
		t.Errorf("subdomain sub: want one service holding both records, got %v", found["sub"])
	}
	if len(found["other"]) != 1 || len(found["other"][0].Records) != 1 {
		t.Errorf("subdomain other: want one service holding one record, got %v", found["other"])
	}
	if len(found["sub"]) == 1 && len(found["other"]) == 1 && found["sub"][0] == found["other"][0] {
		t.Error("subdomains sub and other share the same service body")
	}
}
