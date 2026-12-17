// Package domain holds the shared wire and storage types for the intake pipeline.
package domain

const (
	SchemaVersion  = "1.0.0"
	CatalogVersion = "synthetic-1"
)

type IntakeChannel string

const (
	ChannelDeskTyping  IntakeChannel = "DESK_TYPING"
	ChannelQRText      IntakeChannel = "QR_TEXT"
	ChannelQRRecording IntakeChannel = "QR_RECORDING"
	ChannelQRCall      IntakeChannel = "QR_CALL"
)

type Readiness string

const (
	ReadinessNoAction       Readiness = "NO_ACTION"
	ReadinessNeedsClarify   Readiness = "NEEDS_CLARIFICATION"
	ReadinessNeedsReview    Readiness = "NEEDS_REVIEW"
	ReadinessReadyToConfirm Readiness = "READY_TO_CONFIRM"
	ReadinessReadyToCommit  Readiness = "READY_TO_COMMIT"
)

type FactTag string

const (
	FactModelCandidate  FactTag = "MODEL_CANDIDATE"
	FactUserConfirmed   FactTag = "USER_CONFIRMED"
	FactTrustedContext  FactTag = "TRUSTED_CONTEXT"
	FactCatalogRule     FactTag = "CATALOG_RESOLUTION"
	FactInferredDefault FactTag = "INFERRED_DEFAULT"
)

// LocationRef is a location reference inside a draft: a resolved catalog location or reported text.
type LocationRef struct {
	LocationID    string  `json:"location_id"`
	Label         string  `json:"label"`
	ReportedLabel string  `json:"reported_label"`
	Source        FactTag `json:"source"`
}

type DraftItem struct {
	ItemID     string   `json:"item_id"`
	ItemCode   string   `json:"item_code"`
	Name       string   `json:"name"`
	ReportedAs string   `json:"reported_as"`
	Quantity   *float64 `json:"quantity"`
	Unit       string   `json:"unit"`
	Source     FactTag  `json:"source"`
}

// MissingField names one required field that still blocks readiness.
type MissingField struct {
	Field   string `json:"field"`
	TaskKey string `json:"task_key"`
	Reason  string `json:"reason"`
}

// Question is the single blocking question the caller sees next.
type Question struct {
	TaskKey   string `json:"task_key"`
	Path      string `json:"path"`
	Field     string `json:"field"`
	Reason    string `json:"reason"`
	Fallback  string `json:"fallback"`
	ItemIndex int    `json:"item_index,omitempty"`
	CopyKey   string `json:"copy_key,omitempty"`
	ItemName  string `json:"item_name,omitempty"`
}

type Uncertainty struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

type DraftTask struct {
	TaskKey                string            `json:"task_key"`
	ServiceID              string            `json:"service_id"`
	ServiceCode            string            `json:"service_code"`
	ServiceLabel           string            `json:"service_label"`
	RequestSummary         string            `json:"request_summary"`
	Items                  []DraftItem       `json:"items"`
	Attributes             map[string]string `json:"attributes,omitempty"`
	Urgency                string            `json:"urgency"`
	UrgencyJustification   string            `json:"urgency_justification,omitempty"`
	Destination            *LocationRef      `json:"destination"`
	RequiredFields         []string          `json:"required_fields"`
	MissingFields          []MissingField    `json:"missing_fields"`
	Uncertainties          []Uncertainty     `json:"uncertainties"`
	Instructions           []string          `json:"instructions"`
	EvidenceQuotes         []string          `json:"evidence_quotes"`
	HumanAttentionRequired bool              `json:"human_attention_required"`
	DestinationRequired    bool              `json:"destination_required"`
}

