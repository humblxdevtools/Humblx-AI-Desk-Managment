package store

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
)

// CallerPresentation holds the approved static caller copy: English source strings are the keys, and each
// locale maps them to reviewed wording. The rebuild preserves the keys and placeholders; it never invents a
// translation and never translates canonical values (counts, room codes, references).
type CallerPresentation struct {
	Source   string   `json:"source"`
	Locales  []string `json:"locales"`
	Notice   string   `json:"notice"`
	Native   string   `json:"native_review"`
	filename string
	entries  map[string]map[string]string
	once     sync.Once
	loadErr  error
}

// callerCopyFile is the reference corpus path; it is declarative data, so the service reads it as shipped.
func (s *Store) callerCopyPath() string {
	if strings.TrimSpace(s.callerCopyFile) != "" {
		return s.callerCopyFile
	}
	return "fixtures/caller-copy-reference.json"
}

func (s *Store) presentation() (*CallerPresentation, error) {
	s.presentationOnce.Do(func() {
		file, err := os.ReadFile(s.callerCopyPath())
		if err != nil {
			s.presentationErr = fmt.Errorf("the caller copy corpus is unavailable: %w", err)
			return
		}
		var payload struct {
			Classification string                       `json:"classification"`
			NativeReview   string                       `json:"native_review"`
			Dictionaries   map[string]map[string]string `json:"dictionaries"`
		}
		if err := json.Unmarshal(file, &payload); err != nil {
			s.presentationErr = fmt.Errorf("the caller copy corpus is unreadable: %w", err)
			return
		}
		locales := make([]string, 0, len(payload.Dictionaries))
		for locale := range payload.Dictionaries {
			locales = append(locales, locale)
		}
		sort.Strings(locales)
		s.presentationData = &CallerPresentation{
			Source:   "en",
			Locales:  locales,
			Notice:   "Static approved caller copy. English remains the source and native-speaker review is still pending.",
			Native:   payload.NativeReview,
			filename: s.callerCopyPath(),
			entries:  payload.Dictionaries,
		}
	})
	if s.presentationErr != nil {
		return nil, s.presentationErr
	}
	return s.presentationData, nil
}

// PresentationLocales lists the non-English choices the approved corpus covers.
func (s *Store) PresentationLocales() ([]string, string, error) {
	data, err := s.presentation()
	if err != nil {
		return nil, "", err
	}
	return data.Locales, data.Notice, nil
}

// PresentationDictionary returns one locale's copy, with the English source keys and the placeholder rules.
func (s *Store) PresentationDictionary(locale string) (map[string]string, string, error) {
	data, err := s.presentation()
	if err != nil {
		return nil, "", err
	}
	needle := strings.TrimSpace(locale)
	for _, candidate := range data.Locales {
		if strings.EqualFold(candidate, needle) {
			return data.entries[candidate], data.Notice, nil
		}
	}
	return nil, data.Notice, fmt.Errorf("%w: %q is not one of the %d approved choices", ErrNotFound, locale, len(data.Locales))
}

// CallerSessionPolicyView mirrors hospital_caller_session_policies.
type CallerSessionPolicyView struct {
	IdleTimeoutHours int    `json:"idle_timeout_hours"`
	Version          int    `json:"version"`
	UpdatedAt        string `json:"updated_at"`
}

// CallerSessionPolicy reads the site's inactivity policy that governs caller sessions.
func (s *Store) CallerSessionPolicy(ctx context.Context, siteID string) (CallerSessionPolicyView, error) {
	var (
		view      CallerSessionPolicyView
		updatedAt string
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT idle_timeout_hours, version, updated_at::text
		FROM hospital_caller_session_policies WHERE site_id = $1`, siteID).
		Scan(&view.IdleTimeoutHours, &view.Version, &updatedAt)
	if err != nil {
		return CallerSessionPolicyView{IdleTimeoutHours: 24, Version: 0}, nil
	}
	view.UpdatedAt = updatedAt
	return view, nil
}

// UpdateCallerSessionPolicy writes a new policy version; the bounds mirror the database CHECK.
func (s *Store) UpdateCallerSessionPolicy(ctx context.Context, siteID string, actorStaffID, hours, expectedVersion int) (CallerSessionPolicyView, error) {
	if hours < 1 || hours > 720 {
		return CallerSessionPolicyView{}, fmt.Errorf("idle_timeout_hours must be 1-720")
	}
	current, err := s.CallerSessionPolicy(ctx, siteID)
	if err != nil {
		return CallerSessionPolicyView{}, err
	}
	if expectedVersion != 0 && current.Version != expectedVersion {
		return CallerSessionPolicyView{}, fmt.Errorf("%w: the caller session policy is at version %d, not %d", ErrConflict, current.Version, expectedVersion)
	}
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO hospital_caller_session_policies (site_id, idle_timeout_hours, version, updated_by)
		VALUES ($1, $2, 1, $3)
		ON CONFLICT (site_id) DO UPDATE SET
			idle_timeout_hours = EXCLUDED.idle_timeout_hours,
			version = hospital_caller_session_policies.version + 1,
			updated_by = EXCLUDED.updated_by,
			updated_at = NOW()`, siteID, hours, actorStaffID); err != nil {
		return CallerSessionPolicyView{}, err
	}
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO caller_session_policy_events (site_id, version, idle_timeout_hours, actor_staff_id)
		VALUES ($1, $2, $3, $4)`, siteID, current.Version+1, hours, actorStaffID); err != nil {
		return CallerSessionPolicyView{}, err
	}
	return s.CallerSessionPolicy(ctx, siteID)
}

// SLAPolicyView mirrors ticket_sla_policies.
type SLAPolicyView struct {
	PolicyID          string `json:"policy_id,omitempty"`
	ServiceCode       string `json:"service_code"`
	Urgency           string `json:"urgency"`
	PolicyVersion     int    `json:"policy_version"`
	ResponseMinutes   int    `json:"response_minutes"`
	ResolutionMinutes int    `json:"resolution_minutes"`
	EscalationRole    string `json:"escalation_role"`
	DemoOnly          bool   `json:"demo_only"`
	Active            bool   `json:"active"`
	PauseOnHold       bool   `json:"pause_resolution_when_all_work_on_hold"`
	CreatedAt         string `json:"created_at,omitempty"`
}

// SLAPolicies lists the site's versioned SLA policy set.
func (s *Store) SLAPolicies(ctx context.Context, siteID string) ([]SLAPolicyView, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, service_code, urgency, policy_version, response_minutes, resolution_minutes,
		       escalation_role, demo_only, active, pause_resolution_when_all_work_on_hold, created_at::text
		FROM ticket_sla_policies WHERE site_id = $1
		ORDER BY service_code, urgency, policy_version DESC`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SLAPolicyView
	for rows.Next() {
		var policy SLAPolicyView
		if err := rows.Scan(&policy.PolicyID, &policy.ServiceCode, &policy.Urgency, &policy.PolicyVersion,
			&policy.ResponseMinutes, &policy.ResolutionMinutes, &policy.EscalationRole, &policy.DemoOnly,
			&policy.Active, &policy.PauseOnHold, &policy.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, policy)
	}
	return out, rows.Err()
}

