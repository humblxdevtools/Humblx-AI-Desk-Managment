// Package intake turns free text into a validated, server-owned draft.
//
// Gate M1 uses a deterministic catalog-backed rule extractor instead of a provider call: the product
// contract requires the model to propose facts and the server to validate them, so the same validation
// path serves both. Provider adapters are a later gate and must plug in behind the same interface.
package intake

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"localhost/deskfirework/internal/domain"
)

const ExtractorName = "catalog-rule-extractor"

// stopWords never count as distinctive signals.
var stopWords = map[string]bool{
	"the": true, "is": true, "are": true, "and": true, "for": true, "with": true, "not": true,
	"from": true, "into": true, "this": true, "that": true, "please": true, "need": true,
	"needs": true, "want": true, "send": true, "give": true, "bring": true, "my": true,
	"our": true, "we": true, "in": true, "on": true, "at": true, "of": true, "to": true,
	"room": true, "ward": true, "hospital": true, "help": true, "request": true, "there": true,
}

// faultWords mark a reported problem; one distinctive token plus a fault word is enough evidence.
var faultWords = []string{
	"not", "no", "broken", "blocked", "leak", "leaking", "leaked", "fault", "faulty", "spill",
	"spilled", "cleaning", "clean", "dirty", "failed", "failing", "stopped", "issue", "problem",
	"hot", "cold", "slow", "noisy", "noise", "flushing", "working", "cooling", "smell",
}

// requestVerbs mark a request to bring or supply something, in English and in romanized Indian languages
// ("chahiye", "venum", "venam", "kavali", "bring", "need"). Paired with an item word it means a delivery
// request, not a fault: "pani chaiye" asks for drinking water, "paani gir gaya" reports a spill.
var requestVerbs = []string{
	// Hindi, Hinglish, Bhojpuri
	"chahiye", "chaiye", "chahie", "chahi", "chahin", "chahiya", "chahiyega", "chaahiye", "chahije",
	"chaiyye", "chayie", "chahe", "mangta", "de do", "dedo", "de dijiye", "dijiye", "bhej do", "bhejo",
	"bhejiye", "bhej", "la do", "lado", "lao", "laao",
	// Tamil, Tanglish
	"venum", "vendum", "vaendum", "kudunga", "kodunga", "thanga", "thaanga", "anuppunga", "anuppu",
	"anuppanum", "kavali", "kavale", "kaavali", "pettali", "pettandi",
	// Malayalam, Manglish
	"venam", "vennam", "veno", "ayakkuka", "ayakku", "tharu", "tharamo", "kittan",
	// Telugu, Kannada, Marathi, Gujarati, Bengali, Punjabi
	"kavali", "kaavali", "beku", "bekku", "pahije", "pahijel", "joiye", "joye", "chahi", "chahida",
	"chaida", "lagbe", "dorkar", "darakar",
	// English
	"need", "needs", "want", "wants", "bring", "brings", "send", "give", "require", "requires",
	"provide", "arrange", "deliver", "order", "please", "give me", "i want", "i need", "we need",
	"we want", "can i get",
}

// faultSignals separate a reported fault or cleanup ("water cooler not working", "paani gir gaya") from a
// request to bring an item ("pani chaiye", "enikku vellam venam"). Unlike faultWords it leaves hot/cold out,
// so "hot water bag chahiye" is not mistaken for a fault.
var faultSignals = []string{
	"not", "no", "broken", "blocked", "leak", "leaking", "leaked", "fault", "faulty", "spill",
	"spilled", "spilt", "cleaning", "clean", "dirty", "failed", "failing", "stopped", "issue",
	"problem", "repair", "fix", "damaged", "cracked", "torn", "overflow", "overflowing", "smell",
	"noisy", "noise", "flushing", "cooling", "working", "slow",
	// Romanized Hindi/Hinglish/Bhojpuri, Tamil and Malayalam fault words
	"kharab", "kharaab", "nahi", "nai", "nhi", "illai", "illa", "aayilla", "pattilla", "mudiyala",
	"band", "bandh", "toot", "toota", "tuta", "tut", "gir", "gira", "gaya", "gayi", "safai", "saaf",
	"cheyyanam", "ozhukunnu", "ozhuki",
}

