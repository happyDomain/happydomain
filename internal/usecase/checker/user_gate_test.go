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
	"sync"
	"testing"
	"time"

	"git.happydns.org/happyDomain/model"
)

// mockUserResolver is declared in janitor_test.go (same package).

func newGateResolver() *mockUserResolver {
	return &mockUserResolver{users: make(map[string]*happydns.User)}
}

func addGateUser(r *mockUserResolver, quota happydns.UserQuota, lastSeen time.Time) string {
	uid, _ := happydns.NewRandomIdentifier()
	r.users[uid.String()] = &happydns.User{
		Id:       uid,
		LastSeen: lastSeen,
		Quota:    quota,
	}
	return uid.String()
}

// rateLimited reports whether the planned-run snapshot of uid flags a job
// of the given interval.
func rateLimited(g *UserGater, uid string, interval time.Duration) bool {
	isLimited, _ := g.RateLimiterFor(uid)
	return isLimited(interval)
}

// --- Allow tests ---

func TestUserGater_ActiveUser(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{}, time.Now())

	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	if !g.AllowWithInterval(target, 0) {
		t.Error("expected active user to be allowed")
	}
}

func TestUserGater_SchedulingPaused(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{SchedulingPaused: true}, time.Now())

	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	if g.AllowWithInterval(target, 0) {
		t.Error("expected paused user to be blocked")
	}
}

func TestUserGater_ConsumeIgnoresSchedulingPolicy(t *testing.T) {
	r := newGateResolver()
	paused := addGateUser(r, happydns.UserQuota{SchedulingPaused: true, MaxChecksPerDay: 2}, time.Now())
	inactive := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: 2}, time.Now().AddDate(0, 0, -100))

	g := NewUserGater(r, 90, 0)
	for _, uid := range []string{paused, inactive} {
		target := happydns.CheckTarget{UserId: uid}
		for i := 0; i < 2; i++ {
			if !g.Consume(target) {
				t.Errorf("user %s: run %d refused despite budget left", uid, i+1)
			}
		}
		if g.Consume(target) {
			t.Errorf("user %s: expected refusal at the limit", uid)
		}
	}
}

func TestUserGater_ConsumeSharesBudgetWithScheduler(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: 2}, time.Now())

	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid}
	g.IncrementUsage(target)
	if !g.Consume(target) {
		t.Fatal("expected one check left after one scheduled run")
	}
	if g.Consume(target) {
		t.Error("expected refusal once scheduled and manual runs reach the limit")
	}
}

func TestUserGater_ConsumeConcurrent(t *testing.T) {
	const limit, callers = 5, 50
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: limit}, time.Now())

	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	var wg sync.WaitGroup
	var mu sync.Mutex
	granted := 0
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if g.Consume(target) {
				mu.Lock()
				granted++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if granted != limit {
		t.Errorf("expected exactly %d runs granted, got %d", limit, granted)
	}
}

func TestUserGater_ConsumeWithoutUserOrResolver(t *testing.T) {
	if !NewUserGater(newGateResolver(), 90, 1).Consume(happydns.CheckTarget{}) {
		t.Error("expected a target without user to be allowed")
	}
	g := NewUserGater(nil, 90, 1)
	target := happydns.CheckTarget{UserId: "u"}
	for i := 0; i < 3; i++ {
		if !g.Consume(target) {
			t.Fatal("expected no limit without resolver")
		}
	}
}

func TestUserGater_InactiveUser(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{}, time.Now().AddDate(0, 0, -100))

	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	if g.AllowWithInterval(target, 0) {
		t.Error("expected inactive user (100 days) to be blocked with 90-day threshold")
	}
}

func TestUserGater_InactiveUserWithinThreshold(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{}, time.Now().AddDate(0, 0, -30))

	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	if !g.AllowWithInterval(target, 0) {
		t.Error("expected user seen 30 days ago to be allowed with 90-day threshold")
	}
}

func TestUserGater_PerUserInactivityOverride(t *testing.T) {
	r := newGateResolver()
	// User has custom 14-day inactivity threshold, last seen 20 days ago.
	uid := addGateUser(r, happydns.UserQuota{InactivityPauseDays: 14}, time.Now().AddDate(0, 0, -20))

	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	if g.AllowWithInterval(target, 0) {
		t.Error("expected user with 14-day override to be blocked after 20 days")
	}
}

