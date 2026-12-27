package ai

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

type ProviderConfig struct {
	ID, Name, ProviderType, BaseURL, APIMode, CredentialRef string
	Enabled                                                 bool
	ConfigJSON                                              string
}
type ModelConfig struct {
	ProviderID, ModelID, DisplayName, CapabilitiesJSON string
	Enabled                                            bool
}
type ConfigStore struct{ db *sql.DB }

func NewConfigStore(db *sql.DB) *ConfigStore { return &ConfigStore{db: db} }
func (s *ConfigStore) UpsertProvider(ctx context.Context, provider ProviderConfig) error {
	if provider.ID == "" || provider.Name == "" || provider.BaseURL == "" {
		return errors.New("provider id, name and base URL are required")
	}
	if provider.ConfigJSON == "" {
		provider.ConfigJSON = "{}"
	}
	if !json.Valid([]byte(provider.ConfigJSON)) {
		return errors.New("provider config is not valid JSON")
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.ExecContext(ctx, `INSERT INTO ai_providers(id,name,provider_type,base_url,api_mode,credential_ref,enabled,config_json,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET name=excluded.name,provider_type=excluded.provider_type,base_url=excluded.base_url,api_mode=excluded.api_mode,credential_ref=excluded.credential_ref,enabled=excluded.enabled,config_json=excluded.config_json,updated_at=excluded.updated_at`, provider.ID, provider.Name, provider.ProviderType, provider.BaseURL, provider.APIMode, provider.CredentialRef, boolInt(provider.Enabled), provider.ConfigJSON, now, now)
	return err
}
func (s *ConfigStore) ListProviders(ctx context.Context) ([]ProviderConfig, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,name,provider_type,base_url,api_mode,credential_ref,enabled,config_json FROM ai_providers ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []ProviderConfig
	for rows.Next() {
		var p ProviderConfig
		var enabled int
		if err := rows.Scan(&p.ID, &p.Name, &p.ProviderType, &p.BaseURL, &p.APIMode, &p.CredentialRef, &enabled, &p.ConfigJSON); err != nil {
			return nil, err
		}
		p.Enabled = enabled == 1
		result = append(result, p)
	}
	return result, rows.Err()
}
func (s *ConfigStore) DeleteProvider(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM ai_providers WHERE id=?`, id)
	return err
}
func (s *ConfigStore) UpsertModel(ctx context.Context, model ModelConfig) error {
	if model.ProviderID == "" || model.ModelID == "" {
		return errors.New("provider and model are required")
	}
	if model.CapabilitiesJSON == "" {
		model.CapabilitiesJSON = "[]"
	}
	if !json.Valid([]byte(model.CapabilitiesJSON)) {
		return errors.New("capabilities are not valid JSON")
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.ExecContext(ctx, `INSERT INTO ai_models(provider_id,model_id,display_name,capabilities_json,enabled,created_at,updated_at) VALUES(?,?,?,?,?,?,?) ON CONFLICT(provider_id,model_id) DO UPDATE SET display_name=excluded.display_name,capabilities_json=excluded.capabilities_json,enabled=excluded.enabled,updated_at=excluded.updated_at`, model.ProviderID, model.ModelID, model.DisplayName, model.CapabilitiesJSON, boolInt(model.Enabled), now, now)
	return err
}
func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
