// Package config loads and saves AltShift settings.
package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	converter "AltShift/internal/convert"
)

// DefaultHotkey is used the first time the app runs.
const DefaultHotkey = "Ctrl+Alt+K"

// Conversion methods.
const (
	// MethodSelection copies the selected text, converts it and pastes it back (replacing the selection).
	MethodSelection = "selection"
	// MethodClipboard only converts the text that is already in the clipboard.
	MethodClipboard = "clipboard"
)

// Config holds all persisted settings.
type Config struct {
	Hotkey           string `json:"hotkey"`
	Mode             string `json:"mode"`     // auto | en2fa | fa2en
	Method           string `json:"method"`   // selection | clipboard
	Enabled          bool   `json:"enabled"`  // global hotkey active
	StartWithWindows bool   `json:"startWithWindows"`
	// ShiftAsLower treats Shift/caps as "ignored" when converting: text typed
	// with Caps Lock on (or while Shift was stuck) converts by the base key,
	// so "SALAM" becomes "سشمشئ" rather than the shifted Persian row. When
	// false, Shift is honoured literally (uppercase Latin -> shifted Persian).
	ShiftAsLower bool `json:"shiftAsLower"`
}

// Default returns the default configuration.
func Default() Config {
	return Config{
		Hotkey:           DefaultHotkey,
		Mode:             string(converter.ModeAuto),
		Method:           MethodSelection,
		Enabled:          true,
		StartWithWindows: false,
		ShiftAsLower:     false,
	}
}

// ConvertOptions returns the converter options implied by the config.
func (c Config) ConvertOptions() converter.Options {
	return converter.Options{IgnoreShift: c.ShiftAsLower}
}

// Normalize fixes up invalid or missing fields.
func (c *Config) Normalize() {
	def := Default()
	if c.Hotkey == "" {
		c.Hotkey = def.Hotkey
	}
	if !converter.ValidMode(converter.Mode(c.Mode)) {
		c.Mode = def.Mode
	}
	if c.Method != MethodSelection && c.Method != MethodClipboard {
		c.Method = def.Method
	}
}

// Dir returns the directory where AltShift stores its data.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "AltShift"), nil
}

// Path returns the config file path.
func Path() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// Load reads the config file. When the file does not exist it returns the
// defaults and existed=false (without error).
func Load() (cfg Config, existed bool, err error) {
	path, err := Path()
	if err != nil {
		return Default(), false, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), false, nil
		}
		return Default(), false, err
	}
	cfg = Default()
	if err := json.Unmarshal(data, &cfg); err != nil {
		// Corrupt file: fall back to defaults but report it so it can be rewritten.
		return Default(), true, err
	}
	cfg.Normalize()
	return cfg, true, nil
}

// Save writes the config file atomically.
func Save(cfg Config) error {
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