func TestUserGater_NegativeInactivityDaysDisablesCheck(t *testing.T) {
	r := newGateResolver()
	// User opts out of inactivity pause with negative value, last seen 1 year ago.
	uid := addGateUser(r, happydns.UserQuota{InactivityPauseDays: -1}, time.Now().AddDate(-1, 0, 0))

	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	if !g.AllowWithInterval(target, 0) {
		t.Error("expected negative InactivityPauseDays to disable inactivity check")
	}
}

func TestUserGater_ZeroDefaultInactivityDisablesCheck(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{}, time.Now().AddDate(-1, 0, 0))

	g := NewUserGater(r, 0, 0) // system default disabled
	target := happydns.CheckTarget{UserId: uid}

	if !g.AllowWithInterval(target, 0) {
		t.Error("expected zero defaultInactivityDays to disable inactivity check")
	}
}

func TestUserGater_NegativeDefaultInactivityDisablesCheck(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{}, time.Now().AddDate(-1, 0, 0))

	g := NewUserGater(r, -1, 0)
	target := happydns.CheckTarget{UserId: uid}

	if !g.AllowWithInterval(target, 0) {
		t.Error("expected negative defaultInactivityDays to disable inactivity check")
	}
}

func TestUserGater_ZeroLastSeenAllowed(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{}, time.Time{})

	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	if !g.AllowWithInterval(target, 0) {
		t.Error("expected zero LastSeen to be allowed (user never logged in yet)")
	}
}

func TestUserGater_UnknownUserAllowed(t *testing.T) {
	r := newGateResolver()
	uid, _ := happydns.NewRandomIdentifier()

	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid.String()}

	if !g.AllowWithInterval(target, 0) {
		t.Error("expected unknown user to be allowed (fail-open)")
	}
}

func TestUserGater_EmptyUserIdAllowed(t *testing.T) {
	r := newGateResolver()
	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: ""}

	if !g.AllowWithInterval(target, 0) {
		t.Error("expected empty UserId to be allowed")
	}
}

func TestUserGater_NilResolverAllowed(t *testing.T) {
	g := NewUserGater(nil, 90, 0)
	uid, _ := happydns.NewRandomIdentifier()
	target := happydns.CheckTarget{UserId: uid.String()}

	if !g.AllowWithInterval(target, 0) {
		t.Error("expected nil resolver to allow all targets")
	}
}

// --- Cache tests ---

func TestUserGater_CacheHit(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{SchedulingPaused: true}, time.Now())

	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	// First call populates cache.
	if g.AllowWithInterval(target, 0) {
		t.Fatal("expected paused user to be blocked")
	}

	// Remove user from resolver; cached result should still apply.
	delete(r.users, uid)

	if g.AllowWithInterval(target, 0) {
		t.Error("expected cached blocked result to persist")
	}
}

func TestUserGater_Invalidate(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{SchedulingPaused: true}, time.Now())

	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	// Populate cache with blocked result.
	if g.AllowWithInterval(target, 0) {
		t.Fatal("expected paused user to be blocked")
	}

	// Admin unpauses the user.
	r.users[uid].Quota.SchedulingPaused = false

	// Without invalidation, cache still blocks.
	if g.AllowWithInterval(target, 0) {
		t.Fatal("expected cache to still block before invalidation")
	}

	// Invalidate and re-check.
	g.Invalidate(uid)

	if !g.AllowWithInterval(target, 0) {
		t.Error("expected user to be allowed after invalidation and unpause")
	}
}

func TestUserGater_CacheExpiry(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{SchedulingPaused: true}, time.Now())

	g := NewUserGater(r, 90, 0)
	g.cacheTTL = 10 * time.Millisecond // very short TTL for testing
	target := happydns.CheckTarget{UserId: uid}

	// Populate cache.
	if g.AllowWithInterval(target, 0) {
		t.Fatal("expected paused user to be blocked")
	}

	// Unpause and wait for cache expiry.
	r.users[uid].Quota.SchedulingPaused = false
	time.Sleep(20 * time.Millisecond)

	if !g.AllowWithInterval(target, 0) {
		t.Error("expected cache to expire and re-evaluate to allowed")
	}
}

// --- Daily budget tests ---

func TestUserGater_UnlimitedByDefault(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{}, time.Now())
	g := NewUserGater(r, 90, 0) // default = 0 means unlimited
	target := happydns.CheckTarget{UserId: uid}

	for i := range 1000 {
		if !g.AllowWithInterval(target, 0) {
			t.Fatalf("expected unlimited quota to always allow, blocked at i=%d", i)
		}
		g.IncrementUsage(happydns.CheckTarget{UserId: uid})
	}
	if rateLimited(g, uid, 0) {
		t.Error("expected rate-limited=false for unlimited user")
	}
}

