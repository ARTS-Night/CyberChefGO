package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// settings is what the web UI kept in localStorage.
type settings struct {
	Favourites  []string          `json:"favourites"`
	Recipes     map[string]string `json:"recipes"`
	Light       bool              `json:"light"`
	OpsWidth    int               `json:"opsWidth"`
	IOWidth     int               `json:"ioWidth"`
	InputHeight int               `json:"inputHeight"`
}

func defaultSettings() settings {
	return settings{
		Favourites: []string{"To_Base64", "From_Base64", "To_Hex", "From_Hex", "To_Hexdump", "From_Hexdump", "URL_Decode", "Regular_expression", "Entropy", "Fork", "Magic"},
		Recipes:    map[string]string{},
		OpsWidth:   280,
		IOWidth:    460,
	}
}

func settingsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "CyberChefGO", "settings.json")
}

func loadSettings(path string) (settings, error) {
	s := defaultSettings()
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) || path == "" {
		return s, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &s)
	}
	if err != nil {
		// Keep the unreadable file: the next save would otherwise destroy saved recipes.
		_ = os.Rename(path, path+".bak")
		return defaultSettings(), err
	}
	if s.Recipes == nil {
		s.Recipes = map[string]string{}
	}
	return s, nil
}

func saveSettings(path string, s settings) error {
	if path == "" {
		return errors.New("no settings directory")
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	// Write then rename so a crash never leaves a half-written recipe library.
	if err := os.WriteFile(path+".tmp", data, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}
