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

package serviceanalyzer_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/serviceanalyzer"
	"git.happydns.org/happyDomain/model"
	_ "git.happydns.org/happyDomain/services"
	_ "git.happydns.org/happyDomain/services/abstract"
)

// ttlZone has most of its records at 3600. fast keeps one at 300; the MX of
// lists share none with the zone, most at 600.
const ttlZone = `$ORIGIN example.com.
$TTL 3600
@     IN MX 10 mail
www   IN A  192.0.2.1
mail  IN A  192.0.2.2
fast  300 IN A 192.0.2.3
mixed IN A  192.0.2.4
mixed 60 IN AAAA 2001:db8::4
lists 600 IN MX 10 mx1
lists 600 IN MX 20 mx2
lists 60  IN MX 30 mx3
`

func analyzeTTLZone(t *testing.T) ([]happydns.Record, map[happydns.Subdomain][]*happydns.Service, uint32) {
	t.Helper()
	return analyzeZoneText(t, ttlZone)
}

func analyzeZoneText(t *testing.T, zone string) ([]happydns.Record, map[happydns.Subdomain][]*happydns.Service, uint32) {
	t.Helper()
	zp := dns.NewZoneParser(strings.NewReader(zone), "example.com.", "")
	var rrs []happydns.Record
	for rr, ok := zp.Next(); ok; rr, ok = zp.Next() {
		rrs = append(rrs, rr)
	}
	if err := zp.Err(); err != nil {
		t.Fatal(err)
	}
	svcs, defaultTTL, err := serviceanalyzer.AnalyzeZone("example.com.", rrs)
	if err != nil {
		t.Fatalf("AnalyzeZone: %v", err)
	}
	return rrs, svcs, defaultTTL
}

// onlyService is the single service of subdomain.
func onlyService(t *testing.T, svcs map[happydns.Subdomain][]*happydns.Service, subdomain happydns.Subdomain) *happydns.Service {
	t.Helper()
	if len(svcs[subdomain]) != 1 {
		t.Fatalf("services of %q = %d, want 1", subdomain, len(svcs[subdomain]))
	}
	return svcs[subdomain][0]
}

// recordTTLs are the TTLs the records of the service carry themselves, by
// record type.
func recordTTLs(t *testing.T, subdomain happydns.Subdomain, svc *happydns.Service) map[string][]uint32 {
	t.Helper()
	rrs, err := svc.Service.GetRecords(string(subdomain), 0, "example.com.")
	if err != nil {
		t.Fatalf("GetRecords: %v", err)
	}
	ttls := map[string][]uint32{}
	for _, rr := range rrs {
		rrtype := dns.TypeToString[rr.Header().Rrtype]
		ttls[rrtype] = append(ttls[rrtype], rr.Header().Ttl)
	}
	return ttls
}

func checkTTLs(t *testing.T, svcs map[happydns.Subdomain][]*happydns.Service, subdomain happydns.Subdomain, serviceTTL uint32, records map[string][]uint32) {
	t.Helper()
	svc := onlyService(t, svcs, subdomain)
	if svc.Ttl != serviceTTL {
		t.Errorf("TTL of the service of %q = %d, want %d", subdomain, svc.Ttl, serviceTTL)
	}
	if got := recordTTLs(t, subdomain, svc); !reflect.DeepEqual(got, records) {
		t.Errorf("TTLs of the records of %q = %v, want %v", subdomain, got, records)
	}
}

// The default TTL of a zone is the TTL most of its records have.
func TestAnalyzeZoneDefaultTTLIsTheMostUsed(t *testing.T) {
	_, _, defaultTTL := analyzeTTLZone(t)
	if defaultTTL != 3600 {
		t.Errorf("default TTL = %d, want 3600", defaultTTL)
	}
}

// A service with a record at the default TTL of the zone follows it, as do
// its records at that TTL; neither keeps a TTL of its own.
func TestAnalyzeZoneRecordsAtTheDefaultTTLFollowIt(t *testing.T) {
	_, svcs, _ := analyzeTTLZone(t)
	checkTTLs(t, svcs, "", 0, map[string][]uint32{"MX": {0}})
	checkTTLs(t, svcs, "www", 0, map[string][]uint32{"A": {0}})
	checkTTLs(t, svcs, "mail", 0, map[string][]uint32{"A": {0}})
}