// CreateSLAPolicy adds a new version for one service/urgency and deactivates the previous one, so a site
// keeps at most one active version per covered rule (the dictionary's unique index enforces it too).
func (s *Store) CreateSLAPolicy(ctx context.Context, siteID string, actorStaffID int, policy SLAPolicyView) (SLAPolicyView, error) {
	policy.ServiceCode = strings.TrimSpace(policy.ServiceCode)
	policy.Urgency = strings.ToUpper(strings.TrimSpace(policy.Urgency))
	if policy.ServiceCode == "" {
		return SLAPolicyView{}, fmt.Errorf("a service code is required")
	}
	switch policy.Urgency {
	case "ROUTINE", "URGENT", "POSSIBLE_HAZARD":
	default:
		return SLAPolicyView{}, fmt.Errorf("urgency must be ROUTINE, URGENT or POSSIBLE_HAZARD")
	}
	if policy.ResponseMinutes < 1 || policy.ResponseMinutes > 10080 {
		return SLAPolicyView{}, fmt.Errorf("response_minutes must be 1-10080")
	}
	if policy.ResolutionMinutes < 1 || policy.ResolutionMinutes > 100800 {
		return SLAPolicyView{}, fmt.Errorf("resolution_minutes must be 1-100800")
	}
	if policy.ResolutionMinutes < policy.ResponseMinutes {
		return SLAPolicyView{}, fmt.Errorf("resolution_minutes cannot be shorter than response_minutes")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return SLAPolicyView{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var nextVersion int
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(max(policy_version), 0) + 1 FROM ticket_sla_policies
		WHERE site_id = $1 AND service_code = $2 AND urgency = $3`, siteID, policy.ServiceCode, policy.Urgency).
		Scan(&nextVersion); err != nil {
		return SLAPolicyView{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE ticket_sla_policies SET active = FALSE
		WHERE site_id = $1 AND service_code = $2 AND urgency = $3 AND active`, siteID, policy.ServiceCode, policy.Urgency); err != nil {
		return SLAPolicyView{}, err
	}
	var id string
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO ticket_sla_policies (site_id, service_code, urgency, policy_version, response_minutes,
			resolution_minutes, escalation_role, demo_only, active, pause_resolution_when_all_work_on_hold)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, TRUE, $9)
		RETURNING id`,
		siteID, policy.ServiceCode, policy.Urgency, nextVersion, policy.ResponseMinutes, policy.ResolutionMinutes,
		policy.EscalationRole, policy.DemoOnly, policy.PauseOnHold).Scan(&id); err != nil {
		return SLAPolicyView{}, err
	}
	payload, _ := json.Marshal(map[string]any{
		"service_code": policy.ServiceCode, "urgency": policy.Urgency, "version": nextVersion,
		"response_minutes": policy.ResponseMinutes, "resolution_minutes": policy.ResolutionMinutes,
	})
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO voice_media_audit (site_id, actor_staff_id, object_type, object_id, action, reason, payload)
		VALUES ($1, $2, 'SLA_POLICY', $3, 'POLICY_VERSION_CREATED', 'synthetic demo policy', $4::jsonb)`,
		siteID, actorStaffID, id, string(payload)); err != nil {
		return SLAPolicyView{}, err
	}
	if err := tx.Commit(); err != nil {
		return SLAPolicyView{}, err
	}
	policy.PolicyID = id
	policy.PolicyVersion = nextVersion
	policy.Active = true
	return policy, nil
}
