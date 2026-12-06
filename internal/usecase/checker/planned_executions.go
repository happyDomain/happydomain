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
	"time"

	"git.happydns.org/happyDomain/model"
)

// RateLimitSnapshotter resolves a user's state once, so listing many planned
// jobs does not take the budget lock for each of them. scheduled is false
// when the user's scheduled runs are stopped (pause, inactivity).
type RateLimitSnapshotter interface {
	RateLimiterFor(userID string) (isLimited func(time.Duration) bool, scheduled bool)
}

// PlannedExecutionsUsecase shows the upcoming scheduled runs, flagging those
// the daily budget would refuse so users understand why a check is late.
type PlannedExecutionsUsecase struct {
	provider PlannedJobProvider
	// limiter is nil when no budget applies.
	limiter RateLimitSnapshotter
}

// NewPlannedExecutionsUsecase builds the usecase. provider and limiter may be
// nil.
func NewPlannedExecutionsUsecase(provider PlannedJobProvider, limiter RateLimitSnapshotter) *PlannedExecutionsUsecase {
	return &PlannedExecutionsUsecase{
		provider: provider,
		limiter:  limiter,
	}
}

// ListPlannedExecutions returns synthetic Execution records for upcoming
// scheduled jobs, with status ExecutionRateLimited instead of
// ExecutionPending when the budget would deny the job right now. It lists
// nothing when the user's scheduled runs are stopped; manual runs remain
// possible.
func (u *PlannedExecutionsUsecase) ListPlannedExecutions(checkerID string, target happydns.CheckTarget) []*happydns.Execution {
	if u.provider == nil {
		return nil
	}
	isLimited := func(time.Duration) bool { return false }
	if u.limiter != nil {
		var scheduled bool
		if isLimited, scheduled = u.limiter.RateLimiterFor(target.UserId); !scheduled {
			return []*happydns.Execution{}
		}
	}

	jobs := u.provider.GetPlannedJobsForChecker(checkerID, target)
	result := make([]*happydns.Execution, 0, len(jobs))

	for _, job := range jobs {
		status := happydns.ExecutionPending
		if isLimited(job.Interval) {
			status = happydns.ExecutionRateLimited
		}
		result = append(result, &happydns.Execution{
			CheckerID: job.CheckerID,
			PlanID:    job.PlanID,
			Target:    job.Target,
			Trigger:   happydns.TriggerInfo{Type: happydns.TriggerSchedule},
			StartedAt: job.NextRun,
			Status:    status,
		})
	}
	return result
}
