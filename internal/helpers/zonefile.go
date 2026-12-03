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
	"fmt"
	"io"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/model"
)

// OutOfOriginError tells a record of a zone file is not under the origin the
// file is read for.
type OutOfOriginError struct {
	Record happydns.Record
	Origin string
}

func (e *OutOfOriginError) Error() string {
	return fmt.Sprintf("record %q is not part of %s", e.Record.Header().String(), e.Origin)
}

// ParseZoneFile reads the records of a BIND-style zone file under origin. It
// fails on the first syntax error rather than returning a truncated zone.
// $INCLUDE is refused: it would read files of the server.
func ParseZoneFile(zoneFile io.Reader, origin string) ([]happydns.Record, error) {
	zp := dns.NewZoneParser(zoneFile, origin, "")
	zp.SetIncludeAllowed(false)

	var rrs []happydns.Record
	for rr, ok := zp.Next(); ok; rr, ok = zp.Next() {
		if !dns.IsSubDomain(origin, dns.CanonicalName(rr.Header().Name)) {
			return nil, &OutOfOriginError{Record: rr, Origin: origin}
		}
		rrs = append(rrs, rr)
	}
	if err := zp.Err(); err != nil {
		return nil, err
	}

	return rrs, nil
}
