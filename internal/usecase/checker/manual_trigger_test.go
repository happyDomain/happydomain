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
	"testing"

	"git.happydns.org/happyDomain/model"
)

// triggerEngine counts the executions created; err makes the creation fail.
type triggerEngine struct {
	err     error
	created int
}

func (e *triggerEngine) CreateExecution(checkerID string, target happydns.CheckTarget, plan *happydns.CheckPlan) (*happydns.Execution, error) {
	if e.err != nil {
		return nil, e.err
	}
	e.created++
	return &happydns.Execution{CheckerID: checkerID, Target: target}, nil
}

func (e *triggerEngine) RunExecution(context.Context, *happydns.Execution, *happydns.CheckPlan, happydns.CheckerOptions) (*happydns.CheckEvaluation, error) {
	return nil, nil
}

// triggerBudget allows or refuses every run, and counts the runs consumed.
type triggerBudget struct {
	allow    bool
	consumed int
}

func (b *triggerBudget) Consume(happydns.CheckTarget) bool {
	if b.allow {
		b.consumed++
	}
	return b.allow
}

var triggerTarget = happydns.CheckTarget{UserId: "user"}

func TestManualTrigger_RefusedWhenOverBudget(t *testing.T) {
	engine := &triggerEngine{}
	budget := &triggerBudget{allow: false}
	uc := NewManualTriggerUsecase(engine, budget, true)

	if _, err := uc.CreateExecution("c", triggerTarget, nil); !errors.Is(err, ErrCheckQuotaExhausted) {
		t.Fatalf("expected ErrCheckQuotaExhausted, got %v", err)
	}
	if engine.created != 0 {
		t.Errorf("expected no execution created, got %d", engine.created)
	}
	if budget.consumed != 0 {
		t.Errorf("expected nothing consumed, got %d", budget.consumed)
	}
}

func TestManualTrigger_CountsOnSuccess(t *testing.T) {
	engine := &triggerEngine{}
	budget := &triggerBudget{allow: true}
	uc := NewManualTriggerUsecase(engine, budget, true)

	exec, err := uc.CreateExecution("c", triggerTarget, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exec == nil || exec.CheckerID != "c" {
		t.Errorf("unexpected execution: %+v", exec)
	}
	if budget.consumed != 1 {
		t.Errorf("expected one run consumed, got %d", budget.consumed)
	}
}

func TestManualTrigger_CountedOnEngineError(t *testing.T) {
	engineErr := errors.New("engine failure")
	budget := &triggerBudget{allow: true}
	uc := NewManualTriggerUsecase(&triggerEngine{err: engineErr}, budget, true)

	if _, err := uc.CreateExecution("c", triggerTarget, nil); !errors.Is(err, engineErr) {
		t.Fatalf("expected the engine error, got %v", err)
	}
	if budget.consumed != 1 {
		t.Errorf("expected the failed run to stay counted, got %d", budget.consumed)
	}
}

func TestManualTrigger_BypassWhenNotCounted(t *testing.T) {
	engine := &triggerEngine{}
	budget := &triggerBudget{allow: false}
	uc := NewManualTriggerUsecase(engine, budget, false)

	if _, err := uc.CreateExecution("c", triggerTarget, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if engine.created != 1 {
		t.Errorf("expected one execution created, got %d", engine.created)
	}
	if budget.consumed != 0 {
		t.Errorf("expected nothing consumed, got %d", budget.consumed)
	}
}

func TestManualTrigger_NilBudget(t *testing.T) {
	engine := &triggerEngine{}
	uc := NewManualTriggerUsecase(engine, nil, true)

	if _, err := uc.CreateExecution("c", triggerTarget, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if engine.created != 1 {
		t.Errorf("expected one execution created, got %d", engine.created)
	}
}
