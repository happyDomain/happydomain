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

package svcs_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/miekg/dns"

	intsvc "git.happydns.org/happyDomain/internal/serviceanalyzer"
	"git.happydns.org/happyDomain/model"
	svcs "git.happydns.org/happyDomain/services"
	"git.happydns.org/happyDomain/services/abstract"
)

// storedRecordsZone has records of every registered service, but the origin
// (see storedRecordsOriginZone).
const storedRecordsZone = `$ORIGIN example.com.
$TTL 3600
@               IN NS    ns1.example.net.
@               IN NS    ns2.example.net.
@               IN MX    10 mail
@               IN TXT   "v=spf1 mx -all"
@               IN CAA   0 issue "letsencrypt.org"
_dmarc          IN TXT   "v=DMARC1; p=none"
sel._domainkey  IN CNAME sel.dkim.example.net.
default._bimi   IN TXT   "v=BIMI1; l=https://bimi.example.com/bimi/logo.svg"
bimi            IN CNAME happydomain.example.net.
www             IN A     192.0.2.1
www             IN AAAA  2001:db8::1
mail            IN A     192.0.2.2
blog            IN CNAME www
_sip._tcp       IN SRV   10 10 5060 sip
_submission._tcp IN SRV  0 1 587 mail
_avatars._tcp   IN SRV   0 0 80 www
sub             IN NS    ns.example.net.
misc            IN HINFO "cpu" "os"
note            IN TXT   "hello"
@               IN TXT   "google-site-verification=abc123"
_acme-challenge IN TXT   "token"
_github-challenge-myorg-org IN TXT "0123456789"
_caldavs._tcp   IN SRV   10 5 443 dav
_carddavs._tcp  IN SRV   10 5 443 dav
_kerberos._udp  IN SRV   0 0 88 kdc
_ldap._tcp      IN SRV   0 0 389 ldap
_matrix._tcp    IN SRV   10 0 8448 matrix
_xmpp-client._tcp IN SRV 5 0 5222 xmpp
_foo._tcp       IN SRV   0 0 1234 www
_svc._tcp.cn    IN CNAME svc.example.net.
autoconfig.cfg  IN CNAME happydomain.example.net.
autodiscover.cfg IN CNAME happydomain.example.net.
_imaps._tcp.cfg IN SRV   0 1 993 mail
_submission._tcp.cfg IN SRV 0 1 587 mail
_mta-sts        IN TXT   "v=STSv1; id=20260101"
mta-sts         IN CNAME happydomain.example.net.
_mta-sts.other  IN TXT   "v=STSv1; id=20260101"
_smtp._tls      IN TXT   "v=TLSRPTv1; rua=mailto:tls@example.com"
other._domainkey IN TXT  "v=DKIM1; k=rsa; p=MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQDH9It5KukPtcaKaaz/SEGALMOBfZvNzVMO5CFQHfT4df5wvl9n5/7RjJK/yB96jiWNabSTTlTfMbH4M2LhOWNppY8T1IjePbQnycPb5oG648BJF+DACuHVUTyN30BOAtD/B0KAfVi94jDc+NoDXK941bcz0KlvjngoKaCBmuvSSwIDAQAB"
brand._bimi     IN TXT   "v=BIMI1; l=https://example.org/logo.svg"
example.net._report._dmarc IN TXT "v=DMARC1"
_for-sale       IN TXT   "v=FORSALE1;fval=USD750"
@               IN NAPTR 100 10 "S" "SIP+D2U" "" _sip._udp
4.3.2.1.in-addr.arpa. IN PTR www
_443._tcp.www   IN TLSA  3 1 1 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
ssh             IN A     192.0.2.7
ssh             IN A     192.0.2.8
ssh             IN SSHFP 4 2 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
0123456789abcdef0123456789abcdef0123456789abcdef0123456789ab._openpgpkey IN OPENPGPKEY AQID
0123456789abcdef0123456789abcdef0123456789abcdef0123456789ab._smimecert IN SMIMEA 3 0 0 0102
gsuite          IN MX    1 aspmx.l.google.com.
gsuite          IN MX    5 alt1.aspmx.l.google.com.
`

// storedRecordsOriginZone gives an origin, which storedRecordsZone, without a SOA,
// gives as an NSOnlyOrigin.
const storedRecordsOriginZone = `$ORIGIN example.com.
$TTL 3600
@               IN SOA   ns1.example.net. hostmaster.example.com. 1 7200 3600 1209600 300
@               IN NS    ns1.example.net.
`

// analyzeAllServices gives the services of storedRecordsZone and
// storedRecordsOriginZone, one of each registered service type.
func analyzeAllServices(t *testing.T, origin string) (ret []*happydns.Service) {
	t.Helper()

	// Hosted services (BIMI, MTA-STS, email autoconfig) are detected on the
	// CNAME to the host serving their files.
	abstract.SetServiceHostingHost("happydomain.example.net")
	t.Cleanup(func() { abstract.SetServiceHostingHost("") })

	seen := map[string]bool{}
	for _, zone := range []string{storedRecordsZone, storedRecordsOriginZone} {
		zp := dns.NewZoneParser(strings.NewReader(zone), origin, "")
		var records []happydns.Record
		for rr, ok := zp.Next(); ok; rr, ok = zp.Next() {
			records = append(records, rr)
		}
		if err := zp.Err(); err != nil {
			t.Fatal(err)
		}

		zoneServices, _, err := intsvc.AnalyzeZone(origin, records)
		if err != nil {
			t.Fatalf("AnalyzeZone: %v", err)
		}
		for _, services := range zoneServices {
			for _, svc := range services {
				seen[svc.Type] = true
				ret = append(ret, svc)
			}
		}
	}

	// Every registered service must be in the zone, or the tests check
	// nothing for it.
	for svcType := range *intsvc.ListServices() {
		if !seen[svcType] {
			t.Errorf("the zone gives no %s service: add its records to storedRecordsZone", svcType)
		}
	}

	return
}

// sameRecords checks ServiceRecords gives the records the body stores: two calls
// give the same records, not copies, so that a change made to a record it
// gives is a change of the service.
func sameRecords(t *testing.T, svc *happydns.Service, origin string) {
	t.Helper()

	first := happydns.ServiceRecords(svc.Service)
	second := happydns.ServiceRecords(svc.Service)

	if len(first) != len(second) {
		t.Fatalf("%s on %q: %d records, then %d", svc.Type, svc.Domain, len(first), len(second))
	}
	for i := range first {
		if first[i] != second[i] {
			t.Errorf("%s on %q: record %d is a copy, not the stored record", svc.Type, svc.Domain, i)
		}
	}
}

func TestServiceRecordsGivesStoredRecords(t *testing.T) {
	const origin = "example.com."
	for _, svc := range analyzeAllServices(t, origin) {
		sameRecords(t, svc, origin)
	}
}

// The SSHFP stored before the body carried whole records lack their header:
// decoding the body completes it, and ServiceRecords gives them as stored.
func TestServiceRecordsGivesStoredLegacySSHFP(t *testing.T) {
	body := &svcs.SSHFPs{}
	if err := json.Unmarshal([]byte(`{"SSHFP":[{"Algorithm":4,"Type":2,"FingerPrint":"abcd"}]}`), body); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if hdr := body.SSHFP[0].Hdr; hdr.Rrtype != dns.TypeSSHFP || hdr.Class != dns.ClassINET {
		t.Errorf("header = %+v; want an SSHFP of class IN", hdr)
	}
	sameRecords(t, &happydns.Service{Service: body}, "example.com.")
}
