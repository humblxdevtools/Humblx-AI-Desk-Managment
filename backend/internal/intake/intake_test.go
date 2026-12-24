package intake

import (
	"testing"

	"localhost/deskfirework/internal/domain"
)

func testCatalog() domain.Catalog {
	linen := domain.CatalogService{
		ServiceID: "svc-linen", ServiceCode: "LINEN_DELIVERY", DisplayName: "Linen delivery",
		Aliases: []string{"linen", "towel delivery"}, RequiredFields: []string{"location", "item", "quantity"},
		Items: []domain.CatalogItem{
			{ItemID: "item-towel", ItemCode: "TOWEL", DisplayName: "Towel", Aliases: []string{"towels", "towls"}, AllowedUnits: []string{"piece"}, ServiceCode: "LINEN_DELIVERY"},
		},
	}
	housekeeping := domain.CatalogService{
		ServiceID: "svc-supply", ServiceCode: "HK_ROOM_SUPPLY_DELIVERY", DisplayName: "Room supply delivery",
		Aliases: []string{"room supply"}, RequiredFields: []string{"location", "item", "quantity"},
		Items: []domain.CatalogItem{
			{ItemID: "item-soap", ItemCode: "SOAP", DisplayName: "Soap", Aliases: []string{"soap", "sabun"}, AllowedUnits: []string{"piece"}, ServiceCode: "HK_ROOM_SUPPLY_DELIVERY"},
		},
	}
	hvac := domain.CatalogService{
		ServiceID: "svc-ac", ServiceCode: "ENG_AC_REPAIR", DisplayName: "Air conditioning repair",
		Aliases:        []string{"ac repair", "air conditioner not cooling", "ac not working", "room too hot"},
		RequiredFields: []string{"location", "equipment"},
	}
	bio := domain.CatalogService{
		ServiceID: "svc-bio", ServiceCode: "HK_SPILL_BIO", DisplayName: "Biohazard spill",
		Aliases: []string{"blood spill"}, RequiredFields: []string{"location", "hazard_review"}, HumanReviewReq: true,
	}
	countUnit := "piece"
	return domain.Catalog{
		SiteID: "site-1", SiteCode: "p4-synthetic-demo", CountUnit: countUnit,
		Services: []domain.CatalogService{linen, housekeeping, hvac, bio},
		Locations: []domain.CatalogLocation{
			{LocationID: "loc-203", Code: "ROOM-203", Label: "Room 203", Aliases: []string{"203"}, Kind: "ROOM", Zone: "MAIN-LOWER", Active: true},
			{LocationID: "loc-204", Code: "ROOM-204", Label: "Room 204", Aliases: []string{"204"}, Kind: "ROOM", Zone: "MAIN-LOWER", Active: true},
			{LocationID: "loc-main2", Code: "MAIN-2", Label: "Demo Main · floor 2", Kind: "FLOOR", Zone: "MAIN-LOWER", Active: true},
			{LocationID: "loc-desk", Code: "GENERAL_DESK", Label: "General Desk", Kind: "SERVICE_POINT", Active: true},
		},
	}
}

func trustedRoom() *domain.LocationRef {
	return &domain.LocationRef{LocationID: "loc-203", Label: "Room 203", Source: domain.FactTrustedContext}
}

func newDraft(text string, channel domain.IntakeChannel, location *domain.LocationRef, catalog domain.Catalog) *domain.Draft {
	draft := &domain.Draft{
		DraftID:          "draft-1",
		Revision:         1,
		SchemaVersion:    domain.SchemaVersion,
		CatalogVersion:   domain.CatalogVersion,
		SourceTranscript: text,
		IntakeChannel:    channel,
		Intent:           "CREATE_REQUEST",
		Location:         location,
		Provenance:       domain.Provenance{Extractor: ExtractorName, Provider: "none", Model: "rules"},
	}
	draft.Tasks = Extract(text, catalog, channel)
	Evaluate(draft, catalog)
	return draft
}

