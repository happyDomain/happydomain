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

import ()

type CorrectionKind uint8

const (
	_ CorrectionKind = iota // Skip 0
	CorrectionKindAddition
	CorrectionKindUpdate
	CorrectionKindDeletion
	CorrectionKindOther CorrectionKind = 99
)

type Correction struct {
	F          func() error   `json:"-"`
	Id         Identifier     `json:"id,omitempty" swaggertype:"string"`
	Msg        string         `json:"msg" binding:"required"`
	Kind       CorrectionKind `json:"kind" binding:"required"`
	OldRecords []Record       `json:"-"`
	NewRecords []Record       `json:"-"`
}

// SettingsChange is a record whose provider settings publishing changes: the
// settings the provider compares records on beside their DNS data (usually its
// record metadata, like "proxy=true" on Cloudflare).
type SettingsChange struct {
	// Name is the owner name of the record, without the trailing dot.
	Name string `json:"name" binding:"required"`
	// Type is the record type.
	Type string `json:"type" binding:"required"`
	// Data is the data of the record once published.
	Data string `json:"data" binding:"required"`
	// OldSettings are the settings of the record online.
	OldSettings string `json:"oldSettings"`
	// NewSettings are the settings of the record once published.
	NewSettings string `json:"newSettings"`
}
