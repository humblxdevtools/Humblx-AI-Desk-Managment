// Command seed builds the synthetic local demo dataset from fixtures/ (see fixtures/README.md).
// It is idempotent and scoped to the synthetic site: re-running updates the same rows instead of
// duplicating them. It never touches another database or the incumbent project.
package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/lib/pq"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"

	"localhost/deskfirework/internal/config"
)

type site struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Timezone string `json:"timezone"`
}

type baselineLocation struct {
	Code     string `json:"code"`
	Building string `json:"building"`
	Floor    int    `json:"floor"`
	Zone     string `json:"zone"`
}

type overlayLocation struct {
	Code                  string   `json:"code"`
	Parent                string   `json:"parent"`
	Kind                  string   `json:"kind"`
	Label                 string   `json:"label"`
	Aliases               []string `json:"aliases"`
	Zone                  string   `json:"zone"`
	Active                bool     `json:"active"`
	RequiresRoomSelection bool     `json:"requires_room_selection"`
}

type baselineTeam struct {
	Code     string   `json:"code"`
	Name     string   `json:"name"`
	Services []string `json:"services"`
	Zones    []string `json:"zones"`
}

type baselineService struct {
	Code           string   `json:"code"`
	Team           string   `json:"team"`
	Skill          string   `json:"skill"`
	RequiredFields []string `json:"required_fields"`
}

type baselineStaff struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Role             string   `json:"role"`
	Team             string   `json:"team"`
	Zones            []string `json:"zones"`
	Skills           []string `json:"skills"`
	Shift            string   `json:"shift"`
	Active           bool     `json:"active"`
	HeartbeatSeconds int      `json:"heartbeat_seconds"`
	Capacity         int      `json:"capacity"`
}

type deliveryItem struct {
	Code    string   `json:"code"`
	Label   string   `json:"label"`
	Service string   `json:"service"`
	Aliases []string `json:"aliases"`
}

type rosterOverride struct {
	StaffName string   `json:"staff_name"`
	AddSkills []string `json:"add_skills"`
}

type loginAlias struct {
	Role           string `json:"role"`
	Username       string `json:"username"`
	StaffReference string `json:"staff_reference"`
}

type recordingPolicy struct {
	State          string `json:"state"`
	CleanupEnabled bool   `json:"cleanup_enabled"`
}

type catalogWords struct {
	Services []struct {
		ServiceCode string   `json:"service_code"`
		DisplayName string   `json:"display_name"`
		Aliases     []string `json:"aliases"`
	} `json:"services"`
}

type fixtures struct {
	Site            site
	Locations       []baselineLocation
	Teams           []baselineTeam
	Services        []baselineService
	Staff           []baselineStaff
	OverlayLocs     []overlayLocation
	DeliveryItems   []deliveryItem
	CountUnits      []string
	Overrides       []rosterOverride
	Aliases         []loginAlias
	RecordingPolicy recordingPolicy
	IdleHours       int
	Words           catalogWords
}

// Derived display labels for services the vocabulary fixture does not name. Recorded in BUILD-LOG.md.
var derivedServiceLabels = map[string]string{
	"LINEN_DELIVERY":          "Linen delivery",
	"HK_ROOM_SUPPLY_DELIVERY": "Room supply delivery",
	"PORTER_EQUIPMENT":        "Equipment transport",
}

