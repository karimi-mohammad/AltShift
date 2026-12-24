//go:build windows

package winplat

import (
	"runtime"
	"time"
	"unsafe"
)

const (
	inputKeyboard = 1
	keyEventKeyUp = 0x0002
	keyEventUni   = 0x0004

	vkShift  = 0x10
	vkCtrl   = 0x11
	vkMenu   = 0x12
	vkLShift = 0xA0
	vkRShift = 0xA1
	vkRAlt   = 0xA5
	vkRWin   = 0x5C
	vkLWin   = 0x5B
)

// Win32 KEYBDINPUT / INPUT. On 64-bit Windows INPUT is 40 bytes: a 4-byte
// type, 4 bytes padding, then a 32-byte union (KEYBDINPUT itself is 24 bytes
// on x64: 2+2+4+4+8, padded to 32 by MOUSEINPUT). We model the union as the
// KEYBDINPUT fields plus explicit padding so unsafe.Sizeof gives 40 on amd64.
type keybdInput struct {
	Vk          uint16
	Scan        uint16
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

type input struct {
	Type uint32
	Ki   keybdInput
	_    [8]byte
}

// sendInputs sends a batch of INPUT structs and returns how many were sent.
func sendInputs(in []input) uint32 {
	if len(in) == 0 {
		return 0
	}
	r, _, _ := procSendInput.Call(
		uintptr(len(in)),
		uintptr(unsafe.Pointer(&in[0])),
		unsafe.Sizeof(in[0]),
	)
	return uint32(r)
}

// keyUp sends a key-up for the given virtual key.
func keyUp(vk uint16) {
	sendInputs([]input{{
		Type: inputKeyboard,
		Ki:   keybdInput{Vk: vk, Flags: keyEventKeyUp},
	}})
}

func keyUpWithScan(vk, scan uint16) {
	sendInputs([]input{{
		Type: inputKeyboard,
		Ki:   keybdInput{Vk: vk, Scan: scan, Flags: keyEventKeyUp},
	}})
}

// isDown reports whether the key is currently held down.
func isDown(vk uint16) bool {
	r, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return uint16(r)&0x8000 != 0
}

// releaseModifiers releases modifier keys that are still physically held, so
// the hotkey itself does not leak into the simulated input.
func ReleaseModifiers() {
	release := []uint16{vkLShift, vkRShift, vkCtrl, vkMenu, vkRAlt, vkLWin, vkRWin}
	for _, vk := range release {
		if isDown(vk) {
			keyUp(vk)
		}
	}
	// Let the target app process the key-ups before synthetic input arrives.
	time.Sleep(40 * time.Millisecond)
}

// sendUnicode sends a single UTF-16 code unit as a unicode key event.
func sendUnicode(unit uint16, keyup bool) input {
	in := input{Type: inputKeyboard}
	in.Ki.Scan = unit
	in.Ki.Flags = keyEventUni
	if keyup {
		in.Ki.Flags |= keyEventKeyUp
	}
	return in
}

// utf16Units converts a Go string to UTF-16 code units (handles surrogate pairs).
func utf16Units(s string) []uint16 {
	rs := []rune(s)
	out := make([]uint16, 0, len(rs))
	for _, r := range rs {
		if r <= 0xFFFF {
			out = append(out, uint16(r))
			continue
		}
		r -= 0x10000
		out = append(out, uint16(0xD800+(r>>10)), uint16(0xDC00+(r&0x3FF)))
	}
	return out
}

// TypeText types text into the currently focused control using unicode input,
// which works regardless of the active keyboard layout.
func TypeText(text string) {
	if text == "" {
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	units := utf16Units(text)
	const chunk = 24
	for i := 0; i < len(units); i += chunk {
		end := i + chunk
		if end > len(units) {
			end = len(units)
		}
		batch := make([]input, 0, (end-i)*2)
		for _, u := range units[i:end] {
			batch = append(batch, sendUnicode(u, false))
		}
		for _, u := range units[i:end] {
			batch = append(batch, sendUnicode(u, true))
		}
		for off := 0; off < len(batch); {
			n := sendInputs(batch[off:])
			if n == 0 {
				break
			}
			off += int(n)
		}
		// Let the target application drain its input queue between chunks.
		time.Sleep(6 * time.Millisecond)
	}
}

// vkForChar maps a lowercase ASCII letter or digit to its virtual-key code.
func vkForChar(c byte) uint16 {
	switch {
	case c >= 'a' && c <= 'z':
		return uint16(c - 'a' + 'A')
	case c >= 'A' && c <= 'Z':
		return uint16(c)
	case c >= '0' && c <= '9':
		return uint16(c)
	}
	return 0
}

// TapKey taps a single virtual key with the given modifiers held down.
// For "Ctrl+V" call TapKey('V', vkCtrl). For "Ctrl+A" call TapKey('A', vkCtrl).
func TapKey(vk uint16, mods ...uint16) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	scanOf := func(v uint16) uint16 {
		s, _, _ := procMapVirtualKeyW.Call(uintptr(v), 0)
		return uint16(s)
	}
	batch := make([]input, 0, 2*len(mods)+2)
	for _, m := range mods {
		batch = append(batch, input{Type: inputKeyboard, Ki: keybdInput{Vk: m, Scan: scanOf(m)}})
	}
	ks := scanOf(vk)
	// Extended scancode flag for navigation keys.
	ext := uint32(0)
	if ks&0x100 != 0 {
		ext = 0x0001 // KEYEVENTF_EXTENDEDKEY
	}
	batch = append(batch, input{Type: inputKeyboard, Ki: keybdInput{Vk: vk, Scan: ks & 0xFF, Flags: ext}})
	batch = append(batch, input{Type: inputKeyboard, Ki: keybdInput{Vk: vk, Scan: ks & 0xFF, Flags: ext | keyEventKeyUp}})
	for i := len(mods) - 1; i >= 0; i-- {
		m := mods[i]
		batch = append(batch, input{Type: inputKeyboard, Ki: keybdInput{Vk: m, Scan: scanOf(m), Flags: keyEventKeyUp}})
	}
	for off := 0; off < len(batch); {
		n := sendInputs(batch[off:])
		if n == 0 {
			break
		}
		off += int(n)
	}
}
