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

package helpers

import (
	"errors"
	"testing"

	"github.com/miekg/dns"
)

func TestParseRecord_NoRecord(t *testing.T) {
	for _, input := range []string{"", "   ", "; only a comment", "\n\n"} {
		rr, err := ParseRecord(input, "example.com.")
		if !errors.Is(err, ErrNoRecord) {
			t.Errorf("ParseRecord(%q) = %v, %v; want ErrNoRecord", input, rr, err)
		}
	}
}

func TestParseRelativeRecord(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		origin   string
		wantName string
		wantErr  error
	}{
		{name: "relative name", input: "www 3600 IN A 192.0.2.1", origin: "example.com.", wantName: "www"},
		{name: "apex as @", input: "@ 3600 IN A 192.0.2.1", origin: "example.com.", wantName: ""},
		{name: "apex as FQDN", input: "example.com. 3600 IN A 192.0.2.1", origin: "example.com.", wantName: ""},
		{name: "subdomain as FQDN", input: "a.b.example.com. 3600 IN A 192.0.2.1", origin: "example.com.", wantName: "a.b"},
		{name: "wildcard", input: "*.example.com. 3600 IN A 192.0.2.1", origin: "example.com.", wantName: "*"},
		{name: "origin without final dot", input: "www.example.com. 3600 IN A 192.0.2.1", origin: "example.com", wantName: "www"},
		{name: "owner in another case", input: "WWW.Example.COM. 3600 IN A 192.0.2.1", origin: "example.com.", wantName: "WWW"},
		{name: "relative owner in upper case", input: "WWW 3600 IN A 192.0.2.1", origin: "example.com.", wantName: "WWW"},
		{name: "origin in another case", input: "www.example.com. 3600 IN A 192.0.2.1", origin: "Example.COM.", wantName: "www"},
		{name: "other domain", input: "www.example.org. 3600 IN A 192.0.2.1", origin: "example.com.", wantErr: ErrRecordOutsideOrigin},
		{name: "domain sharing a suffix", input: "badexample.com. 3600 IN A 192.0.2.1", origin: "example.com.", wantErr: ErrRecordOutsideOrigin},
		{name: "subdomain of a domain sharing a suffix", input: "www.badexample.com. 3600 IN A 192.0.2.1", origin: "example.com.", wantErr: ErrRecordOutsideOrigin},
		{name: "parent of the origin", input: "com. 3600 IN A 192.0.2.1", origin: "example.com.", wantErr: ErrRecordOutsideOrigin},
		{name: "empty", input: "", origin: "example.com.", wantErr: ErrNoRecord},
		{name: "comment", input: "; nothing", origin: "example.com.", wantErr: ErrNoRecord},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr, err := ParseRelativeRecord(tt.input, tt.origin)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("got %v, %v; want error %v", rr, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if rr.Header().Name != tt.wantName {
				t.Errorf("name = %q, want %q", rr.Header().Name, tt.wantName)
			}
		})
	}
}

func TestParseRelativeRecord_SyntaxError(t *testing.T) {
	_, err := ParseRelativeRecord("www 3600 IN A not-an-ip", "example.com.")
	if err == nil || errors.Is(err, ErrNoRecord) || errors.Is(err, ErrRecordOutsideOrigin) {
		t.Fatalf("got %v, want a parse error", err)
	}
}

func TestParseRelativeRecord_RDataRelative(t *testing.T) {
	rr, err := ParseRelativeRecord("@ 3600 IN MX 10 mail.example.com.", "example.com.")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	mx, ok := rr.(*dns.MX)
	if !ok {
		t.Fatalf("got %T, want *dns.MX", rr)
	}
	if mx.Mx != "mail" {
		t.Errorf("Mx = %q, want %q", mx.Mx, "mail")
	}
}
