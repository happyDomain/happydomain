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

package serviceanalyzer

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/helpers"
	"git.happydns.org/happyDomain/model"
)

// ServiceAnalyzer is a callback function that inspects DNS records in an
// Analyzer and claims those that belong to a particular service type.
//
// A record the analyzer cannot parse is no error: the analyzer leaves it
// unclaimed, for the analyzers coming next and, at last, the orphans. An
// error returned is abnormal, such as a record claimed twice, and stops the
// analysis of the whole zone.
type ServiceAnalyzer func(*Analyzer) error

// recordPool holds DNS records and tracks which ones have been claimed by
// service analyzers.
type recordPool struct {
	zone    []happydns.Record
	claimed []bool
	// handed tells, for each copy SearchRR handed, the index of its record
	// in zone.
	handed map[happydns.Record]int
}

// SearchRR returns a copy of each unclaimed record that matches at least one
// of the given filters. Each record appears at most once in the result.
//
// Analyzers store the records in their bodies as handed, absolute: the
// analysis makes them relative once all analyzers ran (see
// makeRecordsRelative). Handing copies keeps the records of the zone intact,
// whatever an analyzer does with the ones it is handed, for the analyzers
// coming next and the orphans.
func (p *recordPool) SearchRR(arrs ...AnalyzerRecordFilter) (rrs []happydns.Record) {
	for i, record := range p.zone {
		if p.claimed[i] {
			continue
		}

		for _, arr := range arrs {
			rhdr := record.Header()
			rdtype := rhdr.Rrtype
			if strings.HasPrefix(rhdr.Name, arr.Prefix) &&
				strings.HasSuffix(rhdr.Name, arr.SubdomainsOf) &&
				strings.Contains(rhdr.Name, arr.DomainContains) &&
				(arr.Domain == "" || rhdr.Name == arr.Domain || rhdr.Name == strings.TrimSuffix(arr.Domain, ".")) &&
				(arr.Type == 0 || rdtype == arr.Type) &&
				(arr.Ttl == 0 || rhdr.Ttl == arr.Ttl) &&
				(arr.Contains == "" || strings.Contains(record.String(), arr.Contains)) {
				handed := helpers.CopyRecord(record)
				if p.handed == nil {
					p.handed = map[happydns.Record]int{}
				}
				p.handed[handed] = i
				rrs = append(rrs, handed)
				break
			}
		}
	}

	return
}

// markClaimed marks the record a copy handed by SearchRR stands for as
// claimed. Returns an error if the copy was not handed by SearchRR or the
// record was already claimed.
func (p *recordPool) markClaimed(rr happydns.Record) error {
	k, ok := p.handed[rr]
	if !ok {
		return errors.New("Record not found.")
	}
	if p.claimed[k] {
		return errors.New("Record already claimed.")
	}
	p.claimed[k] = true
	return nil
}

// serviceAccumulator collects services discovered during zone analysis,
// keyed by subdomain. It deduplicates services and normalizes domain names.
type serviceAccumulator struct {
	origin     string
	defaultTTL uint32
	services   map[happydns.Subdomain][]*happydns.Service
	// ttls are the TTLs of the records each service claimed.
	ttls map[*happydns.Service]*ttlCounter
}

// addService registers a service for the given domain and returns it. If the
// same service instance is already registered there, it returns that one. The
// service follows the default TTL: AnalyzeZone gives it its own TTL
// afterwards, if it has one, while an edit keeps on each record the TTL it was
// given.
func (sa *serviceAccumulator) addService(domain string, svc happydns.ServiceBody) (*happydns.Service, error) {
	// Remove origin to get a relative domain here
	sdomain := happydns.Subdomain(strings.TrimSuffix(helpers.DomainRelative(domain, sa.origin), ".")).Normalize()

	for _, service := range sa.services[sdomain] {
		if service.Service == svc {
			return service, nil
		}
	}

	id, err := happydns.NewRandomIdentifier()
	if err != nil {
		return nil, err
	}

	service := &happydns.Service{
		Service: svc,
		ServiceMeta: happydns.ServiceMeta{
			Id:     id,
			Type:   reflect.Indirect(reflect.ValueOf(svc)).Type().String(),
			Domain: string(sdomain),
		},
	}
	sa.services[sdomain] = append(sa.services[sdomain], service)

	return service, nil
}

// AnalyzerRecordFilter specifies criteria for matching DNS records.
// Zero-value fields are treated as wildcards (match anything).
type AnalyzerRecordFilter struct {
	Prefix         string
	Domain         string
	SubdomainsOf   string
	DomainContains string
	Contains       string
	Type           uint16
	Ttl            uint32
}