func TestUserGater_NegativeQuotaOptsOutPerUser(t *testing.T) {
	// A negative per-user MaxChecksPerDay means "explicitly unlimited for
	// this user", regardless of the system default.
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: -1}, time.Now())
	g := NewUserGater(r, 90, 5) // default = 5 (tight)
	target := happydns.CheckTarget{UserId: uid}

	for i := range 50 {
		if !g.AllowWithInterval(target, 0) {
			t.Fatalf("expected per-user opt-out (negative quota) to always allow, blocked at i=%d", i)
		}
		g.IncrementUsage(happydns.CheckTarget{UserId: uid})
	}
	if rateLimited(g, uid, 0) {
		t.Error("expected rate-limited=false for user with negative quota")
	}
	if rateLimited(g, uid, time.Minute) {
		t.Error("expected rate-limited=false for short interval on opted-out user")
	}
	// Interval-aware throttling must also be bypassed.
	if !g.AllowWithInterval(target, time.Minute) {
		t.Error("expected short-interval check to be allowed for opted-out user")
	}
}

func TestUserGater_DailyQuotaEnforced(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: 5}, time.Now())
	g := NewUserGater(r, 90, 100)
	target := happydns.CheckTarget{UserId: uid}

	// User quota overrides default (5 < 100).
	for i := range 5 {
		if !g.AllowWithInterval(target, 0) {
			t.Fatalf("expected first 5 checks to be allowed, blocked at i=%d", i)
		}
		g.IncrementUsage(happydns.CheckTarget{UserId: uid})
	}
	if g.AllowWithInterval(target, 0) {
		t.Error("expected 6th check to be blocked (quota 5 exceeded)")
	}
	if !rateLimited(g, uid, 0) {
		t.Error("expected rate-limited=true after exhausting quota")
	}
}

func TestUserGater_SystemDefaultEnforced(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{}, time.Now()) // no per-user quota
	g := NewUserGater(r, 90, 3)                             // default = 3
	target := happydns.CheckTarget{UserId: uid}

	for i := range 3 {
		if !g.AllowWithInterval(target, 0) {
			t.Fatalf("expected first 3 checks to be allowed, blocked at i=%d", i)
		}
		g.IncrementUsage(happydns.CheckTarget{UserId: uid})
	}
	if g.AllowWithInterval(target, 0) {
		t.Error("expected 4th check to be blocked (default 3 exceeded)")
	}
}

func TestUserGater_IntervalThrottling(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: 10}, time.Now())
	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	// Burn 80% of the budget (8 checks) — we are now in throttle mode.
	for i := range 8 {
		if !g.AllowWithInterval(target, time.Minute) {
			t.Fatalf("expected first 8 checks to be allowed, blocked at i=%d", i)
		}
		g.IncrementUsage(happydns.CheckTarget{UserId: uid})
	}

	// At 80% usage: short-interval jobs denied.
	if g.AllowWithInterval(target, time.Minute) {
		t.Error("expected 1-minute interval to be throttled at 80% usage")
	}
	if g.AllowWithInterval(target, time.Hour) {
		t.Error("expected 1-hour interval (< 4h) to be throttled at 80% usage")
	}

	// Long-interval jobs still allowed.
	if !g.AllowWithInterval(target, 6*time.Hour) {
		t.Error("expected 6-hour interval to be allowed at 80% usage")
	}
	if !g.AllowWithInterval(target, 24*time.Hour) {
		t.Error("expected daily interval to be allowed at 80% usage")
	}
}

func TestUserGater_AllowTreatsZeroIntervalAsLong(t *testing.T) {
	// Plain Allow (no interval info) should not trigger interval-based
	// throttling — it should only deny at the hard limit.
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: 10}, time.Now())
	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	for range 9 {
		g.IncrementUsage(happydns.CheckTarget{UserId: uid})
	}
	// At 90% usage, Allow (interval=0) should still allow.
	if !g.AllowWithInterval(target, 0) {
		t.Error("expected Allow to ignore interval-throttling (interval=0 means long)")
	}
}

func TestUserGater_IncrementUsage(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: 2}, time.Now())
	g := NewUserGater(r, 90, 0)

	g.IncrementUsage(happydns.CheckTarget{UserId: uid})
	g.IncrementUsage(happydns.CheckTarget{UserId: uid})
	if !rateLimited(g, uid, 0) {
		t.Error("expected rate-limited=true after 2 increments with limit 2")
	}
}