// HasRequestVerb reports whether the normalized text asks for something to be brought, sent or given.
func HasRequestVerb(normalized string) bool {
	for _, verb := range requestVerbs {
		if containsWord(normalized, verb) {
			return true
		}
	}
	return false
}

// HasFaultSignal reports whether the normalized text reports a fault, leak, spill, cleaning or repair need.
func HasFaultSignal(normalized string) bool {
	for _, signal := range faultSignals {
		if containsWord(normalized, signal) {
			return true
		}
	}
	return false
}

type aliasSpan struct {
	serviceCode string
	start       int
	end         int
	alias       string
}

// Extract proposes the tasks for a piece of caller or operator text using catalog evidence only.
func Extract(text string, catalog domain.Catalog, channel domain.IntakeChannel) []domain.DraftTask {
	return ExtractWithHints(text, catalog, channel, Hints{})
}

// Hints carry what the desk already knows and stated explicitly during manual intake. They are applied after
// extraction, because a person typing the request outranks the extractor for the fields they filled in: the
// text still supplies the service, the items and the location, while an explicit priority or handling note is
// never overwritten by a phrase the extractor would have classified differently.
type Hints struct {
	Urgency       string
	Justification string
	Instructions  string
}

func ExtractWithHints(text string, catalog domain.Catalog, channel domain.IntakeChannel, hints Hints) []domain.DraftTask {
	normalized := Normalize(text)
	if normalized == "" {
		return nil
	}
	tasks := extractTasks(normalized, text, catalog, channel)
	applyHints(tasks, hints)
	return tasks
}

func applyHints(tasks []domain.DraftTask, hints Hints) {
	if len(tasks) == 0 {
		return
	}
	for i := range tasks {
		if urgency := strings.ToUpper(strings.TrimSpace(hints.Urgency)); urgency != "" {
			tasks[i].Urgency = urgency
			tasks[i].UrgencyJustification = strings.TrimSpace(hints.Justification)
			tasks[i].Uncertainties = withoutField(tasks[i].Uncertainties, "urgency")
		}
		if instruction := strings.TrimSpace(hints.Instructions); instruction != "" {
			tasks[i].Instructions = []string{instruction}
		}
	}
}

// withoutField drops an uncertainty the desk has just answered.
func withoutField(list []domain.Uncertainty, field string) []domain.Uncertainty {
	out := list[:0]
	for _, entry := range list {
		if entry.Field != field {
			out = append(out, entry)
		}
	}
	return out
}

