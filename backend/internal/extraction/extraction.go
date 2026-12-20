// Package extraction asks the configured Sarvam chat model (sarvam-105b) to turn caller text into request
// facts, including Tamil, Hindi, Malayalam and Hinglish messages the English catalog rules cannot read.
//
// The model only proposes. Every service code, item code, quantity and urgency is re-validated against the
// hospital catalog here, and anything unsupported is dropped rather than invented, so readiness and
// clarification stay server-owned. The prompt lists only catalog facts and holds no caller data beyond the
// single message being extracted.
package extraction

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"localhost/deskfirework/internal/domain"
	"localhost/deskfirework/internal/intake"
)

// providerName is recorded on the draft provenance alongside the model.
const providerName = "sarvam"

// ChatFunc sends one system+user prompt to the chat model and returns its content (expected to be JSON).
type ChatFunc func(ctx context.Context, system, user string) (content, requestID string, err error)

// Extractor validates model proposals against the catalog.
type Extractor struct {
	chat  ChatFunc
	model string
}

// New builds an extractor over one chat call. model is recorded as provenance and never sent anywhere else.
func New(chat ChatFunc, model string) *Extractor {
	return &Extractor{chat: chat, model: strings.TrimSpace(model)}
}

// Model returns the chat model recorded in provenance.
func (e *Extractor) Model() string { return e.model }

// Extract asks the model for request facts and validates them. It returns an error when the provider fails
// or the answer holds no usable JSON, so the caller can keep the deterministic catalog rules.
func (e *Extractor) Extract(ctx context.Context, text string, catalog domain.Catalog) (intake.ModelProposal, error) {
	if e == nil || e.chat == nil {
		return intake.ModelProposal{}, errors.New("extraction: no chat client")
	}
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return intake.ModelProposal{}, errors.New("extraction: empty message")
	}
	content, requestID, err := e.chat(ctx, e.systemPrompt(catalog), userPrompt(trimmed))
	if err != nil {
		return intake.ModelProposal{}, err
	}
	parsed, err := parseModelOutput(content)
	if err != nil {
		return intake.ModelProposal{}, err
	}
	language := intake.NormalizeLanguageTag(parsed.LanguageCode)
	// An unmistakable script outranks the model's label: Devanagari text is Hindi, Tamil script is Tamil and
	// Malayalam script is Malayalam, even if the model answered hi-Latn or en-IN for the same message.
	if scriptTag := scriptLanguage(trimmed); scriptTag != "" {
		language = scriptTag
	}
	return intake.ModelProposal{
		Tasks:     validateTasks(parsed, trimmed, catalog),
		Language:  language,
		Provider:  providerName,
		Model:     e.model,
		RequestID: requestID,
	}, nil
}

// scriptLanguage maps the first Indic script it recognises in the text to its language tag. Latin text
// returns "", leaving the language to the model's detection (English or hi-Latn Hinglish).
func scriptLanguage(text string) string {
	for _, r := range text {
		switch {
		case r >= 0x0900 && r <= 0x097F:
			return "hi-IN" // Devanagari
		case r >= 0x0980 && r <= 0x09FF:
			return "bn-IN" // Bengali
		case r >= 0x0A00 && r <= 0x0A7F:
			return "pa-IN" // Gurmukhi
		case r >= 0x0A80 && r <= 0x0AFF:
			return "gu-IN" // Gujarati
		case r >= 0x0B00 && r <= 0x0B7F:
			return "od-IN" // Odia
		case r >= 0x0B80 && r <= 0x0BFF:
			return "ta-IN" // Tamil
		case r >= 0x0C00 && r <= 0x0C7F:
			return "te-IN" // Telugu
		case r >= 0x0C80 && r <= 0x0CFF:
			return "kn-IN" // Kannada
		case r >= 0x0D00 && r <= 0x0D7F:
			return "ml-IN" // Malayalam
		}
	}
	return ""
}