func main() {
	fixturesDir := flag.String("fixtures", "fixtures", "directory holding the synthetic fixture JSON files")
	credentialsOut := flag.String("credentials-out", filepath.Join(".local", "seed-credentials.json"), "ignored local file receiving generated login secrets")
	flag.Parse()

	cfg, err := config.Load()
	must(err)

	fx, err := loadFixtures(*fixturesDir)
	must(err)

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	must(err)
	defer db.Close()
	must(db.Ping())

	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	must(err)
	defer func() { _ = tx.Rollback() }()

	summary := map[string]int{}
	var (
		teamIDs    map[string]int
		serviceIDs map[string]string
		staffIDs   map[string]int
	)

	siteID, err := upsertSite(ctx, tx, fx.Site)
	must(err)
	summary["sites"] = 1

	summary["zones"], err = upsertZones(ctx, tx, fx)
	must(err)

	_, summary["locations"], err = upsertLocations(ctx, tx, siteID, fx)
	must(err)

	teamIDs, summary["teams"], err = upsertTeams(ctx, tx, siteID, fx)
	must(err)

	serviceIDs, summary["services"], err = upsertServices(ctx, tx, siteID, fx)
	must(err)

	summary["items"], err = upsertItems(ctx, tx, siteID, fx, serviceIDs)
	must(err)

	staffIDs, summary["staff"], err = upsertStaff(ctx, tx, siteID, fx, teamIDs)
	must(err)

	summary["profiles"], err = upsertProfiles(ctx, tx, siteID, fx, teamIDs, staffIDs)
	must(err)

	summary["skills"], err = upsertSkills(ctx, tx, siteID, fx, staffIDs)
	must(err)

	summary["routes"], err = upsertRoutes(ctx, tx, siteID, fx, teamIDs)
	must(err)

	summary["credentials"], err = upsertAccountsAndCredentials(ctx, tx, siteID, fx, staffIDs, *credentialsOut)
	must(err)

	must(upsertRecordingPolicy(ctx, tx, siteID, fx))
	must(upsertCallerSessionPolicy(ctx, tx, siteID, fx))
	summary["policies"] = 2

	summary["sla_policies"], err = upsertSLAPolicies(ctx, tx, siteID, fx)
	must(err)

	must(tx.Commit())

	log.Printf("seed complete for site %s (%s)", fx.Site.Code, fx.Site.Name)
	keys := make([]string, 0, len(summary))
	for k := range summary {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		log.Printf("  %-12s %d", k, summary[k])
	}
	log.Print("  note: GENERAL_DESK requires room selection (no column in this schema; evaluated at intake)")
}

func loadFixtures(dir string) (fixtures, error) {
	var fx fixtures
	read := func(name string, target any) error {
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		return json.Unmarshal(raw, target)
	}

	var base struct {
		Site      site               `json:"site"`
		Locations []baselineLocation `json:"locations"`
		Teams     []baselineTeam     `json:"teams"`
		Services  []baselineService  `json:"services"`
		Staff     []baselineStaff    `json:"staff"`
	}
	if err := read("assignment-baseline.json", &base); err != nil {
		return fx, err
	}
	fx.Site = base.Site
	fx.Locations = base.Locations
	fx.Teams = base.Teams
	fx.Services = base.Services
	fx.Staff = base.Staff

	var overlay struct {
		Site            site              `json:"site"`
		Locations       []overlayLocation `json:"locations"`
		DeliveryItems   []deliveryItem    `json:"delivery_items"`
		CountUnits      []string          `json:"default_count_units"`
		Overrides       []rosterOverride  `json:"runtime_roster_overrides"`
		Aliases         []loginAlias      `json:"fresh_login_aliases"`
		RecordingPolicy recordingPolicy   `json:"recording_policy"`
		IdleHours       int               `json:"synthetic_caller_idle_policy_hours"`
	}
	if err := read("seed-overlay.json", &overlay); err != nil {
		return fx, err
	}
	fx.OverlayLocs = overlay.Locations
	fx.DeliveryItems = overlay.DeliveryItems
	fx.CountUnits = overlay.CountUnits
	fx.Overrides = overlay.Overrides
	fx.Aliases = overlay.Aliases
	fx.RecordingPolicy = overlay.RecordingPolicy
	fx.IdleHours = overlay.IdleHours

	if err := read("catalog-request-words.json", &fx.Words); err != nil {
		return fx, err
	}
	return fx, nil
}

func upsertSite(ctx context.Context, tx *sql.Tx, s site) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx, `
		INSERT INTO hospital_sites (site_code, display_name, timezone)
		VALUES ($1, $2, $3)
		ON CONFLICT (site_code) DO UPDATE
		  SET display_name = EXCLUDED.display_name,
		      timezone = EXCLUDED.timezone,
		      active = TRUE,
		      updated_at = NOW()
		RETURNING id`, s.Code, s.Name, s.Timezone).Scan(&id)
	return id, err
}

