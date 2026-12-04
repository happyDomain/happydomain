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

package database

import (
	"encoding/json"
	"testing"

	"git.happydns.org/happyDomain/model"
	"git.happydns.org/happyDomain/services/abstract"
)

// A Server body as an editor stored it before migrateFrom15: the A record is
// the stub it was given, left unfilled, the AAAA is filled in.
const serverWithStub = `{"A":{"Hdr":{"Name":"","Rrtype":1,"Class":1,"Ttl":0,"Rdlength":0},"A":""},"AAAA":{"Hdr":{"Name":"","Rrtype":28,"Class":1,"Ttl":0,"Rdlength":0},"AAAA":"2001:db8::1"}}`

// An unknown service type is kept as it is.
const unknownBody = `{"whatever":1}`

func stubServices() map[happydns.Subdomain][]*happydns.ServiceMessage {
	return map[happydns.Subdomain][]*happydns.ServiceMessage{
		"www": {
			{ServiceMeta: happydns.ServiceMeta{Type: "abstract.Server"}, Service: json.RawMessage(serverWithStub)},
			{ServiceMeta: happydns.ServiceMeta{Type: "abstract.Unknown"}, Service: json.RawMessage(unknownBody)},
		},
	}
}

// checkServer fails unless raw is a Server body with no A record and the AAAA
// record it was stored with.
func checkServer(t *testing.T, what string, raw json.RawMessage) {
	t.Helper()

	var body abstract.Server
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("%s: decode %s: %v", what, raw, err)
	}
	if body.A != nil {
		t.Errorf("%s: the stub A record is still stored: %s", what, raw)
	}
	if body.AAAA == nil || body.AAAA.AAAA.String() != "2001:db8::1" {
		t.Errorf("%s: the AAAA record is lost: %s", what, raw)
	}
}

func TestMigrateFrom15DropsStubsFromZones(t *testing.T) {
	s := &KVStorage{db: newFakeKV()}
	id := happydns.Identifier([]byte("zone"))
	if err := s.db.Put(zonePrimaryKey(id), &happydns.ZoneMessage{ZoneMeta: happydns.ZoneMeta{Id: id}, Services: stubServices()}); err != nil {
		t.Fatalf("put zone: %v", err)
	}

	if err := migrateFrom15(s); err != nil {
		t.Fatalf("migrateFrom15: %v", err)
	}

	z, err := s.GetZone(id)
	if err != nil {
		t.Fatalf("GetZone: %v", err)
	}
	checkServer(t, "zone", z.Services["www"][0].Service)
	if got := string(z.Services["www"][1].Service); got != unknownBody {
		t.Errorf("the unknown service became %s", got)
	}
}

func TestMigrateFrom15DropsStubsFromZoneTemplates(t *testing.T) {
	s := &KVStorage{db: newFakeKV()}
	id := happydns.Identifier([]byte("template"))
	if err := s.db.Put(zonetplPrimaryKey(id), &happydns.ZoneTemplateMessage{ZoneTemplateMeta: happydns.ZoneTemplateMeta{Id: id}, Services: stubServices()}); err != nil {
		t.Fatalf("put template: %v", err)
	}

	if err := migrateFrom15(s); err != nil {
		t.Fatalf("migrateFrom15: %v", err)
	}

	tpl, err := s.GetZoneTemplate(id)
	if err != nil {
		t.Fatalf("GetZoneTemplate: %v", err)
	}
	checkServer(t, "template", tpl.Services["www"][0].Service)
}
