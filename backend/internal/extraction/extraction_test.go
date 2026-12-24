package extraction

import (
	"context"
	"errors"
	"strings"
	"testing"

	"localhost/deskfirework/internal/domain"
	"localhost/deskfirework/internal/intake"
)

func extractionCatalog() domain.Catalog {
	return domain.Catalog{
		SiteID:    "site-1",
		SiteCode:  "p4-synthetic-demo",
		CountUnit: "piece",
		Services: []domain.CatalogService{
			{
				ServiceID: "svc-linen", ServiceCode: "LINEN_DELIVERY", DisplayName: "Linen delivery",
				Aliases:        []string{"linen delivery", "fresh linen", "bedsheet change"},
				RequiredFields: []string{"location", "item", "quantity"},
				Items: []domain.CatalogItem{
					{ItemID: "item-towel", ItemCode: "TOWEL", DisplayName: "Towel", AllowedUnits: []string{"piece"}, ServiceCode: "LINEN_DELIVERY"},
				},
			},
			{
				ServiceID: "svc-supply", ServiceCode: "HK_ROOM_SUPPLY_DELIVERY", DisplayName: "Room supply delivery",
				RequiredFields: []string{"location", "item", "quantity"},
				Items: []domain.CatalogItem{
					{ItemID: "item-water", ItemCode: "WATER_BOTTLE", DisplayName: "Drinking water bottle", AllowedUnits: []string{"piece"}, ServiceCode: "HK_ROOM_SUPPLY_DELIVERY"},
				},
			},
			{
				ServiceID: "svc-ac", ServiceCode: "ENG_AC_REPAIR", DisplayName: "Air conditioning repair",
				RequiredFields: []string{"location", "equipment"},
			},
			{
				ServiceID: "svc-bio", ServiceCode: "HK_SPILL_BIO", DisplayName: "Biohazard spill",
				RequiredFields: []string{"location", "hazard_review"}, HumanReviewReq: true,
			},
		},
	}
}

func TestExtractValidatesModelProposal(t *testing.T) {
	catalog := extractionCatalog()
	var gotSystem, gotUser string
	chat := func(_ context.Context, system, user string) (string, string, error) {
		gotSystem, gotUser = system, user
		return "```json\n" + `{
  "language_code": "hi-in",
  "tasks": [{
    "service_code": "HK_ROOM_SUPPLY_DELIVERY",
    "summary": "Two drinking water bottles for the room",
    "evidence_quote": "मुझे पीने के पानी की दो बोतलें चाहिए।",
    "urgency": "ROUTINE",
    "items": [{"item_code": "WATER_BOTTLE", "quantity": 2, "reported_as": "पानी की बोतलें"}]
  }]
}` + "\n```", "req-1", nil
	}
	proposal, err := New(chat, "sarvam-105b").Extract(context.Background(), "मुझे पीने के पानी की दो बोतलें चाहिए।", catalog)
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if proposal.Provider != "sarvam" || proposal.Model != "sarvam-105b" || proposal.RequestID != "req-1" {
		t.Fatalf("provenance: %+v", proposal)
	}
	if proposal.Language != "hi-IN" {
		t.Fatalf("language tag: %q", proposal.Language)
	}
	if len(proposal.Tasks) != 1 {
		t.Fatalf("want one task, got %d", len(proposal.Tasks))
	}
	task := proposal.Tasks[0]
	if task.ServiceCode != "HK_ROOM_SUPPLY_DELIVERY" || task.ServiceLabel != "Room supply delivery" || task.ServiceID != "svc-supply" {
		t.Fatalf("service must come from the catalog: %+v", task)
	}
	if task.TaskKey != "t1" || task.Urgency != "ROUTINE" {
		t.Fatalf("task basics: %+v", task)
	}
	if task.RequestSummary != "Two drinking water bottles for the room" {
		t.Fatalf("summary: %q", task.RequestSummary)
	}
	if len(task.EvidenceQuotes) != 1 || task.EvidenceQuotes[0] != "मुझे पीने के पानी की दो बोतलें चाहिए।" {
		t.Fatalf("evidence must keep the caller's words: %+v", task.EvidenceQuotes)
	}
	if len(task.Items) != 1 {
		t.Fatalf("want one item, got %d", len(task.Items))
	}
	item := task.Items[0]
	if item.ItemID != "item-water" || item.ItemCode != "WATER_BOTTLE" || item.Name != "Drinking water bottle" || item.Unit != "piece" {
		t.Fatalf("item must come from the catalog: %+v", item)
	}
	if item.Quantity == nil || *item.Quantity != 2 || item.Source != domain.FactUserConfirmed {
		t.Fatalf("stated quantity must be user-confirmed: %+v", item)
	}
	if item.ReportedAs != "पानी की बोतलें" {
		t.Fatalf("reported_as: %q", item.ReportedAs)
	}
	// The prompt lists the catalog and the caller's message, and never asks the model to pick a worker.
	for _, want := range []string{"HK_ROOM_SUPPLY_DELIVERY", "WATER_BOTTLE", "Never guess a quantity", "Never invent a code", "caller phrases: linen delivery, fresh linen, bedsheet change"} {
		if !strings.Contains(gotSystem, want) {
			t.Errorf("system prompt must contain %q", want)
		}
	}
	if !strings.Contains(gotUser, "मुझे पीने के पानी की दो बोतलें चाहिए।") {
		t.Errorf("user prompt must carry the caller message: %q", gotUser)
	}
	if strings.Contains(strings.ToLower(gotSystem), "staff_id") || strings.Contains(strings.ToLower(gotSystem), "assign") {
		t.Error("the extraction prompt must not ask the model to choose a worker")
	}
}