func upsertZones(ctx context.Context, tx *sql.Tx, fx fixtures) (int, error) {
	type zoneRow struct {
		name     string
		building string
		floor    int
	}
	zones := map[string]zoneRow{}
	add := func(code, building string, floor int) {
		if code == "" {
			return
		}
		row, ok := zones[code]
		if !ok || (row.building == "" && building != "") || (row.floor == 0 && floor != 0) {
			if row.name == "" {
				row.name = code
			}
			if building != "" {
				row.building = building
			}
			if floor != 0 || row.floor == 0 {
				row.floor = floor
			}
			zones[code] = row
		}
	}
	for _, l := range fx.Locations {
		add(l.Zone, l.Building, l.Floor)
	}
	for _, l := range fx.OverlayLocs {
		add(l.Zone, "", 0)
	}

	count := 0
	for _, code := range sortedKeys(zones) {
		row := zones[code]
		if row.building == "" {
			row.building = "Synthetic Demo"
		}
		if row.floor == 0 {
			row.floor = 1
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO hospital_zones (name, building, floor)
			VALUES ($1, $2, $3)
			ON CONFLICT (name) DO UPDATE SET building = EXCLUDED.building, floor = EXCLUDED.floor, is_active = TRUE`,
			row.name, row.building, row.floor); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func upsertLocations(ctx context.Context, tx *sql.Tx, siteID string, fx fixtures) (map[string]string, int, error) {
	ids := map[string]string{}
	count := 0

	upsert := func(code, parentCode, kind, display string, aliases []string, zone string) error {
		var parent any
		if parentCode != "" {
			pid, ok := ids[parentCode]
			if !ok {
				return fmt.Errorf("location %s references unknown parent %s", code, parentCode)
			}
			parent = pid
		}
		var id string
		aliasesArray := textArray(aliases)
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO hospital_locations (site_id, parent_id, location_code, kind, display_name, aliases, assignment_zone_code)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (site_id, location_code) DO UPDATE
			  SET parent_id = EXCLUDED.parent_id,
			      kind = EXCLUDED.kind,
			      display_name = EXCLUDED.display_name,
			      aliases = EXCLUDED.aliases,
			      assignment_zone_code = EXCLUDED.assignment_zone_code,
			      active = TRUE,
			      version = hospital_locations.version + 1,
			      updated_at = NOW()
			RETURNING id`, siteID, parent, code, kind, display, aliasesArray, zone).Scan(&id); err != nil {
			return err
		}
		ids[code] = id
		count++
		return nil
	}

	for _, l := range fx.Locations {
		if err := upsert(l.Code, "", "FLOOR", fmt.Sprintf("%s · floor %d", l.Building, l.Floor), nil, l.Zone); err != nil {
			return ids, count, err
		}
	}
	for _, l := range fx.OverlayLocs {
		kind := l.Kind
		if kind == "" {
			kind = "ROOM"
		}
		active := l.Active
		if !active {
			// Fixtures mark demo locations active; a false value means "leave disabled".
			continue
		}
		if err := upsert(l.Code, l.Parent, kind, l.Label, l.Aliases, l.Zone); err != nil {
			return ids, count, err
		}
	}
	return ids, count, nil
}

func upsertTeams(ctx context.Context, tx *sql.Tx, siteID string, fx fixtures) (map[string]int, int, error) {
	ids := map[string]int{}
	count := 0
	for _, t := range fx.Teams {
		zone := ""
		if len(t.Zones) > 0 {
			zone = t.Zones[0]
		}
		department := strings.TrimSuffix(strings.TrimPrefix(t.Name, "Synthetic "), " Team")

		var teamID int
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO teams (name, department, zone, member_count, is_active)
			VALUES ($1, $2, $3, 0, TRUE)
			ON CONFLICT (name) DO UPDATE SET department = EXCLUDED.department, zone = EXCLUDED.zone, is_active = TRUE
			RETURNING id`, t.Name, department, zone).Scan(&teamID); err != nil {
			return ids, count, err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO hospital_site_teams (site_id, team_id, display_name, department, zone)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (site_id, team_id) DO UPDATE
			  SET display_name = EXCLUDED.display_name,
			      department = EXCLUDED.department,
			      zone = EXCLUDED.zone,
			      active = TRUE,
			      version = hospital_site_teams.version + 1,
			      updated_at = NOW()`, siteID, teamID, t.Name, department, zone); err != nil {
			return ids, count, err
		}
		ids[t.Code] = teamID
		count++
	}
	return ids, count, nil
}

