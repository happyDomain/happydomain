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
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-git/go-git/v5/plumbing"

	"git.happydns.org/happyDomain/internal/gitserve"
	"git.happydns.org/happyDomain/internal/usecase/zonegit"
)

func at(day int) *time.Time {
	t := time.Date(2026, time.November, day, 10, 30, 0, 0, time.FixedZone("ICT", 7*3600))
	return &t
}

func revision(day int, serial uint32, published bool) zonegit.Revision {
	rev := zonegit.Revision{
		ZoneId:      fmt.Sprintf("zone%02d", day),
		AuthorEmail: "alice@example.com",
		Date:        *at(day),
		Message:     fmt.Sprintf("Change of day %d", day),
		Content:     fmt.Sprintf("example.com.\t3600\tIN\tSOA\tns. root. %d 0 0 0 0\nwww.example.com.\t3600\tIN\tA\t192.0.2.%d\n", serial, day),
		Serial:      serial,
	}
	if published {
		rev.Published = at(day)
	}
	return rev
}

func TestBuild_Deterministic(t *testing.T) {
	revs := []zonegit.Revision{revision(1, 1, true), revision(2, 2, false), revision(3, 3, true)}

	a, err := zonegit.Build("example.com.zone", revs)
	if err != nil {
		t.Fatal(err)
	}
	b, err := zonegit.Build("example.com.zone", revs)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Refs) != len(b.Refs) {
		t.Fatalf("refs differ: %v and %v", a.Refs, b.Refs)
	}
	for name, hash := range a.Refs {
		if b.Refs[name] != hash {
			t.Errorf("%s: %s then %s", name, hash, b.Refs[name])
		}
	}

	// Appending a revision keeps the earlier commits.
	c, err := zonegit.Build("example.com.zone", append(revs, revision(4, 4, true)))
	if err != nil {
		t.Fatal(err)
	}
	for name, hash := range a.Refs {
		if name == zonegit.Branch {
			continue
		}
		if c.Refs[name] != hash {
			t.Errorf("%s moved when the history grew: %s then %s", name, hash, c.Refs[name])
		}
	}
}

func TestBuild_TagNames(t *testing.T) {
	revs := []zonegit.Revision{
		revision(1, 2026110101, true),
		revision(2, 2026110201, false), // not published: no tag
		revision(3, 2026110301, true),
		revision(4, 2026110301, true), // serial not updated
		revision(5, 0, true),          // no SOA
		revision(6, 2026110101, true), // serial already used
		revision(7, 2026110701, true),
	}

	repo, err := zonegit.Build("example.com.zone", revs)
	if err != nil {
		t.Fatal(err)
	}

	var got []string
	for name := range repo.Refs {
		if name.IsTag() {
			got = append(got, name.Short())
		}
	}
	want := []string{
		"2026110101",
		"2026110301",
		"published-20261104T033000Z",
		"published-20261105T033000Z",
		"published-20261106T033000Z",
		"2026110701",
	}
	if len(got) != len(want) {
		t.Fatalf("tags = %v, want %v", got, want)
	}
	for _, name := range want {
		if _, ok := repo.Refs[plumbing.NewTagReferenceName(name)]; !ok {
			t.Errorf("missing tag %s in %v", name, got)
		}
	}
}

// server serves the repository it is given, which a test can swap.
type server struct {
	mu   sync.Mutex
	repo *gitserve.Repository
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	repo := s.repo
	s.mu.Unlock()

	switch {
	case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/info/refs"):
		gitserve.InfoRefs(w, r, repo)
	case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/git-upload-pack"):
		gitserve.UploadPack(w, r, repo)
	default:
		http.NotFound(w, r)
	}
}

func (s *server) set(t *testing.T, revs []zonegit.Revision) {
	t.Helper()
	repo, err := zonegit.Build("example.com.zone", revs)
	if err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	s.repo = repo
	s.mu.Unlock()
}

func gitCmd(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"HOME="+dir,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_TERMINAL_PROMPT=0",
		"LC_ALL=C",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// TestServe_GitClient drives the git command line against the repository:
// clone, then fetch a new revision, then fetch after a history rewrite.
func TestServe_GitClient(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}

	srv := &server{}
	srv.set(t, []zonegit.Revision{revision(1, 1, true), revision(2, 2, false), revision(3, 3, true)})
	ts := httptest.NewServer(srv)
	defer ts.Close()

	dir := t.TempDir()
	url := ts.URL + "/example.com.git"

	for _, proto := range []string{"0", "2"} {
		t.Run("protocol v"+proto, func(t *testing.T) {
			clone := filepath.Join(dir, "v"+proto)
			gitCmd(t, dir, "-c", "protocol.version="+proto, "clone", url, clone)
			gitCmd(t, clone, "fsck", "--strict")

			if got := gitCmd(t, clone, "rev-list", "--count", "HEAD"); got != "3" {
				t.Errorf("commits = %s, want 3", got)
			}
			if got := gitCmd(t, clone, "tag", "--list"); got != "1\n3" {
				t.Errorf("tags = %q, want 1 and 3", got)
			}
			if got := gitCmd(t, clone, "log", "-1", "--format=%ae %aI %s"); got != "alice@example.com 2026-11-03T03:30:00Z Change of day 3" {
				t.Errorf("last commit = %q", got)
			}
			content, err := os.ReadFile(filepath.Join(clone, "example.com.zone"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(content), "192.0.2.3") {
				t.Errorf("zone file = %q, want the last revision", content)
			}
		})
	}

	clone := filepath.Join(dir, "v2")

	// A new revision comes as a fast-forward.
	srv.set(t, []zonegit.Revision{revision(1, 1, true), revision(2, 2, false), revision(3, 3, true), revision(4, 4, true)})
	gitCmd(t, clone, "pull", "--ff-only")
	gitCmd(t, clone, "fsck", "--strict")
	if got := gitCmd(t, clone, "rev-list", "--count", "HEAD"); got != "4" {
		t.Errorf("commits after the pull = %s, want 4", got)
	}
	if got := gitCmd(t, clone, "tag", "--list", "4"); got != "4" {
		t.Errorf("tag 4 missing after the pull")
	}

	// The user deleted a revision: the history is rewritten, and the
	// client is told the branch was forced.
	srv.set(t, []zonegit.Revision{revision(1, 1, true), revision(3, 3, true), revision(4, 4, true)})
	out := gitCmd(t, clone, "fetch")
	if !strings.Contains(out, "forced update") {
		t.Errorf("fetch after a rewrite = %q, want a forced update", out)
	}
	gitCmd(t, clone, "reset", "--hard", "origin/main")
	gitCmd(t, clone, "fsck", "--strict")
	if got := gitCmd(t, clone, "rev-list", "--count", "HEAD"); got != "3" {
		t.Errorf("commits after the rewrite = %s, want 3", got)
	}
}

func TestServe_EmptyHistory(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}

	srv := &server{}
	srv.set(t, nil)
	ts := httptest.NewServer(srv)
	defer ts.Close()

	dir := t.TempDir()
	gitCmd(t, dir, "clone", ts.URL+"/example.com.git", filepath.Join(dir, "empty"))
}