func TestUserGater_IncrementUsageEmptyUID(t *testing.T) {
	g := NewUserGater(nil, 90, 5)
	g.IncrementUsage(happydns.CheckTarget{}) // must not panic
}

func TestUserGater_IncrementUsageSkipsLookup(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: 2}, time.Now())
	calls := 0
	g := NewUserGater(&countingUserResolver{inner: r, calls: &calls}, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	// Unknown entry, then an invalidated one: counting needs no lookup.
	g.IncrementUsage(target)
	g.AllowWithInterval(target, 0)
	g.Invalidate(uid)
	before := calls
	g.IncrementUsage(target)
	if calls != before {
		t.Fatalf("expected no lookup on IncrementUsage, got %d", calls-before)
	}
	if g.AllowWithInterval(target, 0) {
		t.Error("expected both increments counted against the limit of 2")
	}
	if calls != before+1 {
		t.Errorf("expected the next AllowWithInterval to resolve the user, got %d lookups", calls-before)
	}
}

func TestUserGater_IncrementUsageFirstDoesNotSkipPolicy(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{SchedulingPaused: true}, time.Now())
	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	g.IncrementUsage(target)
	if g.AllowWithInterval(target, 0) {
		t.Error("expected the entry created by IncrementUsage to be resolved before use")
	}
}

func TestUserGater_IncrementUsageResetsStaleDay(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: 2}, time.Now())
	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	g.IncrementUsage(target)
	g.IncrementUsage(target)
	backdateUserState(g, uid)

	g.IncrementUsage(target)
	if !g.AllowWithInterval(target, 0) {
		t.Error("expected yesterday's usage dropped: 1 check used today out of 2")
	}
}

func TestUserGater_RateLimiterForUnknownUser(t *testing.T) {
	g := NewUserGater(nil, 90, 5)
	if rateLimited(g, "nonexistent", 0) {
		t.Error("expected unknown user to not be rate-limited (nil resolver, no user known)")
	}
}

func TestUserGater_RateLimiterForEmptyUID(t *testing.T) {
	g := NewUserGater(nil, 90, 5)
	if rateLimited(g, "", time.Minute) {
		t.Error("expected empty userID to not be rate-limited")
	}
}

func TestUserGater_RateLimiterForSnapshot(t *testing.T) {
	// A closure obtained before further IncrementUsage calls must reflect
	// the used/limit values at the moment RateLimiterFor was invoked, not
	// the current state. This is the behavioural contract that makes the
	// API amortise the budget lookup across many planned-job lookups.
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: 10}, time.Now())
	g := NewUserGater(r, 90, 0)

	// At used=0, nothing is throttled.
	snapshot, _ := g.RateLimiterFor(uid)
	if snapshot(time.Minute) {
		t.Fatal("expected fresh snapshot to allow short interval")
	}

	// Drive the live state into hard-limit territory.
	for range 20 {
		g.IncrementUsage(happydns.CheckTarget{UserId: uid})
	}
	// The snapshot captured earlier must still allow; only a fresh snapshot
	// should see the new state.
	if snapshot(time.Minute) {
		t.Error("expected snapshot to be frozen at used=0, but it reflected later increments")
	}
	if !rateLimited(g, uid, time.Minute) {
		t.Error("expected fresh snapshot to deny short interval at used>=limit")
	}
}

func TestUserGater_MidnightReset(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: 1}, time.Now())
	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	g.IncrementUsage(happydns.CheckTarget{UserId: uid})
	if g.AllowWithInterval(target, 0) {
		t.Fatal("expected user to be over budget after 1 check with limit 1")
	}

	backdateUserState(g, uid)

	// Next call should reset the counter and allow.
	if !g.AllowWithInterval(target, 0) {
		t.Error("expected budget to reset on new day and allow")
	}
	if rateLimited(g, uid, 0) {
		t.Error("expected rate-limited=false after day reset")
	}
}

func TestUserGater_InvalidatePreservesUsage(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: 5}, time.Now())
	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	for range 5 {
		g.IncrementUsage(target)
	}
	if g.AllowWithInterval(target, 0) {
		t.Fatal("expected user to be over budget after 5 checks with limit 5")
	}

	// Admin raises the quota; invalidate is called.
	r.users[uid].Quota.MaxChecksPerDay = 10
	g.Invalidate(uid)

	if !g.AllowWithInterval(target, 0) {
		t.Fatal("expected the raised limit to apply right after invalidate")
	}
	// The 5 checks already run must still count against the new limit.
	for range 5 {
		g.IncrementUsage(target)
	}
	if g.AllowWithInterval(target, 0) {
		t.Error("expected usage counter preserved across invalidate")
	}
}

