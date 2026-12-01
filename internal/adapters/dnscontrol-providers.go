// This file is part of the happyDomain (R) project.
// Copyright (c) 2020-2025 happyDomain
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
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/DNSControl/dnscontrol/v4/models"
	dnscontrol "github.com/DNSControl/dnscontrol/v4/pkg/providers"
	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/metrics"
	"git.happydns.org/happyDomain/model"
)

// RegisterDNSControlProviderAdapter registers a DNS provider that uses DNSControl as its backend.
// It automatically populates the provider's capabilities by querying DNSControl's capability system
// and sets the help link to the DNSControl documentation for that provider.
func RegisterDNSControlProviderAdapter(creator happydns.ProviderCreatorFunc, infos happydns.ProviderInfos, registerFunc happydns.RegisterProviderFunc) {
	prvInstance := creator().(DNSControlConfigAdapter)
	infos.Capabilities = append(infos.Capabilities, GetDNSControlProviderCapabilities(prvInstance)...)
	infos.HelpLink = "https://docs.dnscontrol.org/service-providers/providers/" + strings.ToLower(prvInstance.DNSControlName())

	registerFunc(creator, infos)
}

// GetDNSControlProviderCapabilities queries DNSControl to determine which capabilities
// a provider supports, including domain creation, zone listing, and supported record types.
// Returns a slice of capability strings in the format "rr-{type}-{name}" for record types
// and feature names like "CreateDomain" and "ListDomains" for provider features.
func GetDNSControlProviderCapabilities(prvd DNSControlConfigAdapter) (caps []string) {
	// Features
	if dnscontrol.ProviderHasCapability(prvd.DNSControlName(), dnscontrol.DocCreateDomains) {
		caps = append(caps, "CreateDomain")
	}
	if dnscontrol.ProviderHasCapability(prvd.DNSControlName(), dnscontrol.CanGetZones) {
		caps = append(caps, "ListDomains")
	}

	// Compatible RR
	for _, v := range []uint16{dns.TypeA, dns.TypeAAAA, dns.TypeCNAME, dns.TypeMX, dns.TypeNS, dns.TypeTXT} {
		caps = append(caps, fmt.Sprintf("rr-%d-%s", v, dns.TypeToString[v]))
	}
	if dnscontrol.ProviderHasCapability(prvd.DNSControlName(), dnscontrol.CanUseCAA) {
		caps = append(caps, fmt.Sprintf("rr-%d-%s", dns.TypeCAA, dns.TypeToString[dns.TypeCAA]))
	}
	if dnscontrol.ProviderHasCapability(prvd.DNSControlName(), dnscontrol.CanUseDHCID) {
		caps = append(caps, fmt.Sprintf("rr-%d-%s", dns.TypeDHCID, dns.TypeToString[dns.TypeDHCID]))
	}
	if dnscontrol.ProviderHasCapability(prvd.DNSControlName(), dnscontrol.CanUseDNAME) {
		caps = append(caps, fmt.Sprintf("rr-%d-%s", dns.TypeDNAME, dns.TypeToString[dns.TypeDNAME]))
	}
	if dnscontrol.ProviderHasCapability(prvd.DNSControlName(), dnscontrol.CanUseDS) {
		caps = append(caps, fmt.Sprintf("rr-%d-%s", dns.TypeDS, dns.TypeToString[dns.TypeDS]))
	}
	if dnscontrol.ProviderHasCapability(prvd.DNSControlName(), dnscontrol.CanUseHTTPS) {
		caps = append(caps, fmt.Sprintf("rr-%d-%s", dns.TypeHTTPS, dns.TypeToString[dns.TypeHTTPS]))
	}
	if dnscontrol.ProviderHasCapability(prvd.DNSControlName(), dnscontrol.CanUseLOC) {
		caps = append(caps, fmt.Sprintf("rr-%d-%s", dns.TypeLOC, dns.TypeToString[dns.TypeLOC]))
	}
	if dnscontrol.ProviderHasCapability(prvd.DNSControlName(), dnscontrol.CanUseNAPTR) {
		caps = append(caps, fmt.Sprintf("rr-%d-%s", dns.TypeNAPTR, dns.TypeToString[dns.TypeNAPTR]))
	}
	if dnscontrol.ProviderHasCapability(prvd.DNSControlName(), dnscontrol.CanUsePTR) {
		caps = append(caps, fmt.Sprintf("rr-%d-%s", dns.TypePTR, dns.TypeToString[dns.TypePTR]))
	}
	if dnscontrol.ProviderHasCapability(prvd.DNSControlName(), dnscontrol.CanUseRP) {
		caps = append(caps, fmt.Sprintf("rr-%d-%s", dns.TypeRP, dns.TypeToString[dns.TypeRP]))
	}
	if dnscontrol.ProviderHasCapability(prvd.DNSControlName(), dnscontrol.CanUseSMIMEA) {
		caps = append(caps, fmt.Sprintf("rr-%d-%s", dns.TypeSMIMEA, dns.TypeToString[dns.TypeSMIMEA]))
	}
	if dnscontrol.ProviderHasCapability(prvd.DNSControlName(), dnscontrol.CanUseSOA) {
		caps = append(caps, fmt.Sprintf("rr-%d-%s", dns.TypeSOA, dns.TypeToString[dns.TypeSOA]))
	}
	if dnscontrol.ProviderHasCapability(prvd.DNSControlName(), dnscontrol.CanUseSRV) {
		caps = append(caps, fmt.Sprintf("rr-%d-%s", dns.TypeSRV, dns.TypeToString[dns.TypeSRV]))
	}
	if dnscontrol.ProviderHasCapability(prvd.DNSControlName(), dnscontrol.CanUseSSHFP) {
		caps = append(caps, fmt.Sprintf("rr-%d-%s", dns.TypeSSHFP, dns.TypeToString[dns.TypeSSHFP]))
	}
	if dnscontrol.ProviderHasCapability(prvd.DNSControlName(), dnscontrol.CanUseSVCB) {
		caps = append(caps, fmt.Sprintf("rr-%d-%s", dns.TypeSVCB, dns.TypeToString[dns.TypeSVCB]))
	}
	if dnscontrol.ProviderHasCapability(prvd.DNSControlName(), dnscontrol.CanUseTLSA) {
		caps = append(caps, fmt.Sprintf("rr-%d-%s", dns.TypeTLSA, dns.TypeToString[dns.TypeTLSA]))
	}
	if dnscontrol.ProviderHasCapability(prvd.DNSControlName(), dnscontrol.CanUseOPENPGPKEY) {
		caps = append(caps, fmt.Sprintf("rr-%d-%s", dns.TypeOPENPGPKEY, dns.TypeToString[dns.TypeOPENPGPKEY]))
	}

	// Pseudo-types (ALIAS and friends), which happyDomain gives a private use
	// type code to.
	caps = append(caps, pseudoTypeCapabilities(prvd.DNSControlName())...)

	return
}