func TestExtractDropsUnsupportedFactsAndKeepsUnstatedQuantities(t *testing.T) {
	catalog := extractionCatalog()
	content := `{
  "language_code": "ta-IN",
  "tasks": [
    {"service_code": "INVENTED_SERVICE", "summary": "Made up", "items": []},
    {"service_code": "linen_delivery", "summary": "Towel request", "urgency": "SUPER_URGENT", "items": [
      {"item_code": "INVENTED_ITEM", "quantity": 2},
      {"item_code": "TOWEL", "quantity": "2"}
    ]},
    {"service_code": "Linen delivery", "summary": "Duplicate", "items": [{"item_code": "TOWEL", "quantity": 9}]},
    {"service_code": "HK_ROOM_SUPPLY_DELIVERY", "summary": "Water", "items": [
      {"item_code": "WATER_BOTTLE", "quantity": null, "reported_as": "தண்ணீர் பாட்டில்"}
    ]},
    {"service_code": "HK_SPILL_BIO", "summary": "Blood spill", "urgency": "POSSIBLE_HAZARD", "items": []},
    {"service_code": "ENG_AC_REPAIR", "summary": "AC", "items": [{"item_code": "X", "quantity": 5000}]}
  ]
}`
	proposal, err := New(func(context.Context, string, string) (string, string, error) {
		return content, "req-2", nil
	}, "sarvam-105b").Extract(context.Background(), "தண்ணீர் வேண்டும்", catalog)
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if len(proposal.Tasks) != 4 {
		t.Fatalf("invented or duplicate services must be dropped, got %d tasks: %+v", len(proposal.Tasks), proposal.Tasks)
	}
	towel := proposal.Tasks[0]
	if towel.ServiceCode != "LINEN_DELIVERY" {
		t.Fatalf("service must resolve to the catalog code: %+v", towel)
	}
	if len(towel.Items) != 1 || towel.Items[0].ItemCode != "TOWEL" {
		t.Fatalf("invented items must be dropped: %+v", towel.Items)
	}
	if towel.Items[0].Quantity == nil || *towel.Items[0].Quantity != 2 {
		t.Fatalf("a numeric string count is still an explicit count: %+v", towel.Items[0].Quantity)
	}
	if towel.Urgency != "ROUTINE" {
		t.Fatalf("an invalid urgency must fall back to the text rules, got %q", towel.Urgency)
	}
	water := proposal.Tasks[1]
	if water.Items[0].Quantity != nil || water.Items[0].Source != domain.FactCatalogRule {
		t.Fatalf("a null quantity must stay unstated: %+v", water.Items[0])
	}
	if proposal.Tasks[2].ServiceCode != "HK_SPILL_BIO" || proposal.Tasks[2].Urgency != "POSSIBLE_HAZARD" {
		t.Fatalf("a valid urgency is kept: %+v", proposal.Tasks[2])
	}
	if !proposal.Tasks[2].HumanAttentionRequired {
		t.Fatalf("the catalog review flag must survive the model path: %+v", proposal.Tasks[2])
	}
	for _, task := range proposal.Tasks {
		if task.RequestSummary == "" {
			t.Errorf("every task needs a summary: %+v", task)
		}
	}
}

