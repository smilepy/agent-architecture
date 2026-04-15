package plugins

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const pluginDirName = ".claw/plugins"

// InstallDir returns the plugin installation directory.
func InstallDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, pluginDirName)
}

// Install writes plugin metadata to the plugins directory.
func Install(meta *PluginMetadata) error {
	dir := InstallDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create plugin dir: %w", err)
	}
	path := filepath.Join(dir, meta.Name+".json")
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// Uninstall removes a plugin's metadata file.
func Uninstall(name string) error {
	path := filepath.Join(InstallDir(), name+".json")
	return os.Remove(path)
}

// LoadAll loads all plugin metadata files from the plugins directory.
func LoadAll() ([]*PluginMetadata, error) {
	dir := InstallDir()
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var metas []*PluginMetadata
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var m PluginMetadata
		if err := json.Unmarshal(data, &m); err != nil {
			continue
		}
		metas = append(metas, &m)
	}
	return metas, nil
}
