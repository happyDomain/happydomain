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
	"context"
	"errors"

	"git.happydns.org/happyDomain/model"
)

// ErrCheckQuotaExhausted refuses a manual run once the daily check quota of
// its user is spent.
var ErrCheckQuotaExhausted = errors.New("daily check quota exhausted; try again after 00:00 UTC")

// BudgetConsumer lets manual runs spend the same daily quota as the scheduler.
type BudgetConsumer interface {
	// Consume takes one check from the target user's daily quota, or
	// reports false when none is left.
	Consume(target happydns.CheckTarget) bool
}

// ManualTriggerUsecase creates the executions the users ask for, counted
// against the same daily quota as the scheduled ones.
type ManualTriggerUsecase struct {
	engine happydns.CheckerEngine
	// budget is nil when manual runs are not counted.
	budget BudgetConsumer
}

// NewManualTriggerUsecase builds the usecase. With countManualTriggers false,
// or no budget, manual runs bypass the quota.
func NewManualTriggerUsecase(engine happydns.CheckerEngine, budget BudgetConsumer, countManualTriggers bool) *ManualTriggerUsecase {
	if !countManualTriggers {
		budget = nil
	}
	return &ManualTriggerUsecase{
		engine: engine,
		budget: budget,
	}
}

// CreateExecution spends one check of the daily quota, then creates the
// execution. Manual runs are only refused at the hard limit: neither the
// scheduling policy nor the interval-aware throttling apply to them. As for
// scheduled runs, a run that fails afterwards stays counted.
func (u *ManualTriggerUsecase) CreateExecution(checkerID string, target happydns.CheckTarget, plan *happydns.CheckPlan) (*happydns.Execution, error) {
	if u.budget != nil && !u.budget.Consume(target) {
		return nil, ErrCheckQuotaExhausted
	}
	return u.engine.CreateExecution(checkerID, target, plan)
}

// RunExecution runs an execution created by CreateExecution.
func (u *ManualTriggerUsecase) RunExecution(ctx context.Context, exec *happydns.Execution, plan *happydns.CheckPlan, opts happydns.CheckerOptions) (*happydns.CheckEvaluation, error) {
	return u.engine.RunExecution(ctx, exec, plan, opts)
}
