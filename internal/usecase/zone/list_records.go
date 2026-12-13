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

package zone

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/DNSControl/dnscontrol/v4/pkg/prettyzone"
	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/adapters"
	"git.happydns.org/happyDomain/internal/helpers"
	"git.happydns.org/happyDomain/internal/usecase/service"
	"git.happydns.org/happyDomain/model"
	svcs "git.happydns.org/happyDomain/services"
)

// ListRecordsUsecase expands the service tree of a Zone into flat lists of raw
// DNS records and provides helpers to render them as a standard zone file.
type ListRecordsUsecase struct{}

// NewListRecordsUsecase constructs a ListRecordsUsecase.
func NewListRecordsUsecase() *ListRecordsUsecase {
	return &ListRecordsUsecase{}
}

// ToZoneFile renders all records of zone as a standard zone-file string. The
// records are sorted by owner name, after the SOA and the apex NS records, so
// the same zone always renders to the same text.
func (uc *ListRecordsUsecase) ToZoneFile(domain *happydns.Domain, zone *happydns.Zone) string {
	return writeZoneFileLines(uc.sortedRecords(domain, zone), func(rr happydns.Record) string {
		return rr.String()
	})
}

// ToRelativeZoneFile renders the records of zone in the order of ToZoneFile,
// with owner and rdata names relative to the domain, "@" being its apex: the
// text AddRecords reads back.
func (uc *ListRecordsUsecase) ToRelativeZoneFile(domain *happydns.Domain, zone *happydns.Zone) string {
	origin := dns.Fqdn(domain.DomainName)

	return writeZoneFileLines(uc.sortedRecords(domain, zone), func(rr happydns.Record) string {
		rr = helpers.RRRelative(helpers.CopyRecord(rr), origin)
		owner := rr.Header().Name
		rr.Header().Name = ""
		if owner == "" {
			owner = "@"
		}
		// miekg/dns writes a name "@" as "\@", a label: the apex is "@".
		return owner + escapedApex.ReplaceAllString(rr.String(), "${1}@${2}")
	})
}

// ToBindZoneFile renders the records of zone as a BIND zone file: $ORIGIN,
// $TTL the default TTL of the zone, then the records with names relative to
// the domain, grouped by owner and without the TTLs equal to the default one.
func (uc *ListRecordsUsecase) ToBindZoneFile(domain *happydns.Domain, zone *happydns.Zone) (string, error) {
	origin := dns.Fqdn(domain.DomainName)

	// Owners stay absolute: prettyzone shortens them itself.
	records := uc.List(domain, zone)
	for i, rr := range records {
		records[i] = helpers.RDataRelative(helpers.CopyRecord(rr), origin)
	}

	rcs, err := adapter.DNSControlRRtoRC(records, origin)
	if err != nil {
		return "", err
	}

	var ret strings.Builder
	fmt.Fprintf(&ret, "$ORIGIN %s\n", origin)
	if err := prettyzone.WriteZoneFileRC(&ret, rcs, strings.TrimSuffix(origin, "."), zone.DefaultTTL, nil); err != nil {
		return "", err
	}

	return escapedApex.ReplaceAllString(ret.String(), "${1}@${2}"), nil
}

// escapedApex matches a name "@" in the text of a record, which miekg/dns
// escapes. A name with a label "@" just under the apex reads the same; no
// hostname has one.
var escapedApex = regexp.MustCompile(`(\s)\\@(\s|$)`)

// sortedRecords lists the records of zone in the order of the exports: the
// SOA, the apex NS records, then the others by owner name, type and text.
func (uc *ListRecordsUsecase) sortedRecords(domain *happydns.Domain, zone *happydns.Zone) []happydns.Record {
	records := uc.List(domain, zone)
	origin := dns.Fqdn(domain.DomainName)

	lines := make([]zoneFileLine, len(records))
	for i, rr := range records {
		hdr := rr.Header()
		rank := 2
		if hdr.Rrtype == dns.TypeSOA {
			rank = 0
		} else if hdr.Rrtype == dns.TypeNS && strings.EqualFold(hdr.Name, origin) {
			rank = 1
		}
		lines[i] = zoneFileLine{
			rank:   rank,
			name:   hdr.Name,
			rrtype: hdr.Rrtype,
			text:   rr.String(),
			rr:     rr,
		}
	}
	slices.SortFunc(lines, compareZoneFileLines)

	sorted := make([]happydns.Record, len(lines))
	for i, line := range lines {
		sorted[i] = line.rr
	}
	return sorted
}

// writeZoneFileLines writes each record of records on its own line, as text
// gives it.
func writeZoneFileLines(records []happydns.Record, text func(happydns.Record) string) string {
	var ret strings.Builder

	for _, rr := range records {
		ret.WriteString(text(rr))
		ret.WriteString("\n")
	}

	return ret.String()
}

// zoneFileLine precomputes the text of a record, so it is not rebuilt on
// each comparison.
type zoneFileLine struct {
	rank   int // 0 for the SOA, 1 for the apex NS, 2 for the others
	name   string
	rrtype uint16
	text   string
	rr     happydns.Record
}

func compareZoneFileLines(a, b zoneFileLine) int {
	if c := cmp.Compare(a.rank, b.rank); c != 0 {
		return c
	}
	if c := helpers.CompareDomainNames(a.name, b.name); c != 0 {
		return c
	}
	if c := cmp.Compare(a.rrtype, b.rrtype); c != 0 {
		return c
	}
	return strings.Compare(a.text, b.text)
}

// List expands every service in zone into its raw DNS records, ensures the SOA
// record is first, and merges SPF contributions into single TXT records per
// domain name.
func (uc *ListRecordsUsecase) List(domain *happydns.Domain, zone *happydns.Zone) (rrs []happydns.Record) {
	for _, services := range zone.Services {
		for _, svc := range services {
			rrs = append(rrs, service.ListRecords(svc, domain.DomainName, zone.DefaultTTL)...)
		}
	}

	// Ensure SOA is the first record
	for i, rr := range rrs {
		if rr.Header().Rrtype == dns.TypeSOA {
			rrs[0], rrs[i] = rrs[i], rrs[0]
			break
		}
	}

	// Collect SPF contributions and merge into single records per domain.
	rrs = svcs.CollectAndMergeSPF(domain.DomainName, zone, rrs, zone.DefaultTTL)

	return
}