func TestServerRehomesItemsToTheirOwningService(t *testing.T) {
	catalog := extractionCatalog()
	// The model folded the towel into the room-supply task (as it does for "Enakku thanneerum thundum vendum");
	// the server moves the towel to the service that actually lists it and creates that service's task.
	content := `{"language_code":"ta-Latn","tasks":[{"service_code":"HK_ROOM_SUPPLY_DELIVERY","summary":"Caller requests water and towel","evidence_quote":"Enakku thanneerum thundum vendum","urgency":"ROUTINE","items":[{"item_code":"WATER_BOTTLE","quantity":null,"reported_as":"thanneerum"},{"item_code":"TOWEL","quantity":null,"reported_as":"thundum"}]}]}`
	proposal, err := New(func(context.Context, string, string) (string, string, error) {
		return content, "req-rehome", nil
	}, "sarvam-105b").Extract(context.Background(), "Enakku thanneerum thundum vendum", catalog)
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if len(proposal.Tasks) != 2 {
		t.Fatalf("water and towel must become two service tasks, got %d: %+v", len(proposal.Tasks), proposal.Tasks)
	}
	byService := map[string]domain.DraftTask{}
	for _, task := range proposal.Tasks {
		byService[task.ServiceCode] = task
	}
	towel, ok := byService["LINEN_DELIVERY"]
	if !ok || len(towel.Items) != 1 || towel.Items[0].ItemCode != "TOWEL" || towel.Items[0].Quantity != nil {
		t.Fatalf("towel must move to LINEN_DELIVERY without an invented quantity: %+v", towel)
	}
	water, ok := byService["HK_ROOM_SUPPLY_DELIVERY"]
	if !ok || len(water.Items) != 1 || water.Items[0].ItemCode != "WATER_BOTTLE" {
		t.Fatalf("water stays under room supply: %+v", water)
	}
	if proposal.Language != "ta-Latn" {
		t.Fatalf("romanized Tamil must keep ta-Latn, got %q", proposal.Language)
	}
}

func TestExtractRejectsNonJsonAndPropagatesProviderErrors(t *testing.T) {
	catalog := extractionCatalog()
	prose := New(func(context.Context, string, string) (string, string, error) {
		return "I think the caller wants towels.", "req-3", nil
	}, "sarvam-105b")
	if _, err := prose.Extract(context.Background(), "towels", catalog); err == nil {
		t.Fatal("prose without a JSON object must be rejected so the rules take over")
	}
	broken := New(func(context.Context, string, string) (string, string, error) {
		return `{"tasks": [`, "req-4", nil
	}, "sarvam-105b")
	if _, err := broken.Extract(context.Background(), "towels", catalog); err == nil {
		t.Fatal("malformed JSON must be rejected")
	}
	down := New(func(context.Context, string, string) (string, string, error) {
		return "", "", errors.New("provider down")
	}, "sarvam-105b")
	if _, err := down.Extract(context.Background(), "towels", catalog); err == nil {
		t.Fatal("a provider failure must be returned to the caller")
	}
}