func TestUserGater_BlockedPolicyShortCircuitsBudget(t *testing.T) {
	// When policy (paused) denies, budget should not be consulted/mutated.
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{SchedulingPaused: true, MaxChecksPerDay: 100}, time.Now())
	g := NewUserGater(r, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	if g.AllowWithInterval(target, 0) {
		t.Error("expected paused user to be blocked regardless of budget")
	}
}

// TestUserGater_InvalidateDoesNotLoseIncrements guards against the
// delete+replace race the old Invalidate had: IncrementUsage calls running
// concurrently with Invalidate must not be dropped. Run with -race.
func TestUserGater_InvalidateDoesNotLoseIncrements(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: 1_000_000}, time.Now())
	g := NewUserGater(r, 90, 0)

	const increments = 10_000
	const invalidations = 100

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for range increments {
			g.IncrementUsage(happydns.CheckTarget{UserId: uid})
		}
	}()

	go func() {
		defer wg.Done()
		for range invalidations {
			g.Invalidate(uid)
		}
	}()

	wg.Wait()

	s, ok := userStateOf(g, uid)
	if !ok {
		t.Fatal("expected user entry to exist after concurrent run")
	}
	if got := s.used; got != increments {
		t.Errorf("lost increments under concurrent Invalidate: got used=%d, want %d", got, increments)
	}
}

// --- Sweep tests ---

func TestUserGater_SweepKeepsTodayWhenPolicyExpired(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: 5}, time.Now())
	g := NewUserGater(r, 90, 0)

	g.IncrementUsage(happydns.CheckTarget{UserId: uid})
	g.Invalidate(uid) // the policy is now expired, the counter still matters

	if pruned := g.Sweep(); pruned != 0 {
		t.Errorf("expected no entry pruned, got %d", pruned)
	}
	if s, ok := userStateOf(g, uid); !ok || s.used != 1 {
		t.Errorf("expected today's entry kept with used=1, got %+v (present=%v)", s, ok)
	}
}

func TestUserGater_SweepStaleDays(t *testing.T) {
	r := newGateResolver()
	todayUID := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: 5}, time.Now())
	yesterdayUID := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: 5}, time.Now())

	g := NewUserGater(r, 90, 0)

	g.IncrementUsage(happydns.CheckTarget{UserId: todayUID})
	g.IncrementUsage(happydns.CheckTarget{UserId: yesterdayUID})
	backdateUserState(g, yesterdayUID)

	if pruned := g.Sweep(); pruned != 1 {
		t.Errorf("expected 1 entry pruned, got %d", pruned)
	}
	if _, ok := userStateOf(g, yesterdayUID); ok {
		t.Error("expected stale entry to be evicted")
	}
	if _, ok := userStateOf(g, todayUID); !ok {
		t.Error("expected today's entry to be preserved")
	}
}

func TestUserGater_StartStopRunsSweep(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: 5}, time.Now())
	g := NewUserGater(r, 90, 0)
	g.sweeper.Interval = 10 * time.Millisecond

	// Populate a stale entry so the sweeper has something to prune.
	g.IncrementUsage(happydns.CheckTarget{UserId: uid})
	backdateUserState(g, uid)

	g.Start(context.Background())

	// Poll for the sweeper to prune the stale entry.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, ok := userStateOf(g, uid); !ok {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}

	g.Stop()

	if _, ok := userStateOf(g, uid); ok {
		t.Error("expected background sweeper to evict stale entry")
	}
}

func TestUserGater_StartIsIdempotent(t *testing.T) {
	g := NewUserGater(newGateResolver(), 90, 0)
	g.sweeper.Interval = time.Hour // effectively disable ticks during the test

	g.Start(context.Background())
	g.Start(context.Background()) // second call must be a no-op, not start another goroutine

	g.Stop()
	// Reaching this point without hanging or panicking is the assertion.
}

func TestUserGater_StopWithoutStart(t *testing.T) {
	g := NewUserGater(newGateResolver(), 90, 0)
	g.Stop() // must not panic or block
}