// systemPrompt describes the JSON contract and the catalog the model may use. No example is taken from any
// real caller: the shape is the only instruction.
func (e *Extractor) systemPrompt(catalog domain.Catalog) string {
	var builder strings.Builder
	builder.WriteString(`You extract structured hospital desk requests from one caller message. The caller may write in English, Hindi, Tamil, Malayalam or Hinglish (Hindi-English code-mixed in Latin script), or another Indian language. Reply with ONE JSON object and nothing else.

JSON shape:
{"language_code":"<BCP-47 tag>","tasks":[{"service_code":"...","summary":"...","evidence_quote":"...","urgency":"ROUTINE|URGENT|POSSIBLE_HAZARD","items":[{"item_code":"...","quantity":<number or null>,"reported_as":"..."}]}]}

Rules:
- Only use service_code and item_code values listed in the catalog below. Never invent a code.
- language_code: hi-Latn for Latin-script Hinglish, hi-IN for Hindi in Devanagari, ta-IN for Tamil, ml-IN for Malayalam, en-IN for English, or the matching tag for another language.
- One task per distinct service the caller asked for, in the order mentioned.
- quantity is a number ONLY when the caller stated an explicit count, including number words in any language (for example "दो"=2, "இரண்டு"=2, "രണ്ട്"=2, "do"=2, "2"=2). If no count was stated, or the caller only said "some"/"a few", set quantity to null. Never guess a quantity.
- For a delivery service include one item entry for every item the caller mentioned, with an item_code from that service.
- For a fault, repair, cleaning or review service, items may be empty.
- urgency: POSSIBLE_HAZARD only for blood, body-fluid, chemical or hazard evidence; URGENT only when the caller says it is urgent, an emergency or immediate; otherwise ROUTINE.
- summary: a short English summary of this task for hospital staff, at most 12 words.
- evidence_quote and reported_as: the caller's own words, copied as written; do not translate them.
- If the message asks for no catalog service, return {"language_code":"...","tasks":[]}.

Catalog services:
`)
	for _, svc := range catalog.Services {
		builder.WriteString("- service_code: ")
		builder.WriteString(svc.ServiceCode)
		builder.WriteString(" | label: ")
		builder.WriteString(svc.DisplayName)
		if len(svc.Items) > 0 {
			builder.WriteString(" | items: ")
			for index, item := range svc.Items {
				if index > 0 {
					builder.WriteString(", ")
				}
				builder.WriteString(item.ItemCode)
				builder.WriteString(" (")
				builder.WriteString(item.DisplayName)
				builder.WriteString(")")
			}
		} else {
			builder.WriteString(" | items: none")
		}
		builder.WriteString("\n")
	}
	return builder.String()
}

func userPrompt(text string) string {
	return "Caller message:\n\"\"\"\n" + text + "\n\"\"\"\nReturn the JSON object."
}

// flexQuantity accepts a JSON number, a numeric string or null. An unusable value is treated as "no
// quantity stated", never as an error that would discard the whole answer.
type flexQuantity struct {
	Value *float64
}

func (q *flexQuantity) UnmarshalJSON(data []byte) error {
	text := strings.TrimSpace(string(data))
	if text == "" || text == "null" {
		q.Value = nil
		return nil
	}
	if unquoted, err := strconv.Unquote(text); err == nil {
		text = strings.TrimSpace(unquoted)
	}
	if text == "" || text == "null" {
		q.Value = nil
		return nil
	}
	value, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		q.Value = nil
		return nil
	}
	q.Value = &value
	return nil
}

type modelOutput struct {
	LanguageCode string `json:"language_code"`
	Tasks        []struct {
		ServiceCode   string `json:"service_code"`
		Summary       string `json:"summary"`
		EvidenceQuote string `json:"evidence_quote"`
		Urgency       string `json:"urgency"`
		Items         []struct {
			ItemCode   string       `json:"item_code"`
			Quantity   flexQuantity `json:"quantity"`
			ReportedAs string       `json:"reported_as"`
		} `json:"items"`
	} `json:"tasks"`
}

// parseModelOutput tolerates code fences or prose around the JSON object and rejects answers without one.
func parseModelOutput(content string) (modelOutput, error) {
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start < 0 || end <= start {
		return modelOutput{}, errors.New("extraction: the model answer held no JSON object")
	}
	var parsed modelOutput
	if err := json.Unmarshal([]byte(content[start:end+1]), &parsed); err != nil {
		return modelOutput{}, fmt.Errorf("extraction: the model answer was not usable JSON: %w", err)
	}
	return parsed, nil
}