func TestTypedRequestAsksQuantityOnly(t *testing.T) {
	catalog := testCatalog()
	draft := newDraft("Please bring towels", domain.ChannelQRText, trustedRoom(), catalog)

	if len(draft.Tasks) != 1 {
		t.Fatalf("want 1 task, got %d", len(draft.Tasks))
	}
	task := draft.Tasks[0]
	if task.ServiceCode != "LINEN_DELIVERY" {
		t.Fatalf("want LINEN_DELIVERY, got %s", task.ServiceCode)
	}
	if len(task.Items) != 1 || task.Items[0].Quantity != nil {
		t.Fatalf("plural wording must not supply a quantity: %+v", task.Items)
	}
	if draft.Readiness != domain.ReadinessNeedsClarify {
		t.Fatalf("want NEEDS_CLARIFICATION, got %s", draft.Readiness)
	}
	if draft.NextQuestion == nil || draft.NextQuestion.Field != "quantity" || draft.NextQuestion.CopyKey != "ask.quantity" {
		t.Fatalf("want a quantity question, got %+v", draft.NextQuestion)
	}
	if draft.NextQuestion.Fallback != "How many towel should we bring?" {
		t.Fatalf("unexpected question wording: %q", draft.NextQuestion.Fallback)
	}
	if draft.NextQuestion.Path != "items[0].quantity" {
		t.Fatalf("unexpected path: %q", draft.NextQuestion.Path)
	}
}

func TestNativeQuantityWordAndMisspellingAlias(t *testing.T) {
	catalog := testCatalog()
	draft := newDraft("need 2 towls pls in my room", domain.ChannelQRText, trustedRoom(), catalog)

	if len(draft.Tasks) != 1 || draft.Tasks[0].ServiceCode != "LINEN_DELIVERY" {
		t.Fatalf("misspelt alias must still resolve: %+v", draft.Tasks)
	}
	item := draft.Tasks[0].Items[0]
	if item.Quantity == nil || *item.Quantity != 2 {
		t.Fatalf("want quantity 2, got %+v", item.Quantity)
	}
	if item.Unit != "piece" {
		t.Fatalf("catalog must supply the unit, got %q", item.Unit)
	}
	if draft.Readiness != domain.ReadinessReadyToCommit || !draft.CommitAllowed {
		t.Fatalf("fixed-room typed request with complete facts must be ready to commit, got %s", draft.Readiness)
	}
}

func TestStockDepletionNeverInventsQuantity(t *testing.T) {
	catalog := testCatalog()
	draft := newDraft("Sabun khatam ho gaya hai", domain.ChannelQRText, trustedRoom(), catalog)

	if len(draft.Tasks) != 1 || draft.Tasks[0].ServiceCode != "HK_ROOM_SUPPLY_DELIVERY" {
		t.Fatalf("sabun must resolve to soap under the room-supply service: %+v", draft.Tasks)
	}
	item := draft.Tasks[0].Items[0]
	if item.Quantity != nil {
		t.Fatalf("depletion must leave quantity unknown, got %v", *item.Quantity)
	}
	if draft.NextQuestion == nil || draft.NextQuestion.Field != "quantity" {
		t.Fatalf("want exactly one quantity question, got %+v", draft.NextQuestion)
	}
	if len(draft.Tasks[0].Uncertainties) == 0 {
		t.Fatal("depletion should be recorded as an uncertainty")
	}
}

func TestAnswerClearsOnlyItsField(t *testing.T) {
	catalog := testCatalog()
	draft := newDraft("Please bring towels", domain.ChannelQRText, trustedRoom(), catalog)

	if err := ApplyAnswer(draft, Answer{Field: "quantity", TaskKey: "t1", Text: "2", Path: "items[0].quantity"}, catalog, "CALLER"); err != nil {
		t.Fatalf("answer rejected: %v", err)
	}
	if draft.Revision != 2 {
		t.Fatalf("want revision 2, got %d", draft.Revision)
	}
	if got := *draft.Tasks[0].Items[0].Quantity; got != 2 {
		t.Fatalf("want 2, got %v", got)
	}
	if draft.SourceTranscript != "Please bring towels" {
		t.Fatalf("original source must not change: %q", draft.SourceTranscript)
	}
	if draft.Readiness != domain.ReadinessReadyToCommit {
		t.Fatalf("want READY_TO_COMMIT after the last answer, got %s", draft.Readiness)
	}
	if len(draft.ConversationState) != 1 || draft.ConversationState[0].Revision != 2 {
		t.Fatalf("answer turn must be recorded once: %+v", draft.ConversationState)
	}
}

