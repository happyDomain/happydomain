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

package zoneimport_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/storage"
	"git.happydns.org/happyDomain/internal/storage/inmemory"
	serviceUC "git.happydns.org/happyDomain/internal/usecase/service"
	zoneUC "git.happydns.org/happyDomain/internal/usecase/zone"
	"git.happydns.org/happyDomain/internal/usecase/zoneimport"
	"git.happydns.org/happyDomain/model"
	svcs "git.happydns.org/happyDomain/services"
)

// history keeps the zone history stored for a domain.
type history struct {
	saved []happydns.Identifier
}

func (h *history) Update(_ happydns.Identifier, _ *happydns.User, update func(*happydns.Domain)) error {
	domain := happydns.Domain{ZoneHistory: h.saved}
	update(&domain)
	h.saved = domain.ZoneHistory
	return nil
}

// logs keeps the entries appended to the logs of a domain.
type logs struct {
	entries []*happydns.DomainLog
}

func (l *logs) AppendDomainLog(_ *happydns.Domain, entry *happydns.DomainLog) error {
	l.entries = append(l.entries, entry)
	return nil
}

type importFixture struct {
	store   storage.Storage
	history *history
	logs    *logs
	uc      *zoneimport.Service
}

func newImportFixture(t *testing.T) *importFixture {
	t.Helper()
	store, err := inmemory.Instantiate()
	if err != nil {
		t.Fatal(err)
	}
	f := &importFixture{store: store, history: &history{}, logs: &logs{}}
	f.uc = zoneimport.NewService(serviceUC.NewValidateServiceUsecase(), f.history, store, zoneUC.NewGetZoneUsecase(store), f.logs)
	return f
}

var importer = &happydns.User{Id: happydns.Identifier{0x01}}

// domainWith stores zone as the zone being edited of a domain.
func (f *importFixture) domainWith(t *testing.T, zone *happydns.Zone) *happydns.Domain {
	t.Helper()
	if zone.Services == nil {
		zone.Services = map[happydns.Subdomain][]*happydns.Service{}
	}
	if err := f.store.CreateZone(zone); err != nil {
		t.Fatal(err)
	}
	f.history.saved = []happydns.Identifier{zone.Id}
	return &happydns.Domain{Id: happydns.Identifier{0x10}, Owner: importer.Id, DomainName: "example.com.", ZoneHistory: []happydns.Identifier{zone.Id}}
}

func (f *importFixture) get(t *testing.T, id happydns.Identifier) *happydns.Zone {
	t.Helper()
	zone, err := zoneUC.NewGetZoneUsecase(f.store).Get(id)
	if err != nil {
		t.Fatal(err)
	}
	return zone
}

func txtService(txt string) *happydns.Service {
	return &happydns.Service{
		ServiceMeta: happydns.ServiceMeta{Type: "svcs.TXT"},
		Service: &svcs.TXT{Record: &happydns.TXT{
			Hdr: dns.RR_Header{Name: "www", Rrtype: dns.TypeTXT, Class: dns.ClassINET},
			Txt: txt,
		}},
	}
}

func addTXT(txt string) func(*happydns.Zone) error {
	return func(z *happydns.Zone) error {
		z.Services["www"] = append(z.Services["www"], txtService(txt))
		return nil
	}
}