// In a service following the default TTL of the zone, a record at another
// TTL keeps it.
func TestAnalyzeZoneOtherTTLStaysOnTheRecord(t *testing.T) {
	_, svcs, _ := analyzeTTLZone(t)
	checkTTLs(t, svcs, "mixed", 0, map[string][]uint32{"A": {0}, "AAAA": {60}})
}

// A service with no record at the default TTL of the zone takes the TTL
// most of its records have; its records at that TTL follow it.
func TestAnalyzeZoneServiceTakesTheTTLOfItsRecords(t *testing.T) {
	_, svcs, _ := analyzeTTLZone(t)
	checkTTLs(t, svcs, "fast", 300, map[string][]uint32{"A": {0}})
	checkTTLs(t, svcs, "lists", 600, map[string][]uint32{"MX": {0, 0, 60}})
}

// The records handed to the analysis keep their TTL.
func TestAnalyzeZoneLeavesTheRecordsTTL(t *testing.T) {
	rrs, _, _ := analyzeTTLZone(t)
	for _, rr := range rrs {
		if rr.Header().Ttl == 0 {
			t.Errorf("the record handed was changed: %s", rr)
		}
	}
}

// The services whose GetRecords gives copies of their records follow the
// default TTL of the zone too.
func TestAnalyzeZoneCopiedRecordsFollowTheDefaultTTL(t *testing.T) {
	_, svcs, _ := analyzeZoneText(t, `$ORIGIN example.com.
$TTL 3600
@              IN NS    ns1.example.net.
@              IN NS    ns2.example.net.
sel._domainkey IN CNAME sel.dkim.example.net.
www            IN A     192.0.2.1
`)
	for _, svc := range svcs[""] {
		if svc.Ttl != 0 {
			t.Errorf("TTL of %s = %d, want 0", svc.Type, svc.Ttl)
		}
		for rrtype, ttls := range recordTTLs(t, "", svc) {
			for _, ttl := range ttls {
				if ttl != 0 {
					t.Errorf("TTL of a %s record of %s = %d, want 0", rrtype, svc.Type, ttl)
				}
			}
		}
	}
}

// Analyzing records, as an edit does, keeps the TTL each record was given,
// even the one most of them have.
func TestAnalyzeRecordsKeepsTheTTL(t *testing.T) {
	var rrs []happydns.Record
	for _, s := range []string{"www.example.com. 3600 IN A 192.0.2.1", "www.example.com. 3600 IN AAAA 2001:db8::1"} {
		rr, err := dns.NewRR(s)
		if err != nil {
			t.Fatal(err)
		}
		rrs = append(rrs, rr)
	}
	svcs, err := serviceanalyzer.AnalyzeRecords("example.com.", rrs)
	if err != nil {
		t.Fatalf("AnalyzeRecords: %v", err)
	}
	if got := recordTTLs(t, "www", onlyService(t, svcs, "www")); !reflect.DeepEqual(got, map[string][]uint32{"A": {3600}, "AAAA": {3600}}) {
		t.Errorf("TTLs of the records = %v, want 3600 each", got)
	}
}

// On a tie, the most used TTL is the first of them in the zone.
func TestAnalyzeZoneDefaultTTLOnATieIsTheFirst(t *testing.T) {
	_, _, defaultTTL := analyzeZoneText(t, `$ORIGIN example.com.
a 600 IN A 192.0.2.1
b 60  IN A 192.0.2.2
c 60  IN A 192.0.2.3
d 600 IN A 192.0.2.4
`)
	if defaultTTL != 600 {
		t.Errorf("default TTL = %d, want 600, the first of the tie", defaultTTL)
	}
}

// The DNSSEC records, which no service holds, do not count in the default TTL.
func TestAnalyzeZoneDefaultTTLSkipsDNSSEC(t *testing.T) {
	_, _, defaultTTL := analyzeZoneText(t, `$ORIGIN example.com.
www  3600 IN A 192.0.2.1
mail 3600 IN A 192.0.2.2
www  300 IN NSEC mail.example.com. A RRSIG NSEC
mail 300 IN NSEC www.example.com. A RRSIG NSEC
www  300 IN RRSIG A 13 3 3600 20270101000000 20261201000000 12345 example.com. dGVzdA==
mail 300 IN RRSIG A 13 3 3600 20270101000000 20261201000000 12345 example.com. dGVzdA==
`)
	if defaultTTL != 3600 {
		t.Errorf("default TTL = %d, want 3600, the DNSSEC records skipped", defaultTTL)
	}
}