func upsertServices(ctx context.Context, tx *sql.Tx, siteID string, fx fixtures) (map[string]string, int, error) {
	words := map[string]struct {
		display string
		aliases []string
	}{}
	for _, w := range fx.Words.Services {
		words[w.ServiceCode] = struct {
			display string
			aliases []string
		}{w.DisplayName, w.Aliases}
	}

	ids := map[string]string{}
	count := 0
	for _, s := range fx.Services {
		display := derivedServiceLabels[s.Code]
		var aliases []string
		if w, ok := words[s.Code]; ok {
			display = w.display
			aliases = w.aliases
		}
		if display == "" {
			display = strings.ReplaceAll(s.Code, "_", " ")
		}
		requiredFields, err := json.Marshal(s.RequiredFields)
		if err != nil {
			return ids, count, err
		}
		destinationRequired := false
		for _, f := range s.RequiredFields {
			if f == "destination" {
				destinationRequired = true
			}
		}
		humanReview := false
		for _, f := range s.RequiredFields {
			if f == "human_review" || f == "hazard_review" {
				humanReview = true
			}
		}
		aliasesArray := textArray(aliases)

		var id string
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO service_catalog (site_id, service_code, display_name, aliases, destination_required, human_review_required, required_fields, team_code)
			VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8)
			ON CONFLICT (site_id, service_code) DO UPDATE
			  SET display_name = EXCLUDED.display_name,
			      aliases = EXCLUDED.aliases,
			      destination_required = EXCLUDED.destination_required,
			      human_review_required = EXCLUDED.human_review_required,
			      required_fields = EXCLUDED.required_fields,
			      team_code = EXCLUDED.team_code,
			      active = TRUE,
			      version = service_catalog.version + 1,
			      updated_at = NOW()
			RETURNING id`, siteID, s.Code, display, aliasesArray, destinationRequired, humanReview, string(requiredFields), s.Team).Scan(&id); err != nil {
			return ids, count, err
		}
		ids[s.Code] = id
		count++
	}
	return ids, count, nil
}

// demoAliasSupplement carries the small alias additions the documented synthetic walk-through needs but
// the declarative fixtures do not list (fixtures/README.md "Paani chahiye" -> two drinking water bottles).
// Items and services stay catalog-owned: this only extends the alias list of an existing item.
var demoAliasSupplement = map[string][]string{
	"WATER_BOTTLE": {"paani", "pani", "पानी", "water"},
}

func upsertItems(ctx context.Context, tx *sql.Tx, siteID string, fx fixtures, serviceIDs map[string]string) (int, error) {
	count := 0
	for _, it := range fx.DeliveryItems {
		serviceID, ok := serviceIDs[it.Service]
		if !ok {
			return count, fmt.Errorf("item %s references unknown service %s", it.Code, it.Service)
		}
		aliases := append([]string(nil), it.Aliases...)
		if extra, ok := demoAliasSupplement[it.Code]; ok {
			aliases = append(aliases, extra...)
		}
		aliasesArray := textArray(aliases)
		units := textArray(fx.CountUnits)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO service_items (site_id, service_id, item_code, display_name, aliases, allowed_units)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (service_id, item_code) DO UPDATE
			  SET display_name = EXCLUDED.display_name,
			      aliases = EXCLUDED.aliases,
			      allowed_units = EXCLUDED.allowed_units,
			      active = TRUE,
			      version = service_items.version + 1,
			      updated_at = NOW()`, siteID, serviceID, it.Code, it.Label, aliasesArray, units); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func upsertStaff(ctx context.Context, tx *sql.Tx, siteID string, fx fixtures, teamIDs map[string]int) (map[string]int, int, error) {
	ids := map[string]int{}
	count := 0
	sequence := 0
	for _, st := range fx.Staff {
		sequence++
		zone := ""
		if len(st.Zones) > 0 {
			zone = st.Zones[0]
		}
		shift := st.Shift
		if shift == "" {
			shift = "ON_DUTY"
		}

		var id int
		err := tx.QueryRowContext(ctx, `SELECT id FROM staff WHERE name = $1`, st.Name).Scan(&id)
		switch {
		case err == sql.ErrNoRows:
			// Fixtures carry no phone numbers; this explicit synthetic placeholder keeps the column
			// NOT NULL without implying a real contact.
			phone := fmt.Sprintf("+910000%06d", sequence)
			if err := tx.QueryRowContext(ctx, `
				INSERT INTO staff (name, role, department, phone_number, zone, shift_status, is_active)
				VALUES ($1, $2, $3, $4, $5, $6, $7)
				RETURNING id`, st.Name, st.Role, teamLabel(fx, st.Team), phone, zone, shift, st.Active).Scan(&id); err != nil {
				return ids, count, err
			}
		case err != nil:
			return ids, count, err
		default:
			if _, err := tx.ExecContext(ctx, `
				UPDATE staff SET role = $2, department = $3, zone = $4, shift_status = $5, is_active = $6, updated_at = NOW()
				WHERE id = $1`, id, st.Role, teamLabel(fx, st.Team), zone, shift, st.Active); err != nil {
				return ids, count, err
			}
		}
		ids[st.ID] = id
		count++
	}

	// Desk roles are absent from the roster fixture; create named synthetic desk identities so the
	// approved login aliases resolve. Recorded in BUILD-LOG.md.
	desk := []struct {
		name string
		role string
	}{
		{"Synthetic Admin", "ADMIN"},
		{"Synthetic Operator", "OPERATOR"},
		{"Synthetic Supervisor", "SUPERVISOR"},
	}
	for _, d := range desk {
		var id int
		err := tx.QueryRowContext(ctx, `SELECT id FROM staff WHERE name = $1`, d.name).Scan(&id)
		if err == sql.ErrNoRows {
			sequence++
			phone := fmt.Sprintf("+910000%06d", sequence)
			if err := tx.QueryRowContext(ctx, `
				INSERT INTO staff (name, role, department, phone_number, shift_status, is_active)
				VALUES ($1, $2, 'Synthetic Desk', $3, 'ON_DUTY', TRUE)
				RETURNING id`, d.name, d.role, phone).Scan(&id); err != nil {
				return ids, count, err
			}
			ids[d.name] = id
			count++
			continue
		}
		if err != nil {
			return ids, count, err
		}
		ids[d.name] = id
	}

	// Runner profiles need a team; profile rows are written by upsertProfiles.
	return ids, count, nil
}

