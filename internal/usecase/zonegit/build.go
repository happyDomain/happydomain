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

// Package zonegit turns the history of a zone into a git repository: one
// commit per committed revision, holding the zone file, and one tag per
// published revision.
//
// Nothing is stored: the repository is built in memory from the history,
// and the same history always gives the same commits, so that clones keep
// fetching fast-forwards.
package zonegit

import (
	"fmt"
	"strconv"
	"time"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/storage/memory"

	"git.happydns.org/happyDomain/internal/gitserve"
)

// Branch is the only branch of a zone repository.
const Branch = plumbing.ReferenceName("refs/heads/main")

// Revision is one committed version of a zone, as it lands in the
// repository.
type Revision struct {
	ZoneId      string
	AuthorEmail string
	Date        time.Time
	Message     string

	// Content is the zone file.
	Content string

	// Published is when the revision was published, nil if it never was.
	Published *time.Time

	// Serial is the SOA serial of the revision, 0 when it has no SOA.
	Serial uint32
}

// Build makes the repository of revisions, given oldest first, where each
// commit holds the zone file under fileName.
func Build(fileName string, revisions []Revision) (*gitserve.Repository, error) {
	sto := memory.NewStorage()
	repo := &gitserve.Repository{
		Storer: sto,
		Head:   Branch,
		Refs:   map[plumbing.ReferenceName]plumbing.Hash{},
	}

	var parent plumbing.Hash
	tags := tagNamer{used: map[string]bool{}}

	for _, rev := range revisions {
		blob := sto.NewEncodedObject()
		blob.SetType(plumbing.BlobObject)
		w, err := blob.Writer()
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(rev.Content)); err != nil {
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
		blobHash, err := sto.SetEncodedObject(blob)
		if err != nil {
			return nil, err
		}

		treeHash, err := store(sto, &object.Tree{Entries: []object.TreeEntry{
			{Name: fileName, Mode: filemode.Regular, Hash: blobHash},
		}})
		if err != nil {
			return nil, err
		}

		// UTC, so the commits do not depend on the time zone of the
		// server: they would hash differently.
		name := rev.AuthorEmail
		if name == "" {
			// The author no longer exists.
			name = "Unknown author"
		}
		sig := object.Signature{Name: name, Email: rev.AuthorEmail, When: rev.Date.UTC()}
		commit := &object.Commit{
			Author:    sig,
			Committer: sig,
			Message:   commitMessage(rev),
			TreeHash:  treeHash,
		}
		if !parent.IsZero() {
			commit.ParentHashes = []plumbing.Hash{parent}
		}
		parent, err = store(sto, commit)
		if err != nil {
			return nil, err
		}

		if rev.Published != nil {
			repo.Refs[plumbing.NewTagReferenceName(tags.next(rev))] = parent
		}
	}

	if !parent.IsZero() {
		repo.Refs[Branch] = parent
	}

	return repo, nil
}

// encoder is an object that encodes itself into a git object.
type encoder interface {
	Encode(plumbing.EncodedObject) error
}

func store(sto *memory.Storage, obj encoder) (plumbing.Hash, error) {
	o := sto.NewEncodedObject()
	if err := obj.Encode(o); err != nil {
		return plumbing.ZeroHash, err
	}
	return sto.SetEncodedObject(o)
}

func commitMessage(rev Revision) string {
	msg := rev.Message
	if msg == "" {
		if rev.Published != nil {
			msg = "Publish the zone"
		} else {
			msg = "Save the zone"
		}
	}
	return fmt.Sprintf("%s\n\nZone-Id: %s\n", msg, rev.ZoneId)
}

// tagNamer names the tags of the published revisions, oldest first. A name
// only depends on the revisions before it, so it never changes when the
// history grows.
type tagNamer struct {
	used       map[string]bool
	lastSerial uint32
}

// next names the tag of rev after its SOA serial, when the provider keeps
// it up to date: set, changed since the previous publication, and not used
// already. Otherwise the tag is named after the publication time.
func (t *tagNamer) next(rev Revision) string {
	name := ""
	if rev.Serial != 0 && rev.Serial != t.lastSerial {
		name = strconv.FormatUint(uint64(rev.Serial), 10)
	}
	t.lastSerial = rev.Serial

	if name == "" || t.used[name] {
		name = "published-" + rev.Published.UTC().Format("20060102T150405Z")
	}
	for base, i := name, 2; t.used[name]; i++ {
		name = fmt.Sprintf("%s-%d", base, i)
	}

	t.used[name] = true
	return name
}
