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

package checker

import (
	"crypto/rand"
	"errors"
	"log"
	"time"

	"git.happydns.org/happyDomain/model"
)

// CheckShareTTL is how long a share link stays valid.
const CheckShareTTL = 30 * 24 * time.Hour

// ErrExecutionNotShareable is returned when sharing an execution that has not
// finished yet: its report does not exist.
var ErrExecutionNotShareable = errors.New("only a finished execution can be shared")

// CheckShareUsecase hands out and resolves the public, read-only links to an
// execution report.
type CheckShareUsecase struct {
	store     CheckShareStorage
	execStore ExecutionStorage
	now       func() time.Time
}

// NewCheckShareUsecase creates a new CheckShareUsecase.
func NewCheckShareUsecase(store CheckShareStorage, execStore ExecutionStorage) *CheckShareUsecase {
	return &CheckShareUsecase{
		store:     store,
		execStore: execStore,
		now:       time.Now,
	}
}

// WithClock replaces the clock, for tests.
func (u *CheckShareUsecase) WithClock(now func() time.Time) *CheckShareUsecase {
	u.now = now
	return u
}

// ShareExecution returns a link to the execution report, creating it when
// the execution has no valid one yet. scope is the caller's target: the
// execution must belong to it. Only DomainName, Subdomain and ServiceType
// are taken from describe.
func (u *CheckShareUsecase) ShareExecution(scope happydns.CheckTarget, execID happydns.Identifier, describe happydns.CheckShare) (*happydns.CheckShare, error) {
	// An empty scope matches every resource: sharing needs a known owner.
	if scope.UserId == "" {
		return nil, happydns.ErrExecutionNotFound
	}
	userId, err := happydns.NewIdentifierFromString(scope.UserId)
	if err != nil {
		return nil, happydns.ErrExecutionNotFound
	}

	exec, err := u.execStore.GetExecution(execID)
	if errors.Is(err, happydns.ErrNotFound) {
		return nil, happydns.ErrExecutionNotFound
	} else if err != nil {
		return nil, err
	}
	if !targetMatchesResource(scope, exec.Target) {
		return nil, happydns.ErrExecutionNotFound
	}
	if exec.Status != happydns.ExecutionDone && exec.Status != happydns.ExecutionFailed {
		return nil, ErrExecutionNotShareable
	}

	now := u.now()
	if existing, err := u.store.GetCheckShareByExecution(exec.Id); err == nil {
		if !existing.IsExpired(now) {
			return existing, nil
		}
		if err := u.store.DeleteCheckShare(existing.Id); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, happydns.ErrCheckShareNotFound) {
		return nil, err
	}

	id := make(happydns.Identifier, happydns.CHECK_SHARE_ID_LEN)
	if _, err := rand.Read(id); err != nil {
		return nil, err
	}

	share := &happydns.CheckShare{
		Id:          id,
		ExecutionId: exec.Id,
		UserId:      userId,
		DomainName:  describe.DomainName,
		Subdomain:   describe.Subdomain,
		ServiceType: describe.ServiceType,
		CreatedAt:   now,
		ExpiresAt:   now.Add(CheckShareTTL),
	}
	if err := u.store.CreateCheckShare(share); err != nil {
		return nil, err
	}
	return share, nil
}

// ResolveShare returns a valid share and the execution it points to. An
// expired share, or one whose execution is gone, is deleted on the way and
// reported as ErrCheckShareNotFound, like an unknown one.
func (u *CheckShareUsecase) ResolveShare(id happydns.Identifier) (*happydns.CheckShare, *happydns.Execution, error) {
	if len(id) != happydns.CHECK_SHARE_ID_LEN {
		return nil, nil, happydns.ErrCheckShareNotFound
	}

	share, err := u.store.GetCheckShare(id)
	if err != nil {
		return nil, nil, err
	}

	if share.IsExpired(u.now()) {
		u.drop(share)
		return nil, nil, happydns.ErrCheckShareNotFound
	}

	exec, err := u.execStore.GetExecution(share.ExecutionId)
	if errors.Is(err, happydns.ErrNotFound) || errors.Is(err, happydns.ErrExecutionNotFound) {
		u.drop(share)
		return nil, nil, happydns.ErrCheckShareNotFound
	} else if err != nil {
		return nil, nil, err
	}

	return share, exec, nil
}

func (u *CheckShareUsecase) drop(share *happydns.CheckShare) {
	if err := u.store.DeleteCheckShare(share.Id); err != nil && !errors.Is(err, happydns.ErrCheckShareNotFound) {
		log.Printf("CheckShare: unable to delete dead share for execution %s: %v", share.ExecutionId.String(), err)
	}
}
