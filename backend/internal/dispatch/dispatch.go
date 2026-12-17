// Package dispatch holds the deterministic assignment policy: hard eligibility, balanced ranking and
// parent-state aggregation. It is pure so the policy can be tested without a database.
package dispatch

import (
	"fmt"
	"sort"
	"time"
)

// PolicyVersion is recorded on every assignment row.
const PolicyVersion = "balanced-queues-v1"

// MaxHeartbeatAge mirrors the documented 0-120 second presence window.
const MaxHeartbeatAge = 120 * time.Second

// Candidate is one possible owner with the facts the policy needs.
type Candidate struct {
	StaffID         int
	Name            string
	TeamID          int
	TeamLabel       string
	Capacity        int
	Reserved        int
	InProgress      int
	WorkloadMinutes int
	Assignments7d   int
	Zones           []string
	Skills          map[string]time.Time // skill code -> validity end (zero time means open ended)
	SkillFrom       map[string]time.Time // skill code -> validity start
	Duty            string
	Heartbeat       time.Time
	Active          bool
}

// Request describes what must be assigned.
type Request struct {
	TeamID        int
	RequiredSkill string
	Zone          string
	Now           time.Time
}

// Exclusion explains why a candidate cannot take the work.
type Exclusion struct {
	StaffID int
	Reason  string
}

// Evaluate splits candidates into eligible owners and explicit exclusions.
func Evaluate(candidates []Candidate, request Request) ([]Candidate, []Exclusion) {
	var eligible []Candidate
	var excluded []Exclusion

	for _, candidate := range candidates {
		reason := firstExclusion(candidate, request)
		if reason != "" {
			excluded = append(excluded, Exclusion{StaffID: candidate.StaffID, Reason: reason})
			continue
		}
		eligible = append(eligible, candidate)
	}
	sort.Slice(eligible, func(i, j int) bool { return eligible[i].StaffID < eligible[j].StaffID })
	sort.Slice(excluded, func(i, j int) bool { return excluded[i].StaffID < excluded[j].StaffID })
	return eligible, excluded
}

func firstExclusion(candidate Candidate, request Request) string {
	switch {
	case !candidate.Active:
		return "PROFILE_INACTIVE"
	case candidate.TeamID != request.TeamID:
		return "WRONG_TEAM"
	case candidate.Capacity < 1:
		return "NO_CAPACITY"
	case candidate.InProgress >= candidate.Capacity:
		return "NO_USABLE_CAPACITY"
	}

	validUntil, hasSkill := candidate.Skills[request.RequiredSkill]
	validFrom := candidate.SkillFrom[request.RequiredSkill]
	if !hasSkill {
		return "MISSING_SKILL"
	}
	if !validFrom.IsZero() && validFrom.After(request.Now) {
		return "SKILL_NOT_YET_VALID"
	}
	if !validUntil.IsZero() && !validUntil.After(request.Now) {
		// Skill validity is exclusive: a skill ending exactly now is expired.
		return "SKILL_EXPIRED"
	}

	if len(candidate.Zones) > 0 && request.Zone != "" {
		if !contains(candidate.Zones, request.Zone) {
			return "OUTSIDE_ZONE"
		}
	}

	switch candidate.Duty {
	case "ON_DUTY":
	case "BREAK":
		return "ON_BREAK"
	default:
		return "OFF_DUTY"
	}

	age := request.Now.Sub(candidate.Heartbeat)
	if candidate.Heartbeat.IsZero() || age < 0 || age > MaxHeartbeatAge {
		return "STALE_PRESENCE"
	}
	return ""
}

// Rank picks the lowest-scoring eligible owner. Score is the documented normalized reserved load plus
// optional workload minutes and recent assignment count; ties resolve to the lowest staff id.
func Rank(eligible []Candidate) (Candidate, map[string]float64, bool) {
	if len(eligible) == 0 {
		return Candidate{}, nil, false
	}
	best := eligible[0]
	bestScore := score(best)
	for _, candidate := range eligible[1:] {
		current := score(candidate)
		if current.total < bestScore.total || (current.total == bestScore.total && candidate.StaffID < best.StaffID) {
			best = candidate
			bestScore = current
		}
	}
	return best, bestScore.breakdown(), true
}

type ranking struct {
	normalizedLoad float64
	workload       float64
	recent         float64
	total          float64
}

func score(candidate Candidate) ranking {
	capacity := candidate.Capacity
	if capacity < 1 {
		capacity = 1
	}
	normalized := float64(candidate.Reserved) / float64(capacity) * 100
	workload := float64(candidate.WorkloadMinutes) / 10
	recent := float64(candidate.Assignments7d) * 2
	return ranking{
		normalizedLoad: normalized,
		workload:       workload,
		recent:         recent,
		total:          normalized + workload + recent,
	}
}

