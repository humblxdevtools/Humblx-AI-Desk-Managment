package intake

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"localhost/deskfirework/internal/domain"
)

// UncertaintiesForService records the review-worthy uncertainties the rules can prove from the text.
func UncertaintiesForService(normalized string, svc domain.CatalogService) []domain.Uncertainty {
	var out []domain.Uncertainty
	if svc.ServiceCode == "HK_SPILL_BIO" {
		out = append(out, domain.Uncertainty{Field: "hazard_review", Reason: "biohazard service always needs human review"})
	}
	for _, word := range []string{"leak", "leaking", "sewage", "overflowing"} {
		if strings.Contains(normalized, word) && svc.ServiceCode == "HK_SPILL_NON_HAZARDOUS" {
			out = append(out, domain.Uncertainty{Field: "spill_type", Reason: "an active leak may also need plumbing"})
			break
		}
	}
	return out
}

// Answer supplies a caller or operator correction for one required field.
type Answer struct {
	Field      string
	TaskKey    string
	Text       string
	Quantity   *float64
	LocationID string
	Path       string
}

// ApplyAnswer folds an answer into the draft revision and re-evaluates readiness.
// The original transcript and every earlier turn stay untouched.
func ApplyAnswer(draft *domain.Draft, answer Answer, catalog domain.Catalog, actor string) error {
	draft.Revision++

	task := draftTask(draft, answer.TaskKey)
	if task == nil && len(draft.Tasks) == 1 {
		task = &draft.Tasks[0]
	}

	switch answer.Field {
	case "location":
		deliveryOnly := draft.ReceptionMode
		location, err := ResolveLocation(answer.Text, draft.Location, catalog, deliveryOnly)
		if err != nil {
			draft.Revision--
			return err
		}
		location.Source = domain.FactUserConfirmed
		if draft.Location == nil {
			draft.Location = location
		} else {
			*draft.Location = *location
		}
	case "quantity":
		if task == nil {
			draft.Revision--
			return fmt.Errorf("quantity answer needs a task")
		}
		quantity := answer.Quantity
		if quantity == nil {
			parsed, ok := ParseQuantityText(answer.Text)
			if !ok {
				draft.Revision--
				return fmt.Errorf("answer does not contain a supported count")
			}
			quantity = &parsed
		}
		index, ok := itemIndexForPath(task, answer.Path)
		if !ok {
			if len(task.Items) == 1 {
				index = 0
			} else {
				draft.Revision--
				return fmt.Errorf("quantity answer needs the item path")
			}
		}
		value := *quantity
		task.Items[index].Quantity = &value
		task.Items[index].Source = domain.FactUserConfirmed
		task.Uncertainties = removeUncertainty(task.Uncertainties, "quantity")
	default:
		if task == nil {
			draft.Revision--
			return fmt.Errorf("answer for %q needs a task", answer.Field)
		}
		if task.Attributes == nil {
			task.Attributes = map[string]string{}
		}
		task.Attributes[answer.Field] = strings.TrimSpace(answer.Text)
		task.Uncertainties = removeUncertainty(task.Uncertainties, answer.Field)
	}

	draft.ConversationState = append(draft.ConversationState, domain.Turn{
		Role:     actor,
		Path:     answer.Path,
		Field:    answer.Field,
		Revision: draft.Revision,
		Text:     answer.Text,
	})
	Evaluate(draft, catalog)
	return nil
}

func draftTask(draft *domain.Draft, key string) *domain.DraftTask {
	if key == "" {
		return nil
	}
	for i := range draft.Tasks {
		if draft.Tasks[i].TaskKey == key {
			return &draft.Tasks[i]
		}
	}
	return nil
}

func itemIndexForPath(task *domain.DraftTask, path string) (int, bool) {
	if path == "" {
		return 0, false
	}
	// Paths look like items[0].quantity
	opening := strings.Index(path, "[")
	closing := strings.Index(path, "]")
	if opening < 0 || closing < opening {
		return 0, false
	}
	index, err := strconv.Atoi(path[opening+1 : closing])
	if err != nil || index < 0 || index >= len(task.Items) {
		return 0, false
	}
	return index, true
}

func removeUncertainty(list []domain.Uncertainty, field string) []domain.Uncertainty {
	out := list[:0]
	for _, item := range list {
		if item.Field != field {
			out = append(out, item)
		}
	}
	return out
}

