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
	"testing"

	dnscontrolmodels "github.com/DNSControl/dnscontrol/v4/models"

	"git.happydns.org/happyDomain/model"
)

// proxyKeys and normalizeProxy mimic what the Cloudflare provider declares.
var proxyKeys = []string{metaProxy}

func normalizeProxy(key, value string) string {
	if key == metaProxy {
		switch value {
		case "true":
			return "on"
		case "false":
			return "off"
		}
	}
	return value
}

// desiredRecord builds a record as happyDomain asks to publish it: without any
// metadata.
func desiredRecord(t *testing.T, line string) *dnscontrolmodels.RecordConfig {
	t.Helper()

	rc := mustRecordConfig(t, "example.com", line)
	rc.Metadata = nil

	return rc
}

func TestKeepRecordMetadata(t *testing.T) {
	tests := []struct {
		name    string
		live    []*dnscontrolmodels.RecordConfig
		desired *dnscontrolmodels.RecordConfig
		want    string // "" for no metadata
	}{
		{
			name:    "identical record",
			live:    []*dnscontrolmodels.RecordConfig{liveRecord(t, "www.example.com. 1 IN A 192.0.2.1", "true")},
			desired: desiredRecord(t, "www.example.com. 1 IN A 192.0.2.1"),
			want:    "on",
		},
		{
			name:    "identical record, not proxied",
			live:    []*dnscontrolmodels.RecordConfig{liveRecord(t, "www.example.com. 1 IN A 192.0.2.1", "false")},
			desired: desiredRecord(t, "www.example.com. 1 IN A 192.0.2.1"),
			want:    "off",
		},
		{
			name:    "edited target falls back on name and type",
			live:    []*dnscontrolmodels.RecordConfig{liveRecord(t, "www.example.com. 1 IN A 192.0.2.1", "true")},
			desired: desiredRecord(t, "www.example.com. 1 IN A 192.0.2.99"),
			want:    "on",
		},
		{
			name:    "name is case insensitive",
			live:    []*dnscontrolmodels.RecordConfig{liveRecord(t, "WWW.example.com. 1 IN CNAME target.example.net.", "true")},
			desired: desiredRecord(t, "www.example.com. 1 IN CNAME target.example.net."),
			want:    "on",
		},
		{
			name: "edited target among disagreeing records",
			live: []*dnscontrolmodels.RecordConfig{
				liveRecord(t, "www.example.com. 1 IN A 192.0.2.1", "true"),
				liveRecord(t, "www.example.com. 1 IN A 192.0.2.2", "false"),
			},
			desired: desiredRecord(t, "www.example.com. 1 IN A 192.0.2.99"),
			want:    "",
		},
		{
			name: "identical record among disagreeing records",
			live: []*dnscontrolmodels.RecordConfig{
				liveRecord(t, "www.example.com. 1 IN A 192.0.2.1", "true"),
				liveRecord(t, "www.example.com. 1 IN A 192.0.2.2", "false"),
			},
			desired: desiredRecord(t, "www.example.com. 1 IN A 192.0.2.2"),
			want:    "off",
		},
		{
			name:    "new record",
			live:    []*dnscontrolmodels.RecordConfig{liveRecord(t, "www.example.com. 1 IN A 192.0.2.1", "true")},
			desired: desiredRecord(t, "api.example.com. 1 IN A 192.0.2.1"),
			want:    "",
		},
		{
			name:    "other type on the same name",
			live:    []*dnscontrolmodels.RecordConfig{liveRecord(t, "www.example.com. 1 IN A 192.0.2.1", "true")},
			desired: desiredRecord(t, "www.example.com. 1 IN AAAA 2001:db8::1"),
			want:    "",
		},
		{
			name:    "live record without metadata",
			live:    []*dnscontrolmodels.RecordConfig{liveRecord(t, "www.example.com. 1 IN A 192.0.2.1", "")},
			desired: desiredRecord(t, "www.example.com. 1 IN A 192.0.2.1"),
			want:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keepRecordMetadata(dnscontrolmodels.Records{tt.desired}, tt.live, recordMetadataPolicy{keys: proxyKeys, normalize: normalizeProxy})

			if got := tt.desired.Metadata[metaProxy]; got != tt.want {
				t.Errorf("%s = %q; want %q", metaProxy, got, tt.want)
			}
		})
	}
}

