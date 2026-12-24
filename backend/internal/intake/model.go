package intake

import (
	"context"
	"strings"

	"localhost/deskfirework/internal/domain"
)

// ModelExtractorName is recorded as provenance when a model-backed extractor produced the tasks.
const ModelExtractorName = "sarvam-json-extractor"

// ModelProposal is what a model-backed extractor proposes for one piece of caller text. Tasks must already
// be validated against the catalog by the extractor; Language is the caller's BCP-47 tag when the provider
// detected one (for example hi-IN, ta-IN, ml-IN or hi-Latn for Latin-script Hinglish).
type ModelProposal struct {
	Tasks     []domain.DraftTask
	Language  string
	Provider  string
	Model     string
	RequestID string
}

// ModelExtractor is the hook the store calls for a new draft when an AI provider is configured. An error
// (provider down, budget exceeded, unusable answer) makes the store keep the deterministic catalog rules.
type ModelExtractor func(ctx context.Context, text string, catalog domain.Catalog) (ModelProposal, error)

// ApplyHints applies desk-stated priority and instructions to extracted tasks, whichever extractor made them.
func ApplyHints(tasks []domain.DraftTask, hints Hints) { applyHints(tasks, hints) }

// NormalizeLanguageTag canonicalises a language tag so "hi-in", "hi_IN" or "HINDI" become "hi-IN", and
// "hinglish" or "hi-latn" become "hi-Latn". Blank input stays blank.
func NormalizeLanguageTag(raw string) string {
	trimmed := strings.TrimSpace(strings.ReplaceAll(raw, "_", "-"))
	if trimmed == "" {
		return ""
	}
	lowered := strings.ToLower(trimmed)
	switch lowered {
	case "hinglish", "hindi-english", "en-hi", "hi-latn", "hi-latn-in":
		return "hi-Latn"
	case "english", "en":
		return "en-IN"
	case "hindi", "hi":
		return "hi-IN"
	case "tamil", "ta":
		return "ta-IN"
	case "malayalam", "ml":
		return "ml-IN"
	case "telugu", "te":
		return "te-IN"
	case "kannada", "kn":
		return "kn-IN"
	case "bengali", "bn":
		return "bn-IN"
	case "marathi", "mr":
		return "mr-IN"
	case "gujarati", "gu":
		return "gu-IN"
	case "punjabi", "pa":
		return "pa-IN"
	case "odia", "od", "or":
		return "od-IN"
	case "assamese", "as":
		return "as-IN"
	case "urdu", "ur":
		return "ur-IN"
	case "bhojpuri", "bho":
		return "bho-IN"
	case "maithili", "mai":
		return "mai-IN"
	case "nepali", "ne":
		return "ne-IN"
	case "kashmiri", "ks":
		return "ks-IN"
	case "sindhi", "sd":
		return "sd-IN"
	case "konkani", "kok":
		return "kok-IN"
	case "dogri", "doi":
		return "doi-IN"
	case "manipuri", "mni":
		return "mni-IN"
	case "bodo", "brx":
		return "brx-IN"
	case "sanskrit", "sa":
		return "sa-IN"
	case "santali", "sat":
		return "sat-IN"
	case "spanish", "es":
		return "es"
	case "arabic", "ar":
		return "ar"
	}
	parts := strings.Split(trimmed, "-")
	if len(parts) == 0 || len(parts[0]) < 2 || len(parts[0]) > 3 {
		return ""
	}
	language := strings.ToLower(parts[0])
	if len(parts) == 1 {
		return language
	}
	script := ""
	region := ""
	for _, part := range parts[1:] {
		switch len(part) {
		case 4:
			script = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
		case 2, 3:
			region = strings.ToUpper(part)
		}
	}
	if language == "hi" && script == "Latn" {
		return "hi-Latn"
	}
	switch {
	case script != "" && region != "":
		return language + "-" + script + "-" + region
	case script != "":
		return language + "-" + script
	case region != "":
		return language + "-" + region
	default:
		return language
	}
}

// languageNames maps a canonical tag to the language name stored on the ticket (tickets.original_language).
// The bare language subtags are listed too, so romanized tags such as ta-Latn resolve to Tamil and ml-Latn to
// Malayalam while hi-Latn keeps its own name (Hinglish).
var languageNames = map[string]string{
	"en-IN": "English", "en": "English",
	"hi-IN": "Hindi", "hi-Latn": "Hinglish",
	"ta-IN": "Tamil", "ml-IN": "Malayalam", "te-IN": "Telugu", "kn-IN": "Kannada",
	"bn-IN": "Bengali", "mr-IN": "Marathi", "gu-IN": "Gujarati", "pa-IN": "Punjabi",
	"od-IN": "Odia", "as-IN": "Assamese", "ur-IN": "Urdu",
	"bho-IN": "Bhojpuri", "bho-Latn": "Bhojpuri",
	"mai-IN": "Maithili", "mai-Latn": "Maithili",
	"ne-IN": "Nepali", "ks-IN": "Kashmiri", "sd-IN": "Sindhi", "kok-IN": "Konkani",
	"doi-IN": "Dogri", "mni-IN": "Manipuri", "brx-IN": "Bodo", "sa-IN": "Sanskrit",
	"sat-IN": "Santali", "es": "Spanish", "ar": "Arabic",
	"ta": "Tamil", "ml": "Malayalam", "te": "Telugu", "kn": "Kannada",
	"bn": "Bengali", "mr": "Marathi", "gu": "Gujarati", "pa": "Punjabi",
	"od": "Odia", "as": "Assamese", "ur": "Urdu",
	"bho": "Bhojpuri", "mai": "Maithili",
}

// LanguageDisplayName maps a language tag to the ticket's original_language value. Blank input is English,
// because the caller copy and the catalog rules are English when nothing else was detected.
func LanguageDisplayName(tag string) string {
	canonical := NormalizeLanguageTag(tag)
	if canonical == "" {
		return "English"
	}
	if name, ok := languageNames[canonical]; ok {
		return name
	}
	if base, _, found := strings.Cut(canonical, "-"); found {
		if name, ok := languageNames[base]; ok {
			return name
		}
	}
	return canonical
}
