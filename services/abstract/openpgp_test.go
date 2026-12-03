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

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/helpers"
	"git.happydns.org/happyDomain/services/abstract"
)

// A service body deserialized from JSON that omits the record key leaves
// Record nil. GetRecords used to dereference it before noticing.
func TestGetRecordsWithoutRecord(t *testing.T) {
	if _, err := (&abstract.OpenPGP{Username: "hugh"}).GetRecords("example.com", 0, "example.com"); err == nil {
		t.Error("OpenPGP.GetRecords with a nil record: expected an error, got none")
	}

	if _, err := (&abstract.SMimeCert{Username: "hugh"}).GetRecords("example.com", 0, "example.com"); err == nil {
		t.Error("SMimeCert.GetRecords with a nil record: expected an error, got none")
	}
}

// The owner name has to carry the hash of the username, or the records would
// not be found by a client resolving them from an address.
func TestGetRecordsPrefixMismatch(t *testing.T) {
	// RFC 7929 sec. 4 example: hugh@example.com
	const hugh = "c93f1e400f26708f98cb19d936620da35eec8f72e57f9eec01c1afd6"

	pgp := &abstract.OpenPGP{
		Username: "hugh",
		Record:   &dns.OPENPGPKEY{Hdr: dns.RR_Header{Name: hugh + "._openpgpkey.example.com."}},
	}
	if _, err := pgp.GetRecords(hugh+"._openpgpkey.example.com.", 0, "example.com"); err != nil {
		t.Errorf("OpenPGP.GetRecords with a matching prefix: %s", err)
	}
	pgp.Username = "someone-else"
	if _, err := pgp.GetRecords(hugh+"._openpgpkey.example.com.", 0, "example.com"); err == nil {
		t.Error("OpenPGP.GetRecords with a mismatched prefix: expected an error, got none")
	}

	smime := &abstract.SMimeCert{
		Username: "hugh",
		Record:   &dns.SMIMEA{Hdr: dns.RR_Header{Name: hugh + "._smimecert.example.com."}},
	}
	if _, err := smime.GetRecords(hugh+"._smimecert.example.com.", 0, "example.com"); err != nil {
		t.Errorf("SMimeCert.GetRecords with a matching prefix: %s", err)
	}

	smime.Username = "someone-else"
	if _, err := smime.GetRecords(hugh+"._smimecert.example.com.", 0, "example.com"); err == nil {
		t.Error("SMimeCert.GetRecords with a mismatched prefix: expected an error, got none")
	}
}

// A key sits on the domain of its address, as the analyzer and the editor
// put it: the hash of the username prefixes the name of its record, not the
// one of its service.
func TestGetRecordsOnTheDomainOfTheAddress(t *testing.T) {
	// RFC 7929 sec. 4 example: hugh@example.com
	const hugh = "c93f1e400f26708f98cb19d936620da35eec8f72e57f9eec01c1afd6"

	pgp := &abstract.OpenPGP{
		Username: "hugh",
		Record:   &dns.OPENPGPKEY{Hdr: dns.RR_Header{Name: hugh + "._openpgpkey"}, PublicKey: "AQID"},
	}
	if _, err := pgp.GetRecords("", 0, "example.com."); err != nil {
		t.Errorf("OpenPGP.GetRecords at the apex: %s", err)
	}
	pgp.Username = "someone-else"
	if _, err := pgp.GetRecords("", 0, "example.com."); err == nil {
		t.Error("OpenPGP.GetRecords of a record named for another: expected an error, got none")
	}
}

// Enriched from the previous service, a service fills only what it lacks:
// a username of its own, from a template, is kept.
func TestEnrichFromPreviousFillsOnlyWhatIsMissing(t *testing.T) {
	// RFC 7929 sec. 4 example: hugh@example.com
	const hugh = "c93f1e400f26708f98cb19d936620da35eec8f72e57f9eec01c1afd6"

	for name, tc := range map[string]struct {
		enrich func(own string) string
	}{
		"OpenPGP": {func(own string) string {
			s := &abstract.OpenPGP{Username: own, Record: &dns.OPENPGPKEY{Hdr: dns.RR_Header{Name: hugh + "._openpgpkey"}}}
			s.EnrichFromPrevious(&abstract.OpenPGP{Username: "hugh"})
			return s.Username
		}},
		"SMimeCert": {func(own string) string {
			s := &abstract.SMimeCert{Username: own, Record: &dns.SMIMEA{Hdr: dns.RR_Header{Name: hugh + "._smimecert"}}}
			s.EnrichFromPrevious(&abstract.SMimeCert{Username: "hugh"})
			return s.Username
		}},
	} {
		if got := tc.enrich(""); got != "hugh" {
			t.Errorf("%s without username, enriched: %q, want %q", name, got, "hugh")
		}
		if got := tc.enrich("Hugh"); got != "Hugh" {
			t.Errorf("%s with a username, enriched: %q, want its own %q", name, got, "Hugh")
		}
	}
}