// DNSControlConfigAdapter is an interface that provider configurations must implement
// to work with DNSControl. It allows converting provider-specific configuration
// into the format expected by DNSControl's provider initialization.
type DNSControlConfigAdapter interface {
	// DNSControlName returns the DNSControl provider name (e.g., "CLOUDFLARE", "GANDI_V5")
	DNSControlName() string
	// ToDNSControlConfig converts the provider configuration into a map of string key-value pairs
	// that DNSControl uses to initialize the provider
	ToDNSControlConfig() (map[string]string, error)
}

// NewDNSControlProviderAdapter creates a new provider actuator instance from a DNSControl configuration.
// It initializes the DNSControl provider with the configuration and wraps it in a happyDomain-compatible interface.
// Returns an error if the provider configuration is invalid or DNSControl fails to create the provider.
func NewDNSControlProviderAdapter(configAdapter DNSControlConfigAdapter) (ret happydns.ProviderActuator, err error) {
	defer func() {
		if a := recover(); a != nil {
			err = fmt.Errorf("%s", a)
		}
	}()

	config, err := configAdapter.ToDNSControlConfig()
	if err != nil {
		return nil, err
	}

	provider, err := dnscontrol.CreateDNSProvider(configAdapter.DNSControlName(), config, nil)
	if err != nil {
		return nil, err
	}

	var auditor dnscontrol.RecordAuditor
	if p, ok := dnscontrol.DNSProviderTypes[configAdapter.DNSControlName()]; ok && p.RecordAuditor != nil {
		auditor = p.RecordAuditor
	}

	return &DNSControlAdapterNSProvider{
		DNSServiceProvider: provider,
		RecordAuditor:      auditor,
		providerName:       configAdapter.DNSControlName(),
		keptMetadata:       keptRecordMetadata[configAdapter.DNSControlName()],
	}, nil
}

