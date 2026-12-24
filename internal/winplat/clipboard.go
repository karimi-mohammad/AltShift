//go:build windows

package winplat

import (
	"errors"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	cfUnicodeText = 13
	gmemMoveable  = 0x0002
)

// clipboardMu serialises all clipboard access inside this process. The Win32
// clipboard is a global resource; opening it from two goroutines at once
// causes deadlocks.
var clipboardMu sync.Mutex

func openClipboardRetry(hwnd uintptr) bool {
	deadline := time.Now().Add(1500 * time.Millisecond)
	for {
		r, _, _ := procOpenClipboard.Call(hwnd)
		if r != 0 {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(15 * time.Millisecond)
	}
}

// GetClipboardText reads the current clipboard text. It returns "" and nil
// when the clipboard contains no text.
func GetClipboardText() (string, error) {
	clipboardMu.Lock()
	defer clipboardMu.Unlock()
	return getClipboardTextLocked()
}

func getClipboardTextLocked() (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	fmtOK, _, _ := procIsClipboardFormatAvailable.Call(cfUnicodeText)
	if fmtOK == 0 {
		return "", nil
	}
	if !openClipboardRetry(0) {
		return "", errors.New("clipboard busy")
	}
	defer procCloseClipboard.Call()

	h, _, _ := procGetClipboardData.Call(cfUnicodeText)
	if h == 0 {
		return "", nil
	}
	p, _, _ := procGlobalLock.Call(h)
	if p == 0 {
		return "", errors.New("GlobalLock failed")
	}
	defer procGlobalUnlock.Call(h)

	// Read up to a sane maximum (8 MiB of UTF-16).
	const maxChars = 4 << 20
	var buf []uint16
	for i := 0; i < maxChars; i++ {
		u := *(*uint16)(unsafe.Pointer(p + uintptr(i*2)))
		if u == 0 {
			break
		}
		buf = append(buf, u)
	}
	return syscall.UTF16ToString(buf), nil
}

// SetClipboardText replaces the clipboard content with text.
func SetClipboardText(text string) error {
	clipboardMu.Lock()
	defer clipboardMu.Unlock()
	return setClipboardTextLocked(text)
}

func setClipboardTextLocked(text string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if !openClipboardRetry(0) {
		return errors.New("clipboard busy")
	}
	defer procCloseClipboard.Call()

	if r, _, _ := procEmptyClipboard.Call(); r == 0 {
		return errors.New("EmptyClipboard failed")
	}
	data, err := syscall.UTF16FromString(text)
	if err != nil {
		return err
	}
	size := uintptr(len(data) * 2)
	h, _, _ := procGlobalAlloc.Call(gmemMoveable, size)
	if h == 0 {
		return errors.New("GlobalAlloc failed")
	}
	p, _, _ := procGlobalLock.Call(h)
	if p == 0 {
		procGlobalFree.Call(h)
		return errors.New("GlobalLock failed")
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(data)), data)
	procGlobalUnlock.Call(h)

	r, _, _ := procSetClipboardData.Call(cfUnicodeText, h)
	if r == 0 {
		procGlobalFree.Call(h)
		return errors.New("SetClipboardData failed")
	}
	// Ownership was transferred to the system; do not GlobalFree.
	return nil
}

// ClipboardSequence returns the Win32 clipboard change counter. It increases
// every time anything is copied anywhere in Windows.
func ClipboardSequence() uint32 {
	r, _, _ := procGetClipboardSequenceNumber.Call()
	return uint32(r)
}

// ClearClipboard empties the clipboard (used to make Ctrl+C deliver exactly
// the newly copied text and not a stale value).
func ClearClipboard() {
	clipboardMu.Lock()
	defer clipboardMu.Unlock()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !openClipboardRetry(0) {
		return
	}
	procEmptyClipboard.Call()
	procCloseClipboard.Call()
}
