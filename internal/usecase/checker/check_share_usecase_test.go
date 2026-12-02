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

package checker_test

import (
	"errors"
	"testing"
	"time"

	"git.happydns.org/happyDomain/internal/storage"
	"git.happydns.org/happyDomain/internal/storage/inmemory"
	checkerUC "git.happydns.org/happyDomain/internal/usecase/checker"
	"git.happydns.org/happyDomain/model"
)

type shareFixture struct {
	uc     *checkerUC.CheckShareUsecase
	store  storage.Storage
	now    time.Time
	target happydns.CheckTarget
}

func setupShareUC(t *testing.T) *shareFixture {
	t.Helper()
	ms, err := inmemory.Instantiate()
	if err != nil {
		t.Fatalf("Instantiate() returned error: %v", err)
	}
	uid, _ := happydns.NewRandomIdentifier()
	did, _ := happydns.NewRandomIdentifier()
	f := &shareFixture{
		store:  ms,
		now:    time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC),
		target: happydns.CheckTarget{UserId: uid.String(), DomainId: did.String()},
	}
	f.uc = checkerUC.NewCheckShareUsecase(ms, ms).WithClock(func() time.Time { return f.now })
	return f
}

func (f *shareFixture) newExecution(t *testing.T, status happydns.ExecutionStatus) *happydns.Execution {
	t.Helper()
	exec := &happydns.Execution{
		CheckerID: "share_test_checker",
		Target:    f.target,
		StartedAt: f.now.Add(-time.Minute),
		Status:    status,
	}
	if err := f.store.CreateExecution(exec); err != nil {
		t.Fatalf("CreateExecution() error: %v", err)
	}
	return exec
}

func TestCheckShare_IdentifierIsLongAndRandom(t *testing.T) {
	f := setupShareUC(t)

	a, err := f.uc.ShareExecution(f.target, f.newExecution(t, happydns.ExecutionDone).Id, happydns.CheckShare{})
	if err != nil {
		t.Fatalf("ShareExecution() error: %v", err)
	}
	b, err := f.uc.ShareExecution(f.target, f.newExecution(t, happydns.ExecutionDone).Id, happydns.CheckShare{})
	if err != nil {
		t.Fatalf("ShareExecution() error: %v", err)
	}

	if len(a.Id) != happydns.CHECK_SHARE_ID_LEN || len(b.Id) != happydns.CHECK_SHARE_ID_LEN {
		t.Fatalf("expected %d-byte identifiers, got %d and %d", happydns.CHECK_SHARE_ID_LEN, len(a.Id), len(b.Id))
	}
	if a.Id.Equals(b.Id) {
		t.Fatal("two shares got the same identifier")
	}
	if !a.ExpiresAt.Equal(f.now.Add(checkerUC.CheckShareTTL)) {
		t.Errorf("ExpiresAt = %v, want %v", a.ExpiresAt, f.now.Add(checkerUC.CheckShareTTL))
	}
}

func TestCheckShare_KeepsDescriptionAndOwner(t *testing.T) {
	f := setupShareUC(t)
	exec := f.newExecution(t, happydns.ExecutionDone)

	share, err := f.uc.ShareExecution(f.target, exec.Id, happydns.CheckShare{
		DomainName:  "example.com.",
		Subdomain:   "www",
		ServiceType: "abstract.Server",
		// Fields the caller must not be able to choose.
		Id:        happydns.Identifier("chosen"),
		ExpiresAt: f.now.Add(1000 * time.Hour * 24),
	})
	if err != nil {
		t.Fatalf("ShareExecution() error: %v", err)
	}
	if share.DomainName != "example.com." || share.Subdomain != "www" || share.ServiceType != "abstract.Server" {
		t.Errorf("description not kept: %+v", share)
	}
	if share.UserId.String() != f.target.UserId {
		t.Errorf("UserId = %q, want %q", share.UserId.String(), f.target.UserId)
	}
	if string(share.Id) == "chosen" || !share.ExpiresAt.Equal(f.now.Add(checkerUC.CheckShareTTL)) {
		t.Errorf("caller chose the identifier or the expiry: %+v", share)
	}
}

func TestCheckShare_SameExecutionGivesSameLink(t *testing.T) {
	f := setupShareUC(t)
	exec := f.newExecution(t, happydns.ExecutionDone)

	first, err := f.uc.ShareExecution(f.target, exec.Id, happydns.CheckShare{})
	if err != nil {
		t.Fatalf("ShareExecution() error: %v", err)
	}
	second, err := f.uc.ShareExecution(f.target, exec.Id, happydns.CheckShare{})
	if err != nil {
		t.Fatalf("ShareExecution() error: %v", err)
	}
	if !first.Id.Equals(second.Id) {
		t.Error("sharing the same execution twice gave two links")
	}
}

func TestCheckShare_ExpiredShareIsReplaced(t *testing.T) {
	f := setupShareUC(t)
	exec := f.newExecution(t, happydns.ExecutionDone)

	first, _ := f.uc.ShareExecution(f.target, exec.Id, happydns.CheckShare{})
	f.now = f.now.Add(checkerUC.CheckShareTTL)
	second, err := f.uc.ShareExecution(f.target, exec.Id, happydns.CheckShare{})
	if err != nil {
		t.Fatalf("ShareExecution() error: %v", err)
	}
	if first.Id.Equals(second.Id) {
		t.Fatal("an expired link was handed out again")
	}
	if _, err := f.store.GetCheckShare(first.Id); !errors.Is(err, happydns.ErrCheckShareNotFound) {
		t.Errorf("expired share still stored: %v", err)
	}
	if _, _, err := f.uc.ResolveShare(second.Id); err != nil {
		t.Errorf("new share does not resolve: %v", err)
	}
}