func upsertProfiles(ctx context.Context, tx *sql.Tx, siteID string, fx fixtures, teamIDs map[string]int, staffIDs map[string]int) (int, error) {
	count := 0
	for _, st := range fx.Staff {
		staffID, ok := staffIDs[st.ID]
		if !ok {
			return count, fmt.Errorf("staff %s was not seeded", st.ID)
		}
		teamID, ok := teamIDs[st.Team]
		if !ok {
			return count, fmt.Errorf("staff %s references unknown team %s", st.ID, st.Team)
		}
		zones := textArray(st.Zones)
		capacity := st.Capacity
		if capacity < 1 {
			capacity = 1
		}
		shift := st.Shift
		if shift == "" {
			shift = "ON_DUTY"
		}
		heartbeat := time.Now().UTC().Add(-time.Duration(st.HeartbeatSeconds) * time.Second)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO staff_assignment_profiles (site_id, staff_id, team_id, allowed_zones, capacity, heartbeat_at, active, shift_status)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (site_id, staff_id) DO UPDATE
			  SET team_id = EXCLUDED.team_id,
			      allowed_zones = EXCLUDED.allowed_zones,
			      capacity = EXCLUDED.capacity,
			      heartbeat_at = EXCLUDED.heartbeat_at,
			      active = EXCLUDED.active,
			      shift_status = EXCLUDED.shift_status,
			      version = staff_assignment_profiles.version + 1,
			      updated_at = NOW()`, siteID, staffID, teamID, zones, capacity, heartbeat, st.Active, shift); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func upsertSkills(ctx context.Context, tx *sql.Tx, siteID string, fx fixtures, staffIDs map[string]int) (int, error) {
	count := 0
	write := func(staffName, staffRef, skill string) error {
		staffID, ok := staffIDs[staffRef]
		if !ok {
			var id int
			if err := tx.QueryRowContext(ctx, `SELECT id FROM staff WHERE name = $1`, staffName).Scan(&id); err != nil {
				return fmt.Errorf("skill %s: unknown staff %s: %w", skill, staffName, err)
			}
			staffID = id
			staffIDs[staffRef] = id
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO staff_skill_records (site_id, staff_id, skill_code, evidence_reference)
			VALUES ($1, $2, $3, 'fixtures/assignment-baseline.json')
			ON CONFLICT (site_id, staff_id, skill_code) DO UPDATE
			  SET active = TRUE,
			      valid_from = NOW(),
			      version = staff_skill_records.version + 1`, siteID, staffID, skill); err != nil {
			return err
		}
		count++
		return nil
	}

	for _, st := range fx.Staff {
		for _, skill := range st.Skills {
			if err := write(st.Name, st.ID, skill); err != nil {
				return count, err
			}
		}
	}
	for _, ov := range fx.Overrides {
		for _, skill := range ov.AddSkills {
			if err := write(ov.StaffName, ov.StaffName, skill); err != nil {
				return count, err
			}
		}
	}
	return count, nil
}

