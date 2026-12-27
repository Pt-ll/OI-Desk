package plugins

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

type Manager struct {
	db          *sql.DB
	root        string
	dataRoot    string
	coreVersion string
}

type Record struct {
	PluginID, Version, InstallPath, ContentHash, ManifestJSON string
	Enabled                                                   bool
	InstalledAt, UpdatedAt                                    string
}

func (m *Manager) List(ctx context.Context) ([]Record, error) {
	rows, err := m.db.QueryContext(ctx, `SELECT plugin_id,version,install_path,content_hash,manifest_json,enabled,installed_at,updated_at FROM plugin_registry ORDER BY plugin_id`)
	if err != nil { return nil, err }
	defer rows.Close()
	var result []Record
	for rows.Next() { var item Record; var enabled int; if err := rows.Scan(&item.PluginID, &item.Version, &item.InstallPath, &item.ContentHash, &item.ManifestJSON, &enabled, &item.InstalledAt, &item.UpdatedAt); err != nil { return nil, err }; item.Enabled = enabled == 1; result = append(result, item) }
	return result, rows.Err()
}

func (m *Manager) AssetPath(ctx context.Context, pluginID, asset string) (string, error) {
	if !pluginIDPattern.MatchString(pluginID) { return "", fmt.Errorf("invalid plugin id") }
	var root string
	if err := m.db.QueryRowContext(ctx, `SELECT install_path FROM plugin_registry WHERE plugin_id=? AND enabled=1`, pluginID).Scan(&root); err != nil { return "", err }
	clean, err := safeJoin(root, asset); if err != nil { return "", err }
	info, err := os.Stat(clean); if err != nil || info.IsDir() { return "", os.ErrNotExist }
	return clean, nil
}

func NewManager(db *sql.DB, root, coreVersion string) (*Manager, error) {
	if db == nil || root == "" {
		return nil, errors.New("plugin manager requires database and root")
	}
	if coreVersion == "" {
		coreVersion = CoreVersion
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, fmt.Errorf("create plugin root: %w", err)
	}
	dataRoot := filepath.Join(filepath.Dir(root), "plugin-data")
	if err := os.MkdirAll(dataRoot, 0o700); err != nil {
		return nil, fmt.Errorf("create plugin data root: %w", err)
	}
	return &Manager{db: db, root: root, dataRoot: dataRoot, coreVersion: coreVersion}, nil
}