func TestScriptOutranksModelLanguageLabel(t *testing.T) {
	catalog := extractionCatalog()
	proposal, err := New(func(context.Context, string, string) (string, string, error) {
		// The model mislabels Devanagari Hindi as Latin-script Hinglish; the script decides.
		return `{"language_code":"hi-Latn","tasks":[{"service_code":"HK_ROOM_SUPPLY_DELIVERY","summary":"Two water bottles","items":[{"item_code":"WATER_BOTTLE","quantity":2}]}]}`, "req-6", nil
	}, "sarvam-105b").Extract(context.Background(), "मुझे दो पानी की बोतल चाहिए", catalog)
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if proposal.Language != "hi-IN" {
		t.Fatalf("Devanagari text must be hi-IN, got %q", proposal.Language)
	}
	// Latin-script Hinglish keeps the model's hi-Latn label.
	hinglish, err := New(func(context.Context, string, string) (string, string, error) {
		return `{"language_code":"hi-Latn","tasks":[{"service_code":"HK_ROOM_SUPPLY_DELIVERY","summary":"Two water bottles","items":[{"item_code":"WATER_BOTTLE","quantity":2}]}]}`, "req-7", nil
	}, "sarvam-105b").Extract(context.Background(), "mujhe do paani ki bottle chahiye", catalog)
	if err != nil {
		t.Fatalf("extract hinglish: %v", err)
	}
	if hinglish.Language != "hi-Latn" {
		t.Fatalf("Latin-script Hinglish must stay hi-Latn, got %q", hinglish.Language)
	}
}

func TestRequestSummaryUsesCallerWordsWithoutModelSummary(t *testing.T) {
	catalog := extractionCatalog()
	proposal, err := New(func(context.Context, string, string) (string, string, error) {
		return `{"language_code":"ta-IN","tasks":[{"service_code":"HK_ROOM_SUPPLY_DELIVERY","summary":"","items":[{"item_code":"WATER_BOTTLE","quantity":2}]}]}`, "req-5", nil
	}, "sarvam-105b").Extract(context.Background(), "எனக்கு இரண்டு தண்ணீர் பாட்டில் வேண்டும்.", catalog)
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if got := proposal.Tasks[0].RequestSummary; got != "எனக்கு இரண்டு தண்ணீர் பாட்டில் வேண்டும்" {
		t.Fatalf("summary must fall back to the caller's own sentence, got %q", got)
	}
	if proposal.Language != "ta-IN" || intake.LanguageDisplayName(proposal.Language) != "Tamil" {
		t.Fatalf("language: %q", proposal.Language)
	}
}

// "pani chaiye" and "enikku vellam venam" ask for drinking water: when the model still names the water-cooler
// fault service while attaching WATER_BOTTLE, the server drops the phantom fault service and keeps the
// delivery task. A real fault report keeps the fault service and drops the stray item.
func TestWaterRequestDoesNotBecomeFaultOrPhantomTask(t *testing.T) {
	catalog := extractionCatalog()
	catalog.Services = append(catalog.Services, domain.CatalogService{
		ServiceID: "svc-water-fault", ServiceCode: "ENG_WATER_SUPPLY", DisplayName: "Hot water and water cooler fault",
		RequiredFields: []string{"location", "equipment"},
	})
	cases := []struct {
		name        string
		text        string
		content     string
		wantService string
		wantItems   []string
	}{
		{
			name:        "hinglish water request under fault service",
			text:        "pani chaiye",
			content:     `{"language_code":"hi-Latn","tasks":[{"service_code":"ENG_WATER_SUPPLY","summary":"Caller requested drinking water","evidence_quote":"pani chaiye","urgency":"ROUTINE","items":[{"item_code":"WATER_BOTTLE","quantity":null,"reported_as":"pani"}]}]}`,
			wantService: "HK_ROOM_SUPPLY_DELIVERY",
			wantItems:   []string{"WATER_BOTTLE"},
		},
		{
			name:        "manglish water request under fault service",
			text:        "enikku vellam venam",
			content:     `{"language_code":"ml-Latn","tasks":[{"service_code":"ENG_WATER_SUPPLY","summary":"Caller requested drinking water","evidence_quote":"enikku vellam venam","urgency":"ROUTINE","items":[{"item_code":"WATER_BOTTLE","quantity":null,"reported_as":"vellam"}]}]}`,
			wantService: "HK_ROOM_SUPPLY_DELIVERY",
			wantItems:   []string{"WATER_BOTTLE"},
		},
		{
			name:        "bhojpuri water request under wrong delivery service",
			text:        "hamaar paani chahiye",
			content:     `{"language_code":"hi-Latn","tasks":[{"service_code":"LINEN_DELIVERY","summary":"Caller requested water","items":[{"item_code":"WATER_BOTTLE","quantity":null,"reported_as":"paani"}]}]}`,
			wantService: "HK_ROOM_SUPPLY_DELIVERY",
			wantItems:   []string{"WATER_BOTTLE"},
		},
		{
			name:        "water cooler fault keeps fault service and drops stray item",
			text:        "water cooler not working",
			content:     `{"language_code":"en-IN","tasks":[{"service_code":"ENG_WATER_SUPPLY","summary":"Water cooler is not working","items":[{"item_code":"WATER_BOTTLE","quantity":null,"reported_as":"water cooler"}]}]}`,
			wantService: "ENG_WATER_SUPPLY",
			wantItems:   nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			proposal, err := New(func(context.Context, string, string) (string, string, error) {
				return tc.content, "req-water", nil
			}, "sarvam-105b").Extract(context.Background(), tc.text, catalog)
			if err != nil {
				t.Fatalf("extract: %v", err)
			}
			if len(proposal.Tasks) != 1 {
				t.Fatalf("want exactly one task, got %d: %+v", len(proposal.Tasks), proposal.Tasks)
			}
			task := proposal.Tasks[0]
			if task.ServiceCode != tc.wantService {
				t.Fatalf("want service %s, got %s (%+v)", tc.wantService, task.ServiceCode, task)
			}
			if len(task.Items) != len(tc.wantItems) {
				t.Fatalf("want %d items, got %d: %+v", len(tc.wantItems), len(task.Items), task.Items)
			}
			for i, code := range tc.wantItems {
				if task.Items[i].ItemCode != code {
					t.Fatalf("item %d: want %s, got %s", i, code, task.Items[i].ItemCode)
				}
			}
		})
	}
}