// validateTasks keeps only catalog-backed tasks. Anything the model proposed that is not in the catalog is
// dropped; a task whose facts the caller did not state keeps its missing field so the caller is asked.
func validateTasks(parsed modelOutput, original string, catalog domain.Catalog) []domain.DraftTask {
	normalized := intake.Normalize(original)
	tasks := []domain.DraftTask{}
	seen := map[string]bool{}
	for _, candidate := range parsed.Tasks {
		svc := findService(catalog, candidate.ServiceCode)
		if svc == nil || seen[svc.ServiceCode] {
			continue
		}
		seen[svc.ServiceCode] = true
		task := domain.DraftTask{
			TaskKey:                fmt.Sprintf("t%d", len(tasks)+1),
			ServiceID:              svc.ServiceID,
			ServiceCode:            svc.ServiceCode,
			ServiceLabel:           svc.DisplayName,
			RequiredFields:         svc.RequiredFields,
			DestinationRequired:    svc.DestinationReq,
			HumanAttentionRequired: svc.HumanReviewReq,
			Items:                  []domain.DraftItem{},
			Uncertainties:          []domain.Uncertainty{},
			MissingFields:          []domain.MissingField{},
			Instructions:           []string{},
			EvidenceQuotes:         []string{},
			Attributes:             map[string]string{},
		}
		if quote := cleanText(candidate.EvidenceQuote, 280); quote != "" {
			task.EvidenceQuotes = []string{quote}
		}
		task.RequestSummary = requestSummary(candidate.Summary, original, svc.DisplayName)

		itemSeen := map[string]bool{}
		for _, candidateItem := range candidate.Items {
			item := findItem(*svc, candidateItem.ItemCode)
			if item == nil || itemSeen[item.ItemCode] {
				continue
			}
			itemSeen[item.ItemCode] = true
			unit := catalog.CountUnit
			if unit == "" && len(item.AllowedUnits) > 0 {
				unit = item.AllowedUnits[0]
			}
			if unit == "" {
				unit = "piece"
			}
			draftItem := domain.DraftItem{
				ItemID:     item.ItemID,
				ItemCode:   item.ItemCode,
				Name:       item.DisplayName,
				ReportedAs: cleanText(candidateItem.ReportedAs, 120),
				Unit:       unit,
				Source:     domain.FactCatalogRule,
			}
			if draftItem.ReportedAs == "" {
				draftItem.ReportedAs = item.DisplayName
			}
			if validQuantity(candidateItem.Quantity.Value) {
				value := *candidateItem.Quantity.Value
				draftItem.Quantity = &value
				draftItem.Source = domain.FactUserConfirmed
			}
			task.Items = append(task.Items, draftItem)
		}

		task.Urgency = validateUrgency(candidate.Urgency)
		if task.Urgency == "" {
			task.Urgency = intake.ClassifyUrgency(normalized)
		}
		task.Uncertainties = append(task.Uncertainties, intake.UncertaintiesForService(normalized, *svc)...)
		if inferred := intake.InferAttributes(normalized); inferred != nil {
			for key, value := range inferred {
				task.Attributes[key] = value
			}
		}
		tasks = append(tasks, task)
	}
	return tasks
}

func findService(catalog domain.Catalog, code string) *domain.CatalogService {
	wanted := strings.ToUpper(strings.TrimSpace(code))
	if wanted == "" {
		return nil
	}
	for i := range catalog.Services {
		svc := &catalog.Services[i]
		if strings.ToUpper(svc.ServiceCode) == wanted || strings.EqualFold(strings.TrimSpace(svc.DisplayName), strings.TrimSpace(code)) {
			return svc
		}
	}
	return nil
}

func findItem(svc domain.CatalogService, code string) *domain.CatalogItem {
	wanted := strings.ToUpper(strings.TrimSpace(code))
	if wanted == "" {
		return nil
	}
	for i := range svc.Items {
		item := &svc.Items[i]
		if strings.ToUpper(item.ItemCode) == wanted || strings.EqualFold(strings.TrimSpace(item.DisplayName), strings.TrimSpace(code)) {
			return item
		}
	}
	return nil
}

// validQuantity accepts an explicit positive count up to a thousand; anything else is treated as unstated.
func validQuantity(value *float64) bool {
	if value == nil {
		return false
	}
	number := *value
	return !math.IsNaN(number) && !math.IsInf(number, 0) && number > 0 && number <= 1000
}

func validateUrgency(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "ROUTINE", "URGENT", "POSSIBLE_HAZARD":
		return strings.ToUpper(strings.TrimSpace(raw))
	default:
		return ""
	}
}

// requestSummary prefers the model's short English summary for the desk; without one the caller's own first
// sentence is kept, and never an invented label.
func requestSummary(summary, original, fallback string) string {
	if cleaned := cleanText(summary, 160); cleaned != "" {
		return cleaned
	}
	trimmed := strings.TrimSpace(original)
	for index, r := range trimmed {
		if r == '.' || r == '!' || r == '?' || r == '।' {
			if sentence := strings.TrimSpace(trimmed[:index]); sentence != "" {
				return sentence
			}
			break
		}
	}
	if trimmed != "" {
		return truncateRunes(trimmed, 160)
	}
	return fallback
}

// cleanText collapses whitespace and cuts by whole runes so an Indic word is never split mid-character.
func cleanText(raw string, maxRunes int) string {
	cleaned := strings.Join(strings.Fields(strings.TrimSpace(raw)), " ")
	return truncateRunes(cleaned, maxRunes)
}

func truncateRunes(text string, maxRunes int) string {
	runes := []rune(text)
	if len(runes) <= maxRunes {
		return text
	}
	return strings.TrimSpace(string(runes[:maxRunes]))
}
