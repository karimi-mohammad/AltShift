//go:build windows

package winplat

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	wmHotkey    = 0x0312
	wmQuit      = 0x0012
	wmHotkeyReq = 0x8000 + 0x42 // WM_APP + 0x42: internal "change registration" request
	pmRemove    = 0x0000
	hkConvert   = 1
)

type hotkeyReq struct {
	spec string
	resp chan error
}

// HotkeyManager owns a dedicated OS thread with a Win32 message loop that
// receives WM_HOTKEY for the conversion hotkey. All RegisterHotKey calls are
// marshalled onto that thread because a hotkey registered with hWnd=NULL
// posts WM_HOTKEY to the thread that called RegisterHotKey.
type HotkeyManager struct {
	mu      sync.Mutex
	thread  uint32
	started bool
	onFire  func()
	reqs    map[uintptr]*hotkeyReq

	// state, only touched on the hotkey thread (and read via mutex elsewhere)
	stateMu    sync.Mutex
	registered bool
	current    string // display form of the active hotkey
	lastErr    string
}

var (
	hotkeyThreadOnce sync.Once
	hotkeyManager    *HotkeyManager
)

// GetHotkeyManager returns the singleton manager.
func GetHotkeyManager() *HotkeyManager {
	hotkeyThreadOnce.Do(func() {
		hotkeyManager = &HotkeyManager{reqs: make(map[uintptr]*hotkeyReq)}
	})
	return hotkeyManager
}

// SetFireCallback sets the function invoked when the hotkey is pressed.
func (h *HotkeyManager) SetFireCallback(fn func()) {
	h.mu.Lock()
	h.onFire = fn
	h.mu.Unlock()
}

// Start launches the hotkey message-loop thread. It is idempotent.
func (h *HotkeyManager) Start() error {
	h.mu.Lock()
	if h.started {
		h.mu.Unlock()
		return nil
	}
	h.mu.Unlock()

	ready := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		tid := windowsGetCurrentThreadId()
		var msg msgStruct
		// Force creation of the thread message queue before anyone posts to it.
		procPeekMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, pmRemove)

		h.mu.Lock()
		h.thread = tid
		h.started = true
		h.mu.Unlock()
		ready <- nil

		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			switch msg.Message {
			case wmHotkey:
				if msg.WParam == hkConvert {
					h.mu.Lock()
					cb := h.onFire
					h.mu.Unlock()
					if cb != nil {
						go cb()
					}
				}
			case wmHotkeyReq:
				ptr := msg.WParam
				h.mu.Lock()
				req := h.reqs[ptr]
				delete(h.reqs, ptr)
				h.mu.Unlock()
				if req != nil {
					req.resp <- h.applyOnThread(req.spec)
				}
			case wmQuit:
				return
			default:
				procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
				procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
			}
		}
	}()

	if err := <-ready; err != nil {
		return err
	}
	time.Sleep(10 * time.Millisecond)
	return nil
}

// applyOnThread must only be called on the hotkey thread.
func (h *HotkeyManager) applyOnThread(spec string) error {
	// Always drop the previous registration first.
	procUnregisterHotKey.Call(0, uintptr(hkConvert))

	h.stateMu.Lock()
	h.registered = false
	h.current = ""
	h.lastErr = ""
	h.stateMu.Unlock()

	if spec == "" {
		return nil
	}
	parsed, err := ParseHotkey(spec)
	if err != nil {
		h.stateMu.Lock()
		h.lastErr = err.Error()
		h.stateMu.Unlock()
		return err
	}
	mods := parsed.Mods | modNoRepeat
	ok, _, kerr := procRegisterHotKey.Call(0, uintptr(hkConvert), uintptr(mods), uintptr(parsed.VK))
	if ok == 0 {
		var msg string
		if errno, isErrno := kerr.(syscall.Errno); isErrno && errno == 1409 {
			msg = fmt.Sprintf("ترکیب %s قبلاً توسط برنامه دیگری ثبت شده است", parsed.Display)
		} else {
			msg = fmt.Sprintf("ثبت کلید میانبر %s ناموفق بود (احتمالاً برنامه دیگری از آن استفاده می‌کند)", parsed.Display)
		}
		h.stateMu.Lock()
		h.lastErr = msg
		h.stateMu.Unlock()
		return errors.New(msg)
	}
	h.stateMu.Lock()
	h.registered = true
	h.current = parsed.Display
	h.stateMu.Unlock()
	return nil
}

// SetHotkey registers (or re-registers) the global hotkey. Passing an empty
// string unregisters any previous hotkey.
func (h *HotkeyManager) SetHotkey(spec string) error {
	if err := h.Start(); err != nil {
		return err
	}
	h.mu.Lock()
	tid := h.thread
	h.mu.Unlock()
	if tid == 0 {
		return errors.New("hotkey thread not started")
	}

	req := &hotkeyReq{spec: spec, resp: make(chan error, 1)}
	ptr := uintptr(unsafe.Pointer(req))
	h.mu.Lock()
	h.reqs[ptr] = req
	h.mu.Unlock()

	ok, _, _ := procPostThreadMessageW.Call(uintptr(tid), wmHotkeyReq, ptr, 0)
	if ok == 0 {
		h.mu.Lock()
		delete(h.reqs, ptr)
		h.mu.Unlock()
		return errors.New("could not reach hotkey thread")
	}

	select {
	case err := <-req.resp:
		runtime.KeepAlive(req)
		return err
	case <-time.After(3 * time.Second):
		h.mu.Lock()
		delete(h.reqs, ptr)
		h.mu.Unlock()
		runtime.KeepAlive(req)
		return errors.New("hotkey registration timed out")
	}
}

// CurrentHotkey returns the display form of the active hotkey ("" if none).
func (h *HotkeyManager) CurrentHotkey() string {
	h.stateMu.Lock()
	defer h.stateMu.Unlock()
	if !h.registered {
		return ""
	}
	return h.current
}

// Stop terminates the hotkey thread and unregisters the hotkey.
func (h *HotkeyManager) Stop() {
	h.mu.Lock()
	tid := h.thread
	h.thread = 0
	h.started = false
	h.mu.Unlock()
	if tid != 0 {
		procPostThreadMessageW.Call(uintptr(tid), wmQuit, 0, 0)
	}
	h.stateMu.Lock()
	h.registered = false
	h.current = ""
	h.stateMu.Unlock()
}
