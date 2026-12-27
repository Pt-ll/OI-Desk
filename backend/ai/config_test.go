package ai

import (
	"context"
	"github.com/Pt-ll/OI-Desk/backend/database"
	"path/filepath"
	"testing"
)

func TestConfigStoreProviderRoundTrip(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := database.ApplyMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	s := NewConfigStore(db)
	if err := s.UpsertProvider(ctx, ProviderConfig{ID: "fixture", Name: "Fixture", ProviderType: "openai-compatible", BaseURL: "http://localhost", APIMode: "chat-completions", CredentialRef: "credential:fixture", Enabled: true, ConfigJSON: "{}"}); err != nil {
		t.Fatal(err)
	}
	items, err := s.ListProviders(ctx)
	if err != nil || len(items) != 1 || items[0].CredentialRef != "credential:fixture" {
		t.Fatalf("items=%+v err=%v", items, err)
	}
	if err := s.DeleteProvider(ctx, "fixture"); err != nil {
		t.Fatal(err)
	}
}
