package dispatch

import (
	"testing"
	"time"
)

func baseCandidate(id int) Candidate {
	now := time.Now().UTC()
	return Candidate{
		StaffID:    id,
		Name:       "Runner",
		TeamID:     7,
		TeamLabel:  "Synthetic Linen Team",
		Capacity:   3,
		Reserved:   0,
		InProgress: 0,
		Zones:      []string{"MAIN-LOWER", "MAIN-UPPER"},
		Skills:     map[string]time.Time{"LINEN_HANDLING": {}},
		SkillFrom:  map[string]time.Time{"LINEN_HANDLING": now.Add(-24 * time.Hour)},
		Duty:       "ON_DUTY",
		Heartbeat:  now.Add(-30 * time.Second),
		Active:     true,
	}
}

func testRequest() Request {
	return Request{TeamID: 7, RequiredSkill: "LINEN_HANDLING", Zone: "MAIN-LOWER", Now: time.Now().UTC()}
}

func TestEligibilityExclusions(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Candidate)
		want   string
	}{
		{"inactive profile", func(c *Candidate) { c.Active = false }, "PROFILE_INACTIVE"},
		{"another team", func(c *Candidate) { c.TeamID = 9 }, "WRONG_TEAM"},
		{"missing skill", func(c *Candidate) { c.Skills = map[string]time.Time{} }, "MISSING_SKILL"},
		{"skill expiry is exclusive", func(c *Candidate) { c.Skills["LINEN_HANDLING"] = testRequest().Now }, "SKILL_EXPIRED"},
		{"skill not yet valid", func(c *Candidate) { c.SkillFrom["LINEN_HANDLING"] = time.Now().UTC().Add(time.Hour) }, "SKILL_NOT_YET_VALID"},
		{"outside zone", func(c *Candidate) { c.Zones = []string{"ANNEX"} }, "OUTSIDE_ZONE"},
		{"on break", func(c *Candidate) { c.Duty = "BREAK" }, "ON_BREAK"},
		{"off duty", func(c *Candidate) { c.Duty = "OFF_DUTY" }, "OFF_DUTY"},
		{"stale heartbeat", func(c *Candidate) { c.Heartbeat = time.Now().UTC().Add(-5 * time.Minute) }, "STALE_PRESENCE"},
		{"no presence recorded", func(c *Candidate) { c.Heartbeat = time.Time{} }, "STALE_PRESENCE"},
		{"capacity used", func(c *Candidate) { c.Capacity = 1; c.InProgress = 1 }, "NO_USABLE_CAPACITY"},
	}

	for _, tc := range cases {
		candidate := baseCandidate(1)
		tc.mutate(&candidate)
		eligible, excluded := Evaluate([]Candidate{candidate}, testRequest())
		if len(eligible) != 0 {
			t.Fatalf("%s: candidate should be excluded", tc.name)
		}
		if len(excluded) != 1 || excluded[0].Reason != tc.want {
			t.Fatalf("%s: want %s, got %+v", tc.name, tc.want, excluded)
		}
	}
}

func TestEmptyZoneListMeansUnrestricted(t *testing.T) {
	candidate := baseCandidate(1)
	candidate.Zones = nil
	eligible, excluded := Evaluate([]Candidate{candidate}, testRequest())
	if len(excluded) != 0 || len(eligible) != 1 {
		t.Fatalf("an unconfigured zone list must not exclude anyone: %+v", excluded)
	}
}

func TestBusyRunnerStillEligibleAndQueued(t *testing.T) {
	// A busy eligible runner keeps receiving work: busy alone must not make a desk blocker.
	candidate := baseCandidate(4)
	candidate.Capacity = 2
	candidate.Reserved = 2
	candidate.InProgress = 1
	eligible, _ := Evaluate([]Candidate{candidate}, testRequest())
	if len(eligible) != 1 {
		t.Fatal("busy-but-usable capacity must stay eligible")
	}
}

func TestRankingPrefersLowestNormalizedLoad(t *testing.T) {
	now := time.Now().UTC()
	busy := baseCandidate(1)
	busy.Capacity = 2
	busy.Reserved = 2
	busy.Assignments7d = 4

	idle := baseCandidate(2)
	idle.Capacity = 3
	idle.Reserved = 0
	idle.Assignments7d = 4

	winner, breakdown, ok := Rank([]Candidate{busy, idle})
	if !ok || winner.StaffID != 2 {
		t.Fatalf("want staff 2, got %+v", winner)
	}
	if breakdown["normalized_reserved_load"] != 0 {
		t.Fatalf("unexpected breakdown: %+v", breakdown)
	}

	// Identical scores resolve to the lowest staff id, deterministically.
	a := baseCandidate(9)
	b := baseCandidate(3)
	a.Heartbeat, b.Heartbeat = now, now
	winner, _, _ = Rank([]Candidate{a, b})
	if winner.StaffID != 3 {
		t.Fatalf("tie must resolve to the lowest staff id, got %d", winner.StaffID)
	}
}

func TestWorkloadAndRecentAssignmentsRaiseScore(t *testing.T) {
	low := baseCandidate(1)
	high := baseCandidate(2)
	high.WorkloadMinutes = 50
	high.Assignments7d = 3

	winner, _, _ := Rank([]Candidate{low, high})
	if winner.StaffID != 1 {
		t.Fatalf("workload and recent assignments must raise the score, got %d", winner.StaffID)
	}
}

func TestRunnerTransitions(t *testing.T) {
	if status, err := AllowedTransition("start", StatusAssigned); err != nil || status != StatusInProgress {
		t.Fatalf("start from ASSIGNED: %v %s", err, status)
	}
	if _, err := AllowedTransition("start", StatusInProgress); err == nil {
		t.Fatal("a second start must be refused")
	}
	if _, err := AllowedTransition("resolve", StatusAssigned); err == nil {
		t.Fatal("resolve before work starts must be refused")
	}
	if status, err := AllowedTransition("resolve", StatusInProgress); err != nil || status != StatusResolved {
		t.Fatalf("resolve from IN_PROGRESS: %v %s", err, status)
	}
	if status, err := AllowedTransition("hold", StatusInProgress); err != nil || status != StatusOnHold {
		t.Fatalf("hold: %v %s", err, status)
	}
	if status, err := AllowedTransition("resume", StatusOnHold); err != nil || status != StatusInProgress {
		t.Fatalf("resume: %v %s", err, status)
	}
	if _, err := AllowedTransition("teleport", StatusAssigned); err == nil {
		t.Fatal("unknown actions must be refused")
	}
}

func TestParentStatusReflectsEveryChild(t *testing.T) {
	if got := ParentStatus([]string{StatusResolved, StatusInProgress}); got != "IN_PROGRESS" {
		t.Fatalf("one resolved child must not complete the parent, got %s", got)
	}
	if got := ParentStatus([]string{StatusResolved, StatusResolved}); got != "COMPLETED" {
		t.Fatalf("all resolved children complete the parent, got %s", got)
	}
	if got := ParentStatus([]string{StatusOnHold, StatusAssigned}); got != "ON_HOLD" {
		t.Fatalf("want ON_HOLD, got %s", got)
	}
	if got := ParentStatus([]string{StatusResolved, StatusUnableToServe}); got != "CLOSED" {
		t.Fatalf("want CLOSED, got %s", got)
	}
	if got := ParentStatus(nil); got != "UNASSIGNED" {
		t.Fatalf("want UNASSIGNED, got %s", got)
	}
}
