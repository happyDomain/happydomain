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

package happydns

import (
	"io"
)

// ImportMode tells how imported services join those of a zone.
type ImportMode string

const (
	// ImportMerge adds the services imported to those of the zone,
	// replacing those that cannot stand next to them.
	ImportMerge ImportMode = "merge"
	// ImportOverwrite replaces the services of the zone by those
	// imported, but for the origin of the zone, kept unless they bring
	// their own.
	ImportOverwrite ImportMode = "overwrite"
)

// ApplyZoneTemplateForm tells which template to apply to a zone, and how.
type ApplyZoneTemplateForm struct {
	TemplateId Identifier `json:"template_id" swaggertype:"string" binding:"required"`
	Mode       ImportMode `json:"mode" binding:"required" enums:"merge,overwrite"`
}

// ApplyOtherZoneForm tells which other domain of the user to apply the zone
// being edited of to a zone, and how.
type ApplyOtherZoneForm struct {
	DomainId Identifier `json:"domain_id" swaggertype:"string" binding:"required"`
	Mode     ImportMode `json:"mode" binding:"required" enums:"merge,overwrite"`
}

// ZoneImportUsecase imports services into the zone being edited of a
// domain, as a new revision of it, after committing that zone when it is a
// draft. Each method is given its source already read, and returns the new
// revision.
type ZoneImportUsecase interface {
	// ApplyZoneTemplate applies a template to the zone of domain.
	ApplyZoneTemplate(user *User, domain *Domain, template *ZoneTemplate, mode ImportMode) (*Zone, error)
	// ApplyZone applies source, a zone of another domain, as a template,
	// without its origin, which belongs to that domain.
	ApplyZone(user *User, domain *Domain, sourceDomain *Domain, source *Zone, mode ImportMode) (*Zone, error)
	// ApplyZoneFile applies a zone file written for domain as a template.
	// fileName, if any, is told in the commit message of the revision.
	ApplyZoneFile(user *User, domain *Domain, zoneFile io.Reader, fileName string, mode ImportMode) (*Zone, error)
}
