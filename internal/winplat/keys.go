//go:build windows

package winplat

import (
	"errors"
	"fmt"
	"strings"
)

// RegisterHotKey modifier flags.
const (
	ModAlt      uint32 = 0x0001
	ModControl  uint32 = 0x0002
	ModShift    uint32 = 0x0004
	ModWin      uint32 = 0x0008
	modNoRepeat uint32 = 0x4000
)

// ParsedHotkey is a validated global hotkey combination.
type ParsedHotkey struct {
	Mods    uint32
	VK      uint32
	Display string // canonical form, e.g. "Ctrl+Alt+K"
}

type keyInfo struct {
	vk   uint32
	name string
	char bool // character key (letter, digit, symbol, space)
}

var namedKeys = map[string]keyInfo{
	"space":        {0x20, "Space", true},
	"tab":          {0x09, "Tab", false},
	"enter":        {0x0D, "Enter", false},
	"return":       {0x0D, "Enter", false},
	"backspace":    {0x08, "Backspace", false},
	"insert":       {0x2D, "Insert", false},
	"delete":       {0x2E, "Delete", false},
	"del":          {0x2E, "Delete", false},
	"home":         {0x24, "Home", false},
	"end":          {0x23, "End", false},
	"pageup":       {0x21, "PageUp", false},
	"pagedown":     {0x22, "PageDown", false},
	"up":           {0x26, "Up", false},
	"down":         {0x28, "Down", false},
	"left":         {0x25, "Left", false},
	"right":        {0x27, "Right", false},
	"printscreen":  {0x2C, "PrintScreen", false},
	"pause":        {0x13, "Pause", false},
	"scrolllock":   {0x91, "ScrollLock", false},
	"numlock":      {0x90, "NumLock", false},
	"capslock":     {0x14, "CapsLock", false},
	"-":            {0xBD, "-", true},
	"=":            {0xBB, "=", true},
	"[":            {0xDB, "[", true},
	"]":            {0xDD, "]", true},
	"\\":           {0xDC, "\\", true},
	";":            {0xBA, ";", true},
	"'":            {0xDE, "'", true},
	",":            {0xBC, ",", true},
	".":            {0xBE, ".", true},
	"/":            {0xBF, "/", true},
	"`":            {0xC0, "`", true},
}

var fKeyVK = func() map[string]keyInfo {
	m := make(map[string]keyInfo, 24)
	for i := 1; i <= 24; i++ {
		name := fmt.Sprintf("F%d", i)
		m[strings.ToLower(name)] = keyInfo{vk: uint32(0x70 + i - 1), name: name}
	}
	return m
}()

// lookupKey resolves a single key token (case-insensitive) to its VK.
func lookupKey(tok string) (keyInfo, bool) {
	low := strings.ToLower(strings.TrimSpace(tok))
	if len(low) == 1 {
		c := low[0]
		switch {
		case c >= 'a' && c <= 'z':
			return keyInfo{vk: uint32(c - 'a' + 'A'), name: strings.ToUpper(low), char: true}, true
		case c >= '0' && c <= '9':
			return keyInfo{vk: uint32(c), name: low, char: true}, true
		}
	}
	if ki, ok := namedKeys[low]; ok {
		return ki, true
	}
	if ki, ok := fKeyVK[low]; ok {
		return ki, true
	}
	return keyInfo{}, false
}

// ParseHotkey parses strings like "Ctrl+Alt+K" or "Alt+Shift+F9".
func ParseHotkey(s string) (ParsedHotkey, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return ParsedHotkey{}, errors.New("کلید میانبر خالی است")
	}
	var mods uint32
	var key keyInfo
	haveKey := false
	for _, raw := range strings.Split(s, "+") {
		tok := strings.TrimSpace(raw)
		if tok == "" {
			continue
		}
		switch strings.ToLower(tok) {
		case "ctrl", "control", "ctl":
			mods |= ModControl
		case "alt":
			mods |= ModAlt
		case "shift":
			mods |= ModShift
		case "win", "windows", "meta", "super", "cmd":
			mods |= ModWin
		default:
			if haveKey {
				return ParsedHotkey{}, errors.New("فقط یک کلید اصلی مجاز است")
			}
			ki, ok := lookupKey(tok)
			if !ok {
				return ParsedHotkey{}, fmt.Errorf("کلید «%s» شناخته نشد", tok)
			}
			key = ki
			haveKey = true
		}
	}
	if !haveKey {
		return ParsedHotkey{}, errors.New("کلید اصلی مشخص نشده است (مثلاً K یا F9)")
	}
	if mods == 0 {
		return ParsedHotkey{}, errors.New("حداقل یکی از Ctrl، Alt یا Win لازم است")
	}
	// Shift + printable key alone would hijack normal typing (e.g. Shift+A).
	if mods&(ModControl|ModAlt|ModWin) == 0 && (key.char || key.vk == 0x20) {
		return ParsedHotkey{}, errors.New("ترکیب Shift + حرف/عدد امن نیست؛ Ctrl یا Alt را هم اضافه کنید")
	}
	return ParsedHotkey{Mods: mods, VK: key.vk, Display: buildDisplay(mods, key.name)}, nil
}

func buildDisplay(mods uint32, keyName string) string {
	var parts []string
	if mods&ModControl != 0 {
		parts = append(parts, "Ctrl")
	}
	if mods&ModAlt != 0 {
		parts = append(parts, "Alt")
	}
	if mods&ModShift != 0 {
		parts = append(parts, "Shift")
	}
	if mods&ModWin != 0 {
		parts = append(parts, "Win")
	}
	parts = append(parts, keyName)
	return strings.Join(parts, "+")
}
