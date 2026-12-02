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

package usecase_test

import (
	"crypto/rand"
	"errors"
	"testing"
	"time"

	"git.happydns.org/happyDomain/internal/storage/inmemory"
	"git.happydns.org/happyDomain/internal/usecase"
	"git.happydns.org/happyDomain/model"
)

// Expired share links and the links to a deleted execution are removed.
func TestTidyRemovesDeadCheckShares(t *testing.T) {
	db, err := inmemory.Instantiate()
	if err != nil {
		t.Fatal(err)
	}

	newShare := func(execId happydns.Identifier, expiresAt time.Time) *happydns.CheckShare {
		id := make(happydns.Identifier, happydns.CHECK_SHARE_ID_LEN)
		if _, err := rand.Read(id); err != nil {
			t.Fatal(err)
		}
		s := &happydns.CheckShare{Id: id, ExecutionId: execId, ExpiresAt: expiresAt}
		if err := db.CreateCheckShare(s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	newExec := func() *happydns.Execution {
		e := &happydns.Execution{CheckerID: "tidy_share", StartedAt: time.Now(), Status: happydns.ExecutionDone}
		if err := db.CreateExecution(e); err != nil {
			t.Fatal(err)
		}
		return e
	}

	kept := newShare(newExec().Id, time.Now().Add(time.Hour))
	expired := newShare(newExec().Id, time.Now().Add(-time.Second))
	orphan := newShare(newTestId(t), time.Now().Add(time.Hour))

	if err := usecase.NewTidyUpUsecase(db).TidyAll(true); err != nil {
		t.Fatal(err)
	}

	if _, err := db.GetCheckShare(kept.Id); err != nil {
		t.Errorf("a valid share was removed: %v", err)
	}
	for name, s := range map[string]*happydns.CheckShare{"expired": expired, "orphan": orphan} {
		if _, err := db.GetCheckShare(s.Id); !errors.Is(err, happydns.ErrCheckShareNotFound) {
			t.Errorf("the %s share is still there: %v", name, err)
		}
		if _, err := db.GetCheckShareByExecution(s.ExecutionId); !errors.Is(err, happydns.ErrCheckShareNotFound) {
			t.Errorf("the execution index of the %s share is still there: %v", name, err)
		}
	}
}
