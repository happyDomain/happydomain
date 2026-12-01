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

package adapter

// recordMetadataPolicy names the record metadata of a provider that
// happyDomain does not model, to keep them as they are online when publishing.
type recordMetadataPolicy struct {
	// keys lists the metadata keys of a record to keep. They are kept
	// together, or not at all, and never go to a record the user adds.
	keys []string
	// requires, when not empty, names one of keys without which a record
	// keeps none of them: keys only valid along with it.
	requires string
	// rrsetKeys lists the metadata keys shared by all the records of a name
	// and type to keep. They are kept together, or not at all, and go to the
	// records the user adds too.
	rrsetKeys []string
	// normalize, when not nil, turns the value of the given key, as read
	// from the provider, into the one the provider accepts when publishing.
	normalize func(key, value string) string
}

// keptRecordMetadata holds the recordMetadataPolicy of the DNSControl
// providers, by name. Only the settings of the records go here: a metadata the
// provider fills with the previous data of the record (the original SVCB
// parameters on PowerDNS, the original IP on Cloudflare) would publish that
// data again in place of the new one.
var keptRecordMetadata = map[string]recordMetadataPolicy{}