var quantityWords = map[string]float64{
	"zero": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5,
	"six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10, "a": 1, "an": 1,
	// Hinglish (Latin-script Hindi-English): "do bottle" answers a quantity question as 2.
	"ek": 1, "do": 2, "teen": 3, "char": 4, "chaar": 4, "panch": 5, "paanch": 5,
	"chhe": 6, "che": 6, "chhah": 6, "saat": 7, "aath": 8, "nau": 9, "das": 10,
	// Romanized Tamil/Malayalam answers ("rendu", "onnu", "randu", "moonu", ...): the same count in Latin script.
	"onnu": 1, "onru": 1, "rendu": 2, "irandu": 2, "randu": 2, "moonu": 3, "moonnu": 3, "naalu": 4, "anju": 5,
	"anchu": 5, "aaru": 6, "ezhu": 7, "ettu": 8, "onbadhu": 9, "ombadu": 9, "patthu": 10,
	// Hindi.
	"एक": 1, "दो": 2, "तीन": 3, "चार": 4, "पांच": 5, "पाँच": 5, "छह": 6, "छः": 6, "सात": 7, "आठ": 8, "नौ": 9, "दस": 10,
	// Tamil.
	"ஒன்று": 1, "ஒண்ணு": 1, "இரண்டு": 2, "ரெண்டு": 2, "மூன்று": 3, "மூனு": 3, "நான்கு": 4, "நாலு": 4,
	"ஐந்து": 5, "அஞ்சு": 5, "ஆறு": 6, "ஏழு": 7, "எட்டு": 8, "ஒன்பது": 9, "பத்து": 10,
	// Malayalam.
	"ഒന്ന്": 1, "രണ്ട്": 2, "മൂന്ന്": 3, "നാല്": 4, "അഞ്ച്": 5, "ആറ്": 6, "ഏഴ്": 7, "എട്ട്": 8, "ഒമ്പത്": 9, "പത്ത്": 10,
}

// asciiDigits rewrites Devanagari, Bengali, Tamil and Malayalam numerals to ASCII digits so "२", "௨", "൨"
// and "২" parse like "2". Other characters pass through unchanged.
func asciiDigits(text string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= '०' && r <= '९': // Devanagari ०..९
			return '0' + (r - '०')
		case r >= '০' && r <= '৯': // Bengali ০..৯
			return '0' + (r - '০')
		case r >= '௦' && r <= '௯': // Tamil ௦..௯
			return '0' + (r - '௦')
		case r >= '൦' && r <= '൯': // Malayalam ൦..൯
			return '0' + (r - '൦')
		}
		return r
	}, text)
}

// ParseQuantityText accepts a supported explicit count: digits (ASCII or native numerals) or a small number
// word in English, Hindi, Tamil, Malayalam or Hinglish. Ranges, negatives, approximations and ambiguous
// multi-values are rejected.
func ParseQuantityText(text string) (float64, bool) {
	raw := strings.TrimSpace(text)
	if raw == "" {
		return 0, false
	}
	// Reject ranges and negatives before normalization, which would erase the sign or separator.
	if strings.ContainsAny(raw, "-–—~") || strings.Contains(strings.ToLower(raw), " to ") {
		return 0, false
	}
	normalized := Normalize(asciiDigits(raw))
	if normalized == "" {
		return 0, false
	}
	for _, reject := range []string{"about", "around", "approx", "maybe", "several", "some", "many"} {
		if strings.Contains(normalized, reject) {
			return 0, false
		}
	}
	tokens := strings.Fields(normalized)
	if len(tokens) != 1 {
		return 0, false
	}
	if value, ok := quantityWords[tokens[0]]; ok && value > 0 {
		return value, true
	}
	if value, err := strconv.ParseFloat(tokens[0], 64); err == nil && value > 0 {
		return value, true
	}
	return 0, false
}

var digitsRE = regexp.MustCompile(`\d+`)

// isDeliveryTarget reports whether a location kind can receive a delivery request.
func isDeliveryTarget(kind string) bool {
	switch strings.ToUpper(kind) {
	case "ROOM", "BED":
		return true
	default:
		return false
	}
}

// locationDigits returns the location's own room number: the first digit run in its code.
func locationDigits(location domain.CatalogLocation) string {
	return digitsRE.FindString(strings.ReplaceAll(location.Code, " ", ""))
}

