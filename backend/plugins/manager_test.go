package plugins

import (
	"archive/zip"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Pt-ll/OI-Desk/backend/database"
)

func TestManagerInstallEnablePermissionStorageAndUninstall(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "core.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := database.ApplyMigrations(ctx, db); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(t.TempDir(), "plugins")
	manager, err := NewManager(db, root, CoreVersion)
	if err != nil {
		t.Fatal(err)
	}
	packagePath := filepath.Join(t.TempDir(), "hello.zip")
	manifest := map[string]any{"id": "org.oidesk.hello", "name": "Hello", "version": "1.0.0", "entry": "index.html", "minCoreVersion": CoreVersion, "permissions": []string{"storage", "theme"}, "ai": map[string]any{"enabled": false, "capabilities": []string{}}}
	writeManagerZip(t, packagePath, manifest)
	record, err := manager.Install(ctx, packagePath, func(m Manifest) map[string]bool { return map[string]bool{"storage": true} })
	if err != nil {
		t.Fatal(err)
	}
	if record.Enabled {
		t.Fatal("new plugin must start disabled")
	}
	if ok, err := manager.HasPermission(ctx, record.PluginID, "storage"); err != nil || !ok {
		t.Fatalf("storage permission: %v %v", ok, err)
	}
	if ok, err := manager.HasPermission(ctx, record.PluginID, "theme"); err != nil || ok {
		t.Fatalf("theme permission: %v %v", ok, err)
	}
	if err := manager.StorageSet(ctx, record.PluginID, "note", `{"ok":true}`); err != nil {
		t.Fatal(err)
	}
	value, err := manager.StorageGet(ctx, record.PluginID, "note")
	if err != nil || value != `{"ok":true}` {
		t.Fatalf("storage value=%q err=%v", value, err)
	}
	if _, err := manager.StorageGet(ctx, record.PluginID, "../escape"); err == nil {
		t.Fatal("storage traversal accepted")
	}
	if err := manager.SetEnabled(ctx, record.PluginID, true); err != nil {
		t.Fatal(err)
	}
	path, err := manager.StoragePath(record.PluginID)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != record.PluginID {
		t.Fatalf("storage path %q", path)
	}
	if _, err := os.Stat(filepath.Join(record.InstallPath, "index.html")); err != nil {
		t.Fatal(err)
	}
	if err := manager.Uninstall(ctx, record.PluginID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(record.InstallPath); !os.IsNotExist(err) {
		t.Fatalf("plugin files remain: %v", err)
	}
	var count int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM plugin_registry`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("registry count=%d err=%v", count, err)
	}
}

func writeManagerZip(t *testing.T, filename string, manifest map[string]any) {
	t.Helper()
	file, err := os.Create(filename)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	data, _ := json.Marshal(manifest)
	entries := map[string][]byte{"manifest.json": data, "index.html": []byte("hello")}
	for name, content := range entries {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