// DNSControlAdapterNSProvider wraps a DNSControl provider to implement the happyDomain ProviderActuator interface.
// It provides a bridge between happyDomain's provider interface and DNSControl's provider system.
type DNSControlAdapterNSProvider struct {
	// DNSServiceProvider is the underlying DNSControl provider instance
	DNSServiceProvider dnscontrol.DNSServiceProvider
	// RecordAuditor validates records for provider-specific requirements
	RecordAuditor dnscontrol.RecordAuditor
	// providerName is the DNSControl provider name used for metrics labels
	providerName string
	// keptMetadata names the record metadata kept as they are online when
	// publishing a zone: see keptRecordMetadata.
	keptMetadata recordMetadataPolicy
}

// CanListZones checks if the provider supports listing zones (domains).
// Returns true if the provider implements the ZoneLister interface.
func (p *DNSControlAdapterNSProvider) CanListZones() bool {
	_, ok := p.DNSServiceProvider.(dnscontrol.ZoneLister)
	return ok
}

// observeProviderCall starts timing a provider API call and returns a closure
// that records the outcome. Intended use:
//
//	defer p.observeProviderCall("op")(&err)
//
// The returned closure reads *err at defer-execution time, so it observes the
// final value of the named return even if it is reassigned later in the
// function (including from a recover() block).
func (p *DNSControlAdapterNSProvider) observeProviderCall(operation string) func(err *error) {
	start := time.Now()
	return func(err *error) {
		status := "success"
		if err != nil && *err != nil {
			status = "error"
		}
		metrics.ProviderAPICallsTotal.WithLabelValues(p.providerName, operation, status).Inc()
		metrics.ProviderAPIDuration.WithLabelValues(p.providerName, operation).Observe(time.Since(start).Seconds())
	}
}

// CanCreateDomain checks if the provider supports creating new domains.
// Returns true if the provider implements the ZoneCreator interface.
func (p *DNSControlAdapterNSProvider) CanCreateDomain() bool {
	_, ok := p.DNSServiceProvider.(dnscontrol.ZoneCreator)
	return ok
}

// GetZoneRecords retrieves all DNS records for the specified domain from the provider.
// The domain parameter should be a fully qualified domain name (with or without trailing dot).
// Returns a slice of records converted from DNSControl's record format to happyDomain's Record type.
func (p *DNSControlAdapterNSProvider) GetZoneRecords(domain string) (ret []happydns.Record, err error) {
	var records models.Records

	defer p.observeProviderCall("get_zone_records")(&err)
	// Turn into an error the panics raised by the provider implementation and
	// by the record conversion below, so that malformed data coming from a
	// provider degrades one request instead of the whole server.
	//
	// This says nothing about the records happyDomain cannot represent: those
	// make DNSControl call log.Fatalf, hence os.Exit, which no recover() can
	// intercept. Keeping them away from ToRR() is the job of dropPseudoRecords.
	defer func() {
		if a := recover(); a != nil {
			ret = nil
			err = fmt.Errorf("%s", a)
		}
	}()

	records, err = p.DNSServiceProvider.GetZoneRecords(NewDNSControlDomainConfigName(domain))
	if err != nil {
		return
	}

	for _, rec := range dropPseudoRecords(records) {
		var rr happydns.Record
		rr, err = recordFromRecordConfig(rec)
		if err != nil {
			ret = nil
			return
		}

		ret = append(ret, rr)
	}

	return
}