func extractTasks(normalized, text string, catalog domain.Catalog, channel domain.IntakeChannel) []domain.DraftTask {
	spans := servicePhraseSpans(normalized, catalog)

	type itemHit struct {
		item  domain.CatalogItem
		start int
		end   int
		alias string
	}
	var itemHits []itemHit
	for _, svc := range catalog.Services {
		for _, item := range svc.Items {
			start, end, alias, ok := findAnyAlias(normalized, itemAliasVocabulary(item))
			if !ok {
				continue
			}
			if containedInServicePhrase(spans, start, end, item.ServiceCode) {
				// "spilled drinking water" is spill cleanup, not a water-bottle delivery.
				continue
			}
			itemHits = append(itemHits, itemHit{item: item, start: start, end: end, alias: alias})
		}
	}

	serviceHits := map[string]int{}
	for _, span := range spans {
		if _, ok := serviceHits[span.serviceCode]; !ok {
			serviceHits[span.serviceCode] = span.start
		}
	}
	for _, hit := range itemHits {
		if _, ok := serviceHits[hit.item.ServiceCode]; !ok {
			serviceHits[hit.item.ServiceCode] = hit.start
		}
	}
	for code, start := range matchByDistinctiveTokens(normalized, catalog) {
		if _, ok := serviceHits[code]; !ok {
			serviceHits[code] = start
		}
	}

	if len(serviceHits) == 0 {
		return nil
	}

	codes := make([]string, 0, len(serviceHits))
	for code := range serviceHits {
		codes = append(codes, code)
	}
	sort.Slice(codes, func(i, j int) bool {
		if serviceHits[codes[i]] == serviceHits[codes[j]] {
			return codes[i] < codes[j]
		}
		return serviceHits[codes[i]] < serviceHits[codes[j]]
	})

	multi := len(codes) > 1
	tasks := make([]domain.DraftTask, 0, len(codes))
	for index, code := range codes {
		svc := catalogService(catalog, code)
		if svc == nil {
			continue
		}
		window := text
		if multi {
			window = windowAround(text, normalized, serviceHits[code], codes, serviceHits)
		}

		task := domain.DraftTask{
			TaskKey:                fmt.Sprintf("t%d", index+1),
			ServiceID:              svc.ServiceID,
			ServiceCode:            svc.ServiceCode,
			ServiceLabel:           svc.DisplayName,
			RequiredFields:         svc.RequiredFields,
			DestinationRequired:    svc.DestinationReq,
			HumanAttentionRequired: svc.HumanReviewReq,
			// Empty collections, never null: clients read these arrays directly.
			Items:          []domain.DraftItem{},
			Uncertainties:  []domain.Uncertainty{},
			MissingFields:  []domain.MissingField{},
			Instructions:   []string{},
			EvidenceQuotes: []string{},
			Attributes:     map[string]string{},
		}
		if evidence := strings.TrimSpace(window); evidence != "" {
			task.EvidenceQuotes = []string{evidence}
		}
		task.RequestSummary = firstSentence(window)
		if strings.TrimSpace(task.RequestSummary) == "" {
			task.RequestSummary = svc.DisplayName
		}

		for _, hit := range itemHits {
			if hit.item.ServiceCode != code {
				continue
			}
			quantity, unit, ok, depletion := QuantityAround(normalized, hit.start, hit.end, catalog.CountUnit)
			item := domain.DraftItem{
				ItemID:     hit.item.ItemID,
				ItemCode:   hit.item.ItemCode,
				Name:       hit.item.DisplayName,
				ReportedAs: originalSlice(text, hit.alias),
				Unit:       unit,
				Source:     domain.FactCatalogRule,
			}
			if ok {
				value := quantity
				item.Quantity = &value
				item.Source = domain.FactUserConfirmed
			}
			if depletion {
				task.Uncertainties = append(task.Uncertainties, domain.Uncertainty{
					Field:  "quantity",
					Reason: "stock depletion was reported; no quantity was stated",
				})
			}
			task.Items = append(task.Items, item)
		}

		task.Urgency = ClassifyUrgency(normalized)
		task.Uncertainties = append(task.Uncertainties, UncertaintiesForService(normalized, *svc)...)
		if inferred := InferAttributes(normalized); inferred != nil {
			for key, value := range inferred {
				task.Attributes[key] = value
			}
		}
		tasks = append(tasks, task)
	}
	return tasks
}

func windowAround(text, normalized string, start int, codes []string, hits map[string]int) string {
	lo, hi := start, len(normalized)
	for _, other := range codes {
		otherStart := hits[other]
		if otherStart == start {
			continue
		}
		if otherStart > start && otherStart < hi {
			hi = otherStart
		}
		if otherStart < start && otherStart > lo {
			lo = otherStart
		}
	}
	lo = sentenceStart(normalized, lo)
	hi = sentenceEnd(normalized, hi)
	if hi <= lo || lo >= len(text) {
		return text
	}
	return strings.TrimSpace(text[lo:min(hi, len(text))])
}

func servicePhraseSpans(normalized string, catalog domain.Catalog) []aliasSpan {
	var spans []aliasSpan
	for _, svc := range catalog.Services {
		vocabulary := append([]string{svc.DisplayName}, svc.Aliases...)
		for _, alias := range vocabulary {
			needle := Normalize(alias)
			if len(strings.Fields(needle)) < 2 {
				// Single generic words are not accepted as phrase evidence on their own.
				continue
			}
			start, end, ok := findAlias(normalized, alias)
			if !ok {
				continue
			}
			spans = append(spans, aliasSpan{serviceCode: svc.ServiceCode, start: start, end: end, alias: alias})
		}
	}
	return spans
}

func containedInServicePhrase(spans []aliasSpan, start, end int, serviceCode string) bool {
	for _, span := range spans {
		if span.serviceCode == serviceCode {
			continue
		}
		if start >= span.start && end <= span.end {
			return true
		}
	}
	return false
}

