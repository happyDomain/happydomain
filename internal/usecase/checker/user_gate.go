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
	"log"
	"sync"
	"time"

	"git.happydns.org/happyDomain/internal/periodic"
	"git.happydns.org/happyDomain/model"
)

// throttleShortIntervalCutoff is the interval below which jobs are skipped
// when the daily budget is getting tight (>= throttleFillRatio consumed).
// Jobs scheduled more rarely than this are considered "important enough"
// that they should be allowed through so they are not starved by frequent
// short-interval checks.
const throttleShortIntervalCutoff = 4 * time.Hour

// throttleFillRatio is the budget consumption ratio above which
// short-interval jobs start being throttled.
const throttleFillRatio = 0.8

// defaultSweepInterval is how often the background sweeper drops the
// entries of previous UTC days.
const defaultSweepInterval = 1 * time.Hour

// UserGater builds a Scheduler gate function that filters out check jobs
// belonging to users that are paused, have been inactive for too long, or
// have exhausted their daily MaxChecksPerDay quota.
//
// Users are resolved at most once per cacheTTL so the scheduler hot path does
// not hit storage on every job pop. Daily usage counters are kept in memory;
// they reset at midnight UTC and on process restart.
type UserGater struct {
	resolver               JanitorUserResolver
	defaultInactivityDays  int
	defaultMaxChecksPerDay int
	cacheTTL               time.Duration

	mu    sync.Mutex
	users map[string]*userState
	gen   uint64 // incremented by every Invalidate

	sweeper periodic.Runner
}

// userState is the policy and the daily budget of one user. Both come from
// the same user record, so they are refreshed together; the counter is
// updated in place and survives refreshes until the day changes.
type userState struct {
	allow   bool
	expires time.Time // the user is resolved again after this instant
	day     time.Time // UTC midnight of the day used is counted for
	limit   int64
	used    int64
}

// NewUserGater creates a UserGater. defaultInactivityDays is used for users
// whose UserQuota.InactivityPauseDays is zero. A negative effective value
// disables inactivity-based pausing for that user. defaultMaxChecksPerDay
// is used for users whose UserQuota.MaxChecksPerDay is zero; 0 means
// unlimited. A negative UserQuota.MaxChecksPerDay disables the daily cap
// for that specific user regardless of the system default.
func NewUserGater(resolver JanitorUserResolver, defaultInactivityDays, defaultMaxChecksPerDay int) *UserGater {
	g := &UserGater{
		resolver:               resolver,
		defaultInactivityDays:  defaultInactivityDays,
		defaultMaxChecksPerDay: defaultMaxChecksPerDay,
		cacheTTL:               5 * time.Minute,
		users:                  map[string]*userState{},
	}
	g.sweeper = periodic.Runner{
		Interval: defaultSweepInterval,
		Task: func(context.Context) {
			if n := g.Sweep(); n > 0 {
				log.Printf("UserGater: swept %d stale user entries", n)
			}
		},
	}
	return g
}

// AllowWithInterval returns true if the scheduler should run jobs for the
// given target. The job interval is used for budget-aware throttling: when
// the user's daily budget is more than throttleFillRatio consumed, jobs
// with interval shorter than throttleShortIntervalCutoff are denied so that
// rarer checks (interval >= cutoff) are not starved.
func (g *UserGater) AllowWithInterval(target happydns.CheckTarget, interval time.Duration) bool {
	uid := target.UserId
	if uid == "" || g.resolver == nil {
		return true
	}
	var allow bool
	g.withState(uid, func(s *userState) {
		allow = s.allow && !budgetDenies(s.used, s.limit, interval)
	})
	return allow
}

// Consume takes one check from the user's daily budget if one is left. The
// check and the count happen under one lock, so parallel callers cannot all
// pass on the last check. Unlike AllowWithInterval, it ignores the scheduling
// policy (pause, inactivity): manual runs are only bound by the daily limit.
func (g *UserGater) Consume(target happydns.CheckTarget) bool {
	uid := target.UserId
	if uid == "" || g.resolver == nil {
		return true
	}
	var ok bool
	g.withState(uid, func(s *userState) {
		if ok = !budgetDenies(s.used, s.limit, 0); ok {
			s.used++
		}
	})
	return ok
}

// budgetDenies is the single budget rule, shared by the scheduler gate and
// the planned-executions snapshot so both always agree. Short-interval jobs
// are refused early, near the cap, so they do not starve the rarer ones.
func budgetDenies(used, limit int64, interval time.Duration) bool {
	if limit <= 0 {
		return false
	}
	if used >= limit {
		return true
	}
	return float64(used)/float64(limit) >= throttleFillRatio && interval > 0 && interval < throttleShortIntervalCutoff
}

