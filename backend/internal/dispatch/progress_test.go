package dispatch

import (
	"testing"
	"time"
)

func TestRetryThrottle(t *testing.T) {
	now := time.Now().UTC()
	if !RetryAllowed(time.Time{}, now) {
		t.Fatal("a task that never attempted assignment may retry")
	}
	if RetryAllowed(now.Add(-5*time.Second), now) {
		t.Fatal("a retry inside the 30-second interval must be refused")
	}
	if !RetryAllowed(now.Add(-31*time.Second), now) {
		t.Fatal("a retry after the interval is allowed")
	}
	if got := RetryAfterSeconds(now.Add(-10*time.Second), now); got != 21 {
		t.Fatalf("want about 20 seconds remaining, got %d", got)
	}
	if got := RetryAfterSeconds(now.Add(-90*time.Second), now); got != 0 {
		t.Fatalf("want no remaining throttle, got %d", got)
	}
}

func TestGroupStatePartialMeansSomeFinished(t *testing.T) {
	if got := GroupState([]string{StatusResolved, StatusInProgress}); got != "PARTIAL" {
		t.Fatalf("one resolved child of two must be PARTIAL, got %s", got)
	}
	if got := GroupState([]string{StatusResolved, StatusResolved}); got != "COMPLETED" {
		t.Fatalf("want COMPLETED, got %s", got)
	}
	if got := GroupState([]string{StatusAssigned, StatusOnHold}); got != "OPEN" {
		t.Fatalf("want OPEN, got %s", got)
	}
	if got := GroupState(nil); got != "NO_TASKS" {
		t.Fatalf("want NO_TASKS, got %s", got)
	}
}

func TestManualAssignmentStillNeedsEligibility(t *testing.T) {
	// A manual choice must pass the same hard filters as automatic dispatch.
	candidate := baseCandidate(5)
	candidate.Duty = "OFF_DUTY"
	eligible, excluded := Evaluate([]Candidate{candidate}, testRequest())
	if len(eligible) != 0 || excluded[0].Reason != "OFF_DUTY" {
		t.Fatalf("a manual pick who is off duty must be refused: %+v", excluded)
	}
}
