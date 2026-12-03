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

package zone_test

import (
	"encoding/json"
	"testing"

	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	"git.happydns.org/happyDomain/model"
	_ "git.happydns.org/happyDomain/services"
)

// Services sent under "@" must be stored at the root, where lookups search them.
func TestParseZoneNormalizesRoot(t *testing.T) {
	id := happydns.Identifier{1, 2, 3, 4}

	var msg happydns.ZoneMessage
	if err := json.Unmarshal([]byte(`{"services":{"@":[{"_svctype":"svcs.Alias","_id":"`+id.String()+`","_domain":"","_ttl":3600,`+
		`"Service":{"cname":{"Hdr":{"Name":"","Rrtype":5,"Class":1,"Ttl":3600},"Target":"target.example.org."}}}]}}`), &msg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	zone, err := zoneUC.ParseZone(&msg)
	if err != nil {
		t.Fatalf("ParseZone: %v", err)
	}

	if _, ok := zone.Services["@"]; ok {
		t.Errorf("services kept under %q", "@")
	}
	if _, svc := zone.FindSubdomainService("", id); svc == nil {
		t.Errorf("service sent under %q not found at the root", "@")
	}
}