func TestUnsupportedAnswerIsRejected(t *testing.T) {
	catalog := testCatalog()
	draft := newDraft("Please bring towels", domain.ChannelQRText, trustedRoom(), catalog)

	for _, text := range []string{"about two", "several", "2 to 3", "-2", "many"} {
		if err := ApplyAnswer(draft, Answer{Field: "quantity", TaskKey: "t1", Text: text, Path: "items[0].quantity"}, catalog, "CALLER"); err == nil {
			t.Fatalf("answer %q must be rejected", text)
		}
		if draft.Revision != 1 {
			t.Fatalf("a rejected answer must not advance the revision, got %d", draft.Revision)
		}
	}
}

func TestRepairAsksNoItemCount(t *testing.T) {
	catalog := testCatalog()
	draft := newDraft("The AC is not cooling", domain.ChannelQRText, trustedRoom(), catalog)

	if len(draft.Tasks) != 1 || draft.Tasks[0].ServiceCode != "ENG_AC_REPAIR" {
		t.Fatalf("want the AC repair service: %+v", draft.Tasks)
	}
	if len(draft.Tasks[0].Items) != 0 {
		t.Fatalf("a repair must not gain delivery items: %+v", draft.Tasks[0].Items)
	}
	if draft.NextQuestion != nil {
		t.Fatalf("the equipment is named in the request, so nothing should be asked: %+v", draft.NextQuestion)
	}
	if draft.Readiness != domain.ReadinessReadyToCommit {
		t.Fatalf("want READY_TO_COMMIT, got %s", draft.Readiness)
	}
}

func TestCompoundRequestSplitsServices(t *testing.T) {
	catalog := testCatalog()
	draft := newDraft("Two towels and the AC is not cooling", domain.ChannelQRText, trustedRoom(), catalog)

	if len(draft.Tasks) != 2 {
		t.Fatalf("want two service tasks, got %d", len(draft.Tasks))
	}
	codes := map[string]bool{}
	for _, task := range draft.Tasks {
		codes[task.ServiceCode] = true
		if task.ServiceCode == "LINEN_DELIVERY" {
			if len(task.Items) != 1 || task.Items[0].Quantity == nil || *task.Items[0].Quantity != 2 {
				t.Fatalf("linen task must carry quantity 2: %+v", task.Items)
			}
		}
	}
	if !codes["LINEN_DELIVERY"] || !codes["ENG_AC_REPAIR"] {
		t.Fatalf("unexpected services: %+v", codes)
	}
	if draft.Readiness != domain.ReadinessReadyToCommit {
		t.Fatalf("both tasks are complete, want READY_TO_COMMIT, got %s", draft.Readiness)
	}
}

func TestGeneralDeskNeedsRegisteredRoomThenConfirmation(t *testing.T) {
	catalog := testCatalog()
	desk := &domain.LocationRef{LocationID: "loc-desk", Label: "General Desk", Source: domain.FactTrustedContext}

	draft := newDraft("Towels", domain.ChannelQRText, desk, catalog)
	draft.ReceptionMode = true
	draft.RequiresRoomChoice = true
	Evaluate(draft, catalog)

	if draft.NextQuestion == nil || draft.NextQuestion.CopyKey != "ask.quantity" {
		t.Fatalf("quantity must be asked before the room: %+v", draft.NextQuestion)
	}
	if err := ApplyAnswer(draft, Answer{Field: "quantity", TaskKey: "t1", Text: "2", Path: "items[0].quantity"}, catalog, "CALLER"); err != nil {
		t.Fatalf("quantity answer rejected: %v", err)
	}
	if draft.NextQuestion == nil || draft.NextQuestion.CopyKey != "ask.room" {
		t.Fatalf("want the registered-room question next, got %+v", draft.NextQuestion)
	}
	if draft.Readiness != domain.ReadinessNeedsClarify || draft.CommitAllowed {
		t.Fatalf("an unconfirmed reception request must not be committable, got %s", draft.Readiness)
	}

	// A floor code must not satisfy the delivery-room question.
	if err := ApplyAnswer(draft, Answer{Field: "location", TaskKey: "t1", Text: "MAIN-2"}, catalog, "CALLER"); err == nil {
		t.Fatal("a floor must be rejected as a delivery room")
	}
	if err := ApplyAnswer(draft, Answer{Field: "location", TaskKey: "t1", Text: "999"}, catalog, "CALLER"); err == nil {
		t.Fatal("an unknown room must be rejected")
	}
	if err := ApplyAnswer(draft, Answer{Field: "location", TaskKey: "t1", Text: "204"}, catalog, "CALLER"); err != nil {
		t.Fatalf("Room 204 must resolve: %v", err)
	}
	if draft.Readiness != domain.ReadinessReadyToConfirm {
		t.Fatalf("want READY_TO_CONFIRM after the corrected room, got %s", draft.Readiness)
	}
	if draft.CommitAllowed {
		t.Fatal("explicit confirmation is still required")
	}

	if err := Confirm(draft, draft.Revision); err != nil {
		t.Fatalf("confirm rejected: %v", err)
	}
	Evaluate(draft, catalog)
	if draft.Readiness != domain.ReadinessReadyToCommit || !draft.CommitAllowed {
		t.Fatalf("want READY_TO_COMMIT after confirmation, got %s", draft.Readiness)
	}

	// A later edit invalidates the confirmation.
	if err := ApplyAnswer(draft, Answer{Field: "quantity", TaskKey: "t1", Text: "3", Path: "items[0].quantity"}, catalog, "CALLER"); err != nil {
		t.Fatalf("correction rejected: %v", err)
	}
	if draft.Readiness != domain.ReadinessReadyToConfirm || draft.CommitAllowed {
		t.Fatalf("an edit must invalidate stale confirmation, got %s", draft.Readiness)
	}
}

