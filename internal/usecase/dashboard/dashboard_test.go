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

package dashboard_test

import (
	"strings"
	"testing"
	"time"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/serviceanalyzer"
	"git.happydns.org/happyDomain/internal/storage/inmemory"
	checkerUC "git.happydns.org/happyDomain/internal/usecase/checker"
	"git.happydns.org/happyDomain/internal/usecase/dashboard"
	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	"git.happydns.org/happyDomain/model"
	svcs "git.happydns.org/happyDomain/services"
)

type domainList []*happydns.Domain

func (l domainList) ListUserDomains(*happydns.User) ([]*happydns.Domain, error) { return l, nil }

type fixture struct {
	t     *testing.T
	store interface {
		CreateZone(*happydns.Zone) error
		CreateDomain(*happydns.Domain) error
		CreateExecution(*happydns.Execution) error
	}
}

// zone stores a zone analyzed from the given records; published sets its
// publication date.
func (f fixture) zone(origin string, published bool, records ...string) *happydns.Zone {
	f.t.Helper()
	var rrs []happydns.Record
	for _, r := range records {
		rr, err := dns.NewRR(r)
		if err != nil {
			f.t.Fatal(err)
		}
		rrs = append(rrs, rr)
	}
	svcs, ttl, err := serviceanalyzer.AnalyzeZone(origin, rrs)
	if err != nil {
		f.t.Fatal(err)
	}
	z := &happydns.Zone{ZoneMeta: happydns.ZoneMeta{DefaultTTL: ttl}, Services: svcs}
	if published {
		now := time.Now()
		z.CommitDate, z.Published = &now, &now
	}
	if err := f.store.CreateZone(z); err != nil {
		f.t.Fatal(err)
	}
	return z
}

func (f fixture) domain(name string, history ...*happydns.Zone) *happydns.Domain {
	f.t.Helper()
	d := &happydns.Domain{DomainName: name}
	for _, z := range history {
		d.ZoneHistory = append(d.ZoneHistory, z.Id)
	}
	if err := f.store.CreateDomain(d); err != nil {
		f.t.Fatal(err)
	}
	return d
}

func findService(z *happydns.Zone, svctype string) *happydns.Service {
	for _, svcs := range z.Services {
		for _, s := range svcs {
			if s.Type == svctype {
				return s
			}
		}
	}
	return nil
}

func TestListServices(t *testing.T) {
	store, err := inmemory.Instantiate()
	if err != nil {
		t.Fatal(err)
	}
	f := fixture{t: t, store: store}
	zones := zoneUC.NewZoneUsecases(store, serviceUC.NewServiceUsecases())
	statusUC := checkerUC.NewCheckStatusUsecase(store, store, store, store, nil)

	user := &happydns.User{}
	user.Id, _ = happydns.NewRandomIdentifier()

	// a.org: published DMARC p=none, draft changed to p=reject.
	aPub := f.zone("a.org.", true,
		`_dmarc.a.org. 3600 IN TXT "v=DMARC1; p=none"`,
		`a.org. 3600 IN TXT "v=spf1 -all"`)
	aDraft := f.zone("a.org.", false,
		`_dmarc.a.org. 3600 IN TXT "v=DMARC1; p=reject"`,
		`a.org. 3600 IN TXT "v=spf1 -all"`)
	a := f.domain("a.org.", aDraft, aPub)

	// b.org: never published.
	bDraft := f.zone("b.org.", false, `_dmarc.b.org. 3600 IN TXT "v=DMARC1; p=none"`)
	b := f.domain("b.org.", bDraft)

	// c.org: the head of the history is the published zone.
	cPub := f.zone("c.org.", true, `c.org. 3600 IN TXT "v=spf1 -all"`)
	c := f.domain("c.org.", cPub)

	dmarc := findService(aPub, "svcs.DMARC")
	if dmarc == nil {
		t.Fatal("no DMARC service analyzed")
	}
	if err := store.CreateExecution(&happydns.Execution{
		CheckerID: "dmarc_checker",
		Target:    happydns.CheckTarget{UserId: user.Id.String(), DomainId: a.Id.String(), ServiceId: dmarc.Id.String()},
		StartedAt: time.Now(),
		Status:    happydns.ExecutionDone,
		Result:    happydns.CheckState{Status: happydns.StatusWarn},
	}); err != nil {
		t.Fatal(err)
	}

	uc := dashboard.NewUsecase(domainList{a, b, c}, zones, statusUC)
	got, err := uc.ListServices(user, []string{"svcs.DMARC"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d domains, want 3", len(got))
	}

	// a.org
	if got[0].PublishedZoneId == nil || !got[0].PublishedZoneId.Equals(aPub.Id) {
		t.Errorf("a.org published zone = %v, want %s", got[0].PublishedZoneId, aPub.Id)
	}
	if !got[0].HasUnpublishedChanges {
		t.Error("a.org should have unpublished changes")
	}
	if len(got[0].Services) != 1 {
		t.Fatalf("a.org: got %d services, want only the DMARC one", len(got[0].Services))
	}
	s := got[0].Services[0]
	if s.Subdomain != "" || !s.Service.Id.Equals(dmarc.Id) {
		t.Errorf("a.org: unexpected service %s on %q", s.Service.Id.String(), s.Subdomain)
	}
	if len(s.Checks) != 1 || s.Checks[0].CheckerId != "dmarc_checker" || s.Checks[0].Status != happydns.StatusWarn {
		t.Errorf("a.org: unexpected checks %+v", s.Checks)
	}

	// b.org
	if got[1].PublishedZoneId != nil || len(got[1].Services) != 0 || got[1].HasUnpublishedChanges {
		t.Errorf("b.org: want no published zone nor services, got %+v", got[1])
	}

	// c.org
	if got[2].HasUnpublishedChanges {
		t.Error("c.org should have no unpublished changes")
	}
	if len(got[2].Services) != 0 {
		t.Errorf("c.org: got %d services, want none", len(got[2].Services))
	}
}

// The published value is shown, not the draft one.
func TestListServices_PublishedValue(t *testing.T) {
	store, err := inmemory.Instantiate()
	if err != nil {
		t.Fatal(err)
	}
	f := fixture{t: t, store: store}
	zones := zoneUC.NewZoneUsecases(store, serviceUC.NewServiceUsecases())

	pub := f.zone("a.org.", true, `_dmarc.a.org. 3600 IN TXT "v=DMARC1; p=none"`)
	draft := f.zone("a.org.", false, `_dmarc.a.org. 3600 IN TXT "v=DMARC1; p=reject"`)
	a := f.domain("a.org.", draft, pub)

	got, err := dashboard.NewUsecase(domainList{a}, zones, nil).ListServices(&happydns.User{}, []string{"svcs.DMARC"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || len(got[0].Services) != 1 {
		t.Fatalf("unexpected result %+v", got)
	}
	body, ok := got[0].Services[0].Service.Service.(*svcs.DMARC)
	if !ok {
		t.Fatalf("unexpected body %T", got[0].Services[0].Service.Service)
	}
	if !strings.Contains(body.Record.Txt, "p=none") {
		t.Errorf("got %q, want the published p=none", body.Record.Txt)
	}
}
