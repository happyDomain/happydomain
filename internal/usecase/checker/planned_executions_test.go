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
	"testing"
	"time"

	checkerUC "git.happydns.org/happyDomain/internal/usecase/checker"
	"git.happydns.org/happyDomain/model"
)

func TestPlannedExecutionsUsecase(t *testing.T) {
	// Test with nil provider.
	result := checkerUC.NewPlannedExecutionsUsecase(nil, nil).ListPlannedExecutions("checker", happydns.CheckTarget{})
	if result != nil {
		t.Errorf("expected nil for nil provider, got %v", result)
	}
}

// fakePlannedProvider is a stub PlannedJobProvider that returns a fixed list
// of scheduler jobs, used to test ListPlannedExecutions independently of the
// scheduler.
type fakePlannedProvider struct {
	jobs []*checkerUC.SchedulerJob
}

func (f *fakePlannedProvider) GetPlannedJobsForChecker(checkerID string, target happydns.CheckTarget) []*checkerUC.SchedulerJob {
	return f.jobs
}

// fakeBudgetChecker is a stub RateLimitSnapshotter denying every job when
// limited, or the jobs shorter than denyBelow, as UserGater throttles them.
type fakeBudgetChecker struct {
	limited   bool
	stopped   bool // scheduling paused or user inactive
	denyBelow time.Duration
	calls     int // number of RateLimiterFor invocations, for fanout assertions
}

func (f *fakeBudgetChecker) RateLimiterFor(userID string) (func(time.Duration) bool, bool) {
	f.calls++
	return func(interval time.Duration) bool {
		if f.limited {
			return true
		}
		if f.denyBelow > 0 && interval > 0 && interval < f.denyBelow {
			return true
		}
		return false
	}, !f.stopped
}

func TestPlannedExecutionsUsecase_StatusPending(t *testing.T) {
	uid, _ := happydns.NewRandomIdentifier()
	target := happydns.CheckTarget{UserId: uid.String(), DomainId: "d1"}
	now := time.Now()
	provider := &fakePlannedProvider{jobs: []*checkerUC.SchedulerJob{
		{CheckerID: "c1", Target: target, Interval: time.Hour, NextRun: now.Add(time.Hour)},
		{CheckerID: "c1", Target: target, Interval: 2 * time.Hour, NextRun: now.Add(2 * time.Hour)},
	}}

	// Nil budget checker -> all entries should be pending.
	result := checkerUC.NewPlannedExecutionsUsecase(provider, nil).ListPlannedExecutions("c1", target)
	if len(result) != 2 {
		t.Fatalf("expected 2 planned executions, got %d", len(result))
	}
	for i, exec := range result {
		if exec.Status != happydns.ExecutionPending {
			t.Errorf("result[%d].Status = %v; want ExecutionPending", i, exec.Status)
		}
		if exec.Trigger.Type != happydns.TriggerSchedule {
			t.Errorf("result[%d].Trigger.Type = %v; want TriggerSchedule", i, exec.Trigger.Type)
		}
	}

	// Budget checker reporting "not rate-limited" -> still pending.
	result = checkerUC.NewPlannedExecutionsUsecase(provider, &fakeBudgetChecker{}).ListPlannedExecutions("c1", target)
	for i, exec := range result {
		if exec.Status != happydns.ExecutionPending {
			t.Errorf("result[%d].Status = %v; want ExecutionPending when budget OK", i, exec.Status)
		}
	}
}

func TestPlannedExecutionsUsecase_StatusRateLimited(t *testing.T) {
	uid, _ := happydns.NewRandomIdentifier()
	target := happydns.CheckTarget{UserId: uid.String(), DomainId: "d1"}
	now := time.Now()
	provider := &fakePlannedProvider{jobs: []*checkerUC.SchedulerJob{
		{CheckerID: "c1", Target: target, Interval: time.Hour, NextRun: now.Add(time.Hour)},
		{CheckerID: "c1", Target: target, Interval: 2 * time.Hour, NextRun: now.Add(2 * time.Hour)},
	}}

	result := checkerUC.NewPlannedExecutionsUsecase(provider, &fakeBudgetChecker{limited: true}).ListPlannedExecutions("c1", target)
	if len(result) != 2 {
		t.Fatalf("expected 2 planned executions, got %d", len(result))
	}
	for i, exec := range result {
		if exec.Status != happydns.ExecutionRateLimited {
			t.Errorf("result[%d].Status = %v; want ExecutionRateLimited", i, exec.Status)
		}
	}
}