func upsertRoutes(ctx context.Context, tx *sql.Tx, siteID string, fx fixtures, teamIDs map[string]int) (int, error) {
	count := 0
	for _, s := range fx.Services {
		teamID, ok := teamIDs[s.Team]
		if !ok {
			return count, fmt.Errorf("service %s references unknown team %s", s.Code, s.Team)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO assignment_service_routes (site_id, service_code, team_id, required_skill)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (site_id, service_code) DO UPDATE
			  SET team_id = EXCLUDED.team_id,
			      required_skill = EXCLUDED.required_skill,
			      active = TRUE,
			      version = assignment_service_routes.version + 1`, siteID, s.Code, teamID, s.Skill); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

// upsertAccountsAndCredentials provisions every synthetic identity with a locally generated secret and
// writes them only to the ignored local credential file. The approved aliases from the overlay keep
// their published usernames; other identities get a deterministic synthetic one so the demo chooser can
// enter any assigned runner.
func upsertAccountsAndCredentials(ctx context.Context, tx *sql.Tx, siteID string, fx fixtures, staffIDs map[string]int, credentialsOut string) (int, error) {
	type row struct {
		Role     string `json:"role"`
		StaffID  int    `json:"staff_id"`
		Name     string `json:"name"`
		Username string `json:"username"`
		Password string `json:"password"`
		Approved bool   `json:"approved_alias"`
	}
	var accounts []row

	staffRows, err := tx.QueryContext(ctx, `
		SELECT id, name, role::text FROM staff WHERE is_active ORDER BY id`)
	if err != nil {
		return 0, err
	}
	defer staffRows.Close()
	type identity struct {
		id   int
		name string
		role string
	}
	var identities []identity
	for staffRows.Next() {
		var entry identity
		if err := staffRows.Scan(&entry.id, &entry.name, &entry.role); err != nil {
			return 0, err
		}
		identities = append(identities, entry)
	}
	if err := staffRows.Err(); err != nil {
		return 0, err
	}

	count := 0
	for _, entry := range identities {
		username := syntheticUsername(entry.name)
		isApproved := false
		for _, alias := range fx.Aliases {
			if alias.StaffReference != "" {
				if staffID, ok := staffIDs[alias.StaffReference]; ok && staffID == entry.id {
					username = alias.Username
					isApproved = true
				}
				continue
			}
			// Desk aliases name a role rather than a staff id: match the named synthetic identity.
			if alias.Role == entry.role && entry.name == "Synthetic "+titleCase(alias.Role) {
				username = alias.Username
				isApproved = true
			}
		}

		password, err := randomSecret()
		if err != nil {
			return count, err
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return count, err
		}

		var accountID string
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO staff_accounts (site_id, staff_id, identity_provider, subject)
			VALUES ($1, $2, 'LOCAL', $3)
			ON CONFLICT (identity_provider, subject) DO UPDATE SET site_id = EXCLUDED.site_id, staff_id = EXCLUDED.staff_id, active = TRUE
			RETURNING id`, siteID, entry.id, username).Scan(&accountID); err != nil {
			return count, err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO local_staff_credentials (staff_account_id, login_name, password_hash)
			VALUES ($1, $2, $3)
			ON CONFLICT (staff_account_id) DO UPDATE
			  SET login_name = EXCLUDED.login_name,
			      password_hash = EXCLUDED.password_hash,
			      updated_at = NOW()`, accountID, username, string(hash)); err != nil {
			return count, err
		}

		accounts = append(accounts, row{
			Role:     entry.role,
			StaffID:  entry.id,
			Name:     entry.name,
			Username: username,
			Password: password,
			Approved: isApproved,
		})
		count++
	}
	if count > 0 {
		if err := os.MkdirAll(filepath.Dir(credentialsOut), 0o700); err != nil {
			return count, err
		}
		payload, err := json.MarshalIndent(map[string]any{
			"notice":       "Locally generated synthetic demo credentials. Ignored by Git. Not hospital accounts.",
			"site":         fx.Site.Code,
			"generated_at": time.Now().UTC().Format(time.RFC3339),
			"accounts":     accounts,
		}, "", "  ")
		if err != nil {
			return count, err
		}
		if err := os.WriteFile(credentialsOut, payload, 0o600); err != nil {
			return count, err
		}
	}
	return count, nil
}

// syntheticUsername derives a stable synthetic login from a fixture display name.
func syntheticUsername(name string) string {
	var builder strings.Builder
	lastDot := false
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			builder.WriteRune(r)
			lastDot = false
		default:
			if !lastDot {
				builder.WriteRune('.')
				lastDot = true
			}
		}
	}
	slug := strings.Trim(builder.String(), ".")
	if slug == "" {
		slug = "synthetic.identity"
	}
	return slug + "@deskfirework.test"
}

func titleCase(value string) string {
	if value == "" {
		return value
	}
	return strings.ToUpper(value[:1]) + strings.ToLower(value[1:])
}

func upsertRecordingPolicy(ctx context.Context, tx *sql.Tx, siteID string, fx fixtures) error {
	mode := fx.RecordingPolicy.State
	if mode == "" {
		mode = "UNCONFIGURED"
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO hospital_recording_policies (site_id, version, policy_mode, cleanup_enabled)
		VALUES ($1, 1, $2, $3)
		ON CONFLICT (site_id) DO UPDATE
		  SET version = hospital_recording_policies.version + 1,
		      policy_mode = EXCLUDED.policy_mode,
		      cleanup_enabled = EXCLUDED.cleanup_enabled,
		      updated_at = NOW()`, siteID, mode, fx.RecordingPolicy.CleanupEnabled)
	return err
}

func upsertCallerSessionPolicy(ctx context.Context, tx *sql.Tx, siteID string, fx fixtures) error {
	hours := fx.IdleHours
	if hours <= 0 {
		hours = 24
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO hospital_caller_session_policies (site_id, idle_timeout_hours, version)
		VALUES ($1, $2, 1)
		ON CONFLICT (site_id) DO UPDATE
		  SET idle_timeout_hours = EXCLUDED.idle_timeout_hours,
		      version = hospital_caller_session_policies.version + 1,
		      updated_at = NOW()`, siteID, hours)
	return err
}

// upsertSLAPolicies installs one synthetic clock per catalog service and urgency. They are demo_only rows on
// purpose: the desk's own approved response and resolution thresholds remain an owner input, and every screen
// that shows a due or overdue count says the clocks are synthetic.
func upsertSLAPolicies(ctx context.Context, tx *sql.Tx, siteID string, fx fixtures) (int, error) {
	installed := 0
	for _, service := range fx.Services {
		for _, urgency := range []string{"ROUTINE", "URGENT", "POSSIBLE_HAZARD"} {
			response := 120
			resolution := 1440
			switch urgency {
			case "URGENT":
				response, resolution = 15, 240
			case "POSSIBLE_HAZARD":
				response, resolution = 10, 120
			}
			result, err := tx.ExecContext(ctx, `
				INSERT INTO ticket_sla_policies (site_id, service_code, urgency, policy_version, response_minutes,
					resolution_minutes, escalation_role, demo_only, active)
				VALUES ($1, $2, $3, 1, $4, $5, '', TRUE, TRUE)
				ON CONFLICT DO NOTHING`, siteID, service.Code, urgency, response, resolution)
			if err != nil {
				return installed, err
			}
			if affected, err := result.RowsAffected(); err == nil && affected > 0 {
				installed++
			}
		}
	}
	return installed, nil
}

func teamLabel(fx fixtures, teamCode string) string {
	for _, t := range fx.Teams {
		if t.Code == teamCode {
			return strings.TrimSuffix(strings.TrimPrefix(t.Name, "Synthetic "), " Team")
		}
	}
	return ""
}

// textArray keeps an empty fixture list as an empty PostgreSQL array instead of NULL.
func textArray(values []string) pq.StringArray {
	if values == nil {
		return pq.StringArray{}
	}
	return pq.StringArray(values)
}

func randomSecret() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "dfw-" + base64.RawURLEncoding.EncodeToString(buf), nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func must(err error) {
	if err != nil {
		log.Fatalf("seed: %v", err)
	}
}
