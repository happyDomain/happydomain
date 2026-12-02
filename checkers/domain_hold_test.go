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
	"testing"

	"git.happydns.org/happyDomain/model"
)

func TestDomainHoldRule_Evaluate(t *testing.T) {
	rule := &domainHoldRule{}

	cases := []struct {
		name   string
		status []string
		want   happydns.Status
		code   string
	}{
		{"nil status", nil, happydns.StatusOK, "hold_ok"},
		{"locked only", []string{"clientTransferProhibited"}, happydns.StatusOK, "hold_ok"},
		{"clientHold next to the transfer lock", []string{"clientHold", "clientTransferProhibited"}, happydns.StatusCrit, "hold_present"},
		{"spaced serverHold", []string{"server hold", "client transfer prohibited"}, happydns.StatusCrit, "hold_present"},
		{"both holds", []string{"clientHold", "serverHold"}, happydns.StatusCrit, "hold_present"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			obs := newWhoisObs(&WHOISData{Status: tc.status})
			states := rule.Evaluate(context.Background(), obs, nil)
			if len(states) != 1 {
				t.Fatalf("expected 1 state, got %d", len(states))
			}
			st := states[0]
			if st.Status != tc.want {
				t.Errorf("status = %v, want %v (msg=%q)", st.Status, tc.want, st.Message)
			}
			if st.Code != tc.code {
				t.Errorf("code = %q, want %q", st.Code, tc.code)
			}
		})
	}
}

func TestDomainHoldRule_EvaluateHoldStatusesOption(t *testing.T) {
	rule := &domainHoldRule{}

	cases := []struct {
		name   string
		hold   any
		status []string
		want   happydns.Status
		code   string
	}{
		{"empty falls back to the defaults", "", []string{"clientHold"}, happydns.StatusCrit, "hold_present"},
		{"separators only fall back to the defaults", " , ", []string{"serverHold"}, happydns.StatusCrit, "hold_present"},
		{"wrong type falls back to the defaults", 42, []string{"clientHold"}, happydns.StatusCrit, "hold_present"},
		{"custom list replaces the defaults", "serverHold", []string{"clientHold"}, happydns.StatusOK, "hold_ok"},
		{"custom list matches", "serverHold, pendingDelete", []string{"pending delete"}, happydns.StatusCrit, "hold_present"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			obs := newWhoisObs(&WHOISData{Status: tc.status})
			states := rule.Evaluate(context.Background(), obs, happydns.CheckerOptions{"holdStatuses": tc.hold})
			if len(states) != 1 {
				t.Fatalf("expected 1 state, got %d", len(states))
			}
			if st := states[0]; st.Status != tc.want || st.Code != tc.code {
				t.Errorf("got %v / %q, want %v / %q (msg=%q)", st.Status, st.Code, tc.want, tc.code, st.Message)
			}
		})
	}
}

func TestDomainHoldRule_EvaluateOKMeta(t *testing.T) {
	rule := &domainHoldRule{}
	obs := newWhoisObs(&WHOISData{Status: []string{"clientHold"}})
	states := rule.Evaluate(context.Background(), obs, happydns.CheckerOptions{"holdStatuses": "serverHold"})
	if len(states) != 1 || states[0].Code != "hold_ok" {
		t.Fatalf("expected one hold_ok state, got %+v", states)
	}
	checked, _ := states[0].Meta["checked"].([]string)
	if len(checked) != 1 || checked[0] != "serverHold" {
		t.Errorf("checked = %v, want [serverHold]", states[0].Meta["checked"])
	}
	present, _ := states[0].Meta["present"].([]string)
	if len(present) != 1 || present[0] != "clientHold" {
		t.Errorf("present = %v, want [clientHold]", states[0].Meta["present"])
	}
}

func TestDomainHoldRule_EvaluateObservationError(t *testing.T) {
	rule := &domainHoldRule{}
	obs := &stubObservationGetter{key: ObservationKeyWhois, err: errString("nope")}
	states := rule.Evaluate(context.Background(), obs, nil)
	if len(states) != 1 {
		t.Fatalf("expected 1 state, got %d", len(states))
	}
	if st := states[0]; st.Status != happydns.StatusError || st.Code != "hold_error" {
		t.Errorf("got %v / %q", st.Status, st.Code)
	}
}