func TestPlannedExecutionsUsecase_MixedByInterval(t *testing.T) {
	// When throttling is interval-aware, ListPlannedExecutions should flag
	// short-interval jobs as rate-limited while leaving longer ones pending.
	uid, _ := happydns.NewRandomIdentifier()
	target := happydns.CheckTarget{UserId: uid.String(), DomainId: "d1"}
	now := time.Now()
	provider := &fakePlannedProvider{jobs: []*checkerUC.SchedulerJob{
		{CheckerID: "c1", Target: target, Interval: time.Minute, NextRun: now.Add(time.Minute)},
		{CheckerID: "c1", Target: target, Interval: 6 * time.Hour, NextRun: now.Add(6 * time.Hour)},
	}}

	// Throttle anything shorter than 4h (mirrors UserGater's cutoff).
	result := checkerUC.NewPlannedExecutionsUsecase(provider, &fakeBudgetChecker{denyBelow: 4 * time.Hour}).ListPlannedExecutions("c1", target)
	if len(result) != 2 {
		t.Fatalf("expected 2 planned executions, got %d", len(result))
	}
	if result[0].Status != happydns.ExecutionRateLimited {
		t.Errorf("result[0].Status = %v; want ExecutionRateLimited for 1-minute interval", result[0].Status)
	}
	if result[1].Status != happydns.ExecutionPending {
		t.Errorf("result[1].Status = %v; want ExecutionPending for 6-hour interval", result[1].Status)
	}
}

func TestPlannedExecutionsUsecase_EmptyJobs(t *testing.T) {
	// Callers rely on a non-nil slice whenever there is a provider.
	provider := &fakePlannedProvider{jobs: nil}
	result := checkerUC.NewPlannedExecutionsUsecase(provider, &fakeBudgetChecker{limited: true}).ListPlannedExecutions("c1", happydns.CheckTarget{})
	if result == nil {
		t.Fatal("expected non-nil (empty) slice, got nil")
	}
	if len(result) != 0 {
		t.Errorf("expected 0 planned executions, got %d", len(result))
	}
}

func TestPlannedExecutionsUsecase_SnapshotsBudgetOnce(t *testing.T) {
	// The snapshot exists so many jobs cost a single budget lookup.
	uid, _ := happydns.NewRandomIdentifier()
	target := happydns.CheckTarget{UserId: uid.String(), DomainId: "d1"}
	now := time.Now()
	provider := &fakePlannedProvider{jobs: []*checkerUC.SchedulerJob{
		{CheckerID: "c1", Target: target, Interval: time.Minute, NextRun: now},
		{CheckerID: "c1", Target: target, Interval: time.Hour, NextRun: now},
		{CheckerID: "c1", Target: target, Interval: 6 * time.Hour, NextRun: now},
		{CheckerID: "c1", Target: target, Interval: 24 * time.Hour, NextRun: now},
	}}

	bc := &fakeBudgetChecker{denyBelow: 4 * time.Hour}
	_ = checkerUC.NewPlannedExecutionsUsecase(provider, bc).ListPlannedExecutions("c1", target)
	if bc.calls != 1 {
		t.Errorf("RateLimiterFor called %d times; want 1 (one snapshot per call)", bc.calls)
	}
}

func TestPlannedExecutionsUsecase_SchedulingStopped(t *testing.T) {
	// A paused or inactive user has no scheduled run: none is listed.
	uid, _ := happydns.NewRandomIdentifier()
	target := happydns.CheckTarget{UserId: uid.String(), DomainId: "d1"}
	provider := &fakePlannedProvider{jobs: []*checkerUC.SchedulerJob{
		{CheckerID: "c1", Target: target, Interval: time.Hour, NextRun: time.Now().Add(time.Hour)},
	}}

	result := checkerUC.NewPlannedExecutionsUsecase(provider, &fakeBudgetChecker{stopped: true}).ListPlannedExecutions("c1", target)
	if result == nil {
		t.Fatal("expected non-nil (empty) slice, got nil")
	}
	if len(result) != 0 {
		t.Errorf("expected 0 planned executions, got %d", len(result))
	}
}