func (r ranking) breakdown() map[string]float64 {
	return map[string]float64{
		"normalized_reserved_load": round(r.normalizedLoad),
		"workload_minutes_div10":   round(r.workload),
		"assignments_7d_x2":        round(r.recent),
		"total":                    round(r.total),
	}
}

func round(value float64) float64 {
	return float64(int64(value*1000+0.5)) / 1000
}

// AssignmentStatus values persisted on ticket_task_assignments.
const (
	StatusAssigned      = "ASSIGNED"
	StatusAcknowledged  = "ACKNOWLEDGED"
	StatusInProgress    = "IN_PROGRESS"
	StatusOnHold        = "ON_HOLD"
	StatusResolved      = "RESOLVED"
	StatusUnableToServe = "UNABLE_TO_SERVE"
	StatusStandDown     = "STAND_DOWN"
)

// AllowedTransition reports whether a runner action may move a task from one assignment status to another.
func AllowedTransition(action, current string) (string, error) {
	switch action {
	case "start":
		if current != StatusAssigned {
			return "", fmt.Errorf("start needs an ASSIGNED task, found %s", current)
		}
		return StatusInProgress, nil
	case "hold":
		if current != StatusInProgress && current != StatusAcknowledged && current != StatusAssigned {
			return "", fmt.Errorf("hold needs an open task, found %s", current)
		}
		return StatusOnHold, nil
	case "resume":
		if current != StatusOnHold {
			return "", fmt.Errorf("resume needs an ON_HOLD task, found %s", current)
		}
		return StatusInProgress, nil
	case "unable":
		if current == StatusResolved || current == StatusUnableToServe {
			return "", fmt.Errorf("unable needs an open task, found %s", current)
		}
		return StatusUnableToServe, nil
	case "resolve":
		if current != StatusInProgress && current != StatusOnHold && current != StatusAcknowledged {
			return "", fmt.Errorf("resolve needs work that started, found %s", current)
		}
		return StatusResolved, nil
	default:
		return "", fmt.Errorf("unknown runner action %q", action)
	}
}

// RetryInterval is the documented automatic-dispatch retry throttle.
const RetryInterval = 30 * time.Second

// RetryAllowed reports whether another automatic assignment attempt may run for a task whose last
// attempt is recorded in lastAttempt. A zero time means no attempt has been recorded yet.
func RetryAllowed(lastAttempt, now time.Time) bool {
	if lastAttempt.IsZero() {
		return true
	}
	return now.Sub(lastAttempt) >= RetryInterval
}

// RetryAfterSeconds is the remaining throttle for a waiting task, for display.
func RetryAfterSeconds(lastAttempt, now time.Time) int {
	if lastAttempt.IsZero() {
		return 0
	}
	remaining := RetryInterval - now.Sub(lastAttempt)
	if remaining <= 0 {
		return 0
	}
	return int(remaining.Seconds()) + 1
}

// GroupProgress describes compound progress across sibling service tasks.
type GroupProgress struct {
	Index     int    `json:"index"`
	Total     int    `json:"total"`
	Completed int    `json:"completed"`
	State     string `json:"state"`
}

// GroupState derives the honest aggregate state of a compound request:
// partial means some service tasks finished while others are still open.
func GroupState(childStatuses []string) string {
	if len(childStatuses) == 0 {
		return "NO_TASKS"
	}
	finished := 0
	for _, status := range childStatuses {
		if status == StatusResolved {
			finished++
		}
	}
	switch {
	case finished == len(childStatuses):
		return "COMPLETED"
	case finished > 0:
		return "PARTIAL"
	default:
		return "OPEN"
	}
}

// ParentStatus aggregates child assignment statuses into the parent ticket status the caller sees.
// One completed child never implies parent delivery.
func ParentStatus(childStatuses []string) string {
	if len(childStatuses) == 0 {
		return "UNASSIGNED"
	}
	counts := map[string]int{}
	for _, status := range childStatuses {
		counts[status]++
	}
	total := len(childStatuses)

	if counts[StatusResolved]+counts[StatusUnableToServe] == total {
		if counts[StatusResolved] == total {
			return "COMPLETED"
		}
		return "CLOSED"
	}
	if counts[StatusInProgress] > 0 {
		return "IN_PROGRESS"
	}
	if counts[StatusOnHold] > 0 {
		return "ON_HOLD"
	}
	if counts[StatusStandDown] == total {
		return "UNASSIGNED"
	}
	return "ASSIGNED"
}

func contains(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}
