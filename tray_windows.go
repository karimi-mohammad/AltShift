//go:build windows

package main

import (
	_ "embed"
	"sync"
	"time"

	"github.com/energye/systray"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed assets/tray.ico
var trayIconIdle []byte

//go:embed assets/tray-active.ico
var trayIconActive []byte

// Tray wraps the systray icon and its context menu.
type Tray struct {
	app *App

	ready chan struct{}
	once  sync.Once

	mu       sync.Mutex
	mShow    *systray.MenuItem
	mConvert *systray.MenuItem
	mMethod  *systray.MenuItem
	mSel     *systray.MenuItem
	mClip    *systray.MenuItem
	mEnabled *systray.MenuItem
	mQuit    *systray.MenuItem
	mStatus  *systray.MenuItem

	started    bool
	iconActive bool
	flashSeq   int
}

// NewTray creates the tray controller; call Start to launch it.
func NewTray(app *App) *Tray {
	return &Tray{app: app, ready: make(chan struct{})}
}

// Start launches the systray loop in the background.
func (t *Tray) Start() {
	systray.SetDClickTimeMinInterval(400)
	go systray.Run(t.onReady, func() {})
}

func (t *Tray) onReady() {
	systray.SetIcon(trayIconIdle)
	systray.SetTitle("AltShift")
	systray.SetTooltip("AltShift")

	t.mu.Lock()

	// Left click opens the settings window; right click shows the menu.
	systray.SetOnClick(func(_ systray.IMenu) {
		t.app.ShowWindow()
	})

	t.mStatus = systray.AddMenuItem("AltShift", "وضعیت")
	t.mStatus.Disable()
	t.mConvert = systray.AddMenuItem("تبدیل متن انتخاب‌شده", "Convert the selected text now")
	t.mShow = systray.AddMenuItem("باز کردن تنظیمات", "Open settings")
	systray.AddSeparator()
	t.mEnabled = systray.AddMenuItemCheckbox("کلید میانبر فعال باشد", "Enable/disable the global hotkey", true)
	t.mMethod = systray.AddMenuItem("روش کار", "Conversion method")
	t.mSel = t.mMethod.AddSubMenuItemCheckbox("جایگزینی متن انتخاب‌شده", "Copy, convert and paste over the selection", true)
	t.mClip = t.mMethod.AddSubMenuItemCheckbox("فقط کلیپ‌بورد", "Convert the clipboard only", false)
	systray.AddSeparator()
	t.mQuit = systray.AddMenuItem("خروج", "Quit AltShift")
	t.started = true

	// The systray library invokes Click callbacks on its own message-loop
	// thread; handle them on fresh goroutines so a slow conversion never
	// blocks the tray menu.
	t.mConvert.Click(func() { go t.app.ConvertNow("tray") })
	t.mShow.Click(func() { go t.app.ShowWindow() })
	t.mEnabled.Click(func() { go t.app.ToggleEnabled() })
	t.mSel.Click(func() { go t.app.SetMethod(configMethodSelection) })
	t.mClip.Click(func() { go t.app.SetMethod(configMethodClipboard) })
	t.mQuit.Click(func() { go t.app.Quit() })
	t.mu.Unlock()

	t.once.Do(func() { close(t.ready) })
	t.Sync()
}

// Sync refreshes checkmarks, labels, icon and tooltip from the config.
func (t *Tray) Sync() {
	<-t.ready
	t.mu.Lock()
	if !t.started {
		t.mu.Unlock()
		return
	}
	t.mu.Unlock()

	cfg := t.app.Config()

	if cfg.Method == configMethodClipboard {
		t.mSel.Uncheck()
		t.mClip.Check()
	} else {
		t.mClip.Uncheck()
		t.mSel.Check()
	}
	if cfg.Enabled {
		t.mEnabled.Check()
		t.mConvert.Enable()
		hk := cfg.Hotkey
		if cur := t.app.hotkeys.CurrentHotkey(); cur != "" {
			hk = cur
		}
		t.mStatus.SetTitle("AltShift — فعال (" + hk + ")")
		t.mConvert.SetTitle("تبدیل متن انتخاب‌شده (" + hk + ")")
	} else {
		t.mEnabled.Uncheck()
		t.mConvert.Disable()
		t.mStatus.SetTitle("AltShift — غیرفعال")
		t.mConvert.SetTitle("تبدیل متن انتخاب‌شده")
	}
	systray.SetTooltip(t.app.tooltipText())
	t.setIconLocked(false)
}

func (t *Tray) setIconLocked(active bool) {
	t.mu.Lock()
	if t.iconActive == active {
		t.mu.Unlock()
		return
	}
	t.iconActive = active
	t.mu.Unlock()
	if active {
		systray.SetIcon(trayIconActive)
	} else {
		systray.SetIcon(trayIconIdle)
	}
}

func (t *Tray) setIconActive(active bool) {
	<-t.ready
	t.setIconLocked(active)
}

// FlashActive briefly switches the tray icon to the green "active" variant.
func (t *Tray) FlashActive() {
	<-t.ready
	t.mu.Lock()
	t.flashSeq++
	seq := t.flashSeq
	t.mu.Unlock()
	t.setIconLocked(true)
	go func() {
		time.Sleep(1200 * time.Millisecond)
		t.mu.Lock()
		still := t.flashSeq == seq
		t.mu.Unlock()
		if still {
			t.setIconLocked(false)
		}
	}()
}

// QuitIcon removes the tray icon.
func (t *Tray) QuitIcon() {
	<-t.ready
	defer func() { _ = recover() }()
	systray.Quit()
}

// notify sends a Windows toast notification via Wails.
func (a *App) notify(title, message string) {
	if a.ctx == nil {
		return
	}
	go runtime.SendNotification(a.ctx, runtime.NotificationOptions{
		ID:    "altshift",
		Title: title,
		Body:  message,
	})
}
