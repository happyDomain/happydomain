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

// Package gitserve serves a git repository, read-only, over the smart HTTP
// protocol (version 0, stateless), so that the git command line can clone
// and fetch it.
//
// Only what a clone or a fetch needs is implemented: no push, no shallow
// clone, no side-band. The negotiation follows git upload-pack when the
// client does not use multi_ack: the server acknowledges the first object
// both sides share, and the pack holds what the wanted commits reach minus
// what the shared ones reach.
package gitserve

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/format/packfile"
	"github.com/go-git/go-git/v5/plumbing/format/pktline"
	"github.com/go-git/go-git/v5/plumbing/protocol/packp"
	"github.com/go-git/go-git/v5/plumbing/protocol/packp/capability"
	"github.com/go-git/go-git/v5/plumbing/revlist"
	"github.com/go-git/go-git/v5/plumbing/storer"
)

const (
	uploadPack = "git-upload-pack"

	// maxRequestSize bounds an upload-pack request: wants and haves are
	// 50 bytes each, so this leaves room for many thousands of them.
	maxRequestSize = 1 << 20

	// deltaWindow is how many objects the pack encoder compares to find
	// deltas: zone revisions differ by a few lines, they delta well.
	deltaWindow = 10
)

// Repository is what gets served: the objects, and the references to
// advertise.
type Repository struct {
	Storer storer.EncodedObjectStorer

	// Head names the branch HEAD points to, such as refs/heads/main.
	Head plumbing.ReferenceName

	// Refs maps each reference to the commit it points to.
	Refs map[plumbing.ReferenceName]plumbing.Hash
}

// InfoRefs answers GET <repo>/info/refs?service=git-upload-pack, the
// advertisement a smart client asks for first.
func InfoRefs(w http.ResponseWriter, r *http.Request, repo *Repository) {
	if r.URL.Query().Get("service") != uploadPack {
		http.Error(w, "Only the smart HTTP protocol is supported, with git-upload-pack: this repository is read-only.", http.StatusForbidden)
		return
	}

	ar := packp.NewAdvRefs()
	ar.Prefix = [][]byte{[]byte("# service=" + uploadPack), pktline.Flush}
	if err := ar.Capabilities.Set(capability.OFSDelta); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := ar.Capabilities.Set(capability.Agent, "happyDomain"); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	for name, hash := range repo.Refs {
		ar.References[name.String()] = hash
	}
	if head, ok := repo.Refs[repo.Head]; ok {
		ar.Head = &head
		if err := ar.Capabilities.Set(capability.SymRef, plumbing.HEAD.String()+":"+repo.Head.String()); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	var buf bytes.Buffer
	if err := ar.Encode(&buf); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/x-"+uploadPack+"-advertisement")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(buf.Bytes())
}

// uploadRequest is what a client sends to git-upload-pack.
type uploadRequest struct {
	wants    []plumbing.Hash
	haves    []plumbing.Hash
	ofsDelta bool
	done     bool
}

// UploadPack answers POST <repo>/git-upload-pack: one negotiation round,
// and the pack once the client says it is done.
func UploadPack(w http.ResponseWriter, r *http.Request, repo *Repository) {
	body := io.Reader(r.Body)
	if r.Header.Get("Content-Encoding") == "gzip" {
		gz, err := gzip.NewReader(r.Body)
		if err != nil {
			http.Error(w, "Invalid gzip body.", http.StatusBadRequest)
			return
		}
		defer gz.Close()
		body = gz
	}

	req, err := decodeUploadRequest(io.LimitReader(body, maxRequestSize))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	for _, want := range req.wants {
		if _, err := repo.Storer.EncodedObject(plumbing.CommitObject, want); err != nil {
			http.Error(w, fmt.Sprintf("Unknown commit wanted: %s.", want), http.StatusBadRequest)
			return
		}
	}

	// The objects the client has and the server knows. After a history
	// rewrite, the client has commits the server does not: ignore them.
	var common []plumbing.Hash
	for _, have := range req.haves {
		if _, err := repo.Storer.EncodedObject(plumbing.CommitObject, have); err == nil {
			common = append(common, have)
		}
	}

	w.Header().Set("Content-Type", "application/x-"+uploadPack+"-result")
	w.Header().Set("Cache-Control", "no-cache")

	// Without multi_ack, the server acknowledges only the first common
	// object, and a NAK means none is known yet.
	e := pktline.NewEncoder(w)
	if len(common) > 0 {
		err = e.Encodef("ACK %s\n", common[0])
	} else {
		err = e.EncodeString("NAK\n")
	}
	if err != nil || !req.done {
		return
	}

	objects, err := revlist.Objects(repo.Storer, req.wants, common)
	if err != nil {
		// The status is sent already: tell the client in the protocol.
		e.EncodeString(fmt.Sprintf("ERR unable to list the objects to send: %s\n", err))
		return
	}

	window := uint(0)
	if req.ofsDelta {
		window = deltaWindow
	}
	packfile.NewEncoder(w, repo.Storer, false).Encode(objects, window)
}

// decodeUploadRequest reads the wants, then the haves, of an upload-pack
// request, as sent over stateless HTTP.
func decodeUploadRequest(r io.Reader) (*uploadRequest, error) {
	req := &uploadRequest{}
	s := pktline.NewScanner(r)

	// The wants, the first one carrying the capabilities, until a flush.
	for {
		if !s.Scan() {
			return nil, errors.Join(errors.New("truncated request: flush-pkt expected after the wants"), s.Err())
		}
		line := bytes.TrimSuffix(s.Bytes(), []byte("\n"))
		if len(line) == 0 {
			break
		}

		rest, ok := bytes.CutPrefix(line, []byte("want "))
		if !ok {
			// Shallow and deepen lines land here: this server does
			// not advertise the shallow capability.
			return nil, fmt.Errorf("unsupported request line: %q", line)
		}
		hash, caps, _ := bytes.Cut(rest, []byte(" "))
		if !plumbing.IsHash(string(hash)) {
			return nil, fmt.Errorf("invalid wanted object: %q", hash)
		}
		req.wants = append(req.wants, plumbing.NewHash(string(hash)))

		if len(req.wants) == 1 {
			for _, c := range bytes.Fields(caps) {
				if string(c) == capability.OFSDelta.String() {
					req.ofsDelta = true
				}
			}
		}
	}

	if len(req.wants) == 0 {
		return nil, errors.New("no object wanted")
	}

	// The haves, in rounds separated by flushes, until done or the end.
	for s.Scan() {
		line := bytes.TrimSuffix(s.Bytes(), []byte("\n"))
		switch {
		case len(line) == 0:
			continue
		case string(line) == "done":
			req.done = true
			return req, nil
		}

		hash, ok := bytes.CutPrefix(line, []byte("have "))
		if !ok || !plumbing.IsHash(string(hash)) {
			return nil, fmt.Errorf("unsupported request line: %q", line)
		}
		req.haves = append(req.haves, plumbing.NewHash(string(hash)))
	}

	return req, s.Err()
}
