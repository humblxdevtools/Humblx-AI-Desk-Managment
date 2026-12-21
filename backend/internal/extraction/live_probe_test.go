package extraction

import (
	"context"
	"os"
	"testing"

	"localhost/deskfirework/internal/config"
	"localhost/deskfirework/internal/provider"
	"localhost/deskfirework/internal/store"
)

func TestLiveExtractionProbe(t *testing.T) {
	if os.Getenv("EXTRACTION_PROBE") != "1" {
		t.Skip("set EXTRACTION_PROBE=1 to print the raw model answer")
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	st, err := store.Open(cfg.DatabaseURL)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	defer st.Close()
	ctx := context.Background()
	siteID, err := st.SiteID(ctx, cfg.SyntheticSiteCode)
	if err != nil {
		t.Fatalf("site: %v", err)
	}
	catalog, err := st.Catalog(ctx, siteID)
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	adapter := provider.NewSarvam(cfg.Sarvam.APIKey, cfg.Sarvam.BaseURL, cfg.Sarvam.STTModel, cfg.Sarvam.TTSModel, cfg.Sarvam.TTSSpeaker, cfg.Sarvam.TTSLanguage).WithChatModel(cfg.Sarvam.ChatModel)
	extractor := New(func(ctx context.Context, system, user string) (string, string, error) {
		result, err := adapter.Chat(ctx, system, user)
		if err != nil {
			return "", "", err
		}
		return result.Content, result.RequestID, nil
	}, cfg.Sarvam.ChatModel)
	text := os.Getenv("EXTRACTION_PROBE_TEXT")
	if text == "" {
		text = "Enakku thanneerum thundum vendum"
	}
	content, _, err := extractor.chat(ctx, extractor.systemPrompt(catalog), userPrompt(text))
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	t.Logf("RAW:\n%s", content)
}
