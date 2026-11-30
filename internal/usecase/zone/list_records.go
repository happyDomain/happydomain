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
	"slices"
	"strings"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/usecase/service"
	"git.happydns.org/happyDomain/model"
	svcs "git.happydns.org/happyDomain/services"
)

// ListRecordsUsecase expands the service tree of a Zone into flat lists of raw
// DNS records and provides helpers to render them as a standard zone file.
type ListRecordsUsecase struct {
	serviceListRecordsUC *service.ListRecordsUsecase
}

// NewListRecordsUsecase constructs a ListRecordsUsecase with the given
// service record-listing dependency.
func NewListRecordsUsecase(serviceListRecordsUC *service.ListRecordsUsecase) *ListRecordsUsecase {
	return &ListRecordsUsecase{
		serviceListRecordsUC: serviceListRecordsUC,
	}
}

// ToZoneFile renders all records of zone as a standard zone-file string. The
// output is deterministic: the SOA record comes first, then the records in
// canonical DNS name order (a name followed by its subdomains), by type and
// by text. The git history of a zone hashes this text, so the same zone must
// always render the same.
func (uc *ListRecordsUsecase) ToZoneFile(domain *happydns.Domain, zone *happydns.Zone) (string, error) {
	records, err := uc.List(domain, zone)
	if err != nil {
		return "", happydns.InternalError{
			Err: fmt.Errorf("unable to retrieve records for old zone: %w", err),
		}
	}

	lines := make([]zoneFileLine, len(records))
	for i, rr := range records {
		lines[i] = zoneFileLine{
			labels: canonicalLabels(rr.Header().Name),
			rrtype: rr.Header().Rrtype,
			text:   rr.String(),
		}
	}
	slices.SortStableFunc(lines, compareZoneFileLines)

	var ret strings.Builder

	for _, line := range lines {
		ret.WriteString(line.text)
		ret.WriteString("\n")
	}

	return ret.String(), nil
}

// zoneFileLine holds a record with the keys it is sorted on.
type zoneFileLine struct {
	labels []string
	rrtype uint16
	text   string
}

// canonicalLabels returns the labels of name, lowercased, from the rightmost
// one: comparing these slices gives the canonical DNS name order of RFC 4034.
func canonicalLabels(name string) []string {
	labels := dns.SplitDomainName(strings.ToLower(name))
	slices.Reverse(labels)
	return labels
}

func compareZoneFileLines(a, b zoneFileLine) int {
	if aSOA, bSOA := a.rrtype == dns.TypeSOA, b.rrtype == dns.TypeSOA; aSOA != bSOA {
		if aSOA {
			return -1
		}
		return 1
	}
	if c := slices.Compare(a.labels, b.labels); c != 0 {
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
func (uc *ListRecordsUsecase) List(domain *happydns.Domain, zone *happydns.Zone) (rrs []happydns.Record, err error) {
	var svcRRs []happydns.Record

	for _, services := range zone.Services {
		for _, svc := range services {
			svcRRs, err = uc.serviceListRecordsUC.List(svc, domain.DomainName, zone.DefaultTTL)
			if err != nil {
				return
			}

			rrs = append(rrs, svcRRs...)
		}

		// Ensure SOA is the first record
		for i, rr := range rrs {
			if rr.Header().Rrtype == dns.TypeSOA {
				rrs[0], rrs[i] = rrs[i], rrs[0]
				break
			}
		}
	}

	// Collect SPF contributions and merge into single records per domain.
	rrs = svcs.CollectAndMergeSPF(domain.DomainName, zone, rrs, zone.DefaultTTL)

	return
}