func TestManualIntakeNeedsExplicitReview(t *testing.T) {
	catalog := testCatalog()
	draft := newDraft("2 towels", domain.ChannelDeskTyping, trustedRoom(), catalog)

	if draft.Readiness != domain.ReadinessNeedsReview || draft.CommitAllowed {
		t.Fatalf("manual intake must wait for review, got %s", draft.Readiness)
	}
	if err := Confirm(draft, draft.Revision+1); err == nil {
		t.Fatal("a stale confirmation revision must be refused")
	}
	if err := Confirm(draft, draft.Revision); err != nil {
		t.Fatalf("confirm rejected: %v", err)
	}
	Evaluate(draft, catalog)
	if !draft.CommitAllowed {
		t.Fatalf("confirmed manual draft must be committable, got %s", draft.Readiness)
	}
}

func TestBiohazardFlagsHumanAttentionWithoutCallerQuestion(t *testing.T) {
	catalog := testCatalog()
	draft := newDraft("blood spill in the corridor", domain.ChannelQRText, trustedRoom(), catalog)

	if len(draft.Tasks) != 1 || draft.Tasks[0].ServiceCode != "HK_SPILL_BIO" {
		t.Fatalf("want the biohazard service: %+v", draft.Tasks)
	}
	if !draft.Tasks[0].HumanAttentionRequired {
		t.Fatal("biohazard work must be flagged for staff review")
	}
	if draft.NextQuestion != nil {
		t.Fatalf("hazard review is a staff flag, not a caller question: %+v", draft.NextQuestion)
	}
	if draft.Readiness != domain.ReadinessReadyToCommit {
		t.Fatalf("caller facts are complete, want READY_TO_COMMIT, got %s", draft.Readiness)
	}
}

func TestUrgencyClassification(t *testing.T) {
	cases := map[string]string{
		"please bring towels":       "ROUTINE",
		"this is urgent, water now": "URGENT",
		"blood on the floor":        "POSSIBLE_HAZARD",
		"need it asap":              "URGENT",
	}
	for text, want := range cases {
		if got := ClassifyUrgency(Normalize(text)); got != want {
			t.Fatalf("urgency for %q: want %s, got %s", text, want, got)
		}
	}
}

func TestLocationResolutionRejectsAmbiguity(t *testing.T) {
	catalog := testCatalog()
	catalog.Locations = append(catalog.Locations,
		domain.CatalogLocation{LocationID: "loc-annex203", Code: "ANNEX-ROOM-203", Label: "Annex Room 203", Kind: "ROOM", Active: true},
	)
	if _, err := ResolveLocation("203", nil, catalog, true); err == nil {
		t.Fatal("two rooms matching 203 must be reported as ambiguous")
	}
	if location, err := ResolveLocation("Room 204", nil, catalog, true); err != nil || location.LocationID != "loc-204" {
		t.Fatalf("exact label must resolve: %v %+v", err, location)
	}
	inactive := catalog
	inactive.Locations = []domain.CatalogLocation{{LocationID: "loc-999", Code: "ROOM-999", Label: "Room 999", Kind: "ROOM", Active: false}}
	if _, err := ResolveLocation("999", nil, inactive, true); err == nil {
		t.Fatal("an inactive room must not resolve")
	}
}