// The key of another address does not take the username of the previous one:
// its record would be refused.
func TestEnrichFromPreviousKeepsTheUsernameOfItsAddress(t *testing.T) {
	alice := helpers.EmailIdentifier("alice")

	pgp := &abstract.OpenPGP{Record: &dns.OPENPGPKEY{Hdr: dns.RR_Header{Name: alice + "._openpgpkey"}}}
	pgp.EnrichFromPrevious(&abstract.OpenPGP{Username: "hugh"})
	if pgp.Username != "" {
		t.Errorf("OpenPGP key of alice enriched from hugh: username %q, want none", pgp.Username)
	}

	smime := &abstract.SMimeCert{Record: &dns.SMIMEA{Hdr: dns.RR_Header{Name: alice + "._smimecert"}}}
	smime.EnrichFromPrevious(&abstract.SMimeCert{Username: "hugh"})
	if smime.Username != "" {
		t.Errorf("S/MIME certificate of alice enriched from hugh: username %q, want none", smime.Username)
	}
}

// DNS names are case-insensitive: a record named with the hash in uppercase
// hex is the one of its username.
func TestGetRecordsUppercaseHash(t *testing.T) {
	// RFC 7929 sec. 4 example: hugh@example.com, in uppercase
	const hugh = "C93F1E400F26708F98CB19D936620DA35EEC8F72E57F9EEC01C1AFD6"

	pgp := &abstract.OpenPGP{Username: "hugh", Record: &dns.OPENPGPKEY{Hdr: dns.RR_Header{Name: hugh + "._openpgpkey"}}}
	if _, err := pgp.GetRecords("", 0, "example.com."); err != nil {
		t.Errorf("OpenPGP.GetRecords of a record named in uppercase: %s", err)
	}

	smime := &abstract.SMimeCert{Username: "hugh", Record: &dns.SMIMEA{Hdr: dns.RR_Header{Name: hugh + "._smimecert"}}}
	if _, err := smime.GetRecords("", 0, "example.com."); err != nil {
		t.Errorf("SMimeCert.GetRecords of a record named in uppercase: %s", err)
	}
}

// Re-analyzed, a record named with the hash in uppercase hex keeps the
// username of its address.
func TestEnrichFromPreviousUppercaseHash(t *testing.T) {
	// RFC 7929 sec. 4 example: hugh@example.com, in uppercase
	const hugh = "C93F1E400F26708F98CB19D936620DA35EEC8F72E57F9EEC01C1AFD6"

	pgp := &abstract.OpenPGP{Record: &dns.OPENPGPKEY{Hdr: dns.RR_Header{Name: hugh + "._openpgpkey"}}}
	pgp.EnrichFromPrevious(&abstract.OpenPGP{Username: "hugh"})
	if pgp.Username != "hugh" {
		t.Errorf("OpenPGP key named in uppercase, enriched: username %q, want %q", pgp.Username, "hugh")
	}

	smime := &abstract.SMimeCert{Record: &dns.SMIMEA{Hdr: dns.RR_Header{Name: hugh + "._smimecert"}}}
	smime.EnrichFromPrevious(&abstract.SMimeCert{Username: "hugh"})
	if smime.Username != "hugh" {
		t.Errorf("S/MIME certificate named in uppercase, enriched: username %q, want %q", smime.Username, "hugh")
	}
}

// The hash of a username names a record only as a whole label: a longer
// first label is the name of another address.
func TestUsernameNamesAWholeLabel(t *testing.T) {
	longer := helpers.EmailIdentifier("hugh") + "ff"

	pgp := &abstract.OpenPGP{Username: "hugh", Record: &dns.OPENPGPKEY{Hdr: dns.RR_Header{Name: longer + "._openpgpkey"}}}
	if _, err := pgp.GetRecords("", 0, "example.com."); err == nil {
		t.Error("OpenPGP.GetRecords of a record whose first label only starts with the hash: expected an error, got none")
	}

	pgp = &abstract.OpenPGP{Record: &dns.OPENPGPKEY{Hdr: dns.RR_Header{Name: longer + "._openpgpkey"}}}
	pgp.EnrichFromPrevious(&abstract.OpenPGP{Username: "hugh"})
	if pgp.Username != "" {
		t.Errorf("OpenPGP key whose first label only starts with the hash, enriched: username %q, want none", pgp.Username)
	}

	smime := &abstract.SMimeCert{Username: "hugh", Record: &dns.SMIMEA{Hdr: dns.RR_Header{Name: longer + "._smimecert"}}}
	if _, err := smime.GetRecords("", 0, "example.com."); err == nil {
		t.Error("SMimeCert.GetRecords of a record whose first label only starts with the hash: expected an error, got none")
	}
}