// Analyzer holds the state for zone analysis. It is composed of a recordPool
// (DNS records with mark-delete claiming) and a serviceAccumulator (services
// discovered so far, keyed by subdomain).
//
// # Claim protocol
//
// ServiceAnalyzer callbacks are invoked in weight order (lowest first).
// Each analyzer inspects the pool via SearchRR, then claims matching records
// with UseRR. UseRR marks the record as claimed and registers the service.
// Claimed records are invisible to subsequent SearchRR calls.
//
// For SPF, analyzers call ClaimSPFDirective to claim individual directives
// without claiming the whole TXT record. The SPF analyzer (weight 1) runs
// later and filters out claimed directives.
//
// After all analyzers run, unclaimed records are wrapped as Orphan services.
type Analyzer struct {
	recordPool
	serviceAccumulator
	claimedSPFDirectives map[string]map[string]bool // domain -> directive -> claimed
}

// GetOrigin returns the FQDN of the zone being analyzed.
func (a *Analyzer) GetOrigin() string {
	return a.origin
}

// GetDefaultTTL returns the default TTL for the zone being analyzed, 0 when
// only some of its records are (AnalyzeRecords).
func (a *Analyzer) GetDefaultTTL() uint32 {
	return a.defaultTTL
}

// ClaimSPFDirective marks an SPF directive as claimed by the given service for
// a domain. The directive is not removed from the zone; instead it will be
// filtered out when the SPF service analyzer runs later.
func (a *Analyzer) ClaimSPFDirective(domain string, directive string, svc happydns.ServiceBody) error {
	if a.claimedSPFDirectives == nil {
		a.claimedSPFDirectives = map[string]map[string]bool{}
	}
	if a.claimedSPFDirectives[domain] == nil {
		a.claimedSPFDirectives[domain] = map[string]bool{}
	}
	a.claimedSPFDirectives[domain][directive] = true

	// Ensure the service is registered (addService deduplicates)
	_, err := a.addService(domain, svc)
	return err
}

// GetClaimedSPFDirectives returns the set of SPF directives claimed by other
// services for the given domain.
func (a *Analyzer) GetClaimedSPFDirectives(domain string) map[string]bool {
	if a.claimedSPFDirectives == nil {
		return nil
	}
	return a.claimedSPFDirectives[domain]
}

// UseRR claims a DNS record, marking it as claimed in the record pool,
// and associates it with the given service. If svc is nil the record is
// simply claimed without registering a service.
func (a *Analyzer) UseRR(rr happydns.Record, domain string, svc happydns.ServiceBody) error {
	if err := a.markClaimed(rr); err != nil {
		return err
	}

	// svc nil, just drop the record from the zone (probably handle another way)
	if svc == nil {
		return nil
	}

	service, err := a.addService(domain, svc)
	if err != nil {
		return err
	}
	a.claimTTL(service, rr)
	return nil
}

// claimTTL notes the TTL of a record svc claimed.
func (a *Analyzer) claimTTL(svc *happydns.Service, rr happydns.Record) {
	if a.ttls == nil {
		a.ttls = map[*happydns.Service]*ttlCounter{}
	}
	if a.ttls[svc] == nil {
		a.ttls[svc] = &ttlCounter{}
	}
	a.ttls[svc].add(rr.Header().Ttl)
}

// getMostUsedTTL returns the TTL value that appears most frequently across
// the records of the zone, the first of them on a tie. The DNSSEC records,
// which no service holds, are not counted.
func getMostUsedTTL(zone []happydns.Record) uint32 {
	var ttls ttlCounter
	for _, rr := range zone {
		if !helpers.IsDNSSECType(rr.Header().Rrtype) {
			ttls.add(rr.Header().Ttl)
		}
	}
	return ttls.mostUsed()
}

// OrphanCreator is a function that creates an Orphan service wrapping a DNS record.
// It is set by the services package during init() to avoid a circular import.
var OrphanCreator func(record happydns.Record) happydns.ServiceBody

// AnalyzeZoneFile analyzes a zone file the user gave into services, with
// errors fit to show the user; within names the zone in them, such as "the
// domain example.com.". An empty file is refused: rather a failed export
// than a wish for no record.
func AnalyzeZoneFile(zoneFile io.Reader, origin, within string) (map[happydns.Subdomain][]*happydns.Service, uint32, error) {
	rrs, err := helpers.ParseZoneFile(zoneFile, origin)
	var outOfOrigin *helpers.OutOfOriginError
	if errors.As(err, &outOfOrigin) {
		return nil, 0, happydns.ValidationError{Msg: fmt.Sprintf("Record %q is not part of %s", outOfOrigin.Record.Header().String(), within)}
	} else if err != nil {
		return nil, 0, happydns.ValidationError{Msg: fmt.Sprintf("Unable to read your zone file: %s", err.Error())}
	}
	if len(rrs) == 0 {
		return nil, 0, happydns.ValidationError{Msg: "Your zone file contains no record"}
	}

	services, defaultTTL, err := AnalyzeZone(origin, rrs)
	if err != nil {
		return nil, 0, happydns.ValidationError{Msg: fmt.Sprintf("Unable to perform the analysis of your zone: %s", err.Error())}
	}
	return services, defaultTTL, nil
}