// Desk-stated fields win over the extractor: a hazard the staff recorded is never downgraded by wording, and
// the extractor never fills a priority back in over one the desk stated.
func TestDeskStatedPriorityAndInstructionsWin(t *testing.T) {
	catalog := testCatalog()
	text := "Please bring towels"

	guessed := Extract(text, catalog, domain.ChannelDeskTyping)
	if len(guessed) != 1 || guessed[0].Urgency != "ROUTINE" {
		t.Fatalf("plain wording must stay routine: %+v", guessed)
	}

	hinted := ExtractWithHints(text, catalog, domain.ChannelDeskTyping, Hints{
		Urgency:       "possible_hazard",
		Justification: "caller mentioned an exposed cable",
		Instructions:  "bring an extra mop bucket",
	})
	if len(hinted) != 1 {
		t.Fatalf("want 1 task, got %d", len(hinted))
	}
	if hinted[0].Urgency != "POSSIBLE_HAZARD" {
		t.Fatalf("desk-stated hazard must survive normalization: %q", hinted[0].Urgency)
	}
	if hinted[0].UrgencyJustification != "caller mentioned an exposed cable" {
		t.Fatalf("unexpected justification: %q", hinted[0].UrgencyJustification)
	}
	if len(hinted[0].Instructions) != 1 || hinted[0].Instructions[0] != "bring an extra mop bucket" {
		t.Fatalf("unexpected instructions: %+v", hinted[0].Instructions)
	}
	// The catalog still supplies the service and the item, so a hint never erases extracted facts.
	if hinted[0].ServiceCode != "LINEN_DELIVERY" || len(hinted[0].Items) != 1 {
		t.Fatalf("hints must not disturb extraction: %+v", hinted[0])
	}
}

// An empty hint changes nothing at all.
func TestEmptyHintsLeaveExtractionAlone(t *testing.T) {
	catalog := testCatalog()
	plain := Extract("Please bring towels", catalog, domain.ChannelDeskTyping)
	empty := ExtractWithHints("Please bring towels", catalog, domain.ChannelDeskTyping, Hints{Urgency: "  "})
	if len(plain) != len(empty) {
		t.Fatalf("want %d tasks, got %d", len(plain), len(empty))
	}
	if plain[0].Urgency != empty[0].Urgency || len(empty[0].Instructions) != 0 {
		t.Fatalf("empty hints must be a no-op: %+v vs %+v", plain[0], empty[0])
	}
}

// A caller answering a quantity question in Hindi, Tamil, Malayalam or Hinglish lands on the same count.
func TestParseQuantityTextLocalized(t *testing.T) {
	cases := []struct {
		text string
		want float64
	}{
		{"दो", 2}, {"दो।", 2}, {"२", 2}, {"एक", 1}, {"पांच", 5},
		{"இரண்டு", 2}, {"ரெண்டு", 2}, {"௨", 2},
		{"രണ്ട്", 2}, {"൨", 2}, {"മൂന്ന്", 3},
		{"do", 2}, {"ek", 1}, {"chaar", 4}, {"paanch", 5},
		{"rendu", 2}, {"onnu", 1}, {"randu", 2}, {"moonu", 3},
		{"two", 2}, {"2", 2},
	}
	for _, tc := range cases {
		got, ok := ParseQuantityText(tc.text)
		if !ok || got != tc.want {
			t.Errorf("ParseQuantityText(%q) = %v, %v; want %v, true", tc.text, got, ok, tc.want)
		}
	}
	for _, rejected := range []string{"", "some", "दो तीन", "about दो", "2 to 3", "دو"} {
		if _, ok := ParseQuantityText(rejected); ok {
			t.Errorf("ParseQuantityText(%q) must be rejected", rejected)
		}
	}
}

