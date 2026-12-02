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

package checkers

import (
	"context"
	"fmt"
	"strings"

	"git.happydns.org/happyDomain/model"
	"git.happydns.org/happyDomain/pkg/domaininfo"
)

// defaultHoldStatuses are the EPP statuses under which the registrar
// (clientHold) or the registry (serverHold) takes the domain out of the DNS:
// it still exists, but no longer resolves.
const defaultHoldStatuses = "clientHold,serverHold"

// holdStatuses returns the statuses listed in the holdStatuses option, or
// the default ones when the option lists none.
func holdStatuses(opts happydns.CheckerOptions) []string {
	var statuses []string
	if v, ok := opts["holdStatuses"].(string); ok {
		for s := range strings.SplitSeq(v, ",") {
			if s = strings.TrimSpace(s); s != "" {
				statuses = append(statuses, s)
			}
		}
	}
	if len(statuses) == 0 {
		return strings.Split(defaultHoldStatuses, ",")
	}
	return statuses
}

// domainHoldRule reports a domain put on hold, as seen in RDAP/WHOIS.
type domainHoldRule struct{}

func (r *domainHoldRule) Name() string {
	return "domain_hold_check"
}

func (r *domainHoldRule) Description() string {
	return "Verifies that the domain is not on hold (clientHold or serverHold by default), which takes it out of the DNS"
}

func (r *domainHoldRule) Evaluate(ctx context.Context, obs happydns.ObservationGetter, opts happydns.CheckerOptions) []happydns.CheckState {
	var whois WHOISData
	if err := obs.Get(ctx, ObservationKeyWhois, &whois); err != nil {
		return []happydns.CheckState{{
			Status:  happydns.StatusError,
			Message: fmt.Sprintf("Failed to get WHOIS data: %v", err),
			Code:    "hold_error",
		}}
	}

	checked := holdStatuses(opts)
	var held []string
	for _, h := range checked {
		if domaininfo.HasStatus(whois.Status, h) {
			held = append(held, h)
		}
	}

	if len(held) > 0 {
		return []happydns.CheckState{{
			Status:  happydns.StatusCrit,
			Message: fmt.Sprintf("Domain on hold (%s): it is taken out of the DNS and no longer resolves", strings.Join(held, ", ")),
			Code:    "hold_present",
			Meta: map[string]any{
				"held":    held,
				"present": whois.Status,
			},
		}}
	}

	return []happydns.CheckState{{
		Status:  happydns.StatusOK,
		Message: "Domain is not on hold",
		Code:    "hold_ok",
		Meta: map[string]any{
			"checked": checked,
			"present": whois.Status,
		},
	}}
}