// ResolveLocation resolves reported text to exactly one active location in the site.
// Trusted QR context wins; an ambiguous, unknown or inactive answer is an error, never a guess.
// When deliveryOnly is set, only room-level locations can satisfy the answer: a floor code must not
// pass as a delivery room.
func ResolveLocation(reported string, trusted *domain.LocationRef, catalog domain.Catalog, deliveryOnly bool) (*domain.LocationRef, error) {
	if trusted != nil && trusted.Source == domain.FactTrustedContext && strings.TrimSpace(reported) == "" {
		return trusted, nil
	}
	normalized := Normalize(reported)
	if normalized == "" {
		return nil, fmt.Errorf("location answer is empty")
	}

	var matches []domain.CatalogLocation
	exact := map[string]domain.CatalogLocation{}
	numeric := map[string]domain.CatalogLocation{}
	for _, location := range catalog.Locations {
		if !location.Active {
			continue
		}
		if deliveryOnly && !isDeliveryTarget(location.Kind) {
			continue
		}
		candidates := append([]string{location.Label, location.Code}, location.Aliases...)
		for _, candidate := range candidates {
			if candidate == "" {
				continue
			}
			if Normalize(candidate) == normalized {
				exact[location.LocationID] = location
				break
			}
		}
		if digits := digitsRE.FindString(normalized); digits != "" && locationDigits(location) == digits {
			// A bare number such as "203" is matched against the location's own number, so "2" never
			// matches "203".
			numeric[location.LocationID] = location
		}
	}
	for id, location := range exact {
		matches = append(matches, location)
		_ = id
	}
	for id, location := range numeric {
		if _, seen := exact[id]; !seen {
			matches = append(matches, location)
		}
	}

	// Distinct locations only.
	unique := map[string]domain.CatalogLocation{}
	for _, match := range matches {
		unique[match.LocationID] = match
	}
	switch len(unique) {
	case 0:
		return nil, fmt.Errorf("no active hospital location matches %q", strings.TrimSpace(reported))
	case 1:
		for _, match := range unique {
			return &domain.LocationRef{
				LocationID:    match.LocationID,
				Label:         match.Label,
				ReportedLabel: strings.TrimSpace(reported),
				Source:        domain.FactCatalogRule,
			}, nil
		}
	}
	labels := make([]string, 0, len(unique))
	for _, match := range unique {
		labels = append(labels, match.Label)
	}
	sort.Strings(labels)
	return nil, fmt.Errorf("%q matches more than one location: %s", strings.TrimSpace(reported), strings.Join(labels, ", "))
}

// Evaluate recomputes missing fields, the single next question, readiness and commit permission.
func Evaluate(draft *domain.Draft, catalog domain.Catalog) {
	draft.MissingFields = []domain.MissingField{}
	draft.NextQuestion = nil

	if len(draft.Tasks) == 0 || draft.Intent == "NO_REQUEST" || draft.Intent == "UNKNOWN" {
		draft.Readiness = domain.ReadinessNoAction
		draft.CommitAllowed = false
		return
	}

	// Per-task required facts from the catalog, derived from the draft itself.
	for i := range draft.Tasks {
		task := &draft.Tasks[i]
		missing := missingForTask(draft, task)
		task.MissingFields = missing
		draft.MissingFields = append(draft.MissingFields, missing...)
	}

	if len(draft.MissingFields) > 0 {
		draft.Readiness = domain.ReadinessNeedsClarify
		draft.NextQuestion = nextQuestion(draft)
		draft.CommitAllowed = false
		return
	}

	switch {
	case draft.IntakeChannel == domain.ChannelDeskTyping:
		if draft.ConfirmedRevision != nil && *draft.ConfirmedRevision == draft.Revision {
			draft.Readiness = domain.ReadinessReadyToCommit
			draft.CommitAllowed = true
			return
		}
		draft.Readiness = domain.ReadinessNeedsReview
		draft.CommitAllowed = false
	case draft.ReceptionMode:
		if draft.ConfirmedRevision != nil && *draft.ConfirmedRevision == draft.Revision {
			draft.Readiness = domain.ReadinessReadyToCommit
			draft.CommitAllowed = true
			return
		}
		draft.Readiness = domain.ReadinessReadyToConfirm
		draft.CommitAllowed = false
	default:
		// Fixed-room typed or recorded request: Submit or End is the save intent.
		draft.Readiness = domain.ReadinessReadyToCommit
		draft.CommitAllowed = true
	}
}