// A native-language quantity answer clears the missing field and keeps the original transcript untouched.
func TestLocalizedQuantityAnswerCompletesDraft(t *testing.T) {
	catalog := testCatalog()
	draft := newDraft("Please bring towels", domain.ChannelQRText, trustedRoom(), catalog)
	if draft.NextQuestion == nil || draft.NextQuestion.Field != "quantity" {
		t.Fatalf("want a quantity question, got %+v", draft.NextQuestion)
	}
	original := draft.SourceTranscript
	if err := ApplyAnswer(draft, Answer{Field: "quantity", TaskKey: "t1", Text: "ரெண்டு", Path: "items[0].quantity"}, catalog, "CALLER"); err != nil {
		t.Fatalf("localized answer: %v", err)
	}
	if draft.Readiness != domain.ReadinessReadyToCommit {
		t.Fatalf("want READY_TO_COMMIT after the answer, got %s", draft.Readiness)
	}
	if q := draft.Tasks[0].Items[0].Quantity; q == nil || *q != 2 {
		t.Fatalf("want quantity 2, got %v", q)
	}
	if draft.SourceTranscript != original {
		t.Fatal("an answer must never rewrite the original transcript")
	}
}

func TestLanguageTagsAndNames(t *testing.T) {
	cases := []struct {
		in, tag, name string
	}{
		{"hi-in", "hi-IN", "Hindi"},
		{"HINDI", "hi-IN", "Hindi"},
		{"hinglish", "hi-Latn", "Hinglish"},
		{"hi_latn", "hi-Latn", "Hinglish"},
		{"ta-IN", "ta-IN", "Tamil"},
		{"ml-IN", "ml-IN", "Malayalam"},
		{"en-IN", "en-IN", "English"},
		{"", "", "English"},
	}
	for _, tc := range cases {
		if got := NormalizeLanguageTag(tc.in); got != tc.tag {
			t.Errorf("NormalizeLanguageTag(%q) = %q, want %q", tc.in, got, tc.tag)
		}
		if got := LanguageDisplayName(tc.in); got != tc.name {
			t.Errorf("LanguageDisplayName(%q) = %q, want %q", tc.in, got, tc.name)
		}
	}
}

// Indic vowel signs and viramas survive Normalize, so "രണ്ട്" does not collapse into a different word.
func TestNormalizeKeepsCombiningMarks(t *testing.T) {
	if got := Normalize("രണ്ട്"); got != "രണ്ട്" {
		t.Fatalf("Malayalam word lost its virama: %q", got)
	}
	if got := Normalize("मुझे पीने के पानी की दो बोतलें चाहिए।"); got != "मुझे पीने के पानी की दो बोतलें चाहिए" {
		t.Fatalf("Hindi sentence was mangled: %q", got)
	}
}

// The enriched catalog adds repair, cleaning and logistics domains; InferAttributes must read their
// equipment and area words even when the phrase is at the very start of the caller sentence.
func TestEnrichedServiceAttributes(t *testing.T) {
	cases := []struct {
		text      string
		equipment string
		area      string
	}{
		{"Fire alarm is beeping near room 204", "Fire safety", "ROOM"},
		{"TV remote not working in room 204.", "TV", "ROOM"},
		{"Ventilator alarm is beeping in room 204", "Biomedical", "ROOM"},
		{"Water cooler leaking in the bathroom", "Plumbing", "BATHROOM"},
		{"Door lock not working", "Furniture", ""},
		{"Ups not working in room 203", "Power backup", "ROOM"},
		{"Cockroach problem", "", "ROOM"},
		{"Remove garbage", "", "ROOM"},
	}
	for _, tc := range cases {
		attrs := InferAttributes(Normalize(tc.text))
		if attrs == nil {
			attrs = map[string]string{}
		}
		if attrs["equipment"] != tc.equipment {
			t.Errorf("%q equipment: want %q, got %q", tc.text, tc.equipment, attrs["equipment"])
		}
		if attrs["area"] != tc.area {
			t.Errorf("%q area: want %q, got %q", tc.text, tc.area, attrs["area"])
		}
	}
}

