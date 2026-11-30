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

package helpers

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"reflect"
	"strings"
	"testing"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/model"
)

func TestDomainFQDN(t *testing.T) {
	tests := []struct {
		name      string
		subdomain string
		origin    string
		expected  string
	}{
		{
			name:      "already FQDN",
			subdomain: "www.example.com.",
			origin:    "example.com.",
			expected:  "www.example.com.",
		},
		{
			name:      "relative subdomain",
			subdomain: "www",
			origin:    "example.com.",
			expected:  "www.example.com.",
		},
		{
			name:      "empty subdomain",
			subdomain: "",
			origin:    "example.com.",
			expected:  "example.com.",
		},
		{
			name:      "@ subdomain",
			subdomain: "@",
			origin:    "example.com.",
			expected:  "example.com.",
		},
		{
			name:      "root origin",
			subdomain: "www",
			origin:    ".",
			expected:  "www.",
		},
		{
			name:      "multi-level subdomain",
			subdomain: "api.v1",
			origin:    "example.com.",
			expected:  "api.v1.example.com.",
		},
		{
			name:      "origin without trailing dot",
			subdomain: "www",
			origin:    "example.com",
			expected:  "www.example.com",
		},
		{
			name:      "empty with origin without trailing dot",
			subdomain: "",
			origin:    "example.com",
			expected:  "example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DomainFQDN(tt.subdomain, tt.origin)
			if result != tt.expected {
				t.Errorf("DomainFQDN(%q, %q) = %q, want %q", tt.subdomain, tt.origin, result, tt.expected)
			}
		})
	}
}

func TestDomainJoin(t *testing.T) {
	tests := []struct {
		name     string
		domains  []string
		expected string
	}{
		{
			name:     "two domains",
			domains:  []string{"www", "example.com"},
			expected: "www.example.com",
		},
		{
			name:     "three domains",
			domains:  []string{"api", "v1", "example.com"},
			expected: "api.v1.example.com",
		},
		{
			name:     "single domain",
			domains:  []string{"example.com"},
			expected: "example.com",
		},
		{
			name:     "empty domain in middle",
			domains:  []string{"www", "", "example.com"},
			expected: "www.example.com",
		},
		{
			name:     "@ symbol stops joining",
			domains:  []string{"www", "@", "example.com"},
			expected: "www",
		},
		{
			name:     "FQDN stops joining",
			domains:  []string{"www", "example.com.", "ignored.com"},
			expected: "www.example.com.",
		},
		{
			name:     "all empty",
			domains:  []string{"", "", ""},
			expected: "",
		},
		{
			name:     "@ at start",
			domains:  []string{"@", "example.com"},
			expected: "",
		},
		{
			name:     "empty slice",
			domains:  []string{},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DomainJoin(tt.domains...)
			if result != tt.expected {
				t.Errorf("DomainJoin(%v) = %q, want %q", tt.domains, result, tt.expected)
			}
		})
	}
}

func TestDomainRelative(t *testing.T) {
	tests := []struct {
		name      string
		subdomain string
		origin    string
		expected  string
	}{
		{
			name:      "full FQDN relative to origin",
			subdomain: "www.example.com.",
			origin:    "example.com.",
			expected:  "www",
		},
		{
			name:      "full FQDN without trailing dot relative to origin",
			subdomain: "www.example.com",
			origin:    "example.com.",
			expected:  "www.example.com",
		},
		{
			name:      "origin without trailing dot",
			subdomain: "www.example.com.",
			origin:    "example.com",
			expected:  "www",
		},
		{
			name:      "subdomain equals origin",
			subdomain: "example.com.",
			origin:    "example.com.",
			expected:  "@",
		},
		{
			name:      "subdomain equals origin without dots",
			subdomain: "example.com",
			origin:    "example.com",
			expected:  "example.com",
		},
		{
			name:      "not relative to origin",
			subdomain: "www.other.com.",
			origin:    "example.com.",
			expected:  "www.other.com.",
		},
		{
			name:      "multi-level subdomain",
			subdomain: "api.v1.example.com.",
			origin:    "example.com.",
			expected:  "api.v1",
		},
		{
			name:      "already relative",
			subdomain: "www",
			origin:    "example.com.",
			expected:  "www",
		},
		{
			name:      "empty becomes @",
			subdomain: "",
			origin:    "example.com.",
			expected:  "@",
		},
		{
			name:      "origin in another case",
			subdomain: "www.Example.COM.",
			origin:    "example.com.",
			expected:  "www",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DomainRelative(tt.subdomain, tt.origin)
			if result != tt.expected {
				t.Errorf("DomainRelative(%q, %q) = %q, want %q", tt.subdomain, tt.origin, result, tt.expected)
			}
		})
	}
}

// DNS names are case-insensitive: an owner in another case than the
// subdomain is made relative all the same.
func TestRRRelativeSubdomain_CaseInsensitive(t *testing.T) {
	rr := &dns.A{Hdr: dns.RR_Header{Name: "_dmarc.WWW.Example.COM.", Rrtype: dns.TypeA, Class: dns.ClassINET}}
	RRRelativeSubdomain(rr, "example.com.", "www")
	if rr.Hdr.Name != "_dmarc" {
		t.Errorf("owner = %q, want %q", rr.Hdr.Name, "_dmarc")
	}
}