// An ALIAS is published as a CNAME by Cloudflare, and read back as such.
func TestKeepRecordMetadataAliasMatchesCNAME(t *testing.T) {
	live := liveRecord(t, "example.com. 1 IN CNAME target.example.net.", "")
	live.Metadata["cloudflare_cname_flatten"] = "on"

	desired := &dnscontrolmodels.RecordConfig{Type: "ALIAS", TTL: 1}
	desired.SetLabel("@", "example.com")
	if err := desired.SetTarget("target.example.net."); err != nil {
		t.Fatal(err)
	}

	keepRecordMetadata(dnscontrolmodels.Records{desired}, dnscontrolmodels.Records{live}, recordMetadataPolicy{keys: []string{"cloudflare_cname_flatten"}})

	if got := desired.Metadata["cloudflare_cname_flatten"]; got != "on" {
		t.Errorf("cloudflare_cname_flatten = %q; want \"on\"", got)
	}
}

// A value happyDomain sets itself is never overwritten by the live one.
func TestKeepRecordMetadataKeepsDesiredValue(t *testing.T) {
	live := liveRecord(t, "www.example.com. 1 IN A 192.0.2.1", "true")
	desired := desiredRecord(t, "www.example.com. 1 IN A 192.0.2.1")
	desired.Metadata = map[string]string{metaProxy: "off"}

	keepRecordMetadata(dnscontrolmodels.Records{desired}, dnscontrolmodels.Records{live}, recordMetadataPolicy{keys: proxyKeys, normalize: normalizeProxy})

	if got := desired.Metadata[metaProxy]; got != "off" {
		t.Errorf("%s = %q; want \"off\"", metaProxy, got)
	}
}

// Only the declared keys are copied.
func TestKeepRecordMetadataOnlyDeclaredKeys(t *testing.T) {
	live := liveRecord(t, "www.example.com. 1 IN A 192.0.2.1", "true")
	live.Metadata["cloudflare_comment"] = "managed elsewhere"
	desired := desiredRecord(t, "www.example.com. 1 IN A 192.0.2.1")

	keepRecordMetadata(dnscontrolmodels.Records{desired}, dnscontrolmodels.Records{live}, recordMetadataPolicy{keys: proxyKeys, normalize: normalizeProxy})

	if _, set := desired.Metadata["cloudflare_comment"]; set {
		t.Errorf("cloudflare_comment was copied, it is not a kept key")
	}

	// And nothing at all without declared keys.
	desired = desiredRecord(t, "www.example.com. 1 IN A 192.0.2.1")
	keepRecordMetadata(dnscontrolmodels.Records{desired}, dnscontrolmodels.Records{live}, recordMetadataPolicy{normalize: normalizeProxy})
	if len(desired.Metadata) != 0 {
		t.Errorf("metadata copied without any kept key: %v", desired.Metadata)
	}
}

