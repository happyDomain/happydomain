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
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseZoneFile(t *testing.T) {
	rrs, err := ParseZoneFile(strings.NewReader("$TTL 3600\n@ IN A 192.0.2.1\nwww IN A 192.0.2.2\nWWW.Example.COM. IN AAAA 2001:db8::1\n"), "example.com.")
	if err != nil {
		t.Fatalf("ParseZoneFile: %v", err)
	}
	if len(rrs) != 3 {
		t.Fatalf("ParseZoneFile read %d records, want 3", len(rrs))
	}
	if got := rrs[1].Header().Name; got != "www.example.com." {
		t.Errorf("second record named %q, want www.example.com.", got)
	}
}

// A syntax error must not stop the reading silently, keeping only the
// records before it.
func TestParseZoneFileRefusesSyntaxErrors(t *testing.T) {
	_, err := ParseZoneFile(strings.NewReader("www IN A 192.0.2.1\nmail IN A not-an-ip\nftp IN A 192.0.2.3\n"), "example.com.")
	if err == nil {
		t.Fatal("ParseZoneFile of a broken file succeeded, want an error")
	}
	var oe *OutOfOriginError
	if errors.As(err, &oe) {
		t.Errorf("ParseZoneFile of a broken file = %v, want a syntax error", err)
	}
}

func TestParseZoneFileRefusesInclude(t *testing.T) {
	included := filepath.Join(t.TempDir(), "included.zone")
	if err := os.WriteFile(included, []byte("www 3600 IN A 192.0.2.7\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := ParseZoneFile(strings.NewReader("$INCLUDE "+included+"\n"), "example.com."); err == nil {
		t.Error("ParseZoneFile with $INCLUDE succeeded, want an error")
	}
}

func TestParseZoneFileRefusesRecordsOutOfOrigin(t *testing.T) {
	for _, zone := range []string{
		"$ORIGIN other.org.\nwww 3600 IN A 192.0.2.1\n",
		"www.example.org. 3600 IN A 192.0.2.1\n",
		// Under the same suffix, not under the origin.
		"notexample.com. 3600 IN A 192.0.2.1\n",
	} {
		_, err := ParseZoneFile(strings.NewReader(zone), "example.com.")
		var oe *OutOfOriginError
		if !errors.As(err, &oe) {
			t.Errorf("ParseZoneFile(%q) = %v, want an OutOfOriginError", zone, err)
			continue
		}
		if oe.Origin != "example.com." {
			t.Errorf("OutOfOriginError.Origin = %q, want example.com.", oe.Origin)
		}
	}
}

func TestParseZoneFileEmpty(t *testing.T) {
	rrs, err := ParseZoneFile(strings.NewReader("; nothing here\n"), "example.com.")
	if err != nil {
		t.Fatalf("ParseZoneFile of an empty file: %v", err)
	}
	if len(rrs) != 0 {
		t.Errorf("ParseZoneFile of an empty file read %d records, want 0", len(rrs))
	}
}