// Attachment is a caller-supplied recording or photo bound to the draft before commit.
type Attachment struct {
	Kind        string `json:"kind"` // "recording" or "photo"
	ID          string `json:"id"`
	Label       string `json:"label"`
	MediaType   string `json:"media_type"`
	ByteLength  int64  `json:"byte_length"`
	DurationMs  int    `json:"duration_ms,omitempty"`
	Width       int    `json:"width,omitempty"`
	Height      int    `json:"height,omitempty"`
	Caption     string `json:"caption,omitempty"`
	Transcript  string `json:"transcript_original,omitempty"`
	UploadedAt  string `json:"uploaded_at"`
	StoredBytes bool   `json:"stored_bytes"`
}

// Draft is the server-owned request document persisted as JSONB.
type Draft struct {
	DraftID            string         `json:"draft_id"`
	Revision           int            `json:"revision"`
	SchemaVersion      string         `json:"schema_version"`
	CatalogVersion     string         `json:"catalog_version"`
	SourceTranscript   string         `json:"source_transcript"`
	IntakeChannel      IntakeChannel  `json:"intake_channel"`
	Intent             string         `json:"intent"`
	Tasks              []DraftTask    `json:"tasks"`
	Location           *LocationRef   `json:"location"`
	RequiresRoomChoice bool           `json:"requires_room_confirmation"`
	ReceptionMode      bool           `json:"reception_mode"`
	ConfirmedRevision  *int           `json:"confirmed_revision"`
	Readiness          Readiness      `json:"readiness"`
	MissingFields      []MissingField `json:"missing_fields"`
	NextQuestion       *Question      `json:"next_question"`
	CommitAllowed      bool           `json:"commit_allowed"`
	ConversationState  []Turn         `json:"conversation_state"`
	Attachments        []Attachment   `json:"attachments"`
	Provenance         Provenance     `json:"provenance"`
}

type Turn struct {
	Role      string `json:"role"`
	Path      string `json:"path,omitempty"`
	Field     string `json:"field,omitempty"`
	Revision  int    `json:"revision"`
	Text      string `json:"text"`
	CreatedAt string `json:"created_at"`
}

type Provenance struct {
	Extractor string `json:"extractor"`
	Provider  string `json:"provider"`
	Model     string `json:"model"`
	Language  string `json:"language,omitempty"`
	Version   string `json:"version"`
}

type CatalogService struct {
	ServiceID      string
	ServiceCode    string
	DisplayName    string
	Aliases        []string
	RequiredFields []string
	DestinationReq bool
	HumanReviewReq bool
	TeamCode       string
	Items          []CatalogItem
}

type CatalogItem struct {
	ItemID       string
	ItemCode     string
	DisplayName  string
	Aliases      []string
	AllowedUnits []string
	ServiceCode  string
}

type Catalog struct {
	SiteID    string
	SiteCode  string
	CountUnit string
	Services  []CatalogService
	Locations []CatalogLocation
}

type CatalogLocation struct {
	LocationID string
	Code       string
	Label      string
	Aliases    []string
	Kind       string
	Zone       string
	Active     bool
}

type Receipt struct {
	TicketID      string `json:"ticket_id"`
	PublicRef     string `json:"public_ref"`
	RequestNumber int64  `json:"request_number"`
	Status        string `json:"status"`
	Summary       string `json:"summary"`
	Location      string `json:"location"`
	CreatedAt     string `json:"created_at"`
	TaskID        string `json:"task_id"`
	TeamLabel     string `json:"team_label,omitempty"`
	OwnerName     string `json:"owner_name,omitempty"`
	// Compound receipts share one group id with their index and total, so the caller can follow
	// "1 of 2" honestly.
	CompoundID    string        `json:"parent_compound_id,omitempty"`
	CompoundIndex int           `json:"compound_index,omitempty"`
	CompoundTotal int           `json:"compound_total,omitempty"`
	Items         []ReceiptItem `json:"items"`
}

type ReceiptItem struct {
	Name     string  `json:"name"`
	Quantity float64 `json:"quantity"`
	Unit     string  `json:"unit"`
}