// The scenario of the bug report: two proxied records, only one target edited.
// The provider is asked for exactly that change, the unrelated record keeps
// its proxy.
func TestGetZoneCorrectionsKeepsProxyStatus(t *testing.T) {
	provider := &proxyAwareProvider{mockDNSProvider: mockDNSProvider{
		getZoneRecordsResult: dnscontrolmodels.Records{
			liveRecord(t, "www.example.com. 1 IN A 192.0.2.1", "true"),
			liveRecord(t, "api.example.com. 1 IN A 192.0.2.2", "true"),
		},
	}}

	a := newTestAdapter(provider)
	a.keptMetadata = recordMetadataPolicy{keys: proxyKeys, normalize: normalizeProxy}

	corrections, _, settingsChanges, err := a.GetZoneCorrections("example.com.", []happydns.Record{
		mustRR(t, "www.example.com. 1 IN A 192.0.2.1"),
		mustRR(t, "api.example.com. 1 IN A 192.0.2.99"),
	})
	if err != nil {
		t.Fatalf("GetZoneCorrections() returned an error: %s", err)
	}

	if len(corrections) != 1 {
		for _, c := range corrections {
			t.Logf("correction: %s", c.Msg)
		}
		t.Fatalf("got %d corrections; want 1", len(corrections))
	}

	// The proxy status kept, the edited record raises no warning.
	for _, change := range settingsChanges {
		t.Errorf("%s %s: settings %q -> %q, want them kept", change.Name, change.Type, change.OldSettings, change.NewSettings)
	}
}

// weightedRecord builds a Route 53 weighted record, as read from Route 53.
func weightedRecord(t *testing.T, line, setID, weight string) *dnscontrolmodels.RecordConfig {
	t.Helper()

	rc := mustRecordConfig(t, "example.com", line)
	rc.Metadata = map[string]string{
		"r53_set_identifier": setID,
		"r53_weight":         weight,
	}

	return rc
}

// The kept keys go together: a weight is never copied without the set
// identifier it belongs to, which DNSControl would reject.
func TestKeepRecordMetadataKeepsKeysTogether(t *testing.T) {
	keys := []string{"r53_set_identifier", "r53_weight", "r53_health_check_id"}
	live := dnscontrolmodels.Records{
		weightedRecord(t, "www.example.com. 300 IN A 192.0.2.1", "blue", "50"),
		weightedRecord(t, "www.example.com. 300 IN A 192.0.2.2", "green", "50"),
	}

	// Both records replaced by a single one, and disagreeing: nothing to
	// carry over.
	edited := desiredRecord(t, "www.example.com. 300 IN A 192.0.2.99")
	keepRecordMetadata(dnscontrolmodels.Records{edited}, live, recordMetadataPolicy{keys: keys})
	if len(edited.Metadata) != 0 {
		t.Errorf("metadata copied from disagreeing records: %v", edited.Metadata)
	}

	// The record unchanged gets back its whole routing policy.
	kept := desiredRecord(t, "www.example.com. 300 IN A 192.0.2.2")
	keepRecordMetadata(dnscontrolmodels.Records{kept}, live, recordMetadataPolicy{keys: keys})
	if got := kept.Metadata["r53_set_identifier"]; got != "green" {
		t.Errorf("r53_set_identifier = %q; want \"green\"", got)
	}
	if got := kept.Metadata["r53_weight"]; got != "50" {
		t.Errorf("r53_weight = %q; want \"50\"", got)
	}
	if _, set := kept.Metadata["r53_health_check_id"]; set {
		t.Errorf("r53_health_check_id was set, it is not online")
	}
}