// matchByDistinctiveTokens is the fallback for questions a catalog alias does not phrase exactly, such
// as "the AC is not cooling". It needs two distinctive tokens, or one plus an explicit fault word.
func matchByDistinctiveTokens(normalized string, catalog domain.Catalog) map[string]int {
	text := map[string]bool{}
	for _, token := range strings.Fields(normalized) {
		text[token] = true
	}

	vocab := map[string]map[string]bool{}
	shared := map[string]int{}
	for _, svc := range catalog.Services {
		tokens := map[string]bool{}
		for _, alias := range append([]string{svc.DisplayName}, svc.Aliases...) {
			for _, token := range strings.Fields(Normalize(alias)) {
				if len(token) < 3 || stopWords[token] {
					continue
				}
				tokens[token] = true
			}
		}
		vocab[svc.ServiceCode] = tokens
		for token := range tokens {
			shared[token]++
		}
	}

	fault := false
	for _, word := range faultWords {
		if text[word] {
			fault = true
			break
		}
	}

	matches := map[string]int{}
	for code, tokens := range vocab {
		score := 0
		first := -1
		for token := range tokens {
			if shared[token] > 1 || !text[token] {
				continue
			}
			score++
			if index := strings.Index(normalized, token); index >= 0 && (first < 0 || index < first) {
				first = index
			}
		}
		if score >= 2 || (score == 1 && fault) {
			if first < 0 {
				first = 0
			}
			matches[code] = first
		}
	}
	return matches
}

func itemAliasVocabulary(item domain.CatalogItem) []string {
	vocabulary := append([]string{item.DisplayName}, item.Aliases...)
	if item.ItemCode != "" {
		vocabulary = append(vocabulary, strings.ReplaceAll(item.ItemCode, "_", " "))
	}
	return vocabulary
}

// findAnyAlias returns the longest matching alias so "drinking water bottle" beats "bottle".
func findAnyAlias(normalized string, aliases []string) (int, int, string, bool) {
	sorted := append([]string(nil), aliases...)
	sort.Slice(sorted, func(i, j int) bool { return len(sorted[i]) > len(sorted[j]) })
	for _, alias := range sorted {
		if start, end, ok := findAlias(normalized, alias); ok {
			return start, end, alias, true
		}
	}
	return 0, 0, "", false
}

func catalogService(catalog domain.Catalog, code string) *domain.CatalogService {
	for i := range catalog.Services {
		if catalog.Services[i].ServiceCode == code {
			return &catalog.Services[i]
		}
	}
	return nil
}

// FindServiceByCode returns the catalog service with that code, if present.
func FindServiceByCode(catalog domain.Catalog, code string) *domain.CatalogService {
	return catalogService(catalog, code)
}

// MatchServiceText resolves free text to exactly one catalog service, reporting ambiguity. Manual intake
// uses it to check an operator's typed service before saving.
func MatchServiceText(text string, catalog domain.Catalog) (string, bool) {
	tasks := Extract(text, catalog, domain.ChannelDeskTyping)
	seen := map[string]bool{}
	for _, task := range tasks {
		seen[task.ServiceCode] = true
	}
	if len(seen) != 1 {
		return "", false
	}
	for code := range seen {
		return code, true
	}
	return "", false
}

var (
	spaceRE = regexp.MustCompile(`\s+`)
	// Combining marks (\p{M}) are kept: an Indic word loses meaning when its vowel signs and viramas are
	// stripped ("രണ്ട്" must stay "രണ്ട്", not "രണ്ട").
	nonWordRE = regexp.MustCompile(`[^\p{L}\p{M}\p{N}\s]`)

	numberWords = map[string]float64{
		"zero": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5,
		"six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10,
	}

	depletionWords = []string{"khatam", "finished", "out of stock", "no more", "ran out", "empty", "khatm"}

	urgencyWords = []string{"urgent", "urgency", "immediately", "right now", "asap", "emergency", "critical"}

	hazardWords = []string{"blood", "hazard", "hazardous", "chemical", "infectious", "needle", "biohazard", "vomit", "fire", "sparking", "spark", "short circuit", "smoke", "mercury", "acid"}
)

