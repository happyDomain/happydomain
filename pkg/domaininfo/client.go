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
	"context"
	"net"
	"net/http"
	"time"

	"github.com/likexian/whois"
	"github.com/openrdap/rdap"
	"github.com/openrdap/rdap/bootstrap"

	"git.happydns.org/happyDomain/internal/netguard"
)

// rdapTimeout bounds one RDAP request; the caller's context may be shorter.
const rdapTimeout = 30 * time.Second

// The server to ask is not always the registry's choice: the WHOIS library
// follows a referral found anywhere in an answer, including in the fields the
// registrant fills in, and an RDAP server may redirect. Both clients thus dial
// through the guard. WHOIS and RDAP servers are public: callers pass a nil
// guard, that is the default policy, whatever -outbound-allowed-target opens.

// guardedDialer gives the WHOIS library, which has no context support, a
// dialer bound to ctx and to the guard.
type guardedDialer struct {
	ctx   context.Context
	guard *netguard.Guard
}

func (d guardedDialer) Dial(network, address string) (net.Conn, error) {
	return d.guard.DialContext(d.ctx, network, address)
}

func newWhoisClient(ctx context.Context, guard *netguard.Guard) *whois.Client {
	return whois.NewClient().SetDialer(guardedDialer{ctx, guard})
}

// rdapHTTPClient is shared by every lookup, to reuse its connections.
var rdapHTTPClient = (*netguard.Guard)(nil).HTTPClient(rdapTimeout)

func newRDAPClient(client *http.Client) *rdap.Client {
	return &rdap.Client{HTTP: client, Bootstrap: &bootstrap.Client{HTTP: client}}
}
