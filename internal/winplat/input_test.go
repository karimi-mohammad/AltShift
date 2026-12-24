//go:build windows

package winplat

import (
	"testing"
	"unsafe"
)

func TestInputStructSize(t *testing.T) {
	var in input
	if got := unsafe.Sizeof(in); got != 40 {
		t.Fatalf("sizeof(input) = %d, want 40 on amd64", got)
	}
}

func TestParseHotkey(t *testing.T) {
	good := []string{"Ctrl+Alt+K", "ctrl+alt+k", "ALT+SHIFT+F9", "ctrl+shift+space", "Win+Alt+J", "Ctrl+Alt+;", "Ctrl+Alt+."}
	for _, s := range good {
		p, err := ParseHotkey(s)
		if err != nil {
			t.Errorf("ParseHotkey(%q) err = %v", s, err)
			continue
		}
		if p.VK == 0 || p.Mods == 0 || p.Display == "" {
			t.Errorf("ParseHotkey(%q) = %+v", s, p)
		}
	}
	bad := []string{"", "K", "Shift+A", "Ctrl+Alt", "Ctrl+Alt+K+J", "Ctrl+Alt+Nope"}
	for _, s := range bad {
		if _, err := ParseHotkey(s); err == nil {
			t.Errorf("ParseHotkey(%q) should fail", s)
		}
	}
}
