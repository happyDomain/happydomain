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
var keptRecordMetadata = map[string]recordMetadataPolicy{
	// The proxy status ("orange cloud") and the CNAME flattening, that
	// DNSControl turns off when they are missing.
	"CLOUDFLAREAPI": {
		keys:      []string{"cloudflare_proxy", "cloudflare_cname_flatten"},
		normalize: normalizeCloudflareProxy,
	},

	// The GeoDNS location: DNSControl moves a record without location back
	// to the default one.
	"CLOUDNS": {
		keys: []string{"cloudns_geodns_code"},
	},

	// The disabled status: DNSControl enables every record lacking it when
	// it publishes the zone.
	"FORTIGATE": {
		keys: []string{"fortigate_status"},
	},

	// The GeoDNS filters, the failover checks and the balancing settings:
	// DNSControl removes them from a record lacking them. The filters and the
	// failover checks belong to the RRset, that Gcore refuses with records
	// disagreeing on them.
	"GCORE": {
		keys: []string{
			"gcore_asn", "gcore_continents", "gcore_countries", "gcore_latitude",
			"gcore_longitude", "gcore_fallback", "gcore_backup", "gcore_notes",
			"gcore_weight", "gcore_ip",
		},
		rrsetKeys: []string{
			"gcore_filters", "gcore_failover_protocol", "gcore_failover_port",
			"gcore_failover_frequency", "gcore_failover_timeout",
			"gcore_failover_method", "gcore_failover_command", "gcore_failover_url",
			"gcore_failover_tls", "gcore_failover_regexp",
			"gcore_failover_http_status_code", "gcore_failover_host",
		},
	},

	// The Dynamic DNS status: DNSControl compares it, so it sees every
	// dynamic record lacking it as changed, and a dynamic record it
	// recreates loses it.
	"HEDNS": {
		keys: []string{"hedns_dynamic"},
	},

	// The resolution line, the weight and the record set key: DNSControl
	// moves a record without them to the default line and weight.
	"HUAWEICLOUD": {
		keys: []string{"hw_line", "hw_weight", "hw_rrset_key"},
	},

	// The comment, the address list, the subdomain and regexp matching of
	// the static entries, and the DoH settings of the forwarders: DNSControl
	// clears them on an entry lacking them.
	"MIKROTIK": {
		keys: []string{
			"comment", "address_list", "match_subdomain", "regexp", "doh_servers",
			"verify_doh_cert",
		},
	},

	// The routing policy of the weighted records: DNSControl publishes a
	// record without set identifier, weight nor health check when they are
	// missing. Only the weighted ones: a set identifier without a weight
	// belongs to a policy DNSControl cannot publish (latency, geolocation,
	// failover), which its auditor rejects.
	"ROUTE53": {
		keys:     []string{"r53_set_identifier", "r53_weight", "r53_health_check_id"},
		requires: "r53_weight",
	},
}

// normalizeCloudflareProxy turns the proxy status read from Cloudflare into the
// form DNSControl accepts back. Its GetZoneRecords always reports it as a
// boolean ("true"/"false"), overwriting the "on"/"off" it reads first, while
// publishing fails on anything but "on", "off" or "full".
func normalizeCloudflareProxy(key, value string) string {
	if key == "cloudflare_proxy" {
		switch value {
		case "true":
			return "on"
		case "false":
			return "off"
		}
	}
	return value
}