func (m *Manager) Install(ctx context.Context, packagePath string, grant func(Manifest) map[string]bool) (Record, error) {
	info, err := InspectZip(packagePath, m.coreVersion)
	if err != nil {
		return Record{}, err
	}
	data, err := os.ReadFile(packagePath)
	if err != nil {
		return Record{}, fmt.Errorf("read package: %w", err)
	}
	hash := sha256.Sum256(data)
	digest := hex.EncodeToString(hash[:])
	manifestJSON, err := json.Marshal(info.Manifest)
	if err != nil {
		return Record{}, err
	}
	tx, err := m.db.BeginTx(ctx, nil)
	if err != nil {
		return Record{}, fmt.Errorf("begin plugin install: %w", err)
	}
	defer tx.Rollback()
	var exists string
	err = tx.QueryRowContext(ctx, `SELECT plugin_id FROM plugin_registry WHERE plugin_id = ?`, info.Manifest.ID).Scan(&exists)
	if err == nil {
		return Record{}, fmt.Errorf("plugin %q is already installed", info.Manifest.ID)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Record{}, fmt.Errorf("check plugin registry: %w", err)
	}
	stage, err := os.MkdirTemp(m.root, ".install-")
	if err != nil {
		return Record{}, err
	}
	defer os.RemoveAll(stage)
	if err := extractZip(packagePath, stage); err != nil {
		return Record{}, err
	}
	destination := filepath.Join(m.root, info.Manifest.ID)
	if _, err := os.Stat(destination); err == nil {
		return Record{}, fmt.Errorf("plugin directory already exists: %s", destination)
	} else if !errors.Is(err, os.ErrNotExist) {
		return Record{}, err
	}
	if err := os.Rename(stage, destination); err != nil {
		return Record{}, fmt.Errorf("activate plugin directory: %w", err)
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(destination)
		}
	}()
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err = tx.ExecContext(ctx, `INSERT INTO plugin_registry(plugin_id,version,install_path,content_hash,manifest_json,enabled,installed_at,updated_at) VALUES(?,?,?,?,?,?,?,?)`, info.Manifest.ID, info.Manifest.Version, destination, digest, manifestJSON, 0, now, now); err != nil {
		return Record{}, fmt.Errorf("register plugin: %w", err)
	}
	grants := map[string]bool{}
	if grant != nil {
		grants = grant(info.Manifest)
	}
	for _, permission := range info.Manifest.Permissions {
		value := 0
		if grants[permission] {
			value = 1
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO plugin_permissions(plugin_id,permission,granted,updated_at) VALUES(?,?,?,?)`, info.Manifest.ID, permission, value, now); err != nil {
			return Record{}, fmt.Errorf("register permission: %w", err)
		}
	}
	if err = tx.Commit(); err != nil {
		return Record{}, fmt.Errorf("commit plugin install: %w", err)
	}
	return Record{PluginID: info.Manifest.ID, Version: info.Manifest.Version, InstallPath: destination, ContentHash: digest, ManifestJSON: string(manifestJSON), InstalledAt: now, UpdatedAt: now}, nil
}

func (m *Manager) SetEnabled(ctx context.Context, pluginID string, enabled bool) error {
	result, err := m.db.ExecContext(ctx, `UPDATE plugin_registry SET enabled=?, updated_at=? WHERE plugin_id=?`, boolInt(enabled), time.Now().UTC().Format(time.RFC3339Nano), pluginID)
	if err != nil {
		return fmt.Errorf("set plugin enabled: %w", err)
	}
	if count, _ := result.RowsAffected(); count != 1 {
		return fmt.Errorf("plugin %q not found", pluginID)
	}
	return nil
}

func (m *Manager) Uninstall(ctx context.Context, pluginID string, removeData bool) error {
	var installPath string
	if err := m.db.QueryRowContext(ctx, `SELECT install_path FROM plugin_registry WHERE plugin_id=?`, pluginID).Scan(&installPath); err != nil {
		return fmt.Errorf("find plugin: %w", err)
	}
	if err := m.db.QueryRowContext(ctx, `SELECT enabled FROM plugin_registry WHERE plugin_id=?`, pluginID).Scan(new(int)); err != nil {
		return err
	}
	if err := os.RemoveAll(installPath); err != nil {
		return fmt.Errorf("remove plugin files: %w", err)
	}
	if _, err := m.db.ExecContext(ctx, `DELETE FROM plugin_registry WHERE plugin_id=?`, pluginID); err != nil {
		return fmt.Errorf("remove plugin registry: %w", err)
	}
	if removeData {
		_ = os.RemoveAll(filepath.Join(m.dataRoot, pluginID))
	}
	return nil
}

func (m *Manager) HasPermission(ctx context.Context, pluginID, permission string) (bool, error) {
	var granted int
	err := m.db.QueryRowContext(ctx, `SELECT granted FROM plugin_permissions WHERE plugin_id=? AND permission=?`, pluginID, permission).Scan(&granted)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return granted == 1, nil
}

func (m *Manager) SetPermission(ctx context.Context, pluginID, permission string, granted bool) error {
	if _, ok := AllowedPermissions[permission]; !ok {
		return fmt.Errorf("unknown permission %q", permission)
	}
	result, err := m.db.ExecContext(ctx, `UPDATE plugin_permissions SET granted=?, updated_at=? WHERE plugin_id=? AND permission=?`, boolInt(granted), time.Now().UTC().Format(time.RFC3339Nano), pluginID, permission)
	if err != nil {
		return err
	}
	if count, _ := result.RowsAffected(); count != 1 {
		return fmt.Errorf("plugin permission not found")
	}
	return nil
}

func (m *Manager) StoragePath(pluginID string) (string, error) {
	if !pluginIDPattern.MatchString(pluginID) {
		return "", fmt.Errorf("invalid plugin id %q", pluginID)
	}
	root := filepath.Join(m.dataRoot, pluginID)
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", err
	}
	return root, nil
}

func (m *Manager) StorageSet(ctx context.Context, pluginID, key, value string) error {
	ok, err := m.HasPermission(ctx, pluginID, "storage")
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("permission denied: storage")
	}
	if err := validateStorageKey(key); err != nil {
		return err
	}
	root, err := m.StoragePath(pluginID)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, key+".json"), []byte(value), 0o600)
}

func (m *Manager) StorageGet(ctx context.Context, pluginID, key string) (string, error) {
	ok, err := m.HasPermission(ctx, pluginID, "storage")
	if err != nil {
		return "", err
	}
	if !ok {
		return "", fmt.Errorf("permission denied: storage")
	}
	if err := validateStorageKey(key); err != nil {
		return "", err
	}
	root, err := m.StoragePath(pluginID)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(filepath.Join(root, key+".json"))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func validateStorageKey(key string) error {
	if key == "" || filepath.Base(key) != key || key == "." || key == ".." {
		return fmt.Errorf("invalid storage key")
	}
	return nil
}

func extractZip(filename, destination string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil {
		return err
	}
	reader, err := zip.NewReader(file, stat.Size())
	if err != nil {
		return err
	}
	for _, entry := range reader.File {
		target, err := safeJoin(destination, entry.Name)
		if err != nil {
			return err
		}
		if entry.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o700); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}
		source, err := entry.Open()
		if err != nil {
			return err
		}
		output, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			source.Close()
			return err
		}
		_, copyErr := io.Copy(output, source)
		closeErr := output.Close()
		source.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func safeJoin(root, name string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(name))
	if filepath.IsAbs(clean) || clean == "." || clean == ".." || len(clean) >= 3 && clean[:3] == ".."+string(filepath.Separator) {
		return "", fmt.Errorf("unsafe archive path %q", name)
	}
	return filepath.Join(root, clean), nil
}
func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