func TestNewRecord(t *testing.T) {
	tests := []struct {
		name     string
		domain   string
		rrtype   string
		ttl      uint32
		origin   string
		validate func(t *testing.T, rr dns.RR)
	}{
		{
			name:   "A record with relative domain",
			domain: "www",
			rrtype: "A",
			ttl:    3600,
			origin: "example.com.",
			validate: func(t *testing.T, rr dns.RR) {
				if rr.Header().Name != "www.example.com." {
					t.Errorf("Expected Name to be 'www.example.com.', got %q", rr.Header().Name)
				}
				if rr.Header().Rrtype != dns.TypeA {
					t.Errorf("Expected Rrtype to be TypeA, got %d", rr.Header().Rrtype)
				}
				if rr.Header().Ttl != 3600 {
					t.Errorf("Expected TTL to be 3600, got %d", rr.Header().Ttl)
				}
				if rr.Header().Class != dns.ClassINET {
					t.Errorf("Expected Class to be ClassINET, got %d", rr.Header().Class)
				}
			},
		},
		{
			name:   "AAAA record with absolute domain",
			domain: "www.example.com.",
			rrtype: "AAAA",
			ttl:    7200,
			origin: "example.com.",
			validate: func(t *testing.T, rr dns.RR) {
				if rr.Header().Name != "www.example.com." {
					t.Errorf("Expected Name to be 'www.example.com.', got %q", rr.Header().Name)
				}
				if rr.Header().Rrtype != dns.TypeAAAA {
					t.Errorf("Expected Rrtype to be TypeAAAA, got %d", rr.Header().Rrtype)
				}
				if rr.Header().Ttl != 7200 {
					t.Errorf("Expected TTL to be 7200, got %d", rr.Header().Ttl)
				}
			},
		},
		{
			name:   "MX record",
			domain: "@",
			rrtype: "MX",
			ttl:    1800,
			origin: "example.com.",
			validate: func(t *testing.T, rr dns.RR) {
				if rr.Header().Name != "example.com." {
					t.Errorf("Expected Name to be 'example.com.', got %q", rr.Header().Name)
				}
				if rr.Header().Rrtype != dns.TypeMX {
					t.Errorf("Expected Rrtype to be TypeMX, got %d", rr.Header().Rrtype)
				}
			},
		},
		{
			name:   "TXT record",
			domain: "_dmarc",
			rrtype: "TXT",
			ttl:    300,
			origin: "example.com.",
			validate: func(t *testing.T, rr dns.RR) {
				if rr.Header().Name != "_dmarc.example.com." {
					t.Errorf("Expected Name to be '_dmarc.example.com.', got %q", rr.Header().Name)
				}
				if rr.Header().Rrtype != dns.TypeTXT {
					t.Errorf("Expected Rrtype to be TypeTXT, got %d", rr.Header().Rrtype)
				}
			},
		},
		{
			name:   "CNAME record",
			domain: "www",
			rrtype: "CNAME",
			ttl:    600,
			origin: "example.com.",
			validate: func(t *testing.T, rr dns.RR) {
				if rr.Header().Rrtype != dns.TypeCNAME {
					t.Errorf("Expected Rrtype to be TypeCNAME, got %d", rr.Header().Rrtype)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NewRecord(tt.domain, tt.rrtype, tt.ttl, tt.origin)
			if result == nil {
				t.Fatal("NewRecord returned nil")
			}
			if dnsrr, ok := result.(dns.RR); ok {
				tt.validate(t, dnsrr)
			} else {
				t.Error("Result is not a dns.RR")
			}
		})
	}
}

func TestParseRecord(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		origin    string
		wantError bool
		validate  func(t *testing.T, rr dns.RR)
	}{
		{
			name:      "SOA record",
			input:     "@ 3600	IN	SOA a.misconfigured.dns.server.invalid. hostmaster 2025091001 10800 3600 604800 3600",
			origin:    "example.com.",
			wantError: false,
			validate: func(t *testing.T, rr dns.RR) {
				soa, ok := rr.(*dns.SOA)
				if !ok {
					t.Fatal("Expected *dns.SOA type")
				}
				if soa.Ns != "a.misconfigured.dns.server.invalid." {
					t.Errorf("Expected Ns a.misconfigured.dns.server.invalid., got %s", soa.Ns)
				}
				if soa.Mbox != "hostmaster.example.com." {
					t.Errorf("Expected Mbox hostmaster.example.com., got %s", soa.Mbox)
				}
				if soa.Header().Ttl != 3600 {
					t.Errorf("Expected TTL 3600, got %d", soa.Header().Ttl)
				}
			},
		},
		{
			name:      "A record",
			input:     "www 3600 IN A 192.0.2.1",
			origin:    "example.com.",
			wantError: false,
			validate: func(t *testing.T, rr dns.RR) {
				a, ok := rr.(*dns.A)
				if !ok {
					t.Fatal("Expected *dns.A type")
				}
				if a.A.String() != "192.0.2.1" {
					t.Errorf("Expected IP 192.0.2.1, got %s", a.A.String())
				}
				if a.Header().Ttl != 3600 {
					t.Errorf("Expected TTL 3600, got %d", a.Header().Ttl)
				}
			},
		},
		{
			name:      "AAAA record",
			input:     "www 7200 IN AAAA 2001:db8::1",
			origin:    "example.com.",
			wantError: false,
			validate: func(t *testing.T, rr dns.RR) {
				aaaa, ok := rr.(*dns.AAAA)
				if !ok {
					t.Fatal("Expected *dns.AAAA type")
				}
				if aaaa.AAAA.String() != "2001:db8::1" {
					t.Errorf("Expected IP 2001:db8::1, got %s", aaaa.AAAA.String())
				}
			},
		},
		{
			name:      "MX record",
			input:     "@ 1800 IN MX 10 mail.example.com.",
			origin:    "example.com.",
			wantError: false,
			validate: func(t *testing.T, rr dns.RR) {
				mx, ok := rr.(*dns.MX)
				if !ok {
					t.Fatal("Expected *dns.MX type")
				}
				if mx.Preference != 10 {
					t.Errorf("Expected preference 10, got %d", mx.Preference)
				}
				if mx.Mx != "mail.example.com." {
					t.Errorf("Expected Mx 'mail.example.com.', got %q", mx.Mx)
				}
			},
		},
		{
			name:      "CNAME record",
			input:     "www 600 IN CNAME target.example.com.",
			origin:    "example.com.",
			wantError: false,
			validate: func(t *testing.T, rr dns.RR) {
				cname, ok := rr.(*dns.CNAME)
				if !ok {
					t.Fatal("Expected *dns.CNAME type")
				}
				if cname.Target != "target.example.com." {
					t.Errorf("Expected Target 'target.example.com.', got %q", cname.Target)
				}
			},
		},
		{
			name:      "TXT record with single value",
			input:     "_dmarc 300 IN TXT \"v=DMARC1; p=none\"",
			origin:    "example.com.",
			wantError: false,
			validate: func(t *testing.T, rr dns.RR) {
				// ParseRecord returns happydns.TXT for TXT records
				if rr.Header().Rrtype != dns.TypeTXT {
					t.Errorf("Expected TypeTXT, got %d", rr.Header().Rrtype)
				}
			},
		},
		{
			name:      "NS record",
			input:     "@ 86400 IN NS ns1.example.com.",
			origin:    "example.com.",
			wantError: false,
			validate: func(t *testing.T, rr dns.RR) {
				ns, ok := rr.(*dns.NS)
				if !ok {
					t.Fatal("Expected *dns.NS type")
				}
				if ns.Ns != "ns1.example.com." {
					t.Errorf("Expected Ns 'ns1.example.com.', got %q", ns.Ns)
				}
			},
		},
		{
			name:      "SRV record",
			input:     "_http._tcp 3600 IN SRV 10 60 80 target.example.com.",
			origin:    "example.com.",
			wantError: false,
			validate: func(t *testing.T, rr dns.RR) {
				srv, ok := rr.(*dns.SRV)
				if !ok {
					t.Fatal("Expected *dns.SRV type")
				}
				if srv.Priority != 10 {
					t.Errorf("Expected Priority 10, got %d", srv.Priority)
				}
				if srv.Weight != 60 {
					t.Errorf("Expected Weight 60, got %d", srv.Weight)
				}
				if srv.Port != 80 {
					t.Errorf("Expected Port 80, got %d", srv.Port)
				}
				if srv.Target != "target.example.com." {
					t.Errorf("Expected Target 'target.example.com.', got %q", srv.Target)
				}
			},
		},
		{
			name:      "invalid record",
			input:     "invalid record format",
			origin:    "example.com.",
			wantError: true,
			validate:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseRecord(tt.input, tt.origin)
			if tt.wantError {
				if err == nil {
					t.Error("Expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}
			if result == nil {
				t.Fatal("ParseRecord returned nil")
			}
			if tt.validate != nil {
				if dnsrr, ok := result.(dns.RR); ok {
					tt.validate(t, dnsrr)
				}
			}
		})
	}
}

func TestRRRelative(t *testing.T) {
	origin := "example.com."

	tests := []struct {
		name     string
		input    dns.RR
		origin   string
		validate func(t *testing.T, rr dns.RR)
	}{
		{
			name: "A record",
			input: &dns.A{
				Hdr: dns.RR_Header{
					Name:   "www.example.com.",
					Rrtype: dns.TypeA,
					Class:  dns.ClassINET,
					Ttl:    3600,
				},
				A: []byte{192, 0, 2, 1},
			},
			origin: origin,
			validate: func(t *testing.T, rr dns.RR) {
				if rr.Header().Name != "www" {
					t.Errorf("Expected Name to be 'www', got %q", rr.Header().Name)
				}
			},
		},
		{
			name: "NS record",
			input: &dns.NS{
				Hdr: dns.RR_Header{
					Name:   "example.com.",
					Rrtype: dns.TypeNS,
					Class:  dns.ClassINET,
					Ttl:    86400,
				},
				Ns: "ns1.example.com.",
			},
			origin: origin,
			validate: func(t *testing.T, rr dns.RR) {
				ns := rr.(*dns.NS)
				if ns.Header().Name != "" {
					t.Errorf("Expected Name to be '', got %q", ns.Header().Name)
				}
				if ns.Ns != "ns1" {
					t.Errorf("Expected Ns to be 'ns1', got %q", ns.Ns)
				}
			},
		},
		{
			name: "MX record",
			input: &dns.MX{
				Hdr: dns.RR_Header{
					Name:   "example.com.",
					Rrtype: dns.TypeMX,
					Class:  dns.ClassINET,
					Ttl:    1800,
				},
				Preference: 10,
				Mx:         "mail.example.com.",
			},
			origin: origin,
			validate: func(t *testing.T, rr dns.RR) {
				mx := rr.(*dns.MX)
				if mx.Mx != "mail" {
					t.Errorf("Expected Mx to be 'mail', got %q", mx.Mx)
				}
			},
		},
		{
			name: "CNAME record",
			input: &dns.CNAME{
				Hdr: dns.RR_Header{
					Name:   "www.example.com.",
					Rrtype: dns.TypeCNAME,
					Class:  dns.ClassINET,
					Ttl:    600,
				},
				Target: "target.example.com.",
			},
			origin: origin,
			validate: func(t *testing.T, rr dns.RR) {
				cname := rr.(*dns.CNAME)
				if cname.Target != "target" {
					t.Errorf("Expected Target to be 'target', got %q", cname.Target)
				}
			},
		},
		{
			name: "SRV record",
			input: &dns.SRV{
				Hdr: dns.RR_Header{
					Name:   "_http._tcp.example.com.",
					Rrtype: dns.TypeSRV,
					Class:  dns.ClassINET,
					Ttl:    3600,
				},
				Priority: 10,
				Weight:   60,
				Port:     80,
				Target:   "server.example.com.",
			},
			origin: origin,
			validate: func(t *testing.T, rr dns.RR) {
				srv := rr.(*dns.SRV)
				if srv.Target != "server" {
					t.Errorf("Expected Target to be 'server', got %q", srv.Target)
				}
				if srv.Header().Name != "_http._tcp" {
					t.Errorf("Expected Name to be '_http._tcp', got %q", srv.Header().Name)
				}
			},
		},
		{
			name: "PTR record",
			input: &dns.PTR{
				Hdr: dns.RR_Header{
					Name:   "1.2.0.192.in-addr.arpa.",
					Rrtype: dns.TypePTR,
					Class:  dns.ClassINET,
					Ttl:    3600,
				},
				Ptr: "www.example.com.",
			},
			origin: origin,
			validate: func(t *testing.T, rr dns.RR) {
				ptr := rr.(*dns.PTR)
				if ptr.Ptr != "www" {
					t.Errorf("Expected Ptr to be 'www', got %q", ptr.Ptr)
				}
			},
		},
		{
			name: "SOA record",
			input: &dns.SOA{
				Hdr: dns.RR_Header{
					Name:   "example.com.",
					Rrtype: dns.TypeSOA,
					Class:  dns.ClassINET,
					Ttl:    3600,
				},
				Ns:      "ns1.example.com.",
				Mbox:    "admin.example.com.",
				Serial:  2024010101,
				Refresh: 3600,
				Retry:   600,
				Expire:  604800,
				Minttl:  86400,
			},
			origin: origin,
			validate: func(t *testing.T, rr dns.RR) {
				soa := rr.(*dns.SOA)
				if soa.Ns != "ns1" {
					t.Errorf("Expected Ns to be 'ns1', got %q", soa.Ns)
				}
				if soa.Mbox != "admin" {
					t.Errorf("Expected Mbox to be 'admin', got %q", soa.Mbox)
				}
			},
		},
		{
			name: "SOA record 2",
			input: &dns.SOA{
				Hdr: dns.RR_Header{
					Name:   "example.com.",
					Rrtype: dns.TypeSOA,
					Class:  dns.ClassINET,
					Ttl:    3600,
				},
				Ns:      "ns1.",
				Mbox:    "hostmaster.",
				Serial:  2024010101,
				Refresh: 3600,
				Retry:   600,
				Expire:  604800,
				Minttl:  86400,
			},
			origin: origin,
			validate: func(t *testing.T, rr dns.RR) {
				soa := rr.(*dns.SOA)
				if soa.Ns != "ns1." {
					t.Errorf("Expected Ns to be 'ns1.', got %q", soa.Ns)
				}
				if soa.Mbox != "hostmaster." {
					t.Errorf("Expected Mbox to be 'hostmaster.', got %q", soa.Mbox)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RRRelative(tt.input, tt.origin)
			if result == nil {
				t.Fatal("RRRelative returned nil")
			}
			tt.validate(t, result.(dns.RR))
		})
	}
}

func TestRRAbsolute(t *testing.T) {
	origin := "example.com."

	tests := []struct {
		name     string
		input    dns.RR
		origin   string
		validate func(t *testing.T, rr dns.RR)
	}{
		{
			name: "A record relative domain",
			input: &dns.A{
				Hdr: dns.RR_Header{
					Name:   "www",
					Rrtype: dns.TypeA,
					Class:  dns.ClassINET,
					Ttl:    3600,
				},
				A: []byte{192, 0, 2, 1},
			},
			origin: origin,
			validate: func(t *testing.T, rr dns.RR) {
				if rr.Header().Name != "www.example.com." {
					t.Errorf("Expected Name to be 'www.example.com.', got %q", rr.Header().Name)
				}
			},
		},
		{
			name: "NS record with relative Ns",
			input: &dns.NS{
				Hdr: dns.RR_Header{
					Name:   "@",
					Rrtype: dns.TypeNS,
					Class:  dns.ClassINET,
					Ttl:    86400,
				},
				Ns: "ns1",
			},
			origin: origin,
			validate: func(t *testing.T, rr dns.RR) {
				ns := rr.(*dns.NS)
				if ns.Header().Name != "example.com." {
					t.Errorf("Expected Name to be 'example.com.', got %q", ns.Header().Name)
				}
				if ns.Ns != "ns1.example.com." {
					t.Errorf("Expected Ns to be 'ns1.example.com.', got %q", ns.Ns)
				}
			},
		},
		{
			name: "MX record with relative Mx",
			input: &dns.MX{
				Hdr: dns.RR_Header{
					Name:   "@",
					Rrtype: dns.TypeMX,
					Class:  dns.ClassINET,
					Ttl:    1800,
				},
				Preference: 10,
				Mx:         "mail",
			},
			origin: origin,
			validate: func(t *testing.T, rr dns.RR) {
				mx := rr.(*dns.MX)
				if mx.Mx != "mail.example.com." {
					t.Errorf("Expected Mx to be 'mail.example.com.', got %q", mx.Mx)
				}
			},
		},
		{
			name: "CNAME record with relative Target",
			input: &dns.CNAME{
				Hdr: dns.RR_Header{
					Name:   "www",
					Rrtype: dns.TypeCNAME,
					Class:  dns.ClassINET,
					Ttl:    600,
				},
				Target: "target",
			},
			origin: origin,
			validate: func(t *testing.T, rr dns.RR) {
				cname := rr.(*dns.CNAME)
				if cname.Target != "target.example.com." {
					t.Errorf("Expected Target to be 'target.example.com.', got %q", cname.Target)
				}
			},
		},
		{
			name: "SRV record with relative Target",
			input: &dns.SRV{
				Hdr: dns.RR_Header{
					Name:   "_http._tcp",
					Rrtype: dns.TypeSRV,
					Class:  dns.ClassINET,
					Ttl:    3600,
				},
				Priority: 10,
				Weight:   60,
				Port:     80,
				Target:   "server",
			},
			origin: origin,
			validate: func(t *testing.T, rr dns.RR) {
				srv := rr.(*dns.SRV)
				if srv.Target != "server.example.com." {
					t.Errorf("Expected Target to be 'server.example.com.', got %q", srv.Target)
				}
				if srv.Header().Name != "_http._tcp.example.com." {
					t.Errorf("Expected Name to be '_http._tcp.example.com.', got %q", srv.Header().Name)
				}
			},
		},
		{
			name: "PTR record with relative Ptr",
			input: &dns.PTR{
				Hdr: dns.RR_Header{
					Name:   "1.2.0.192.in-addr.arpa.",
					Rrtype: dns.TypePTR,
					Class:  dns.ClassINET,
					Ttl:    3600,
				},
				Ptr: "www",
			},
			origin: origin,
			validate: func(t *testing.T, rr dns.RR) {
				ptr := rr.(*dns.PTR)
				if ptr.Ptr != "www.example.com." {
					t.Errorf("Expected Ptr to be 'www.example.com.', got %q", ptr.Ptr)
				}
			},
		},
		{
			name: "SOA record with relative fields",
			input: &dns.SOA{
				Hdr: dns.RR_Header{
					Name:   "@",
					Rrtype: dns.TypeSOA,
					Class:  dns.ClassINET,
					Ttl:    3600,
				},
				Ns:      "ns1",
				Mbox:    "admin",
				Serial:  2024010101,
				Refresh: 3600,
				Retry:   600,
				Expire:  604800,
				Minttl:  86400,
			},
			origin: origin,
			validate: func(t *testing.T, rr dns.RR) {
				soa := rr.(*dns.SOA)
				if soa.Ns != "ns1.example.com." {
					t.Errorf("Expected Ns to be 'ns1.example.com.', got %q", soa.Ns)
				}
				if soa.Mbox != "admin.example.com." {
					t.Errorf("Expected Mbox to be 'admin.example.com.', got %q", soa.Mbox)
				}
			},
		},
		{
			name: "empty origin",
			input: &dns.A{
				Hdr: dns.RR_Header{
					Name:   "www.example.com.",
					Rrtype: dns.TypeA,
					Class:  dns.ClassINET,
					Ttl:    3600,
				},
				A: []byte{192, 0, 2, 1},
			},
			origin: "",
			validate: func(t *testing.T, rr dns.RR) {
				if rr.Header().Name != "www.example.com." {
					t.Errorf("Expected Name to remain 'www.example.com.', got %q", rr.Header().Name)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RRAbsolute(tt.input, tt.origin)
			if result == nil {
				t.Fatal("RRAbsolute returned nil")
			}
			tt.validate(t, result.(dns.RR))
		})
	}
}

func TestCopyRecord(t *testing.T) {
	tests := []struct {
		name     string
		input    dns.RR
		validate func(t *testing.T, original, copy dns.RR)
	}{
		{
			name: "A record",
			input: &dns.A{
				Hdr: dns.RR_Header{
					Name:   "www.example.com.",
					Rrtype: dns.TypeA,
					Class:  dns.ClassINET,
					Ttl:    3600,
				},
				A: []byte{192, 0, 2, 1},
			},
			validate: func(t *testing.T, original, copy dns.RR) {
				origA := original.(*dns.A)
				copyA := copy.(*dns.A)
				if origA.A.String() != copyA.A.String() {
					t.Errorf("Expected IP to match, original: %s, copy: %s", origA.A.String(), copyA.A.String())
				}
				if origA.Header().Name != copyA.Header().Name {
					t.Errorf("Expected Name to match")
				}
				// Verify it's a deep copy by modifying the copy
				copyA.A = []byte{192, 0, 2, 2}
				if origA.A.String() == copyA.A.String() {
					t.Error("Copy is not deep - modifying copy affected original")
				}
			},
		},
		{
			name: "MX record",
			input: &dns.MX{
				Hdr: dns.RR_Header{
					Name:   "example.com.",
					Rrtype: dns.TypeMX,
					Class:  dns.ClassINET,
					Ttl:    1800,
				},
				Preference: 10,
				Mx:         "mail.example.com.",
			},
			validate: func(t *testing.T, original, copy dns.RR) {
				origMX := original.(*dns.MX)
				copyMX := copy.(*dns.MX)
				if origMX.Preference != copyMX.Preference {
					t.Errorf("Expected Preference to match, original: %d, copy: %d", origMX.Preference, copyMX.Preference)
				}
				if origMX.Mx != copyMX.Mx {
					t.Errorf("Expected Mx to match, original: %s, copy: %s", origMX.Mx, copyMX.Mx)
				}
				// Verify it's a deep copy
				copyMX.Mx = "mail2.example.com."
				if origMX.Mx == copyMX.Mx {
					t.Error("Copy is not deep - modifying copy affected original")
				}
			},
		},
		{
			name: "TXT record",
			input: &dns.TXT{
				Hdr: dns.RR_Header{
					Name:   "_dmarc.example.com.",
					Rrtype: dns.TypeTXT,
					Class:  dns.ClassINET,
					Ttl:    300,
				},
				Txt: []string{"v=DMARC1", "p=none"},
			},
			validate: func(t *testing.T, original, copy dns.RR) {
				origTXT := original.(*dns.TXT)
				copyTXT := copy.(*dns.TXT)
				if !reflect.DeepEqual(origTXT.Txt, copyTXT.Txt) {
					t.Errorf("Expected Txt to match, original: %v, copy: %v", origTXT.Txt, copyTXT.Txt)
				}
				// Verify it's a deep copy
				copyTXT.Txt[0] = "v=DMARC2"
				if origTXT.Txt[0] == copyTXT.Txt[0] {
					t.Error("Copy is not deep - modifying copy affected original")
				}
			},
		},
		{
			name: "SRV record",
			input: &dns.SRV{
				Hdr: dns.RR_Header{
					Name:   "_http._tcp.example.com.",
					Rrtype: dns.TypeSRV,
					Class:  dns.ClassINET,
					Ttl:    3600,
				},
				Priority: 10,
				Weight:   60,
				Port:     80,
				Target:   "server.example.com.",
			},
			validate: func(t *testing.T, original, copy dns.RR) {
				origSRV := original.(*dns.SRV)
				copySRV := copy.(*dns.SRV)
				if origSRV.Priority != copySRV.Priority ||
					origSRV.Weight != copySRV.Weight ||
					origSRV.Port != copySRV.Port ||
					origSRV.Target != copySRV.Target {
					t.Error("SRV record fields do not match")
				}
				// Verify it's a deep copy
				copySRV.Target = "server2.example.com."
				if origSRV.Target == copySRV.Target {
					t.Error("Copy is not deep - modifying copy affected original")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CopyRecord(tt.input)
			if result == nil {
				t.Fatal("CopyRecord returned nil")
			}
			if dnsrr, ok := result.(dns.RR); ok {
				tt.validate(t, tt.input, dnsrr)
			} else {
				t.Error("Result is not a dns.RR")
			}
		})
	}
}

// TestPseudoTypeTargetAbsolute locks how far the relativization of a zone is
// allowed to touch the pseudo-types: the ones pointing at a domain name follow
// the usual rule, while an AZURE_ALIAS carries an Azure resource id that must
// come back verbatim.
func TestPseudoTypeTargetAbsolute(t *testing.T) {
	const origin = "example.com."
	const resourceID = "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg/providers/Microsoft.Network/dnszones/example.com/A/www"

	alias := NewRecord("@", "ALIAS", 300, origin)
	alias.(*dns.PrivateRR).Data.(*happydns.HostnameRdata).Target = "target"

	if got := RRAbsolute(alias, origin).(*dns.PrivateRR).Data.(*happydns.HostnameRdata).Target; got != "target.example.com." {
		t.Errorf("the ALIAS target came back as %q, want %q", got, "target.example.com.")
	}

	azure := NewRecord("www", "AZURE_ALIAS", 300, origin)
	azure.(*dns.PrivateRR).Data.(*happydns.AzureAliasRdata).Target = resourceID

	azure = RRAbsolute(azure, origin)
	if got := azure.(*dns.PrivateRR).Data.(*happydns.AzureAliasRdata).Target; got != resourceID {
		t.Errorf("the AZURE_ALIAS target came back as %q, want it untouched", got)
	}

	azure = RDataRelative(azure, origin)
	if got := azure.(*dns.PrivateRR).Data.(*happydns.AzureAliasRdata).Target; got != resourceID {
		t.Errorf("the AZURE_ALIAS target came back as %q after relativization, want it untouched", got)
	}
}

// TestRDataNamesRoundTrip checks that every rdata field miekg/dns tags as a
// domain name is made relative to the zone by RDataRelative, and absolute
// again by RRAbsolute. TSIG and TKEY carry an algorithm name instead, kept as
// is.
func TestRDataNamesRoundTrip(t *testing.T) {
	const origin = "example.com."
	const name = "target.example.com."

	for rrtype, newRR := range dns.TypeToRR {
		if rrtype == dns.TypeTSIG || rrtype == dns.TypeTKEY {
			continue
		}

		rr := newRR()
		v := reflect.ValueOf(rr).Elem()
		if v.NumField() == 1 && v.Type().Field(0).Anonymous {
			// This is a redirection to another type
			v = v.Field(0)
		}

		var fields []int
		for i := 0; i < v.NumField(); i++ {
			tag := v.Type().Field(i).Tag.Get("dns")
			if tag != "domain-name" && tag != "cdomain-name" {
				continue
			}
			switch v.Field(i).Kind() {
			case reflect.String:
				v.Field(i).SetString(name)
			case reflect.Slice:
				v.Field(i).Set(reflect.ValueOf([]string{name}))
			default:
				continue
			}
			fields = append(fields, i)
		}
		if len(fields) == 0 {
			continue
		}

		value := func(i int) string {
			if f := v.Field(i); f.Kind() == reflect.Slice {
				return f.Index(0).String()
			} else {
				return f.String()
			}
		}

		rr.Header().Rrtype = rrtype
		RDataRelative(rr, origin)
		for _, i := range fields {
			if got := value(i); got != "target" {
				t.Errorf("%s.%s was made %q, want %q", dns.TypeToString[rrtype], v.Type().Field(i).Name, got, "target")
			}
		}

		RRAbsolute(rr, origin)
		for _, i := range fields {
			if got := value(i); got != name {
				t.Errorf("%s.%s came back as %q, want %q", dns.TypeToString[rrtype], v.Type().Field(i).Name, got, name)
			}
		}
	}
}

// TestSVCBTargetRelative checks the SVCB and HTTPS records as happyDomain
// stores them, and not as miekg/dns parses them.
func TestSVCBTargetRelative(t *testing.T) {
	const origin = "example.com."
	const name = "svc.example.com."

	svcb := &happydns.SVCB{Hdr: dns.RR_Header{Name: "@", Rrtype: dns.TypeSVCB}, Priority: 1, Target: name}
	RDataRelative(svcb, origin)
	if svcb.Target != "svc" {
		t.Errorf("the SVCB target was made %q, want %q", svcb.Target, "svc")
	}
	RRAbsolute(svcb, origin)
	if svcb.Target != name {
		t.Errorf("the SVCB target came back as %q, want %q", svcb.Target, name)
	}

	https := &happydns.HTTPS{SVCB: happydns.SVCB{Hdr: dns.RR_Header{Name: "@", Rrtype: dns.TypeHTTPS}, Priority: 1, Target: name}}
	RDataRelative(https, origin)
	if https.Target != "svc" {
		t.Errorf("the HTTPS target was made %q, want %q", https.Target, "svc")
	}
	RRAbsolute(https, origin)
	if https.Target != name {
		t.Errorf("the HTTPS target came back as %q, want %q", https.Target, name)
	}
}

func TestRDataKeepsAlgorithmNames(t *testing.T) {
	const origin = "example.com."
	const algorithm = "hmac-sha256.example.com."

	tsig := &dns.TSIG{Hdr: dns.RR_Header{Rrtype: dns.TypeTSIG}, Algorithm: algorithm}
	RDataRelative(tsig, origin)
	if tsig.Algorithm != algorithm {
		t.Errorf("the TSIG algorithm was made %q, want it untouched", tsig.Algorithm)
	}

	tkey := &dns.TKEY{Hdr: dns.RR_Header{Rrtype: dns.TypeTKEY}, Algorithm: algorithm}
	RDataRelative(tkey, origin)
	if tkey.Algorithm != algorithm {
		t.Errorf("the TKEY algorithm was made %q, want it untouched", tkey.Algorithm)
	}
}

func TestRDataNameFields(t *testing.T) {
	tests := []struct {
		rr   happydns.Record
		want []string
	}{
		{new(dns.SOA), []string{"Ns", "Mbox"}},
		{new(dns.MX), []string{"Mx"}},
		{new(dns.SVCB), []string{"Target"}},
		{new(dns.HTTPS), []string{"Target"}},
		{new(happydns.HTTPS), []string{"Target"}},
		{new(dns.TSIG), nil},
		{new(dns.A), nil},
		// Lists of names are made relative, but are not single fields.
		{new(dns.HIP), nil},
	}

	for _, tt := range tests {
		if got := RDataNameFields(tt.rr); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("RDataNameFields(%T) = %v, want %v", tt.rr, got, tt.want)
		}
	}
}

// TestConvertibleRecordNameFields checks that the records happyDomain stores in
// its own types tag their names like miekg/dns does, else RDataRelative would
// silently skip them. The types are found in the sources of the model, so a
// new one cannot be left out of this test.
func TestConvertibleRecordNameFields(t *testing.T) {
	records := map[string]happydns.ConvertibleRecord{
		"SPF":   new(happydns.SPF),
		"TXT":   new(happydns.TXT),
		"SVCB":  new(happydns.SVCB),
		"HTTPS": new(happydns.HTTPS),
	}

	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, "../../model", func(fi fs.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Recv == nil || fn.Name.Name != "ToRR" {
					continue
				}
				recv := fn.Recv.List[0].Type
				if star, ok := recv.(*ast.StarExpr); ok {
					recv = star.X
				}
				if name := recv.(*ast.Ident).Name; records[name] == nil {
					t.Errorf("happydns.%s converts to a miekg/dns record, add it to this test", name)
				}
			}
		}
	}

	for name, rr := range records {
		got := RDataNameFields(rr.(happydns.Record))
		want := RDataNameFields(rr.ToRR())
		if !reflect.DeepEqual(got, want) {
			t.Errorf("happydns.%s holds the names %v, want %v like miekg/dns", name, got, want)
		}
	}
}

func TestEmptyRDataNames(t *testing.T) {
	hdr := func(rrtype uint16) dns.RR_Header {
		return dns.RR_Header{Name: "www", Rrtype: rrtype, Class: dns.ClassINET, Ttl: 3600}
	}

	tests := []struct {
		name  string
		input happydns.Record
		want  []string
	}{
		{"CNAME with a target", &dns.CNAME{Hdr: hdr(dns.TypeCNAME), Target: "web"}, nil},
		{"CNAME pointing at the apex", &dns.CNAME{Hdr: hdr(dns.TypeCNAME), Target: "@"}, nil},
		{"CNAME without target", &dns.CNAME{Hdr: hdr(dns.TypeCNAME)}, []string{"Target"}},
		{"MX without host", &dns.MX{Hdr: hdr(dns.TypeMX), Preference: 10}, []string{"Mx"}},
		{"SRV with no service", &dns.SRV{Hdr: hdr(dns.TypeSRV), Target: "."}, nil},
		{"SOA missing both names", &dns.SOA{Hdr: hdr(dns.TypeSOA)}, []string{"Ns", "Mbox"}},
		{"record without names", &dns.A{Hdr: hdr(dns.TypeA), A: []byte{192, 0, 2, 1}}, nil},
		{"HIP with an empty rendezvous server", &dns.HIP{Hdr: hdr(dns.TypeHIP), RendezvousServers: []string{"rvs", ""}}, []string{"RendezvousServers"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EmptyRDataNames(tt.input); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEmptyRDataNames_PseudoType(t *testing.T) {
	rr := NewRecord("www", "ALIAS", 3600, "example.com.")
	if rr == nil {
		t.Fatal("ALIAS should be a known pseudo-type")
	}

	if got := EmptyRDataNames(rr); !reflect.DeepEqual(got, []string{"Target"}) {
		t.Errorf("an ALIAS without target: got %v, want [Target]", got)
	}

	rr.(*dns.PrivateRR).Data.(happydns.TargetRdata).SetTarget("web")
	if got := EmptyRDataNames(rr); got != nil {
		t.Errorf("an ALIAS with a target: got %v, want none", got)
	}
}

func TestServiceAbsolute(t *testing.T) {
	hdr := func(name string, rrtype uint16) dns.RR_Header {
		return dns.RR_Header{Name: name, Rrtype: rrtype, Class: dns.ClassINET, Ttl: 3600}
	}

	type nested struct {
		CNAME *dns.CNAME
	}
	body := &struct {
		MXs     []*dns.MX
		NS      happydns.Record
		Nested  nested
		ByName  map[string]*dns.PTR
		private *dns.CNAME
	}{
		MXs: []*dns.MX{
			{Hdr: hdr("", dns.TypeMX), Preference: 10, Mx: "mx"},
			{Hdr: hdr("", dns.TypeMX), Preference: 20, Mx: "mx.provider.net."},
		},
		NS:      &dns.NS{Hdr: hdr("", dns.TypeNS), Ns: "@"},
		Nested:  nested{CNAME: &dns.CNAME{Hdr: hdr("_dmarc", dns.TypeCNAME), Target: "smtp.mail"}},
		ByName:  map[string]*dns.PTR{"a": {Hdr: hdr("10", dns.TypePTR), Ptr: "host"}},
		private: &dns.CNAME{Hdr: hdr("", dns.TypeCNAME), Target: "web"},
	}

	ServiceAbsolute(body, "example.com", "mail")

	got := []string{
		body.MXs[0].String(),
		body.MXs[1].String(),
		body.NS.String(),
		body.Nested.CNAME.String(),
		body.ByName["a"].String(),
	}
	want := []string{
		"mail.example.com.\t3600\tIN\tMX\t10 mx.example.com.",
		"mail.example.com.\t3600\tIN\tMX\t20 mx.provider.net.",
		"mail.example.com.\t3600\tIN\tNS\texample.com.",
		"_dmarc.mail.example.com.\t3600\tIN\tCNAME\tsmtp.mail.example.com.",
		"10.mail.example.com.\t3600\tIN\tPTR\thost.example.com.",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}

	if body.private.Target != "web" {
		t.Errorf("unexported fields must be left alone, got %q", body.private.Target)
	}
}

type embeddedRecords struct {
	SRVs []*dns.SRV
}

type embeddedRecordList []*dns.SRV

type embeddedRecord struct {
	*dns.CNAME
}

// Exported fields of an embedded unexported struct are serialized by
// encoding/json, so they must be made absolute too.
func TestServiceAbsolute_EmbeddedUnexported(t *testing.T) {
	srv := func() *dns.SRV {
		return &dns.SRV{
			Hdr:    dns.RR_Header{Name: "_sip._tcp", Rrtype: dns.TypeSRV, Class: dns.ClassINET, Ttl: 3600},
			Port:   5060,
			Target: "srv",
		}
	}
	want := "_sip._tcp.example.com.\t3600\tIN\tSRV\t0 0 5060 srv.example.com."

	byValue := &struct {
		embeddedRecords
		Name string
	}{embeddedRecords: embeddedRecords{SRVs: []*dns.SRV{srv()}}}
	ServiceAbsolute(byValue, "example.com.", "")
	if got := byValue.SRVs[0].String(); got != want {
		t.Errorf("embedded struct: got %q, want %q", got, want)
	}

	byPointer := &struct {
		*embeddedRecords
	}{&embeddedRecords{SRVs: []*dns.SRV{srv()}}}
	ServiceAbsolute(byPointer, "example.com.", "")
	if got := byPointer.SRVs[0].String(); got != want {
		t.Errorf("embedded pointer: got %q, want %q", got, want)
	}

	// encoding/json skips embedded unexported non-struct types.
	skipped := &struct {
		embeddedRecordList
	}{embeddedRecordList{srv()}}
	ServiceAbsolute(skipped, "example.com.", "")
	if got := skipped.embeddedRecordList[0].Target; got != "srv" {
		t.Errorf("embedded non-struct must be left alone, got %q", got)
	}

	// An embedded unexported record cannot be reached through Interface().
	type holder struct {
		*embeddedRecord
	}
	record := &struct {
		Inner holder
	}{holder{&embeddedRecord{&dns.CNAME{Hdr: dns.RR_Header{Rrtype: dns.TypeCNAME}, Target: "web"}}}}
	ServiceAbsolute(record, "example.com.", "")
}

func TestServiceAbsolute_Apex(t *testing.T) {
	for _, subdomain := range []string{"", "@"} {
		mx := &dns.MX{Hdr: dns.RR_Header{Rrtype: dns.TypeMX, Class: dns.ClassINET, Ttl: 3600}, Preference: 10, Mx: "mx"}

		ServiceAbsolute(&struct{ MX *dns.MX }{mx}, "example.com.", subdomain)

		if want := "example.com.\t3600\tIN\tMX\t10 mx.example.com."; mx.String() != want {
			t.Errorf("subdomain %q: got %q, want %q", subdomain, mx.String(), want)
		}
	}
}

func TestCompareDomainNames(t *testing.T) {
	// RFC 4034, section 6.1.
	ordered := []string{
		"example.",
		"a.example.",
		"yljkjljk.a.example.",
		"Z.a.example.",
		"zABC.a.EXAMPLE.",
		"z.example.",
		"*.z.example.",
		"\\200.z.example.",
	}

	for i, a := range ordered {
		for j, b := range ordered {
			got := CompareDomainNames(a, b)
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if (got < 0) != (want < 0) || (got > 0) != (want > 0) {
				t.Errorf("CompareDomainNames(%q, %q) = %d, want sign of %d", a, b, got, want)
			}
		}
	}

	if c := CompareDomainNames("WWW.example.com.", "www.example.com."); c != 0 {
		t.Errorf("CompareDomainNames should ignore case, got %d", c)
	}
}
