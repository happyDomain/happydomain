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

package domaininfo

import (
	"bufio"
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/openrdap/rdap"

	"git.happydns.org/happyDomain/internal/netguard"
)

// guardFor allows the given loopback addresses only.
func guardFor(t *testing.T, entries ...string) *netguard.Guard {
	t.Helper()
	g, err := netguard.New("test", "-test", entries)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func listen(t *testing.T, ip string) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", net.JoinHostPort(ip, "0"))
	if err != nil {
		t.Skipf("cannot listen on %s: %v", ip, err)
	}
	t.Cleanup(func() { ln.Close() })
	return ln
}

// whoisServer answers reply to every query, and counts the connections.
func whoisServer(t *testing.T, ip, reply string) (string, *atomic.Int32) {
	t.Helper()
	ln, hits := listen(t, ip), new(atomic.Int32)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			hits.Add(1)
			_, _ = bufio.NewReader(conn).ReadString('\n')
			_, _ = conn.Write([]byte(reply))
			conn.Close()
		}
	}()
	return ln.Addr().String(), hits
}

// A registrant can write a referral in a field of their own domain: it must
// not lead to an internal service.
func TestWhoisReferralIsGuarded(t *testing.T) {
	internal, hits := whoisServer(t, "127.0.0.2", "INTERNAL-SECRET\n")
	registry, _ := whoisServer(t, "127.0.0.1",
		"Domain Name: evil.test\nRegistrant Organization: ACME whois: "+internal+"\n")

	out, err := newWhoisClient(t.Context(), guardFor(t, "127.0.0.1")).Whois("evil.test", registry)
	if !errors.Is(err, netguard.ErrBlocked) {
		t.Errorf("err = %v, want it to wrap ErrBlocked", err)
	}
	if hits.Load() != 0 || strings.Contains(out, "INTERNAL-SECRET") {
		t.Errorf("the referral reached the internal service: %q", out)
	}

	// The same referral is followed when its address is allowed.
	out, err = newWhoisClient(t.Context(), guardFor(t, "127.0.0.1", "127.0.0.2")).Whois("evil.test", registry)
	if err != nil || !strings.Contains(out, "INTERNAL-SECRET") {
		t.Errorf("allowed referral not followed: %q, %v", out, err)
	}
}

func TestWhoisDialHonoursContext(t *testing.T) {
	addr, _ := whoisServer(t, "127.0.0.1", "")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := newWhoisClient(ctx, guardFor(t, "127.0.0.1")).Whois("example.com", addr); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}

func TestRDAPRedirectIsGuarded(t *testing.T) {
	var hits atomic.Int32
	internal := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1) }))
	internal.Listener.Close()
	internal.Listener = listen(t, "127.0.0.2")
	internal.Start()
	t.Cleanup(internal.Close)
	registry := httptest.NewServer(http.RedirectHandler(internal.URL, http.StatusFound))
	t.Cleanup(registry.Close)

	server, err := url.Parse(registry.URL)
	if err != nil {
		t.Fatal(err)
	}
	req := rdap.NewDomainRequest("evil.test").WithServer(server).WithContext(t.Context())
	if _, err := newRDAPClient(guardFor(t, "127.0.0.1").HTTPClient(rdapTimeout)).Do(req); err == nil {
		t.Error("want an error")
	}
	if hits.Load() != 0 {
		t.Error("the redirect reached the internal service")
	}
}

func TestDefaultPolicyRefusesLoopback(t *testing.T) {
	addr, hits := whoisServer(t, "127.0.0.1", "")
	if _, err := newWhoisClient(t.Context(), nil).Whois("example.com", addr); !errors.Is(err, netguard.ErrBlocked) {
		t.Errorf("WHOIS: err = %v, want it to wrap ErrBlocked", err)
	}
	if _, err := rdapHTTPClient.Get("http://" + addr); !errors.Is(err, netguard.ErrBlocked) {
		t.Errorf("RDAP: err = %v, want it to wrap ErrBlocked", err)
	}
	if hits.Load() != 0 {
		t.Error("loopback was reached")
	}
}