func missingForTask(draft *domain.Draft, task *domain.DraftTask) []domain.MissingField {
	missing := []domain.MissingField{}
	for _, field := range task.RequiredFields {
		switch field {
		case "location":
			if draft.Location == nil || draft.Location.LocationID == "" {
				missing = append(missing, domain.MissingField{Field: "location", TaskKey: task.TaskKey, Reason: "the request needs a registered hospital location"})
			} else if draft.ReceptionMode && draft.Location.Source != domain.FactUserConfirmed {
				missing = append(missing, domain.MissingField{Field: "location", TaskKey: task.TaskKey, Reason: "General Desk needs the caller to confirm a registered delivery room"})
			}
		case "item":
			if len(task.Items) == 0 {
				missing = append(missing, domain.MissingField{Field: "item", TaskKey: task.TaskKey, Reason: "the request item is unknown"})
			}
		case "quantity":
			for index, item := range task.Items {
				if item.Quantity == nil || *item.Quantity <= 0 {
					missing = append(missing, domain.MissingField{
						Field:   "quantity",
						TaskKey: task.TaskKey,
						Reason:  fmt.Sprintf("quantity is unknown for %s", item.Name),
					})
					_ = index
					break
				}
			}
		case "destination", "origin":
			if task.DestinationRequired && (task.Destination == nil || task.Destination.LocationID == "") {
				missing = append(missing, domain.MissingField{Field: "destination", TaskKey: task.TaskKey, Reason: "a transfer needs its actual origin and destination"})
			}
		default:
			// area, equipment, equipment_or_service, spill_type, hazard_review, human_review ...
			if _, ok := task.Attributes[field]; !ok {
				switch field {
				case "human_review", "hazard_review":
					// Not a caller question: the service is flagged for staff review instead.
					task.HumanAttentionRequired = true
				default:
					missing = append(missing, domain.MissingField{Field: field, TaskKey: task.TaskKey, Reason: fmt.Sprintf("%s is still needed for this request", field)})
				}
			}
		}
	}
	return missing
}

// nextQuestion returns exactly one blocking question: quantity first, then location, then the other
// required facts, as the product contract requires for General Desk and fixed-room requests.
func nextQuestion(draft *domain.Draft) *domain.Question {
	priority := map[string]int{"quantity": 0, "item": 1, "location": 2}
	best := -1
	var chosen domain.MissingField
	for _, missing := range draft.MissingFields {
		weight, ok := priority[missing.Field]
		if !ok {
			weight = 3
		}
		if best < 0 || weight < best {
			best = weight
			chosen = missing
		}
	}
	question := &domain.Question{
		TaskKey: chosen.TaskKey,
		Field:   chosen.Field,
		Reason:  chosen.Reason,
	}

	switch chosen.Field {
	case "quantity":
		task := draftTask(draft, chosen.TaskKey)
		if task != nil {
			for index, item := range task.Items {
				if item.Quantity == nil || *item.Quantity <= 0 {
					question.ItemIndex = index
					question.Path = fmt.Sprintf("items[%d].quantity", index)
					question.Fallback = fmt.Sprintf("How many %s should we bring?", strings.ToLower(item.Name))
					question.CopyKey = "ask.quantity"
					// The catalog supplies the canonical item label; presentation layers may localize it.
					question.ItemName = item.Name
					break
				}
			}
		}
	case "location":
		if draft.ReceptionMode {
			question.Fallback = "Which registered room is this for? Please give the room number."
			question.CopyKey = "ask.room"
		} else {
			question.Fallback = "Which hospital location should this request be delivered to?"
			question.CopyKey = "ask.location"
		}
	case "item":
		question.Fallback = "What exactly do you need?"
		question.CopyKey = "ask.item"
	case "destination":
		question.Fallback = "Where should this be transferred from, and to?"
		question.CopyKey = "ask.transfer"
	default:
		question.Fallback = fmt.Sprintf("Please give the %s for this request.", strings.ReplaceAll(chosen.Field, "_", " "))
		question.CopyKey = "ask.generic"
	}
	return question
}

// Confirm records the exact revision the caller or operator approved.
func Confirm(draft *domain.Draft, expectedRevision int) error {
	if draft.Revision != expectedRevision {
		return fmt.Errorf("draft is at revision %d, not %d", draft.Revision, expectedRevision)
	}
	revision := draft.Revision
	draft.ConfirmedRevision = &revision
	return nil
}