func TestPromptCarriesMultilingualDeliveryRules(t *testing.T) {
	catalog := extractionCatalog()
	var system string
	_, err := New(func(_ context.Context, s, _ string) (string, string, error) {
		system = s
		return `{"language_code":"hi-Latn","tasks":[]}`, "req", nil
	}, "sarvam-105b").Extract(context.Background(), "pani chaiye", catalog)
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	for _, want := range []string{
		"Bhojpuri", "Manglish", "translate the whole message into English",
		"HK_ROOM_SUPPLY_DELIVERY with item WATER_BOTTLE", "NEVER choose ENG_WATER_SUPPLY",
		`their items array MUST be [] (empty)`,
	} {
		if !strings.Contains(system, want) {
			t.Errorf("system prompt must contain %q", want)
		}
	}
}

// The danda (U+0964) is shared with Bengali script, so it must not turn a Bengali message into Hindi. The
// model's more specific label is kept when it belongs to the detected script (Marathi in Devanagari,
// Assamese in Bengali script), and a Latin label is overridden by the native script.
func TestScriptDetectionAndRegionalLabels(t *testing.T) {
	catalog := extractionCatalog()
	cases := []struct {
		name        string
		text        string
		contentLang string
		want        string
	}{
		{"bengali with danda keeps bn-IN", "আমার দুটি বোতল খাবার পানি দরকার।", "bn-IN", "bn-IN"},
		{"assamese label kept for bengali script", "মোক দুটা পানীৰ বটল লাগে", "as-IN", "as-IN"},
		{"marathi label kept for devanagari", "मला दोन पाण्याच्या बाटल्या पाहिजे", "mr-IN", "mr-IN"},
		{"devanagari overrides latin label", "हमरा पानी चाही", "hi-Latn", "hi-IN"},
		{"romanized stays latin", "hamaar paani chahiye", "hi-Latn", "hi-Latn"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			proposal, err := New(func(context.Context, string, string) (string, string, error) {
				return `{"language_code":"` + tc.contentLang + `","tasks":[]}`, "req-script", nil
			}, "sarvam-105b").Extract(context.Background(), tc.text, catalog)
			if err != nil {
				t.Fatalf("extract: %v", err)
			}
			if proposal.Language != tc.want {
				t.Fatalf("want language %q, got %q", tc.want, proposal.Language)
			}
		})
	}
}