// AnalyzeZone converts the records of a whole zone into services (see
// AnalyzeRecords), and lets them follow the default TTL it finds, the one
// most of the records have:
//   - a service with a record at the default TTL follows it;
//   - any other takes the TTL most of its records have (the first of them,
//     on a tie);
//
// and the records of a service at the TTL it follows keep none of their own.
func AnalyzeZone(origin string, records []happydns.Record) (svcs map[happydns.Subdomain][]*happydns.Service, defaultTTL uint32, err error) {
	a, err := analyze(origin, records, getMostUsedTTL(records))
	if err != nil {
		return nil, 0, err
	}

	for _, services := range a.services {
		for _, svc := range services {
			a.followTTL(svc)
		}
	}

	return a.services, a.defaultTTL, nil
}

// followTTL lets svc follow the default TTL of the zone, or else the TTL
// most of its records have.
func (a *Analyzer) followTTL(svc *happydns.Service) {
	ttls := a.ttls[svc]
	if ttls == nil {
		return
	}

	if ttls.counts[a.defaultTTL] > 0 {
		svc.SetTTL(0, a.defaultTTL)
	} else {
		svc.SetTTL(ttls.mostUsed(), a.defaultTTL)
	}
}

// ttlCounter counts the TTLs it is given.
type ttlCounter struct {
	counts map[uint32]int
	// order holds each TTL once, in the order they were first given.
	order []uint32
}

// add counts one more ttl.
func (c *ttlCounter) add(ttl uint32) {
	if c.counts == nil {
		c.counts = map[uint32]int{}
	}
	if c.counts[ttl] == 0 {
		c.order = append(c.order, ttl)
	}
	c.counts[ttl]++
}

// mostUsed is the TTL most counted, the first given of them on a tie.
func (c *ttlCounter) mostUsed() (ret uint32) {
	best := 0
	for _, ttl := range c.order {
		if c.counts[ttl] > best {
			ret, best = ttl, c.counts[ttl]
		}
	}
	return
}

// AnalyzeRecords converts raw DNS records into higher-level services by
// running each registered ServiceAnalyzer in priority order. Records not
// claimed by any analyzer are wrapped as Orphan services. The records keep
// the TTL they were given, as an edit does.
func AnalyzeRecords(origin string, records []happydns.Record) (map[happydns.Subdomain][]*happydns.Service, error) {
	a, err := analyze(origin, records, 0)
	if err != nil {
		return nil, err
	}
	return a.services, nil
}

// analyze runs the analyzers on a copy of records, defaultTTL being the
// default TTL of the zone, 0 when unknown (an edit).
func analyze(origin string, records []happydns.Record, defaultTTL uint32) (a *Analyzer, err error) {
	// Create a copy of the records as we'll change them in the process
	zone := make([]happydns.Record, len(records))
	for i, record := range records {
		zone[i] = helpers.CopyRecord(record)
	}

	a = &Analyzer{
		recordPool: recordPool{
			zone:    zone,
			claimed: make([]bool, len(zone)),
		},
		serviceAccumulator: serviceAccumulator{
			origin:     origin,
			defaultTTL: defaultTTL,
			services:   map[happydns.Subdomain][]*happydns.Service{},
		},
	}

	for i, record := range a.zone {
		// Convert the records happyDomain has its own abstraction of (TXT merged into one string, storable SVCB)
		switch record.(type) {
		case *dns.TXT:
			a.zone[i] = happydns.NewTXT((record.(*dns.TXT)))
		case *dns.SPF:
			a.zone[i] = happydns.NewSPF((record.(*dns.SPF)))
		case *dns.SVCB:
			a.zone[i] = happydns.NewSVCB(record.(*dns.SVCB))
		case *dns.HTTPS:
			a.zone[i] = happydns.NewHTTPS(record.(*dns.HTTPS))
		}
	}

	// Find services between all registered ones
	for _, service := range OrderedServices() {
		if service.Analyzer == nil {
			continue
		}

		err = service.Analyzer(a)
		// The copies handed are only claimed during the run.
		a.handed = nil
		if err != nil {
			return
		}
	}

	// Consider unclaimed records as Orphan
	if OrphanCreator != nil {
		for i, record := range a.zone {
			if a.claimed[i] {
				continue
			}
			// Skip DNSSEC records
			if helpers.IsDNSSECType(record.Header().Rrtype) {
				continue
			}
			if record.Header().Name == "__dnssec."+origin && record.Header().Rrtype == dns.TypeTXT {
				continue
			}

			domain := record.Header().Name

			orphan := OrphanCreator(record)
			service, err := a.addService(domain, orphan)
			if err != nil {
				return nil, err
			}
			a.claimTTL(service, record)
		}
	}

	a.makeRecordsRelative()

	return
}

// makeRecordsRelative turns the records the services found, absolute, into
// the form their bodies store them in. A body is on a single subdomain.
func (a *Analyzer) makeRecordsRelative() {
	for _, svcs := range a.services {
		for _, svc := range svcs {
			helpers.ServiceRelative(svc.Service, a.origin, svc.Domain)
		}
	}
}