// Normalize lowercases text, drops punctuation and collapses whitespace. Offsets returned by the
// finder functions refer to this normalized form.
func Normalize(text string) string {
	lowered := strings.ToLower(text)
	cleaned := nonWordRE.ReplaceAllString(lowered, " ")
	return strings.TrimSpace(spaceRE.ReplaceAllString(cleaned, " "))
}

func findAlias(normalized, alias string) (int, int, bool) {
	needle := Normalize(alias)
	if needle == "" {
		return 0, 0, false
	}
	from := 0
	for {
		if from >= len(normalized) {
			return 0, 0, false
		}
		index := strings.Index(normalized[from:], needle)
		if index < 0 {
			return 0, 0, false
		}
		start := from + index
		end := start + len(needle)
		if isBoundary(normalized, start, end) {
			return start, end, true
		}
		from = start + 1
	}
}

func isBoundary(text string, start, end int) bool {
	if start > 0 && text[start-1] != ' ' {
		return false
	}
	if end < len(text) && text[end] != ' ' {
		return false
	}
	return true
}

// ClassifyUrgency follows the product rule: routine unless the text carries explicit urgency or hazard
// evidence. A caller never has to justify urgency.
func ClassifyUrgency(normalized string) string {
	for _, word := range hazardWords {
		if containsWord(normalized, word) {
			return "POSSIBLE_HAZARD"
		}
	}
	for _, word := range urgencyWords {
		if containsWord(normalized, word) {
			return "URGENT"
		}
	}
	return "ROUTINE"
}

// QuantityAround looks for an explicit count near an item mention. Plurals, "some" and stock depletion
// never supply a quantity; an item-bound article supplies one.
func QuantityAround(normalized string, start, end int, canonicalUnit string) (float64, string, bool, bool) {
	unit := canonicalUnit
	depletion := false
	for _, word := range depletionWords {
		if strings.Contains(normalized, word) {
			depletion = true
			break
		}
	}

	lo := max(0, start-40)
	hi := min(len(normalized), end+40)
	segment := normalized[lo:hi]

	for _, token := range strings.Fields(segment) {
		value, ok := parseNumber(token)
		if !ok {
			continue
		}
		if depletion {
			// "the towels are finished, we have 2 rooms" must not supply a count.
			return 0, unit, false, true
		}
		return value, unit, true, false
	}

	// An article bound to the item ("a towel", "an extra bedsheet") supplies one.
	prefixStart := max(0, start-6)
	if trimmed := strings.TrimSpace(normalized[prefixStart:start]); trimmed == "a" || trimmed == "an" {
		return 1, unit, true, false
	}
	if end+6 <= len(normalized) {
		if trimmed := strings.TrimSpace(normalized[end : end+6]); strings.HasPrefix(trimmed, "a ") || strings.HasPrefix(trimmed, "an ") {
			return 1, unit, true, false
		}
	}
	return 0, unit, false, depletion
}

func parseNumber(token string) (float64, bool) {
	trimmed := strings.TrimSpace(asciiDigits(token))
	if trimmed == "" {
		return 0, false
	}
	if value, err := strconv.ParseFloat(trimmed, 64); err == nil {
		if value <= 0 {
			return 0, false
		}
		return value, true
	}
	if value, ok := numberWords[trimmed]; ok && value > 0 {
		return value, true
	}
	return 0, false
}

