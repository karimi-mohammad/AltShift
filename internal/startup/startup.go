//go:build windows

// Package startup manages the "run at Windows startup" registry entry.
package startup

import (
	"fmt"
	"os"

	"golang.org/x/sys/windows/registry"
)

const (
	runKey  = `Software\Microsoft\Windows\CurrentVersion\Run`
	appName = "AltShift"
)

// Set enables or disables running AltShift automatically when the user signs
// in to Windows. It points the registry value at the current executable with
// the --tray flag.
func Set(enabled bool) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return fmt.Errorf("registry: %w", err)
	}
	defer key.Close()

	if !enabled {
		if err := key.DeleteValue(appName); err != nil && err != registry.ErrNotExist {
			return fmt.Errorf("registry: %w", err)
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("executable path: %w", err)
	}
	cmd := fmt.Sprintf("\"%s\" --tray", exe)
	if err := key.SetStringValue(appName, cmd); err != nil {
		return fmt.Errorf("registry: %w", err)
	}
	return nil
}

// IsEnabled reports whether the registry Run entry exists.
func IsEnabled() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	_, _, err = key.GetStringValue(appName)
	return err == nil
}
