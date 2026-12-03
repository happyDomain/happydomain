// This file is part of the happyDomain (R) project.
// Copyright (c) 2020-2024 happyDomain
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

package happydns

import (
	"context"
	"io"
)

type RemoteZoneImporterUsecase interface {
	Import(context.Context, *User, *Domain) (*Zone, error)
	// Progress tells how far the import of the domain in flight is, and
	// whether one is.
	Progress(*Domain) (ImportProgressSnapshot, bool)
}

type ZoneCorrectionApplierUsecase interface {
	Apply(context.Context, *User, *Domain, *Zone, *ApplyZoneForm) (*Zone, error)
	List(context.Context, *User, *Domain, *Zone) ([]*Correction, int, error)
	Prepare(context.Context, *User, *Domain, *Zone, *PrepareZoneForm) (*PrepareZoneResponse, error)
}

type ZoneImporterUsecase interface {
	// Import creates the newest zone of the domain from rrs. partial
	// tells rrs may not be the whole zone.
	Import(user *User, domain *Domain, rrs []Record, partial bool) (*Zone, error)

	// ImportFile creates the newest zone of the domain from a BIND-style
	// zone file, refusing one that does not read whole.
	ImportFile(user *User, domain *Domain, zoneFile io.Reader) (*Zone, error)
}