// A record lacking the required key keeps none of the keys: a Route 53 set
// identifier without a weight belongs to a routing policy DNSControl cannot
// publish (latency, geolocation, failover), and its auditor rejects it.
func TestKeepRecordMetadataRequiredKey(t *testing.T) {
	policy := recordMetadataPolicy{
		keys:     []string{"r53_set_identifier", "r53_weight", "r53_health_check_id"},
		requires: "r53_weight",
	}

	latency := mustRecordConfig(t, "example.com", "api.example.com. 300 IN A 192.0.2.1")
	latency.Metadata = map[string]string{"r53_set_identifier": "eu", "r53_health_check_id": "hc"}
	live := dnscontrolmodels.Records{
		latency,
		weightedRecord(t, "www.example.com. 300 IN A 192.0.2.2", "green", "50"),
	}

	kept := desiredRecord(t, "api.example.com. 300 IN A 192.0.2.1")
	edited := desiredRecord(t, "api.example.com. 300 IN A 192.0.2.9")
	keepRecordMetadata(dnscontrolmodels.Records{kept}, live, policy)
	keepRecordMetadata(dnscontrolmodels.Records{edited}, live, policy)
	if len(kept.Metadata) != 0 {
		t.Errorf("unchanged record without weight: metadata copied: %v", kept.Metadata)
	}
	if len(edited.Metadata) != 0 {
		t.Errorf("edited record without weight: metadata copied: %v", edited.Metadata)
	}

	weighted := desiredRecord(t, "www.example.com. 300 IN A 192.0.2.2")
	keepRecordMetadata(dnscontrolmodels.Records{weighted}, live, policy)
	if got := weighted.Metadata["r53_set_identifier"]; got != "green" {
		t.Errorf("weighted record: r53_set_identifier = %q; want \"green\"", got)
	}
	if got := weighted.Metadata["r53_weight"]; got != "50" {
		t.Errorf("weighted record: r53_weight = %q; want \"50\"", got)
	}
}

// fortigateRecord builds a FortiGate record with the given status, as read
// from FortiGate.
func fortigateRecord(t *testing.T, line, status string) *dnscontrolmodels.RecordConfig {
	t.Helper()

	rc := mustRecordConfig(t, "example.com", line)
	rc.Metadata = map[string]string{"fortigate_status": status}

	return rc
}

// A record the user adds next to existing ones gets none of their settings: a
// new record next to a disabled one is published enabled.
func TestKeepRecordMetadataNewRecordInheritsNothing(t *testing.T) {
	policy := recordMetadataPolicy{keys: []string{"fortigate_status"}}
	live := dnscontrolmodels.Records{fortigateRecord(t, "test.example.com. 300 IN A 10.0.0.1", "disable")}

	kept := desiredRecord(t, "test.example.com. 300 IN A 10.0.0.1")
	added := desiredRecord(t, "test.example.com. 300 IN A 10.0.0.2")
	keepRecordMetadata(dnscontrolmodels.Records{kept, added}, live, policy)

	if got := kept.Metadata["fortigate_status"]; got != "disable" {
		t.Errorf("unchanged record: fortigate_status = %q; want \"disable\"", got)
	}
	if got, set := added.Metadata["fortigate_status"]; set {
		t.Errorf("added record: fortigate_status = %q; want it unset", got)
	}
}

// A record edited among others takes the settings of the very record it
// replaces, even when the others disagree.
func TestKeepRecordMetadataEditedRecordTakesItsOwnSettings(t *testing.T) {
	policy := recordMetadataPolicy{keys: []string{"r53_set_identifier", "r53_weight", "r53_health_check_id"}}
	live := dnscontrolmodels.Records{
		weightedRecord(t, "www.example.com. 300 IN A 192.0.2.1", "blue", "10"),
		weightedRecord(t, "www.example.com. 300 IN A 192.0.2.2", "green", "90"),
	}

	edited := desiredRecord(t, "www.example.com. 300 IN A 192.0.2.99")
	kept := desiredRecord(t, "www.example.com. 300 IN A 192.0.2.2")
	keepRecordMetadata(dnscontrolmodels.Records{edited, kept}, live, policy)

	if got := edited.Metadata["r53_set_identifier"]; got != "blue" {
		t.Errorf("edited record: r53_set_identifier = %q; want \"blue\"", got)
	}
	if got := edited.Metadata["r53_weight"]; got != "10" {
		t.Errorf("edited record: r53_weight = %q; want \"10\"", got)
	}
	if got := kept.Metadata["r53_set_identifier"]; got != "green" {
		t.Errorf("unchanged record: r53_set_identifier = %q; want \"green\"", got)
	}
}

