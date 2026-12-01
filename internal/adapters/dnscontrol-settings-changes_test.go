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
	"github.com/DNSControl/dnscontrol/v4/pkg/diff2"

	"git.happydns.org/happyDomain/model"
)

const metaProxy = "cloudflare_proxy"

// proxyAwareProvider mimics how the Cloudflare provider computes corrections:
// a record with no proxy metadata gets the "off" default, and the proxy status
// takes part in the comparison.
type proxyAwareProvider struct {
	mockDNSProvider

	// diffTwice makes it diff the domain twice, diffCopy diff a copy of it.
	diffTwice, diffCopy bool
}

func (m *proxyAwareProvider) GetZoneRecordsCorrections(dc *dnscontrolmodels.DomainConfig, existing dnscontrolmodels.Records) ([]*dnscontrolmodels.Correction, int, error) {
	for _, rec := range dc.Records {
		if rec.Metadata == nil {
			rec.Metadata = map[string]string{}
		}
		if rec.Metadata[metaProxy] == "" {
			rec.Metadata[metaProxy] = "off"
		}
	}

	comparable := func(rec *dnscontrolmodels.RecordConfig) string {
		switch rec.Metadata[metaProxy] {
		case "on", "true":
			return "proxy=true"
		}
		return "proxy=false"
	}

	if m.diffCopy {
		var err error
		if dc, err = dc.Copy(); err != nil {
			return nil, 0, err
		}
	}
	if m.diffTwice {
		if _, _, err := diff2.ByRecord(existing, dc, comparable); err != nil {
			return nil, 0, err
		}
	}

	changes, n, err := diff2.ByRecord(existing, dc, comparable)
	if err != nil {
		return nil, 0, err
	}

	corrections := make([]*dnscontrolmodels.Correction, len(changes))
	for i, change := range changes {
		corrections[i] = &dnscontrolmodels.Correction{Msg: change.MsgsJoined}
	}

	return corrections, n, nil
}

// liveRecord builds a record as read from a provider, with the given proxy
// metadata ("" for none).
func liveRecord(t *testing.T, line, proxy string) *dnscontrolmodels.RecordConfig {
	t.Helper()

	rc := mustRecordConfig(t, "example.com", line)
	rc.Metadata = map[string]string{}
	if proxy != "" {
		rc.Metadata[metaProxy] = proxy
	}

	return rc
}

func TestGetZoneCorrectionsReportsSettingsChanges(t *testing.T) {
	tests := []struct {
		name   string
		live   []string
		wanted []string
		want   []happydns.SettingsChange
	}{
		{
			name:   "edited record losing its setting",
			live:   []string{"www.example.com. 300 IN A 192.0.2.1"},
			wanted: []string{"www.example.com. 300 IN A 192.0.2.99"},
			want: []happydns.SettingsChange{{
				Name: "www.example.com", Type: "A", Data: "192.0.2.99",
				OldSettings: "proxy=true", NewSettings: "proxy=false",
			}},
		},
		{
			name:   "untouched record losing its setting",
			live:   []string{"www.example.com. 300 IN A 192.0.2.1"},
			wanted: []string{"www.example.com. 300 IN A 192.0.2.1"},
			want: []happydns.SettingsChange{{
				Name: "www.example.com", Type: "A", Data: "192.0.2.1",
				OldSettings: "proxy=true", NewSettings: "proxy=false",
			}},
		},
		{
			name:   "created and deleted records",
			live:   []string{"old.example.com. 300 IN A 192.0.2.1"},
			wanted: []string{"new.example.com. 300 IN A 192.0.2.2"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := &proxyAwareProvider{}
			for _, line := range tt.live {
				provider.getZoneRecordsResult = append(provider.getZoneRecordsResult, liveRecord(t, line, "true"))
			}

			var wanted []happydns.Record
			for _, line := range tt.wanted {
				wanted = append(wanted, mustRR(t, line))
			}

			_, _, got, err := newTestAdapter(provider).GetZoneCorrections("example.com.", wanted)
			if err != nil {
				t.Fatalf("GetZoneCorrections returned an error: %s", err)
			}

			if len(got) != len(tt.want) {
				t.Fatalf("got %d settings changes, want %d: %v", len(got), len(tt.want), got)
			}
			for i := range tt.want {
				if *got[i] != tt.want[i] {
					t.Errorf("settings change %d = %+v, want %+v", i, *got[i], tt.want[i])
				}
			}
		})
	}
}

// A record edited with its settings kept raises no settings change.
func TestGetZoneCorrectionsSettingsKept(t *testing.T) {
	provider := &proxyAwareProvider{}
	provider.getZoneRecordsResult = dnscontrolmodels.Records{liveRecord(t, "www.example.com. 300 IN A 192.0.2.1", "off")}

	_, _, got, err := newTestAdapter(provider).GetZoneCorrections("example.com.", []happydns.Record{mustRR(t, "www.example.com. 300 IN A 192.0.2.99")})
	if err != nil {
		t.Fatalf("GetZoneCorrections returned an error: %s", err)
	}

	if len(got) != 0 {
		t.Errorf("got %v, want no settings change", got)
	}
}

// A provider diffing the domain twice, or a copy of it, reports each settings
// change once.
func TestGetZoneCorrectionsSettingsChangesObserved(t *testing.T) {
	want := happydns.SettingsChange{
		Name: "www.example.com", Type: "A", Data: "192.0.2.99",
		OldSettings: "proxy=true", NewSettings: "proxy=false",
	}

	for name, provider := range map[string]*proxyAwareProvider{
		"diffing twice":  {diffTwice: true},
		"diffing a copy": {diffCopy: true},
	} {
		t.Run(name, func(t *testing.T) {
			provider.getZoneRecordsResult = dnscontrolmodels.Records{liveRecord(t, "www.example.com. 300 IN A 192.0.2.1", "true")}

			_, _, got, err := newTestAdapter(provider).GetZoneCorrections("example.com.", []happydns.Record{mustRR(t, "www.example.com. 300 IN A 192.0.2.99")})
			if err != nil {
				t.Fatalf("GetZoneCorrections returned an error: %s", err)
			}

			if len(got) != 1 || *got[0] != want {
				t.Errorf("got %v, want only %+v", got, want)
			}
		})
	}
}

// A provider not going through diff2 reports no settings change.
func TestGetZoneCorrectionsWithoutDiff2(t *testing.T) {
	provider := &mockDNSProvider{}
	provider.getZoneRecordsResult = dnscontrolmodels.Records{liveRecord(t, "www.example.com. 300 IN A 192.0.2.1", "true")}

	_, _, got, err := newTestAdapter(provider).GetZoneCorrections("example.com.", []happydns.Record{mustRR(t, "www.example.com. 300 IN A 192.0.2.99")})
	if err != nil {
		t.Fatalf("GetZoneCorrections returned an error: %s", err)
	}

	if len(got) != 0 {
		t.Errorf("got %v, want no settings change", got)
	}
}