// userStateOf returns a copy of the user's entry, without refreshing it.
func userStateOf(g *UserGater, uid string) (userState, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	s, ok := g.users[uid]
	if !ok {
		return userState{}, false
	}
	return *s, true
}

// backdateUserState moves the user's entry to the previous day, as if
// midnight UTC had passed since it was counted.
func backdateUserState(g *UserGater, uid string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.users[uid].day = g.users[uid].day.AddDate(0, 0, -1)
}

// blockingUserResolver snapshots the user, then blocks the first lookup
// until release is closed, to interleave changes with a slow storage read.
type blockingUserResolver struct {
	inner   *mockUserResolver
	once    sync.Once
	reading chan struct{}
	release chan struct{}
}

func newBlockingUserResolver(inner *mockUserResolver) *blockingUserResolver {
	return &blockingUserResolver{inner: inner, reading: make(chan struct{}), release: make(chan struct{})}
}

func (r *blockingUserResolver) GetUser(id happydns.Identifier) (*happydns.User, error) {
	u, err := r.inner.GetUser(id)
	if err != nil {
		return nil, err
	}
	snapshot := *u
	r.once.Do(func() {
		close(r.reading)
		<-r.release
	})
	return &snapshot, nil
}

func TestUserGater_InvalidateDuringLookupIsNotLost(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{SchedulingPaused: true}, time.Now())
	br := newBlockingUserResolver(r)
	g := NewUserGater(br, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	done := make(chan struct{})
	go func() {
		g.AllowWithInterval(target, 0)
		close(done)
	}()

	// The lookup has read the paused user; the admin unpauses it now.
	<-br.reading
	r.users[uid].Quota.SchedulingPaused = false
	g.Invalidate(uid)
	close(br.release)
	<-done

	if !g.AllowWithInterval(target, 0) {
		t.Error("expected the unpause to apply despite the lookup in flight")
	}
}

func TestUserGater_LookupDoesNotMoveDayBackwards(t *testing.T) {
	r := newGateResolver()
	uid := addGateUser(r, happydns.UserQuota{MaxChecksPerDay: 10}, time.Now())
	br := newBlockingUserResolver(r)
	g := NewUserGater(br, 90, 0)
	target := happydns.CheckTarget{UserId: uid}

	done := make(chan struct{})
	go func() {
		g.AllowWithInterval(target, 0)
		close(done)
	}()

	// While the lookup runs, another caller has already moved to the next
	// day and counted runs on it.
	<-br.reading
	tomorrow := dayUTC(time.Now()).AddDate(0, 0, 1)
	g.mu.Lock()
	g.users[uid] = &userState{day: tomorrow, used: 5}
	g.mu.Unlock()
	close(br.release)
	<-done

	g.mu.Lock()
	defer g.mu.Unlock()
	if s := g.users[uid]; !s.day.Equal(tomorrow) || s.used != 5 {
		t.Errorf("expected day %v with 5 used, got day %v with %d used", tomorrow, s.day, s.used)
	}
}

func TestUserGater_RateLimiterForSchedulingStopped(t *testing.T) {
	r := newGateResolver()
	active := addGateUser(r, happydns.UserQuota{}, time.Now())
	paused := addGateUser(r, happydns.UserQuota{SchedulingPaused: true}, time.Now())
	inactive := addGateUser(r, happydns.UserQuota{}, time.Now().AddDate(0, 0, -100))
	g := NewUserGater(r, 90, 0)

	if _, scheduled := g.RateLimiterFor(active); !scheduled {
		t.Error("expected scheduling to run for an active user")
	}
	if _, scheduled := g.RateLimiterFor(paused); scheduled {
		t.Error("expected scheduling to be stopped for a paused user")
	}
	if _, scheduled := g.RateLimiterFor(inactive); scheduled {
		t.Error("expected scheduling to be stopped for an inactive user")
	}
}

func TestUserGater_RateLimiterForNilResolver(t *testing.T) {
	// Without a resolver the gate allows everything: the snapshot must agree
	// even once the default cap is reached by the counter.
	g := NewUserGater(nil, 90, 5)
	uid, _ := happydns.NewRandomIdentifier()
	for range 10 {
		g.IncrementUsage(happydns.CheckTarget{UserId: uid.String()})
	}
	isLimited, scheduled := g.RateLimiterFor(uid.String())
	if !scheduled {
		t.Error("expected scheduling to run without a resolver")
	}
	if isLimited(0) || isLimited(time.Minute) {
		t.Error("expected no rate limit without a resolver")
	}
}
