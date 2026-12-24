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

// romanizedItemWords lists the Latin-script words callers use for common catalog items in Tamil, Malayalam,
// Hindi and Hinglish. They are printed beside the item in the prompt so a romanized message such as
// "enakku thanneerum thundum vendum" maps "thanneer" to WATER_BOTTLE and "thundu" to TOWEL without guessing.
var romanizedItemWords = map[string][]string{
	// linen
	"TOWEL":          {"thundu", "thundum", "thundam", "tundu", "towel", "towels", "hand towel", "face towel"},
	"GAMCHHA":        {"gamchha", "gamcha", "towel cloth"},
	"BEDSHEET":       {"bedsheet", "bed sheet", "chadar", "chaddar", "sheet"},
	"BLANKET":        {"blanket", "kambal", "kambalam", "rajai", "baby blanket"},
	"PILLOW":         {"pillow", "thalayanai", "takiya"},
	"MATTRESS_COVER": {"mattress cover", "mattress", "gadda"},
	"PATIENT_GOWN":   {"gown", "hospital gown", "patient dress", "kapde"},
	"BATH_MAT":       {"bath mat", "floor mat"},
	"CURTAIN":        {"curtain", "parda", "thirai"},
	"PRIVACY_SCREEN": {"privacy screen", "bed screen"},
	"EXTRA_BLANKET":  {"extra blanket", "kambal", "rajai", "blanket"},
	"EXTRA_PILLOW":   {"extra pillow", "takiya", "thalayanai", "pillow"},
	// porter equipment
	"WHEELCHAIR":      {"wheelchair", "wheel chair", "wheel chair"},
	"WALKER":          {"walker", "walking frame"},
	"CRUTCHES":        {"crutches", "crutch"},
	"COMMODE_CHAIR":   {"commode chair", "commode", "bedside commode"},
	"STRETCHER":       {"stretcher", "trolley", "patient trolley"},
	"NEBULIZER":       {"nebulizer", "nebuliser", "nebulizer machine"},
	"WEIGHING_SCALE":  {"weighing scale", "weight machine"},
	"OXYGEN_CYLINDER": {"oxygen cylinder", "gas cylinder"},
	// room supplies
	"WATER_BOTTLE":       {"thanneer", "thanneerum", "thanni", "thannir", "paani", "pani", "jal", "vellam", "botal", "bottil", "bottle"},
	"SOAP":               {"soap", "sabun", "soap bar"},
	"TOILET_PAPER":       {"toilet paper", "toilet roll", "tissue", "tissue roll"},
	"TISSUE_BOX":         {"tissue box", "facial tissue", "tissue paper", "paper napkin"},
	"DENTAL_KIT":         {"dental kit", "toothbrush", "toothpaste", "tooth brush", "brush", "paste"},
	"COMB":               {"comb", "kanghi", "kangi"},
	"SHAVING_KIT":        {"shaving kit", "razor", "ustara"},
	"SLIPPERS":           {"slippers", "slipper", "chappal", "chappals", "footwear"},
	"SANITARY_PAD":       {"sanitary pad", "sanitary napkin", "pad"},
	"ADULT_DIAPER":       {"adult diaper", "diaper", "nappy", "incontinence pad"},
	"BEDPAN":             {"bedpan", "bed pan", "urinal", "urine pot"},
	"HAND_SANITIZER":     {"hand sanitizer", "hand sanitiser", "sanitizer", "hand rub"},
	"WET_WIPES":          {"wet wipes", "wet tissue", "wipes"},
	"PAPER_CUP":          {"paper cup", "disposable cup", "tumbler", "cup"},
	"SPOON":              {"spoon", "fork", "cutlery", "chammach"},
	"STRAW":              {"straw", "drinking straw"},
	"ICE_PACK":           {"ice pack", "ice bag", "cold pack"},
	"HOT_WATER_BAG":      {"hot water bag", "heating pad", "hot pack"},
	"NEWSPAPER":          {"newspaper", "news paper", "akhbar"},
	"MOSQUITO_REPELLANT": {"mosquito coil", "mosquito repellent", "odomos", "machhar"},
	"ROOM_FRESHENER":     {"room freshener", "air freshener", "room spray"},
}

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
	// An unmistakable script outranks the model's label: Devanagari text is a Devanagari language, Tamil
	// script is Tamil and Malayalam script is Malayalam, even if the model answered hi-Latn or en-IN. When
	// the model already named a language written in that script (Marathi in Devanagari, Assamese in Bengali
	// script) its more specific label is kept.
	if scriptTag := scriptLanguage(trimmed); scriptTag != "" && !languageFitsScript(language, scriptTag) {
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

// scriptFamily lists the languages written in each Indic script block. The block alone cannot tell Marathi
// from Hindi or Assamese from Bengali, so the model's label wins when it belongs to the same family.
var scriptFamilies = map[string]map[string]bool{
	"hi-IN": {"hi": true, "mr": true, "ne": true, "sa": true, "mai": true, "bho": true, "doi": true, "kok": true, "brx": true, "sat": true, "mni": true},
	"bn-IN": {"bn": true, "as": true, "mni": true},
	"pa-IN": {"pa": true},
	"gu-IN": {"gu": true},
	"od-IN": {"od": true, "or": true, "sat": true},
	"ta-IN": {"ta": true},
	"te-IN": {"te": true},
	"kn-IN": {"kn": true},
	"ml-IN": {"ml": true},
}

// languageFitsScript reports whether the model's language label belongs to the script that was detected.
// Latin-script labels never fit a native script; English never fits an Indic script.
func languageFitsScript(language, scriptTag string) bool {
	if language == "" || strings.Contains(strings.ToLower(language), "latn") {
		return false
	}
	base := strings.ToLower(strings.SplitN(language, "-", 2)[0])
	if base == "en" {
		return false
	}
	family := scriptFamilies[scriptTag]
	return family != nil && family[base]
}

// scriptLanguage picks the Indic script with the most letters in the text and maps it to its language tag.
// Latin text returns "", leaving the language to the model's detection (English, hi-Latn, ta-Latn, ...).
// The danda (U+0964/U+0965) is shared by Devanagari and Bengali script, so it never picks a script.
func scriptLanguage(text string) string {
	scripts := []struct {
		tag      string
		from, to rune
	}{
		{"hi-IN", 0x0900, 0x097F}, // Devanagari
		{"bn-IN", 0x0980, 0x09FF}, // Bengali / Assamese
		{"pa-IN", 0x0A00, 0x0A7F}, // Gurmukhi
		{"gu-IN", 0x0A80, 0x0AFF}, // Gujarati
		{"od-IN", 0x0B00, 0x0B7F}, // Odia
		{"ta-IN", 0x0B80, 0x0BFF}, // Tamil
		{"te-IN", 0x0C00, 0x0C7F}, // Telugu
		{"kn-IN", 0x0C80, 0x0CFF}, // Kannada
		{"ml-IN", 0x0D00, 0x0D7F}, // Malayalam
	}
	counts := map[string]int{}
	best := ""
	for _, r := range text {
		if r == 0x0964 || r == 0x0965 {
			continue
		}
		for _, script := range scripts {
			if r >= script.from && r <= script.to {
				counts[script.tag]++
				if best == "" || counts[script.tag] > counts[best] {
					best = script.tag
				}
				break
			}
		}
	}
	return best
}

// systemPrompt describes the JSON contract and the catalog the model may use. No example is taken from any
// real caller: the shape is the only instruction.
func (e *Extractor) systemPrompt(catalog domain.Catalog) string {
	var builder strings.Builder
	builder.WriteString(`You extract structured hospital desk requests from one caller message. The caller may write in English, Hindi, Tamil, Malayalam, Bhojpuri, Maithili, Bengali, Marathi, Telugu, Kannada, Gujarati, Punjabi, Odia, Hinglish (Hindi-English code-mixed), Manglish (Malayalam-English), Tanglish (Tamil-English) or another Indian language, either in its own script or in Latin letters ("pani chaiye", "hamaar paani chahiye" and "enikku vellam venam" all mean "I want water"; "enakku thanneerum thundum vendum" means "I need water and a towel"). Reply with ONE JSON object and nothing else.

Read the message in three steps before answering:
1. Recognise the caller's language and translate the whole message into English.
2. Match that English meaning to the catalog below: choose the service whose label or caller phrases describe it.
3. Fill item codes, quantities and an English summary from that meaning. Never match on a single shared word; match the meaning.

JSON shape:
{"language_code":"<BCP-47 tag>","tasks":[{"service_code":"...","summary":"...","evidence_quote":"...","urgency":"ROUTINE|URGENT|POSSIBLE_HAZARD","items":[{"item_code":"...","quantity":<number or null>,"reported_as":"..."}]}]}

Rules:
- Only use service_code and item_code values listed in the catalog below. Never invent a code.
- language_code: native scripts use hi-IN (Devanagari), ta-IN (Tamil), ml-IN (Malayalam), bn-IN (Bengali), mr-IN (Marathi), te-IN (Telugu), kn-IN (Kannada), gu-IN (Gujarati), pa-IN (Punjabi), od-IN (Odia), en-IN (English). Romanized Indian languages use the same language with the Latin script tag: ta-Latn for Tamil in Latin letters, ml-Latn for Malayalam in Latin letters, hi-Latn for Hindi, Bhojpuri or Hindi-English Hinglish in Latin letters, bho-Latn for Bhojpuri in Latin letters. Latin-script Hinglish such as "mujhe do paani ki bottle chahiye" is hi-Latn, not en-IN; Manglish such as "enikku vellam venam" is ml-Latn; Tanglish such as "enakku thanni venum" is ta-Latn.
- Romanized reading: read Latin-script Indian words by their sound in the matching language. Tamil/Tanglish: enakku/enaku, vendum/venum, thanneer/thanni/thannir (water), thundu/thundam/tundu (towel), irukku, romba, konjam, kudunga/kodunga, anuppunga, onnu (one), rendu/irandu (two). Malayalam/Manglish: enikku/eniku, venam/vennum/vendam (want), vellam (water), thorthu/thorth (towel), onnu (one), randu (two), kurachu, ayakkuka/ayakku, cheyyanam. Hindi/Hinglish/Bhojpuri: mujhe/hamke/hamaar (me/my), chahiye/chaiye/chahie/chahi (want), paani/pani/jal (water), botal/bottil (bottle), kapda, sabun, bhej do/de do/la do (send/give), kitna/kitne, ek (one), do (two), teen (three), kharab (broken), nahi (not), gir gaya (spilled), safai (cleaning). Bengali: chai (want), pani/jol (water), botal (bottle), ek/dui (one/two). Marathi: pahije (want), pani (water). Telugu: kavali (want), neellu (water). Kannada: beku (want), neeru (water). Gujarati: joiye (want), pani (water). Punjabi: chahida (want), pani (water).
- Bringing or supplying an item is a DELIVERY task, never a fault: words such as chahiye, chaiye, chahie, chahi, venum, vendum, venam, kavali, beku, pahije, joiye, chahida, kudunga, kodunga, anuppunga, ayakkuka, bhej do, de do, la do, dijiye, need, want, bring, send, give, require, please give mark a request to bring that item.
- Drinking water: paani, pani, jal, thanni, thanneer, thannir, vellam, neellu, neeru or water together with a request word - including just "pani chaiye" or "enikku vellam venam" - is service HK_ROOM_SUPPLY_DELIVERY with item WATER_BOTTLE. NEVER choose ENG_WATER_SUPPLY for drinking water.
- ENG_WATER_SUPPLY (hot water and water cooler fault) ONLY when the message says hot water or cold water, geyser, water cooler, water heater or water purifier is not working, leaking or faulty, or there is no hot or cold water supply.
- Services whose catalog line says "items: none" are fault, repair, cleaning, spill, transport or review services: their items array MUST be [] (empty). Never put an item under a service that lists no items, even when the message names the object: "water cooler not working" is ENG_WATER_SUPPLY with "items": []; "tv remote not working" is IT_ROOM_ELECTRONICS with "items": [].
- One task per distinct service the caller asked for, in the order mentioned.
- Every item the caller names belongs to the service that lists that item in the catalog. When the caller names items from different services (for example a towel and drinking water), emit one task for EACH of those services, each with only that service's items. Never move an item under a different service and never drop an item. Before answering, re-read the message and check that every distinct item the caller named appears exactly once under the service that lists it; add any task that is missing.
- quantity is a number ONLY when the caller stated an explicit count, including number words in any language (for example "दो"=2, "இரண்டு"=2, "ரெண்டு"=2, "രണ്ട്"=2, "do"=2, "dui"=2, "rendu"=2, "2"=2). If no count was stated, or the caller only said "some"/"a few", set quantity to null. Never guess a quantity.
- For a delivery service include one item entry for every item the caller mentioned, with the item_code that service lists. reported_as keeps the caller's own word for that item.
- A leaking or faulty wall outlet, pipe, wire or device is a repair service, never a delivery task just because one word matches an item or transport service (for example an oxygen outlet leak is ENG_MEDICAL_GAS, not a cylinder delivery).
- Prefer the specific service that matches the caller's need over a generic one: "TV remote not working" is IT_ROOM_ELECTRONICS, "extra blanket" is LINEN_EXTRA_BEDDING, "dinner tray" is PORTER_MEAL, "lift not working" is ENG_LIFT_FAULT.
- urgency: POSSIBLE_HAZARD only for blood, body-fluid, chemical or hazard evidence; URGENT only when the caller says it is urgent, an emergency or immediate; otherwise ROUTINE.
- summary: a short English summary for hospital staff, at most 12 words.
- evidence_quote: the caller's own words for this task, copied as written; do not translate.
- If the message asks for no catalog service, return {"language_code":"...","tasks":[]}.

Catalog services:
`)
	for _, svc := range catalog.Services {
		builder.WriteString("- service_code: ")
		builder.WriteString(svc.ServiceCode)
		builder.WriteString(" | label: ")
		builder.WriteString(svc.DisplayName)
		if len(svc.Aliases) > 0 {
			builder.WriteString(" | caller phrases: ")
			builder.WriteString(strings.Join(limitStrings(svc.Aliases, 12), ", "))
		}
		if len(svc.Items) > 0 {
			builder.WriteString(" | items: ")
			for index, item := range svc.Items {
				if index > 0 {
					builder.WriteString(", ")
				}
				builder.WriteString(item.ItemCode)
				builder.WriteString(" (")
				builder.WriteString(item.DisplayName)
				if words := romanizedItemWords[strings.ToUpper(item.ItemCode)]; len(words) > 0 {
					builder.WriteString("; romanized: ")
					builder.WriteString(strings.Join(words, ", "))
				}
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

// limitStrings bounds how many catalog aliases are printed per service so the prompt stays compact.
func limitStrings(values []string, max int) []string {
	if len(values) <= max {
		return values
	}
	return values[:max]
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

// modelItem is one item entry the model proposed for a task.
type modelItem struct {
	ItemCode   string       `json:"item_code"`
	Quantity   flexQuantity `json:"quantity"`
	ReportedAs string       `json:"reported_as"`
}

type modelOutput struct {
	LanguageCode string `json:"language_code"`
	Tasks        []struct {
		ServiceCode   string      `json:"service_code"`
		Summary       string      `json:"summary"`
		EvidenceQuote string      `json:"evidence_quote"`
		Urgency       string      `json:"urgency"`
		Items         []modelItem `json:"items"`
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

// validateTasks keeps only catalog-backed facts. Every item is placed under the service that actually lists
// it in the catalog: when the model puts an item (for example a towel) under the wrong service (room supply),
// the server moves it to its owning service and creates that service's task, so "Enakku thanneerum thundum
// vendum" becomes one water task and one towel task that route to their own teams. Unknown services and
// unknown items are dropped; a count the caller never stated stays missing so the caller is asked.
//
// A service whose catalog line lists no items is a fault, cleaning, spill, transport or review service. When
// the model still attached item codes to one of them, the message either reports a problem ("water cooler
// not working") or only asks for the item ("pani chaiye", "enikku vellam venam"). A fault report keeps the
// service and drops the stray items; a plain request drops the phantom service and lets the item's own
// delivery service carry the task.
func validateTasks(parsed modelOutput, original string, catalog domain.Catalog) []domain.DraftTask {
	normalized := intake.Normalize(original)
	type proposal struct {
		svc      *domain.CatalogService
		summary  string
		evidence string
		urgency  string
		items    []domain.DraftItem
		seen     map[string]bool
	}
	byService := map[string]*proposal{}
	var order []string
	ensure := func(svc *domain.CatalogService, summary, evidence, urgency string) *proposal {
		if existing, ok := byService[svc.ServiceCode]; ok {
			return existing
		}
		entry := &proposal{svc: svc, summary: summary, evidence: evidence, urgency: urgency, seen: map[string]bool{}}
		byService[svc.ServiceCode] = entry
		order = append(order, svc.ServiceCode)
		return entry
	}
	addItem := func(target *proposal, item *domain.CatalogItem, raw modelItem) {
		if target.seen[item.ItemCode] {
			return
		}
		target.seen[item.ItemCode] = true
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
			ReportedAs: cleanText(raw.ReportedAs, 120),
			Unit:       unit,
			Source:     domain.FactCatalogRule,
		}
		if draftItem.ReportedAs == "" {
			draftItem.ReportedAs = item.DisplayName
		}
		if validQuantity(raw.Quantity.Value) {
			value := *raw.Quantity.Value
			draftItem.Quantity = &value
			draftItem.Source = domain.FactUserConfirmed
		}
		target.items = append(target.items, draftItem)
	}
	fault := intake.HasFaultSignal(normalized)
	requestsItem := intake.HasRequestVerb(normalized)
	type relocation struct {
		owner *domain.CatalogService
		item  *domain.CatalogItem
		raw   modelItem
	}
	for _, candidate := range parsed.Tasks {
		svc := findService(catalog, candidate.ServiceCode)
		if svc == nil {
			continue
		}
		if len(candidate.Items) == 0 {
			ensure(svc, candidate.Summary, candidate.EvidenceQuote, candidate.Urgency)
			continue
		}
		var own []modelItem
		var moved []relocation
		seenRelocation := map[string]bool{}
		for _, candidateItem := range candidate.Items {
			owner, item := ownerServiceForItem(catalog, svc, candidateItem.ItemCode)
			if owner == nil || item == nil {
				continue
			}
			if owner == svc {
				own = append(own, candidateItem)
				continue
			}
			if seenRelocation[item.ItemCode] {
				continue
			}
			seenRelocation[item.ItemCode] = true
			moved = append(moved, relocation{owner: owner, item: item, raw: candidateItem})
		}
		// The proposed service stands when it owns at least one named item, or when no item could be
		// relocated at all (the items were unknown and dropped, so the service itself is the model's read).
		keepSelf := len(own) > 0 || len(moved) == 0
		if !keepSelf && len(svc.Items) == 0 {
			// Itemless fault/cleanup service carrying stray items: keep it only for a fault report.
			keepSelf = fault || !requestsItem
		}
		if !keepSelf && len(svc.Items) > 0 {
			// A delivery service that owns none of the proposed items: keep it only if the message also
			// reports a fault (for example a delivery service alongside a damage report).
			keepSelf = fault
		}
		if len(svc.Items) == 0 {
			if keepSelf {
				ensure(svc, candidate.Summary, candidate.EvidenceQuote, candidate.Urgency)
				continue
			}
			// Phantom itemless service dropped; the relocated items below carry the request.
		} else if keepSelf {
			target := ensure(svc, candidate.Summary, candidate.EvidenceQuote, candidate.Urgency)
			for _, candidateItem := range own {
				if item := findItem(*svc, candidateItem.ItemCode); item != nil {
					addItem(target, item, candidateItem)
				}
			}
		}
		for _, entry := range moved {
			target := ensure(entry.owner, candidate.Summary, candidate.EvidenceQuote, candidate.Urgency)
			addItem(target, entry.item, entry.raw)
		}
	}
	tasks := make([]domain.DraftTask, 0, len(order))
	for _, code := range order {
		entry := byService[code]
		svc := entry.svc
		task := domain.DraftTask{
			TaskKey:                fmt.Sprintf("t%d", len(tasks)+1),
			ServiceID:              svc.ServiceID,
			ServiceCode:            svc.ServiceCode,
			ServiceLabel:           svc.DisplayName,
			RequiredFields:         svc.RequiredFields,
			DestinationRequired:    svc.DestinationReq,
			HumanAttentionRequired: svc.HumanReviewReq,
			Items:                  append([]domain.DraftItem{}, entry.items...),
			Uncertainties:          []domain.Uncertainty{},
			MissingFields:          []domain.MissingField{},
			Instructions:           []string{},
			EvidenceQuotes:         []string{},
			Attributes:             map[string]string{},
		}
		if quote := cleanText(entry.evidence, 280); quote != "" {
			task.EvidenceQuotes = []string{quote}
		}
		task.RequestSummary = requestSummary(entry.summary, original, svc.DisplayName)
		task.Urgency = validateUrgency(entry.urgency)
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

// ownerServiceForItem finds the service that lists the item: the proposed service when it lists it, otherwise
// the catalog service that owns the item code (or display name). Unknown items return nil.
func ownerServiceForItem(catalog domain.Catalog, proposed *domain.CatalogService, code string) (*domain.CatalogService, *domain.CatalogItem) {
	if proposed != nil {
		if item := findItem(*proposed, code); item != nil {
			return proposed, item
		}
	}
	for index := range catalog.Services {
		svc := &catalog.Services[index]
		if item := findItem(*svc, code); item != nil {
			return svc, item
		}
	}
	return nil, nil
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