func TestCheckShare_OtherUsersExecutionIsRefused(t *testing.T) {
	f := setupShareUC(t)
	exec := f.newExecution(t, happydns.ExecutionDone)

	other, _ := happydns.NewRandomIdentifier()
	scope := f.target
	scope.UserId = other.String()
	if _, err := f.uc.ShareExecution(scope, exec.Id, happydns.CheckShare{}); !errors.Is(err, happydns.ErrExecutionNotFound) {
		t.Fatalf("expected ErrExecutionNotFound, got %v", err)
	}

	otherDomain, _ := happydns.NewRandomIdentifier()
	scope = f.target
	scope.DomainId = otherDomain.String()
	if _, err := f.uc.ShareExecution(scope, exec.Id, happydns.CheckShare{}); !errors.Is(err, happydns.ErrExecutionNotFound) {
		t.Fatalf("expected ErrExecutionNotFound for another domain, got %v", err)
	}
}

func TestCheckShare_AnonymousScopeIsRefused(t *testing.T) {
	f := setupShareUC(t)
	exec := f.newExecution(t, happydns.ExecutionDone)

	// An empty scope matches every resource: it must never allow sharing.
	if _, err := f.uc.ShareExecution(happydns.CheckTarget{}, exec.Id, happydns.CheckShare{}); !errors.Is(err, happydns.ErrExecutionNotFound) {
		t.Fatalf("expected ErrExecutionNotFound, got %v", err)
	}
}

func TestCheckShare_RunningExecutionIsRefused(t *testing.T) {
	f := setupShareUC(t)

	for _, status := range []happydns.ExecutionStatus{happydns.ExecutionPending, happydns.ExecutionRunning} {
		exec := f.newExecution(t, status)
		if _, err := f.uc.ShareExecution(f.target, exec.Id, happydns.CheckShare{}); !errors.Is(err, checkerUC.ErrExecutionNotShareable) {
			t.Errorf("status %d: expected ErrExecutionNotShareable, got %v", status, err)
		}
	}

	failed := f.newExecution(t, happydns.ExecutionFailed)
	if _, err := f.uc.ShareExecution(f.target, failed.Id, happydns.CheckShare{}); err != nil {
		t.Errorf("a failed execution should be shareable: %v", err)
	}
}

func TestCheckShare_Resolve(t *testing.T) {
	f := setupShareUC(t)
	exec := f.newExecution(t, happydns.ExecutionDone)
	share, _ := f.uc.ShareExecution(f.target, exec.Id, happydns.CheckShare{})

	gotShare, gotExec, err := f.uc.ResolveShare(share.Id)
	if err != nil {
		t.Fatalf("ResolveShare() error: %v", err)
	}
	if !gotShare.Id.Equals(share.Id) || !gotExec.Id.Equals(exec.Id) {
		t.Errorf("resolved the wrong share or execution")
	}

	unknown := make(happydns.Identifier, happydns.CHECK_SHARE_ID_LEN)
	if _, _, err := f.uc.ResolveShare(unknown); !errors.Is(err, happydns.ErrCheckShareNotFound) {
		t.Errorf("unknown share: expected ErrCheckShareNotFound, got %v", err)
	}
}

func TestCheckShare_ShortIdentifierIsRefused(t *testing.T) {
	f := setupShareUC(t)
	exec := f.newExecution(t, happydns.ExecutionDone)
	share, _ := f.uc.ShareExecution(f.target, exec.Id, happydns.CheckShare{})

	// A truncated token must not resolve, even as a prefix of a real one.
	if _, _, err := f.uc.ResolveShare(share.Id[:16]); !errors.Is(err, happydns.ErrCheckShareNotFound) {
		t.Errorf("expected ErrCheckShareNotFound, got %v", err)
	}
	if _, _, err := f.uc.ResolveShare(nil); !errors.Is(err, happydns.ErrCheckShareNotFound) {
		t.Errorf("expected ErrCheckShareNotFound, got %v", err)
	}
}

func TestCheckShare_ExpiredShareIsGoneOnResolve(t *testing.T) {
	f := setupShareUC(t)
	exec := f.newExecution(t, happydns.ExecutionDone)
	share, _ := f.uc.ShareExecution(f.target, exec.Id, happydns.CheckShare{})

	f.now = f.now.Add(checkerUC.CheckShareTTL - time.Second)
	if _, _, err := f.uc.ResolveShare(share.Id); err != nil {
		t.Fatalf("share expired too early: %v", err)
	}

	f.now = f.now.Add(time.Second)
	if _, _, err := f.uc.ResolveShare(share.Id); !errors.Is(err, happydns.ErrCheckShareNotFound) {
		t.Fatalf("expected ErrCheckShareNotFound, got %v", err)
	}
	if _, err := f.store.GetCheckShare(share.Id); !errors.Is(err, happydns.ErrCheckShareNotFound) {
		t.Errorf("expired share still stored: %v", err)
	}
}

func TestCheckShare_DeletedExecutionIsGone(t *testing.T) {
	f := setupShareUC(t)
	exec := f.newExecution(t, happydns.ExecutionDone)
	share, _ := f.uc.ShareExecution(f.target, exec.Id, happydns.CheckShare{})

	if err := f.store.DeleteExecution(exec.Id); err != nil {
		t.Fatalf("DeleteExecution() error: %v", err)
	}
	if _, _, err := f.uc.ResolveShare(share.Id); !errors.Is(err, happydns.ErrCheckShareNotFound) {
		t.Fatalf("expected ErrCheckShareNotFound, got %v", err)
	}
	if _, err := f.store.GetCheckShare(share.Id); !errors.Is(err, happydns.ErrCheckShareNotFound) {
		t.Errorf("orphan share still stored: %v", err)
	}
}