// withState runs f on the user's up-to-date state, under g.mu.
func (g *UserGater) withState(uid string, f func(*userState)) {
	now := time.Now()
	today := dayUTC(now)

	g.mu.Lock()
	if s, ok := g.users[uid]; ok && now.Before(s.expires) && s.day.Equal(today) {
		f(s)
		g.mu.Unlock()
		return
	}
	gen := g.gen
	g.mu.Unlock()

	// The storage lookup is slow: keep it out of the lock.
	allow, limit := g.resolve(uid)

	g.mu.Lock()
	defer g.mu.Unlock()
	s, ok := g.users[uid]
	if !ok {
		s = &userState{}
		g.users[uid] = s
	}
	// A lookup started before midnight must not move the day backwards
	// over the counter of a caller that already reached the next day.
	if s.day.Before(today) {
		s.day, s.used = today, 0
	}
	s.allow, s.limit, s.expires = allow, limit, now.Add(g.cacheTTL)
	if g.gen != gen {
		// Invalidated during the lookup: the result may predate the
		// change, so use it once but resolve again on the next call.
		s.expires = time.Time{}
	}
	f(s)
}

// resolve reads the user's policy and effective daily cap. An unknown user
// is allowed with the system default cap: dropping work silently would be
// worse than running it.
func (g *UserGater) resolve(uid string) (allow bool, limit int64) {
	user := g.resolveUser(uid)
	if user == nil {
		return true, int64(g.defaultMaxChecksPerDay)
	}
	return g.policyAllows(user), g.effectiveLimit(user)
}

// resolveUser fetches a user by ID string. Returns nil when the resolver
// is absent, the ID is malformed, or the user is unknown.
func (g *UserGater) resolveUser(uid string) *happydns.User {
	if g.resolver == nil {
		return nil
	}
	id, err := happydns.NewIdentifierFromString(uid)
	if err != nil {
		return nil
	}
	user, err := g.resolver.GetUser(id)
	if err != nil {
		return nil
	}
	return user
}

// effectiveLimit returns the user's daily cap: a positive quota as-is, a
// negative one as unlimited (0), and zero as the system default.
func (g *UserGater) effectiveLimit(user *happydns.User) int64 {
	switch q := user.Quota.MaxChecksPerDay; {
	case q > 0:
		return int64(q)
	case q < 0:
		return 0
	default:
		return int64(g.defaultMaxChecksPerDay)
	}
}

func (g *UserGater) policyAllows(user *happydns.User) bool {
	if user.Quota.SchedulingPaused {
		return false
	}

	days := user.Quota.InactivityPauseDays
	if days == 0 {
		days = g.defaultInactivityDays
	}
	if days <= 0 {
		return true
	}
	if user.LastSeen.IsZero() {
		return true
	}
	cutoff := time.Now().AddDate(0, 0, -days)
	return user.LastSeen.After(cutoff)
}

// IncrementUsage records one executed check against the user's daily budget.
// No-op when the target has no user. Counting needs only the day, so it never
// reads storage: a new entry has no policy yet and is resolved on first use.
func (g *UserGater) IncrementUsage(target happydns.CheckTarget) {
	uid := target.UserId
	if uid == "" {
		return
	}
	today := dayUTC(time.Now())

	g.mu.Lock()
	defer g.mu.Unlock()
	s, ok := g.users[uid]
	if !ok {
		s = &userState{day: today}
		g.users[uid] = s
	}
	if s.day.Before(today) {
		s.day, s.used = today, 0
	}
	s.used++
}

// RateLimiterFor snapshots the user's state for the list of planned
// executions. scheduled is false when the scheduling policy stops the user's
// runs (pause, inactivity); otherwise isLimited reports whether a run of the
// given interval would be denied by the daily budget right now. The state is
// read once, so many planned jobs of one user cost a single lookup; later
// executions do not change the answer, which is fine for a best-effort list.
// It agrees with AllowWithInterval, which combines both answers.
func (g *UserGater) RateLimiterFor(userID string) (isLimited func(time.Duration) bool, scheduled bool) {
	if userID == "" || g.resolver == nil {
		return func(time.Duration) bool { return false }, true
	}
	var used, limit int64
	g.withState(userID, func(s *userState) { scheduled, used, limit = s.allow, s.used, s.limit })
	return func(interval time.Duration) bool {
		return budgetDenies(used, limit, interval)
	}, scheduled
}

// Invalidate makes the next call resolve the user again. Call it when a
// user's quota or LastSeen changes (e.g. on login or admin update). The
// entry is kept, not deleted, so the day's usage counter survives.
func (g *UserGater) Invalidate(userID string) {
	g.mu.Lock()
	g.gen++
	if s, ok := g.users[userID]; ok {
		s.expires = time.Time{}
	}
	g.mu.Unlock()
}

// Sweep drops the entries of previous UTC days, and returns how many it
// dropped. Entries of the current day are kept even when their policy has
// expired: they still hold the day's usage counter.
func (g *UserGater) Sweep() (pruned int) {
	today := dayUTC(time.Now())

	g.mu.Lock()
	defer g.mu.Unlock()
	for uid, s := range g.users {
		if !s.day.Equal(today) {
			delete(g.users, uid)
			pruned++
		}
	}
	return
}

// Start launches a background goroutine that periodically sweeps the
// entries of previous days. Calling Start again while the sweeper is
// already running is a no-op.
func (g *UserGater) Start(ctx context.Context) {
	g.sweeper.Start(ctx)
}

// Stop halts the background sweeper, if any, and waits for it to exit.
func (g *UserGater) Stop() {
	g.sweeper.Stop()
}

// dayUTC returns UTC midnight of the day of t.
func dayUTC(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