// GetZoneCorrections compares desired records against the current zone state and returns
// the changes needed to synchronize them. It validates records using the provider's auditor
// before computing corrections.
// Returns a slice of corrections, the total number of corrections needed, the
// records whose provider settings they change (only reported by the providers
// computing their corrections with diff2), and any error.
func (p *DNSControlAdapterNSProvider) GetZoneCorrections(domain string, rrs []happydns.Record) (ret []*happydns.Correction, nbCorrections int, settingsChanges []*happydns.SettingsChange, err error) {
	defer p.observeProviderCall("get_zone_corrections")(&err)

	// Same scope as in GetZoneRecords: catches the panics of the provider
	// implementation, but not the log.Fatalf DNSControl raises on the record
	// types it considers pseudo-types. Registered first, so that the record
	// conversion and the auditor call below are covered too.
	defer func() {
		if a := recover(); a != nil {
			ret = nil
			settingsChanges = nil
			err = fmt.Errorf("%s", a)
		}
	}()

	err = checkPseudoTypesSupported(p.providerName, rrs)
	if err != nil {
		return
	}

	var dc *models.DomainConfig
	dc, err = NewDNSControlDomainConfig(strings.TrimSuffix(domain, "."), rrs)
	if err != nil {
		return
	}

	// Drop the records happyDomain cannot represent from the desired zone as
	// well as from the current one below, so the diff stays symmetric: a record
	// present on both sides yields no correction and is left untouched on the
	// provider. Filtering only one side would make DNSControl take it for a
	// record to delete, or, worse, for one to create: it would then reach
	// RecordConfig.ToRR() and abort the whole process.
	//
	// This is not hypothetical for the desired zone: a zone file uploaded with
	// a private-use type (TYPE65280) is stored as a dns.RFC3597, which
	// DNSControl turns into a RecordConfig with an empty Type.
	dc.Records = dropPseudoRecords(dc.Records)

	// The auditor runs on the records that will actually be published.
	if p.RecordAuditor != nil {
		errs := p.RecordAuditor(dc.Records)
		if errs != nil {
			err = fmt.Errorf("some records are incompatibles with this NS provider: %w. Please fix those errors and retry.", errors.Join(errs...))
			return
		}
	}

	// Retrieve current zone
	var records models.Records
	records, err = p.DNSServiceProvider.GetZoneRecords(dc)
	if err != nil {
		return nil, nbCorrections, nil, err
	}

	records = dropPseudoRecords(records)

	// Keep the provider settings happyDomain does not model, see
	// keptRecordMetadata. This must run before GetZoneRecordsCorrections:
	// providers fill in their defaults for missing metadata there (Cloudflare
	// in its preprocessConfig), and a filled in default would never be
	// replaced by the live value.
	keepRecordMetadata(dc.Records, records, p.keptMetadata)

	// Record how the provider pairs and compares the records, its own
	// settings included: its corrections only carry a message.
	// A provider diffing the domain twice reports the same desired
	// records twice: keep each only once, as the last diff saw it, since
	// that is the one the corrections come from.
	var observed []models.Modification
	index := map[*models.RecordConfig]int{}
	dc.ModificationsObserver = func(mods []models.Modification) {
		for _, mod := range mods {
			if i, ok := index[mod.Desired]; ok {
				observed[i] = mod
			} else {
				index[mod.Desired] = len(observed)
				observed = append(observed, mod)
			}
		}
	}

	// Compute needed corrections
	var corrections []*models.Correction
	corrections, nbCorrections, err = p.DNSServiceProvider.GetZoneRecordsCorrections(dc, records)
	if err != nil {
		return nil, nbCorrections, nil, err
	}

	ret = make([]*happydns.Correction, len(corrections))
	for i, correction := range corrections {
		id := sha256.Sum224([]byte(correction.Msg))

		ret[i] = &happydns.Correction{
			F:    correction.F,
			Id:   id[:],
			Msg:  correction.Msg,
			Kind: DNSControlCorrectionKindFromMessage(correction.Msg),
		}
	}

	for _, mod := range observed {
		if mod.ExistingExtra == mod.DesiredExtra {
			continue
		}
		settingsChanges = append(settingsChanges, &happydns.SettingsChange{
			Name:        strings.TrimSuffix(mod.Desired.NameFQDN, "."),
			Type:        mod.Desired.Type,
			Data:        mod.Desired.GetTargetCombined(),
			OldSettings: mod.ExistingExtra,
			NewSettings: mod.DesiredExtra,
		})
	}

	return ret, nbCorrections, settingsChanges, nil
}

// CreateDomain creates a new zone (domain) on the provider.
// The fqdn parameter should be a fully qualified domain name (with or without trailing dot).
// Returns an error if the provider doesn't support domain creation or if creation fails.
func (p *DNSControlAdapterNSProvider) CreateDomain(fqdn string) (err error) {
	defer p.observeProviderCall("create_domain")(&err)

	zc, ok := p.DNSServiceProvider.(dnscontrol.ZoneCreator)
	if !ok {
		err = fmt.Errorf("Provider doesn't support domain creation.")
		return
	}

	err = zc.EnsureZoneExists(NewDNSControlDomainConfigName(fqdn))
	return
}

// ListZones retrieves a list of all zones (domains) managed by this provider.
// Returns a slice of domain names or an error if the provider doesn't support listing
// or if the operation fails.
func (p *DNSControlAdapterNSProvider) ListZones() (zones []string, err error) {
	defer p.observeProviderCall("list_zones")(&err)

	zl, ok := p.DNSServiceProvider.(dnscontrol.ZoneLister)
	if !ok {
		err = fmt.Errorf("Provider doesn't support domain listing.")
		return
	}

	zones, err = zl.ListZones()
	return
}
