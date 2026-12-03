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

package svcs_test

import (
	"testing"

	intsvc "git.happydns.org/happyDomain/internal/serviceanalyzer"
	_ "git.happydns.org/happyDomain/services"
	_ "git.happydns.org/happyDomain/services/abstract"
	_ "git.happydns.org/happyDomain/services/providers/google"
)

// A body without its records, as a legacy one stored with nil inner pointers,
// gives an error or no records, never a panic.
func TestGetRecords_EmptyBodyDoesNotPanic(t *testing.T) {
	for name := range *intsvc.ListServices() {
		body, err := intsvc.FindService(name)
		if err != nil {
			t.Fatal(err)
		}

		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s: GetRecords of an empty body panics: %v", name, r)
				}
			}()

			rrs, err := body.GetRecords("", 300, "example.com.")
			if err != nil {
				return
			}
			for _, rr := range rrs {
				_ = rr.String()
			}
		}()
	}
}
