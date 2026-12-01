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

import (
	"slices"
	"strings"

	"github.com/DNSControl/dnscontrol/v4/models"
)

// keepRecordMetadata copies the metadata of policy from the live records onto
// the desired records lacking them.
//
// The keys of a record go to the desired record of the same content, else to
// the desired record that replaces it: the only one at its name and type
// without a live match, when exactly one live record there has no desired
// match either. A record the user adds thus gets none of the settings of its
// neighbours.
//
// The keys of an RRset go to every desired record of the name and type, the
// added ones included, when the live records there agree on them.
//
// Each set of keys goes together: it is copied only when the matching live
// records agree on all of them, so that settings depending on each other (a
// Route 53 weight and its set identifier) are never split.
func keepRecordMetadata(desired, live models.Records, policy recordMetadataPolicy) {
	if len(policy.keys) == 0 && len(policy.rrsetKeys) == 0 {
		return
	}

	byRecord := map[string]models.Records{}
	byNameType := map[string]models.Records{}
	for _, rc := range live {
		key, nameType := recordMetadataKey(rc), nameTypeMetadataKey(rc)
		byRecord[key] = append(byRecord[key], rc)
		byNameType[nameType] = append(byNameType[nameType], rc)
	}

	replaced := replacedRecords(desired, live, byRecord)

	for _, rc := range desired {
		if values, ok := agreedMetadata(byNameType[nameTypeMetadataKey(rc)], policy.rrsetKeys, policy.normalize); ok {
			setMissingMetadata(rc, policy.rrsetKeys, values)
		}

		source, ok := byRecord[recordMetadataKey(rc)]
		if !ok {
			source, ok = replaced[rc]
		}
		if !ok {
			continue
		}
		if values, ok := agreedMetadata(source, policy.keys, policy.normalize); ok && policy.complete(values) {
			setMissingMetadata(rc, policy.keys, values)
		}
	}
}

// complete reports whether values, those of the policy keys, hold the key the
// policy requires.
func (p recordMetadataPolicy) complete(values []string) bool {
	i := slices.Index(p.keys, p.requires)
	return i < 0 || values[i] != ""
}

// replacedRecords pairs the desired records without a live match with the
// live record each one replaces: at a name and type, the only desired record
// without a live match and the only live record without a desired match. It
// pairs nothing where several records were replaced at once, nothing telling
// which replaces which.
func replacedRecords(desired, live models.Records, byRecord map[string]models.Records) map[*models.RecordConfig]models.Records {
	wanted := map[string]bool{}
	for _, rc := range desired {
		wanted[recordMetadataKey(rc)] = true
	}

	added := map[string]models.Records{}
	for _, rc := range desired {
		if _, ok := byRecord[recordMetadataKey(rc)]; !ok {
			added[nameTypeMetadataKey(rc)] = append(added[nameTypeMetadataKey(rc)], rc)
		}
	}

	removed := map[string]models.Records{}
	for _, rc := range live {
		if !wanted[recordMetadataKey(rc)] {
			removed[nameTypeMetadataKey(rc)] = append(removed[nameTypeMetadataKey(rc)], rc)
		}
	}

	replaced := map[*models.RecordConfig]models.Records{}
	for nameType, rcs := range added {
		if len(rcs) == 1 && len(removed[nameType]) == 1 {
			replaced[rcs[0]] = removed[nameType]
		}
	}

	return replaced
}

// setMissingMetadata sets on rc the given values of keys it lacks, skipping
// the empty ones.
func setMissingMetadata(rc *models.RecordConfig, keys, values []string) {
	for i, key := range keys {
		if values[i] == "" {
			continue
		}
		if _, set := rc.Metadata[key]; set {
			continue
		}

		if rc.Metadata == nil {
			rc.Metadata = map[string]string{}
		}
		rc.Metadata[key] = values[i]
	}
}

// agreedMetadata returns the values of the given metadata keys, normalized,
// that the records all hold, a missing key counting as an empty value. It
// reports false when there is no record, when they disagree on one of the
// keys, or when they hold none of them.
func agreedMetadata(rcs models.Records, keys []string, normalize func(key, value string) string) (values []string, ok bool) {
	for i, rc := range rcs {
		current := make([]string, len(keys))
		for j, key := range keys {
			v := rc.Metadata[key]
			if v != "" && normalize != nil {
				v = normalize(key, v)
			}
			current[j] = v
		}

		if i == 0 {
			values = current
		} else if !slices.Equal(current, values) {
			return nil, false
		}
	}

	return values, slices.ContainsFunc(values, func(v string) bool { return v != "" })
}

// nameTypeMetadataKey identifies the records sharing a name and a type, an
// ALIAS matching a CNAME.
func nameTypeMetadataKey(rc *models.RecordConfig) string {
	rtype := rc.Type
	if rtype == "ALIAS" {
		rtype = "CNAME"
	}

	return strings.ToLower(rc.NameFQDN) + " " + rtype
}

// recordMetadataKey identifies a record by its name, type and content.
func recordMetadataKey(rc *models.RecordConfig) string {
	return nameTypeMetadataKey(rc) + " " + strings.ToLower(rc.GetTargetCombined())
}