// A draft is committed before the import, so that what it held can be found
// back in the history; the import is a new revision branched from it.
func TestImportCommitsTheDraftFirst(t *testing.T) {
	f := newImportFixture(t)
	draft := &happydns.Zone{Services: map[happydns.Subdomain][]*happydns.Service{"www": {txtService("before")}}}
	domain := f.domainWith(t, draft)

	zone, err := f.uc.ImportIntoDomain(importer, domain, "Imported from file \"x.zone\"", addTXT("imported"))
	if err != nil {
		t.Fatal(err)
	}

	saved := f.get(t, draft.Id)
	if saved.CommitDate == nil || saved.CommitMsg == nil || *saved.CommitMsg == "" {
		t.Errorf("draft after the import: commit date %v, message %v; want it committed with a message", saved.CommitDate, saved.CommitMsg)
	}
	if saved.Published != nil {
		t.Error("the draft committed before the import is marked published")
	}
	if len(saved.Services["www"]) != 1 {
		t.Errorf("draft after the import has %d services at www, want the 1 it had", len(saved.Services["www"]))
	}

	if zone.ParentZone == nil || !zone.ParentZone.Equals(draft.Id) {
		t.Errorf("parent of the zone imported = %v, want the draft %s", zone.ParentZone, draft.Id)
	}
	stored := f.get(t, zone.Id)
	if stored.CommitDate == nil || stored.CommitMsg == nil || *stored.CommitMsg != "Imported from file \"x.zone\"" {
		t.Errorf("zone imported: commit date %v, message %v; want it committed with the message given", stored.CommitDate, stored.CommitMsg)
	}
	if stored.Published != nil {
		t.Error("the zone imported is marked published")
	}
	if len(stored.Services["www"]) != 2 {
		t.Errorf("zone imported has %d services at www, want 2", len(stored.Services["www"]))
	}

	if len(f.history.saved) != 2 || !f.history.saved[0].Equals(zone.Id) || !f.history.saved[1].Equals(draft.Id) {
		t.Errorf("history saved = %v, want the zone imported, then the draft", f.history.saved)
	}
	if len(domain.ZoneHistory) != 2 || !domain.ZoneHistory[0].Equals(zone.Id) {
		t.Errorf("history of the domain = %v, want the zone imported first", domain.ZoneHistory)
	}

	if len(f.logs.entries) != 1 {
		t.Fatalf("%d entries logged, want 1", len(f.logs.entries))
	}
	entry := f.logs.entries[0].Content
	for _, want := range []string{"x.zone", zone.Id.String(), draft.Id.String()} {
		if !strings.Contains(entry, want) {
			t.Errorf("entry logged %q does not tell %s", entry, want)
		}
	}
}

// A committed zone is left as it is: it already is in the history.
func TestImportKeepsACommittedZone(t *testing.T) {
	f := newImportFixture(t)
	then := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	msg := "Zone fetched"
	committed := &happydns.Zone{ZoneMeta: happydns.ZoneMeta{CommitDate: &then, CommitMsg: &msg, Published: &then}}
	domain := f.domainWith(t, committed)

	zone, err := f.uc.ImportIntoDomain(importer, domain, "Merged file", addTXT("imported"))
	if err != nil {
		t.Fatal(err)
	}

	kept := f.get(t, committed.Id)
	if kept.CommitMsg == nil || *kept.CommitMsg != msg || !kept.CommitDate.Equal(then) || len(kept.Services) != 0 {
		t.Errorf("committed zone after the import = %+v, want it unchanged", kept.ZoneMeta)
	}
	if zone.ParentZone == nil || !zone.ParentZone.Equals(committed.Id) {
		t.Errorf("parent of the zone imported = %v, want %s", zone.ParentZone, committed.Id)
	}
	if entry := f.logs.entries[0].Content; strings.Contains(entry, committed.Id.String()) {
		t.Errorf("entry logged %q tells of a draft kept, there was none", entry)
	}
}

// The first zone of a domain is imported from nothing.
func TestImportTheFirstZone(t *testing.T) {
	f := newImportFixture(t)
	domain := &happydns.Domain{Id: happydns.Identifier{0x10}, Owner: importer.Id, DomainName: "example.com."}

	zone, err := f.uc.ImportIntoDomain(importer, domain, "Imported from a zone file", addTXT("imported"))
	if err != nil {
		t.Fatal(err)
	}
	if zone.ParentZone != nil {
		t.Errorf("parent of the first zone = %s, want none", zone.ParentZone)
	}
	if !zone.IdAuthor.Equals(importer.Id) {
		t.Errorf("author of the first zone = %s, want %s", zone.IdAuthor, importer.Id)
	}
	if len(f.history.saved) != 1 || !f.history.saved[0].Equals(zone.Id) {
		t.Errorf("history saved = %v, want the zone imported", f.history.saved)
	}
}