// When several records of a name are replaced at once, nothing tells which
// replaces which: no setting is copied.
func TestKeepRecordMetadataAmbiguousEdit(t *testing.T) {
	policy := recordMetadataPolicy{keys: []string{"fortigate_status"}}
	live := dnscontrolmodels.Records{
		fortigateRecord(t, "test.example.com. 300 IN A 10.0.0.1", "disable"),
		fortigateRecord(t, "test.example.com. 300 IN A 10.0.0.2", "disable"),
	}

	first := desiredRecord(t, "test.example.com. 300 IN A 10.0.0.98")
	second := desiredRecord(t, "test.example.com. 300 IN A 10.0.0.99")
	keepRecordMetadata(dnscontrolmodels.Records{first, second}, live, policy)

	for _, rc := range []*dnscontrolmodels.RecordConfig{first, second} {
		if len(rc.Metadata) != 0 {
			t.Errorf("%s: metadata copied on an ambiguous edit: %v", rc.GetTargetCombined(), rc.Metadata)
		}
	}
}

// gcoreRecord builds a Gcore GeoDNS record, as read from Gcore: the filters
// belong to the RRset, the countries to the record.
func gcoreRecord(t *testing.T, line, filters, countries string) *dnscontrolmodels.RecordConfig {
	t.Helper()

	rc := mustRecordConfig(t, "example.com", line)
	rc.Metadata = map[string]string{"gcore_filters": filters, "gcore_countries": countries}

	return rc
}

// The settings of an RRset go to every record of it, the added ones included,
// while the settings of a record stay with that record.
func TestKeepRecordMetadataRRsetKeys(t *testing.T) {
	policy := recordMetadataPolicy{
		keys:      []string{"gcore_countries"},
		rrsetKeys: []string{"gcore_filters"},
	}
	live := func() dnscontrolmodels.Records {
		return dnscontrolmodels.Records{
			gcoreRecord(t, "www.example.com. 300 IN A 192.0.2.1", "geodns", "FR"),
			gcoreRecord(t, "www.example.com. 300 IN A 192.0.2.2", "geodns", "US"),
		}
	}

	t.Run("edited record", func(t *testing.T) {
		kept := desiredRecord(t, "www.example.com. 300 IN A 192.0.2.1")
		edited := desiredRecord(t, "www.example.com. 300 IN A 192.0.2.3")
		keepRecordMetadata(dnscontrolmodels.Records{kept, edited}, live(), policy)

		if got := edited.Metadata["gcore_filters"]; got != "geodns" {
			t.Errorf("gcore_filters = %q; want \"geodns\"", got)
		}
		if got := edited.Metadata["gcore_countries"]; got != "US" {
			t.Errorf("gcore_countries = %q; want \"US\"", got)
		}
	})

	t.Run("added record", func(t *testing.T) {
		added := desiredRecord(t, "www.example.com. 300 IN A 192.0.2.4")
		keepRecordMetadata(dnscontrolmodels.Records{
			desiredRecord(t, "www.example.com. 300 IN A 192.0.2.1"),
			desiredRecord(t, "www.example.com. 300 IN A 192.0.2.2"),
			added,
		}, live(), policy)

		if got := added.Metadata["gcore_filters"]; got != "geodns" {
			t.Errorf("gcore_filters = %q; want \"geodns\"", got)
		}
		if got, set := added.Metadata["gcore_countries"]; set {
			t.Errorf("gcore_countries = %q; want it unset", got)
		}
	})

	t.Run("disagreeing RRset", func(t *testing.T) {
		records := live()
		records[1].Metadata["gcore_filters"] = "other"
		added := desiredRecord(t, "www.example.com. 300 IN A 192.0.2.4")
		keepRecordMetadata(dnscontrolmodels.Records{added}, records, policy)

		if got, set := added.Metadata["gcore_filters"]; set {
			t.Errorf("gcore_filters = %q; want it unset", got)
		}
	})
}
