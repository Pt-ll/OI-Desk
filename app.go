package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Pt-ll/OI-Desk/backend/ai"
	foundation "github.com/Pt-ll/OI-Desk/backend/app"
	"github.com/Pt-ll/OI-Desk/backend/plugins"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx        context.Context
	foundation *foundation.Runtime
}

type SettingDTO struct {
	Key       string `json:"key"`
	ValueJSON string `json:"valueJson"`
	ValueType string `json:"valueType"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	initialized, err := foundation.Bootstrap(ctx, "OI-Desk", os.Getenv("OIDESK_DATA_DIR"))
	if err != nil {
		fmt.Printf("OI-Desk foundation initialization failed: %v\n", err)
	} else {
		a.foundation = initialized
		a.foundation.Logger.Info("application foundation initialized", "database", a.foundation.Paths.Database)
	}
	if os.Getenv("OIDESK_PHASE0_AUTO_EXIT") == "1" {
		go func() {
			select {
			case <-time.After(15 * time.Second):
				fmt.Println("PHASE0_WEBVIEW_TIMEOUT")
				runtime.Quit(ctx)
			case <-ctx.Done():
			}
		}()
	}
}

func (a *App) shutdown(_ context.Context) {
	if a.foundation != nil {
		if err := a.foundation.Close(); err != nil {
			fmt.Printf("OI-Desk foundation shutdown failed: %v\n", err)
		}
	}
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

func (a *App) GetSetting(key string) (SettingDTO, error) {
	if a.foundation == nil {
		return SettingDTO{}, errors.New("application foundation is not initialized")
	}
	setting, err := a.foundation.Settings.Get(a.ctx, key)
	if err != nil {
		return SettingDTO{}, err
	}
	return SettingDTO{Key: setting.Key, ValueJSON: setting.ValueJSON, ValueType: setting.ValueType, CreatedAt: setting.CreatedAt, UpdatedAt: setting.UpdatedAt}, nil
}

func (a *App) SetSetting(key, valueJSON, valueType string) error {
	if a.foundation == nil {
		return errors.New("application foundation is not initialized")
	}
	return a.foundation.Settings.Set(a.ctx, key, valueJSON, valueType)
}

func (a *App) DeleteSetting(key string) error {
	if a.foundation == nil {
		return errors.New("application foundation is not initialized")
	}
	return a.foundation.Settings.Delete(a.ctx, key)
}

func (a *App) PluginStorageGet(pluginID, key string) (string, error) {
	if a.foundation == nil || a.foundation.Plugins == nil {
		return "", errors.New("plugin runtime is not initialized")
	}
	return a.foundation.Plugins.StorageGet(a.ctx, pluginID, key)
}

func (a *App) PluginStorageSet(pluginID, key, value string) error {
	if a.foundation == nil || a.foundation.Plugins == nil {
		return errors.New("plugin runtime is not initialized")
	}
	return a.foundation.Plugins.StorageSet(a.ctx, pluginID, key, value)
}

func (a *App) InstallPlugin(packagePath string) (plugins.Record, error) {
	if a.foundation == nil || a.foundation.Plugins == nil {
		return plugins.Record{}, errors.New("plugin runtime is not initialized")
	}
	return a.foundation.Plugins.Install(a.ctx, packagePath, func(plugins.Manifest) map[string]bool { return map[string]bool{} })
}

func (a *App) SetPluginEnabled(pluginID string, enabled bool) error {
	if a.foundation == nil || a.foundation.Plugins == nil {
		return errors.New("plugin runtime is not initialized")
	}
	return a.foundation.Plugins.SetEnabled(a.ctx, pluginID, enabled)
}

func (a *App) SetPluginPermission(pluginID, permission string, granted bool) error {
	if a.foundation == nil || a.foundation.Plugins == nil {
		return errors.New("plugin runtime is not initialized")
	}
	return a.foundation.Plugins.SetPermission(a.ctx, pluginID, permission, granted)
}

func (a *App) UninstallPlugin(pluginID string, removeData bool) error {
	if a.foundation == nil || a.foundation.Plugins == nil {
		return errors.New("plugin runtime is not initialized")
	}
	return a.foundation.Plugins.Uninstall(a.ctx, pluginID, removeData)
}

func (a *App) ListAIProviders() ([]ai.ProviderConfig, error) {
	if a.foundation == nil {
		return nil, errors.New("application foundation is not initialized")
	}
	return a.foundation.AIConfig.ListProviders(a.ctx)
}
func (a *App) SaveAIProvider(provider ai.ProviderConfig) error {
	if a.foundation == nil {
		return errors.New("application foundation is not initialized")
	}
	return a.foundation.AIConfig.UpsertProvider(a.ctx, provider)
}
func (a *App) DeleteAIProvider(id string) error {
	if a.foundation == nil {
		return errors.New("application foundation is not initialized")
	}
	return a.foundation.AIConfig.DeleteProvider(a.ctx, id)
}
func (a *App) ListAIModels(providerID string) ([]ai.ModelConfig, error) {
	if a.foundation == nil {
		return nil, errors.New("application foundation is not initialized")
	}
	return a.foundation.AIConfig.ListModels(a.ctx, providerID)
}
func (a *App) SaveAIModel(model ai.ModelConfig) error {
	if a.foundation == nil {
		return errors.New("application foundation is not initialized")
	}
	return a.foundation.AIConfig.UpsertModel(a.ctx, model)
}
func (a *App) DeleteAIModel(providerID, modelID string) error {
	if a.foundation == nil {
		return errors.New("application foundation is not initialized")
	}
	return a.foundation.AIConfig.DeleteModel(a.ctx, providerID, modelID)
}
func (a *App) TestAIProvider(providerID, modelID string) error {
	if a.foundation == nil {
		return errors.New("application foundation is not initialized")
	}
	providers, err := a.foundation.AIConfig.ListProviders(a.ctx)
	if err != nil {
		return err
	}
	for _, cfg := range providers {
		if cfg.ID == providerID {
			parts := strings.SplitN(cfg.CredentialRef, "/", 2)
			if len(parts) != 2 {
				return errors.New("credential reference must be service/account")
			}
			provider, err := ai.NewOpenAICompatible(cfg.ID, cfg.BaseURL, parts[0], parts[1], ai.SystemCredentialStore{}, nil)
			if err != nil {
				return err
			}
			return provider.TestConnection(a.ctx, modelID)
		}
	}
	return errors.New("AI provider not found")
}

func (a *App) ListPlugins() ([]plugins.Record, error) {
	if a.foundation == nil || a.foundation.Plugins == nil {
		return nil, errors.New("plugin runtime is not initialized")
	}
	return a.foundation.Plugins.List(a.ctx)
}

// ReportFrontendProbe is a Phase 0 diagnostic, removed when Phase 1 begins.
func (a *App) ReportFrontendProbe(bindingOK bool, isolationOK bool) {
	fmt.Printf("PHASE0_WEBVIEW_RESULT binding=%t isolation=%t\n", bindingOK, isolationOK)
	if os.Getenv("OIDESK_PHASE0_AUTO_EXIT") == "1" {
		runtime.Quit(a.ctx)
	}
}
