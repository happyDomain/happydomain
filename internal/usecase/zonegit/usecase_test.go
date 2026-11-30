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

package zonegit_test

import (
	"io"
	"strings"
	"testing"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/miekg/dns"

	"git.happydns.org/happyDomain/internal/usecase/zonegit"
	"git.happydns.org/happyDomain/model"
	"git.happydns.org/happyDomain/services/abstract"
)

type fakeZones struct {
	zones map[string]*happydns.Zone
	gets  int
}

func (f *fakeZones) GetZone(id happydns.Identifier) (*happydns.Zone, error) {
	f.gets++
	if z, ok := f.zones[id.String()]; ok {
		return z, nil
	}
	return nil, happydns.ErrNotFound
}

func (f *fakeZones) FlattenZoneFile(_ *happydns.Domain, z *happydns.Zone) (string, error) {
	return "; zone " + z.Id.String() + "\n", nil
}

type fakeUsers struct{}

func (fakeUsers) GetUser(id happydns.Identifier) (*happydns.User, error) {
	if string(id) == "alice" {
		return &happydns.User{Id: id, Email: "alice@example.com"}, nil
	}
	return nil, happydns.ErrNotFound
}

func zone(id, author string, day int, published bool, serial uint32) *happydns.Zone {
	z := &happydns.Zone{ZoneMeta: happydns.ZoneMeta{
		Id:       happydns.Identifier(id),
		IdAuthor: happydns.Identifier(author),
	}}
	if day > 0 {
		z.CommitDate = at(day)
	}
	if published {
		z.Published = at(day)
	}
	if serial != 0 {
		z.Services = map[happydns.Subdomain][]*happydns.Service{"": {{
			Service: &abstract.Origin{SOA: &dns.SOA{Serial: serial}},
		}}}
	}
	return z
}

func TestUsecase_Repository(t *testing.T) {
	zones := &fakeZones{zones: map[string]*happydns.Zone{}}
	for _, z := range []*happydns.Zone{
		zone("draft", "alice", 0, false, 4),
		zone("third", "alice", 3, true, 3),
		zone("second", "bob", 2, false, 2),
		zone("first", "alice", 1, true, 1),
	} {
		zones.zones[z.Id.String()] = z
	}

	domain := &happydns.Domain{
		DomainName: "example.com.",
		ZoneHistory: []happydns.Identifier{
			happydns.Identifier("draft"),
			happydns.Identifier("third"),
			happydns.Identifier("missing"),
			happydns.Identifier("second"),
			happydns.Identifier("first"),
		},
	}

	uc := zonegit.NewUsecase(zones, fakeUsers{})
	repo, err := uc.Repository(domain)
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := repo.Refs[plumbing.NewTagReferenceName("1")]; !ok {
		t.Errorf("missing tag 1 in %v", repo.Refs)
	}
	if _, ok := repo.Refs[plumbing.NewTagReferenceName("3")]; !ok {
		t.Errorf("missing tag 3 in %v", repo.Refs)
	}

	// Walk the branch: the draft is left out, the oldest comes last.
	var got []string
	for hash := repo.Refs[zonegit.Branch]; !hash.IsZero(); {
		commit, err := object.GetCommit(repo.Storer, hash)
		if err != nil {
			t.Fatal(err)
		}
		file, err := commit.File("example.com.zone")
		if err != nil {
			t.Fatal(err)
		}
		r, _ := file.Reader()
		content, _ := io.ReadAll(r)
		got = append(got, commit.Author.Name+": "+strings.TrimSpace(string(content)))

		hash = plumbing.ZeroHash
		if len(commit.ParentHashes) > 0 {
			hash = commit.ParentHashes[0]
		}
	}
	idOf := func(s string) string { id := happydns.Identifier(s); return id.String() }
	want := []string{
		"alice@example.com: ; zone " + idOf("third"),
		"Unknown author: ; zone " + idOf("second"),
		"alice@example.com: ; zone " + idOf("first"),
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("history:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	// A second request with the same history comes from the cache.
	gets := zones.gets
	again, err := uc.Repository(domain)
	if err != nil {
		t.Fatal(err)
	}
	if again != repo || zones.gets != gets {
		t.Error("expected the repository from the cache")
	}

	// A change of the history builds the repository again.
	domain.ZoneHistory = domain.ZoneHistory[1:]
	if _, err := uc.Repository(domain); err != nil {
		t.Fatal(err)
	}
	if zones.gets == gets {
		t.Error("expected the repository to be built again")
	}
}