// Rule extraction routes representative requests from the enriched catalog to their own services without
// asking for facts the caller already supplied.
func TestEnrichedCatalogRulesRouteNewServices(t *testing.T) {
	catalog := testCatalog()
	catalog.Services = append(catalog.Services,
		domain.CatalogService{
			ServiceID: "svc-pest", ServiceCode: "HK_PEST_CONTROL", DisplayName: "Pest control request",
			Aliases: []string{"pest control", "cockroach problem"}, RequiredFields: []string{"location", "area"},
		},
		domain.CatalogService{
			ServiceID: "svc-lift", ServiceCode: "ENG_LIFT_FAULT", DisplayName: "Lift and elevator fault",
			Aliases: []string{"lift not working", "elevator not working"}, RequiredFields: []string{"location", "equipment"},
		},
		domain.CatalogService{
			ServiceID: "svc-fire", ServiceCode: "ENG_FIRE_SAFETY", DisplayName: "Fire safety device fault",
			Aliases: []string{"fire alarm beeping", "smoke detector beeping"}, RequiredFields: []string{"location", "equipment"},
		},
	)
	cases := []struct {
		text, service, attribute, value string
	}{
		{"Cockroach problem in room 203", "HK_PEST_CONTROL", "area", "ROOM"},
		{"The lift is not working in room 203", "ENG_LIFT_FAULT", "equipment", "Lift"},
		{"Fire alarm is beeping in room 203", "ENG_FIRE_SAFETY", "equipment", "Fire safety"},
	}
	for _, tc := range cases {
		draft := newDraft(tc.text, domain.ChannelQRText, trustedRoom(), catalog)
		if len(draft.Tasks) != 1 || draft.Tasks[0].ServiceCode != tc.service {
			t.Fatalf("%q: want %s, got %+v", tc.text, tc.service, draft.Tasks)
		}
		if got := draft.Tasks[0].Attributes[tc.attribute]; got != tc.value {
			t.Fatalf("%q %s: want %q, got %q", tc.text, tc.attribute, tc.value, got)
		}
		if draft.Readiness != domain.ReadinessReadyToCommit {
			t.Fatalf("%q: want READY_TO_COMMIT, got %s (next %+v)", tc.text, draft.Readiness, draft.NextQuestion)
		}
	}
}

// Fire, sparking and chemical evidence is hazard evidence; a plain delivery stays routine.
func TestEnrichedHazardUrgency(t *testing.T) {
	cases := map[string]string{
		"fire alarm is beeping":       "POSSIBLE_HAZARD",
		"socket sparking in room 204": "POSSIBLE_HAZARD",
		"chemical spill in bathroom":  "POSSIBLE_HAZARD",
		"used syringe near the bed":   "ROUTINE",
		"bring dinner to room 203":    "ROUTINE",
		"urgent nurse for room 203":   "URGENT",
	}
	for text, want := range cases {
		if got := ClassifyUrgency(Normalize(text)); got != want {
			t.Errorf("urgency for %q: want %s, got %s", text, want, got)
		}
	}
}

// A request to bring an item and a report of a fault both mention catalog words; the helpers separate them.
func TestRequestVerbAndFaultSignal(t *testing.T) {
	requests := []string{
		"pani chaiye",
		"hamaar paani chahiye",
		"enikku vellam venam",
		"enakku thanni venum",
		"mujhe do bottle paani chahiye",
		"bring two towels to room 203",
		"mala udak pahije",
		"naaku neellu kavali",
		"hot water bag chahiye",
	}
	for _, text := range requests {
		normalized := Normalize(text)
		if !HasRequestVerb(normalized) {
			t.Errorf("request verb not detected in %q", text)
		}
		if HasFaultSignal(normalized) {
			t.Errorf("%q must not read as a fault", text)
		}
	}
	faults := []string{
		"water cooler not working",
		"paani gir gaya hai",
		"floor par paani gir gaya hai safai karwa do",
		"ac kharab hai",
		"tap leaking in room 203",
		"room is dirty please clean",
		"the ac is not cooling",
	}
	for _, text := range faults {
		if !HasFaultSignal(Normalize(text)) {
			t.Errorf("fault signal not detected in %q", text)
		}
	}
}

// Bhojpuri and the other regional languages canonicalise and keep a readable display name.
func TestRegionalLanguageTags(t *testing.T) {
	cases := map[string]string{
		"bhojpuri": "bho-IN",
		"bho":      "bho-IN",
		"bho-latn": "bho-Latn",
		"maithili": "mai-IN",
		"bn-in":    "bn-IN",
		"tamil":    "ta-IN",
		"hinglish": "hi-Latn",
		"manglish": "",
	}
	for raw, want := range cases {
		if got := NormalizeLanguageTag(raw); got != want {
			t.Errorf("tag for %q: want %q, got %q", raw, want, got)
		}
	}
	if got := LanguageDisplayName("bho-Latn"); got != "Bhojpuri" {
		t.Errorf("bho-Latn display name: %q", got)
	}
	if got := LanguageDisplayName("bho-IN"); got != "Bhojpuri" {
		t.Errorf("bho-IN display name: %q", got)
	}
	if got := LanguageDisplayName("bn-IN"); got != "Bengali" {
		t.Errorf("bn-IN display name: %q", got)
	}
}
