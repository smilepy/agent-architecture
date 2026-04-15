package runtime

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Bootstrap initializes a new .claw project configuration in the given directory.
func Bootstrap(dir string) error {
	clawDir := filepath.Join(dir, ".claw")
	if err := os.MkdirAll(clawDir, 0o755); err != nil {
		return fmt.Errorf("create .claw dir: %w", err)
	}

	settingsPath := filepath.Join(clawDir, "settings.json")
	if _, err := os.Stat(settingsPath); err == nil {
		return fmt.Errorf("settings.json already exists at %s", settingsPath)
	}

	cfg := DefaultConfig()
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(settingsPath, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}

	fmt.Printf("Initialized .claw project at %s\n", clawDir)
	return nil
}
