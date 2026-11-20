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

package checker_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/miekg/dns"

	checkerUC "git.happydns.org/happyDomain/internal/usecase/checker"
	"git.happydns.org/happyDomain/model"
	svcs "git.happydns.org/happyDomain/services"
)

func TestAutoFill_FullyQualifiedNames(t *testing.T) {
	alias, err := json.Marshal(svcs.Alias{Record: &dns.CNAME{
		Hdr:    dns.RR_Header{Rrtype: dns.TypeCNAME, Class: dns.ClassINET, Ttl: 3600},
		Target: "web",
	}})
	if err != nil {
		t.Fatal(err)
	}

	aliasId, _ := happydns.NewRandomIdentifier()
	unknown := &happydns.ServiceMessage{ServiceMeta: happydns.ServiceMeta{Type: "svcs.Unknown"}, Service: json.RawMessage(`{"x":1}`)}
	zone := &happydns.ZoneMessage{Services: map[happydns.Subdomain][]*happydns.ServiceMessage{
		"www": {{ServiceMeta: happydns.ServiceMeta{Id: aliasId, Type: "svcs.Alias", Domain: "www"}, Service: alias}},
		"old": {unknown},
	}}
	stored, _ := json.Marshal(zone)

	registerTestChecker("af_fqdn", &happydns.CheckerDefinition{
		Options: happydns.CheckerOptionsDocumentation{
			ServiceOpts: []happydns.CheckerOptionDocumentation{
				{Id: "service", AutoFill: happydns.AutoFillService},
				{Id: "zone", AutoFill: happydns.AutoFillZone},
			},
		},
	})
	afStore := newAutoFillStore()
	uid, did := idPtr(), idPtr()
	zoneId, _ := happydns.NewRandomIdentifier()
	afStore.domains[did.String()] = &happydns.Domain{Id: *did, Owner: *uid, DomainName: "example.com.", ZoneHistory: []happydns.Identifier{zoneId}}
	afStore.zones[zoneId.String()] = zone

	opts, err := checkerUC.NewCheckerOptionsUsecase(newOptionsStore(), afStore).GetAutoFillOptions("af_fqdn", happydns.CheckTarget{
		UserId:    uid.String(),
		DomainId:  did.String(),
		ServiceId: aliasId.String(),
	})
	if err != nil {
		t.Fatal(err)
	}

	svc := opts["service"].(*happydns.ServiceMessage)
	if s := string(svc.Service); !strings.Contains(s, `"www.example.com."`) || !strings.Contains(s, `"web.example.com."`) {
		t.Errorf("service names not fully qualified: %s", s)
	}
	if svc.Domain != "www" {
		t.Errorf("_domain changed: got %q", svc.Domain)
	}

	got := opts["zone"].(*happydns.ZoneMessage)
	if s := string(got.Services["www"][0].Service); !strings.Contains(s, `"web.example.com."`) {
		t.Errorf("zone names not fully qualified: %s", s)
	}
	if _, ok := got.Services["old"]; ok {
		t.Errorf("an undecodable service must be left out, got %v", got.Services["old"])
	}

	if after, _ := json.Marshal(zone); string(after) != string(stored) {
		t.Errorf("the stored zone was modified:\nbefore %s\nafter  %s", stored, after)
	}
}

// A service the user has not completed yet must not prevent its checks: it
// reaches the checker, which reports what is missing.
func TestAutoFill_UnfinishedService(t *testing.T) {
	registerTestChecker("af_unfinished", &happydns.CheckerDefinition{
		Options: happydns.CheckerOptionsDocumentation{
			ServiceOpts: []happydns.CheckerOptionDocumentation{
				{Id: "service", AutoFill: happydns.AutoFillService},
			},
		},
	})

	// MXs requires at least one server.
	svcId, _ := happydns.NewRandomIdentifier()
	zone := &happydns.ZoneMessage{Services: map[happydns.Subdomain][]*happydns.ServiceMessage{
		"": {{ServiceMeta: happydns.ServiceMeta{Id: svcId, Type: "svcs.MXs"}, Service: json.RawMessage(`{}`)}},
	}}

	afStore := newAutoFillStore()
	uid, did := idPtr(), idPtr()
	zoneId, _ := happydns.NewRandomIdentifier()
	afStore.domains[did.String()] = &happydns.Domain{Id: *did, Owner: *uid, DomainName: "example.com.", ZoneHistory: []happydns.Identifier{zoneId}}
	afStore.zones[zoneId.String()] = zone

	opts, err := checkerUC.NewCheckerOptionsUsecase(newOptionsStore(), afStore).GetAutoFillOptions("af_unfinished", happydns.CheckTarget{
		UserId:    uid.String(),
		DomainId:  did.String(),
		ServiceId: svcId.String(),
	})
	if err != nil {
		t.Fatal(err)
	}

	svc, ok := opts["service"].(*happydns.ServiceMessage)
	if !ok {
		t.Fatalf("service not auto-filled: %v", opts)
	}
	if svc.Type != "svcs.MXs" || string(svc.Service) != `{"mx":null}` {
		t.Errorf("got %s %s, want svcs.MXs {\"mx\":null}", svc.Type, svc.Service)
	}
}

// A service that cannot be decoded makes its checks fail rather than reach the
// checker with relative names, and an older version of it from the history
// must not be used instead.
func TestAutoFill_UndecodableService(t *testing.T) {
	registerTestChecker("af_undecodable", &happydns.CheckerDefinition{
		Options: happydns.CheckerOptionsDocumentation{
			ServiceOpts: []happydns.CheckerOptionDocumentation{
				{Id: "service", AutoFill: happydns.AutoFillService},
				{Id: "zone", AutoFill: happydns.AutoFillZone},
			},
		},
	})

	svcId, _ := happydns.NewRandomIdentifier()
	wip := &happydns.ZoneMessage{Services: map[happydns.Subdomain][]*happydns.ServiceMessage{
		"": {{ServiceMeta: happydns.ServiceMeta{Id: svcId, Type: "svcs.Unknown"}, Service: json.RawMessage(`{"x":1}`)}},
	}}
	published := &happydns.ZoneMessage{Services: map[happydns.Subdomain][]*happydns.ServiceMessage{
		"": {{ServiceMeta: happydns.ServiceMeta{Id: svcId, Type: "svcs.MXs"}, Service: json.RawMessage(`{}`)}},
	}}

	afStore := newAutoFillStore()
	uid, did := idPtr(), idPtr()
	wipId, _ := happydns.NewRandomIdentifier()
	publishedId, _ := happydns.NewRandomIdentifier()
	afStore.domains[did.String()] = &happydns.Domain{Id: *did, Owner: *uid, DomainName: "example.com.", ZoneHistory: []happydns.Identifier{wipId, publishedId}}
	afStore.zones[wipId.String()] = wip
	afStore.zones[publishedId.String()] = published

	opts, err := checkerUC.NewCheckerOptionsUsecase(newOptionsStore(), afStore).GetAutoFillOptions("af_undecodable", happydns.CheckTarget{
		UserId:    uid.String(),
		DomainId:  did.String(),
		ServiceId: svcId.String(),
	})
	if err == nil {
		t.Fatalf("expected an error, got %v", opts)
	}
}