// InferAttributes reads the required non-structured fields the request text itself supplies, so a repair
// is not asked for the equipment it already named. Nothing is invented: an unmatched field stays missing.
func InferAttributes(normalized string) map[string]string {
	attributes := map[string]string{}

	equipment := []struct {
		value string
		words []string
	}{
		{"AC", []string{"ac", "air conditioner", "air conditioning", "aircon", "cooling", "cool"}},
		{"Fire safety", []string{"fire alarm", "smoke detector", "fire extinguisher", "fire panel", "fire safety"}},
		{"Biomedical", []string{"monitor", "bedside monitor", "infusion pump", "syringe pump", "ventilator", "ecg", "bp machine", "pulse oximeter", "oxygen concentrator", "suction machine", "nebulizer", "nebuliser", "defibrillator", "medical equipment"}},
		{"Medical gas", []string{"oxygen outlet", "oxygen leak", "oxygen pressure", "medical gas", "wall suction", "suction outlet", "vacuum outlet", "medical air"}},
		{"Power backup", []string{"generator", "ups", "inverter", "battery backup"}},
		{"TV", []string{"tv", "television", "remote", "set top box"}},
		{"Telephone", []string{"telephone", "phone", "intercom", "handset"}},
		{"Nurse call", []string{"nurse call", "call bell", "call button"}},
		{"Lift", []string{"lift", "elevator"}},
		{"IT", []string{"wifi", "wi fi", "internet", "portal", "computer", "login", "printer", "scanner", "photocopier", "email", "network", "password"}},
		{"Furniture", []string{"furniture", "bed rail", "bed", "door", "cupboard", "chair", "table", "window", "lock", "curtain rod"}},
		{"Plumbing", []string{"plumbing", "tap", "washbasin", "wash basin", "toilet", "drain", "flush", "pipe", "sink", "shower", "water cooler", "purifier", "geyser", "water heater", "hot water", "cold water"}},
		{"Electrical", []string{"electrical", "light", "lighting", "fan", "switch", "socket", "power", "wiring", "outlet", "bulb", "mcb", "sparking", "short circuit"}},
	}
	for _, entry := range equipment {
		for _, word := range entry.words {
			if containsWord(normalized, word) {
				attributes["equipment"] = entry.value
				attributes["equipment_or_service"] = entry.value
				break
			}
		}
		if attributes["equipment"] != "" {
			break
		}
	}

	spillTypes := []struct {
		value string
		words []string
	}{
		{"BLOOD", []string{"blood", "khoon", "body fluid", "vomit", "urine", "faeces", "feces"}},
		{"CHEMICAL", []string{"chemical", "acid", "solvent"}},
		{"WATER", []string{"water", "paani", "pani", "tea", "coffee", "juice"}},
	}
	for _, entry := range spillTypes {
		matched := false
		for _, word := range entry.words {
			if containsWord(normalized, word) {
				attributes["spill_type"] = entry.value
				matched = true
				break
			}
		}
		if matched {
			break
		}
	}

	areas := []struct {
		value string
		words []string
	}{
		{"BATHROOM", []string{"bathroom", "washroom", "toilet", "restroom"}},
		{"WARD", []string{"ward", "hall", "corridor"}},
		{"FLOOR", []string{"floor", "staircase", "lobby"}},
		{"ROOM", []string{"room", "bed area", "dustbin", "bin", "garbage", "trash", "waste bin", "cockroach", "ants", "rat", "rats", "lizard", "insect problem", "bed bugs", "pest control", "terminal cleaning", "discharge cleaning", "fumigation", "room disinfection", "dusting", "mop", "sweep"}},
	}
	for _, entry := range areas {
		matched := false
		for _, word := range entry.words {
			if containsWord(normalized, word) {
				attributes["area"] = entry.value
				matched = true
				break
			}
		}
		if matched {
			break
		}
	}

	if len(attributes) == 0 {
		return nil
	}
	return attributes
}

func containsWord(normalized, word string) bool {
	if word == "" {
		return false
	}
	// Pad both ends so a word or multi-word phrase at the very start or end of the text also matches.
	return strings.Contains(" "+normalized+" ", " "+word+" ")
}

// originalSlice returns the caller's own wording for a matched alias when it can be located.
func originalSlice(text, alias string) string {
	if alias == "" {
		return ""
	}
	lowered := strings.ToLower(text)
	if index := strings.Index(lowered, strings.ToLower(alias)); index >= 0 {
		end := index + len(alias)
		if end <= len(text) {
			return strings.TrimSpace(text[index:end])
		}
	}
	return alias
}

func sentenceStart(text string, index int) int {
	if index <= 0 {
		return 0
	}
	for i := index - 1; i > 0; i-- {
		if text[i] == '.' || text[i] == '\n' {
			return i + 1
		}
	}
	return 0
}

func sentenceEnd(text string, index int) int {
	if index >= len(text) {
		return len(text)
	}
	for i := index; i < len(text); i++ {
		if text[i] == '.' || text[i] == '\n' {
			return i
		}
	}
	return len(text)
}

func firstSentence(text string) string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return ""
	}
	for i, r := range trimmed {
		if r == '.' || r == '!' || r == '?' {
			return strings.TrimSpace(trimmed[:i])
		}
	}
	return trimmed
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
