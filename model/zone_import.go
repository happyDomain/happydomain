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

// ZoneImportUsecase imports services into the zones of the domains.
type ZoneImportUsecase interface {
	// ApplyZoneTemplate applies a template to the zone of domain, deriving
	// an editable zone first when that one is already published. It
	// returns the zone changed.
	ApplyZoneTemplate(user *User, domain *Domain, zone *Zone, form ApplyZoneTemplateForm) (*Zone, error)
}
