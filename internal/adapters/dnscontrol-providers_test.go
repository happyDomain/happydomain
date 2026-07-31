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
	dnscontrolmodels "github.com/DNSControl/dnscontrol/v4/models"
	dnscontrol "github.com/DNSControl/dnscontrol/v4/pkg/providers"
)

// mockDNSProvider implements dnscontrol.DNSServiceProvider (i.e. models.DNSProvider).
type mockDNSProvider struct {
	getZoneRecordsErr     error
	getZoneRecordsResult  dnscontrolmodels.Records
	correctionsErr        error
	panicOnGetZoneRecords bool
}

func (m *mockDNSProvider) GetNameservers(domain string) ([]*dnscontrolmodels.Nameserver, error) {
	return nil, nil
}

func (m *mockDNSProvider) GetZoneRecords(dc *dnscontrolmodels.DomainConfig) (dnscontrolmodels.Records, error) {
	if m.panicOnGetZoneRecords {
		panic("simulated provider panic")
	}
	return m.getZoneRecordsResult, m.getZoneRecordsErr
}

func (m *mockDNSProvider) GetZoneRecordsCorrections(dc *dnscontrolmodels.DomainConfig, existing dnscontrolmodels.Records) ([]*dnscontrolmodels.Correction, int, error) {
	return nil, 0, m.correctionsErr
}

// noopAuditor is a RecordAuditor that approves all records.
func noopAuditor(rcs []*dnscontrolmodels.RecordConfig) []error { return nil }

// newTestAdapter constructs a DNSControlAdapterNSProvider around the given
// provider mock.
func newTestAdapter(provider dnscontrol.DNSServiceProvider) *DNSControlAdapterNSProvider {
	return &DNSControlAdapterNSProvider{
		DNSServiceProvider: provider,
		RecordAuditor:      noopAuditor,
	}
}