// A refused import changes nothing: the draft stays a draft.
func TestImportRefusedChangesNothing(t *testing.T) {
	f := newImportFixture(t)
	draft := &happydns.Zone{}
	domain := f.domainWith(t, draft)
	refused := errors.New("refused")

	if _, err := f.uc.ImportIntoDomain(importer, domain, "Imported", func(*happydns.Zone) error { return refused }); !errors.Is(err, refused) {
		t.Fatalf("ImportIntoDomain = %v, want the error of the action", err)
	}
	if f.get(t, draft.Id).CommitDate != nil {
		t.Error("the draft was committed by a refused import")
	}
	if len(f.history.saved) != 1 || !f.history.saved[0].Equals(draft.Id) || len(domain.ZoneHistory) != 1 || len(f.logs.entries) != 0 {
		t.Errorf("refused import: history saved %v, domain %v, %d entries logged; want nothing", f.history.saved, domain.ZoneHistory, len(f.logs.entries))
	}
}

// The import works on a copy: the zone being edited is not changed.
func TestImportLeavesTheServicesOfTheDraft(t *testing.T) {
	f := newImportFixture(t)
	draft := &happydns.Zone{Services: map[happydns.Subdomain][]*happydns.Service{"www": {txtService("before")}}}
	domain := f.domainWith(t, draft)

	if _, err := f.uc.ImportIntoDomain(importer, domain, "Imported", func(z *happydns.Zone) error {
		delete(z.Services, "www")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if got := f.get(t, draft.Id).Services["www"]; len(got) != 1 {
		t.Errorf("draft after the import has %d services at www, want the 1 it had", len(got))
	}
}

// changeDuringImport has another request change the stored zone id while
// the import runs.
func (f *importFixture) changeDuringImport(t *testing.T, id happydns.Identifier, change func(*happydns.Zone)) func(*happydns.Zone) error {
	return func(z *happydns.Zone) error {
		stored := f.get(t, id)
		change(stored)
		if err := f.store.UpdateZone(stored); err != nil {
			t.Fatal(err)
		}
		return addTXT("imported")(z)
	}
}

// A service added to the draft while the import runs would be missing from
// the new revision, derived from the draft before: the import is refused,
// the draft left as the other request made it.
func TestImportRefusesAChangeMadeMeanwhile(t *testing.T) {
	f := newImportFixture(t)
	draft := &happydns.Zone{Services: map[happydns.Subdomain][]*happydns.Service{"www": {txtService("before")}}}
	domain := f.domainWith(t, draft)

	act := f.changeDuringImport(t, draft.Id, func(z *happydns.Zone) {
		z.Services["www"] = append(z.Services["www"], txtService("meanwhile"))
		// Dated, as every change of a zone is.
		z.LastModified = time.Now()
	})
	_, err := f.uc.ImportIntoDomain(importer, domain, "Imported", act)
	var httpErr happydns.HTTPError
	if !errors.As(err, &httpErr) || httpErr.HTTPStatus() != http.StatusConflict {
		t.Fatalf("import over a change made meanwhile: %v, want a conflict", err)
	}

	saved := f.get(t, draft.Id)
	if saved.CommitDate != nil {
		t.Error("the draft was committed by a refused import")
	}
	if len(saved.Services["www"]) != 2 {
		t.Errorf("draft after the import has %d services at www, want 2: the change made meanwhile is lost", len(saved.Services["www"]))
	}
}

// A draft committed by another request while the import runs keeps the
// commit it was given.
func TestImportKeepsACommitMadeMeanwhile(t *testing.T) {
	f := newImportFixture(t)
	draft := &happydns.Zone{}
	domain := f.domainWith(t, draft)

	then := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	msg := "Published"
	act := f.changeDuringImport(t, draft.Id, func(z *happydns.Zone) {
		z.CommitDate = &then
		z.CommitMsg = &msg
		z.Published = &then
	})
	if _, err := f.uc.ImportIntoDomain(importer, domain, "Imported", act); err != nil {
		t.Fatal(err)
	}

	saved := f.get(t, draft.Id)
	if saved.CommitMsg == nil || *saved.CommitMsg != msg || !saved.CommitDate.Equal(then) || saved.Published == nil {
		t.Errorf("zone committed meanwhile = %+v, want its commit kept", saved.ZoneMeta)
	}
}
