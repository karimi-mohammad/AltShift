package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	converter "AltShift/internal/convert"
	"AltShift/internal/config"
	"AltShift/internal/startup"
	"AltShift/internal/winplat"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	configMethodSelection = config.MethodSelection
	configMethodClipboard = config.MethodClipboard
)

// App is the main application controller, bound to the frontend.
type App struct {
	ctx         context.Context
	startHidden bool

	mu            sync.Mutex
	cfg           config.Config
	hotkeyErr     string
	lastResult    string
	lastConvertAt time.Time

	hotkeys *winplat.HotkeyManager
	tray    *Tray
	convert sync.Mutex // serialises conversions so two hotkey presses don't interleave

	// quitting is set by Quit so the close handler lets the window close
	// instead of only hiding it to the tray.
	quitting atomic.Bool
}

// NewApp creates the app; startHidden is true when launched as --tray.
func NewApp(startHidden bool) *App {
	return &App{
		startHidden: startHidden,
		cfg:         config.Default(),
		hotkeys:     winplat.GetHotkeyManager(),
	}
}

// startup runs when Wails is ready (before the DOM).
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	cfg, _, err := config.Load()
	if err != nil {
		// Corrupt config: keep defaults and rewrite a clean file below.
		cfg = config.Default()
	}
	// The registry is the source of truth for the startup toggle.
	cfg.StartWithWindows = startup.IsEnabled()

	a.mu.Lock()
	a.cfg = cfg
	a.mu.Unlock()

	// Start the global hotkey thread and register the configured hotkey.
	a.hotkeys.SetFireCallback(func() { a.ConvertNow("hotkey") })
	if err := a.hotkeys.Start(); err != nil {
		a.setHotkeyError(err.Error())
	} else if cfg.Enabled {
		if err := a.hotkeys.SetHotkey(cfg.Hotkey); err != nil {
			a.setHotkeyError(err.Error())
		}
	}

	// Start the system tray icon.
	a.tray = NewTray(a)
	a.tray.Start()
}

// domReady fires when the frontend finished loading.
func (a *App) domReady(ctx context.Context) {
	if a.startHidden {
		// Launched at login / in the background: stay in the tray only.
		runtime.WindowHide(ctx)
	}
}

// beforeClose is called when the window is closed by the user. We keep
// running in the tray instead of quitting, unless Quit was requested.
func (a *App) beforeClose(ctx context.Context) bool {
	return !a.quitting.Load()
}

// shutdown runs at process exit.
func (a *App) shutdown(ctx context.Context) {
	if a.tray != nil {
		a.tray.QuitIcon()
	}
	if a.hotkeys != nil {
		a.hotkeys.Stop()
	}
}

// SetHotkeyError stores the last registration error and tells the UI.
func (a *App) setHotkeyError(msg string) {
	a.mu.Lock()
	a.hotkeyErr = msg
	a.mu.Unlock()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "hotkey:error", msg)
	}
}

func (a *App) tooltipText() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.cfg.Enabled {
		return "AltShift — غیرفعال (برای تنظیمات کلیک کنید)"
	}
	hk := a.hotkeys.CurrentHotkey()
	if hk == "" {
		hk = a.cfg.Hotkey
	}
	return "AltShift — کلید میانبر: " + hk
}

// Config returns a copy of the current configuration.
func (a *App) Config() config.Config {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg
}

// --- Methods bound to the frontend ---

// Settings is the snapshot the UI renders.
type Settings struct {
	Hotkey           string `json:"hotkey"`
	HotkeyRegistered string `json:"hotkeyRegistered"`
	HotkeyOK         bool   `json:"hotkeyOK"`
	HotkeyError      string `json:"hotkeyError"`
	Mode             string `json:"mode"`
	Method           string `json:"method"`
	Enabled          bool   `json:"enabled"`
	StartWithWindows bool   `json:"startWithWindows"`
	ShiftAsLower     bool   `json:"shiftAsLower"`
}

// GetSettings returns the current configuration for the UI.
func (a *App) GetSettings() Settings {
	a.mu.Lock()
	defer a.mu.Unlock()
	return Settings{
		Hotkey:           a.cfg.Hotkey,
		HotkeyRegistered: a.hotkeys.CurrentHotkey(),
		HotkeyOK:         a.hotkeyErr == "",
		HotkeyError:      a.hotkeyErr,
		Mode:             a.cfg.Mode,
		Method:           a.cfg.Method,
		Enabled:          a.cfg.Enabled,
		StartWithWindows: a.cfg.StartWithWindows,
		ShiftAsLower:     a.cfg.ShiftAsLower,
	}
}

// SetHotkey validates and registers a new global hotkey (e.g.
// "Ctrl+Alt+K"). It returns the canonical display form.
func (a *App) SetHotkey(spec string) (string, error) {
	parsed, err := winplat.ParseHotkey(spec)
	if err != nil {
		a.setHotkeyError(err.Error())
		return "", err
	}
	a.mu.Lock()
	enabled := a.cfg.Enabled
	a.mu.Unlock()

	if enabled {
		if err := a.hotkeys.SetHotkey(parsed.Display); err != nil {
			a.setHotkeyError(err.Error())
			return "", err
		}
	}
	a.mu.Lock()
	a.cfg.Hotkey = parsed.Display
	a.hotkeyErr = ""
	errSave := config.Save(a.cfg)
	a.mu.Unlock()
	if a.tray != nil {
		a.tray.Sync()
	}
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "settings:changed")
	}
	if errSave != nil {
		return parsed.Display, fmt.Errorf("ذخیره تنظیمات ناموفق بود: %w", errSave)
	}
	return parsed.Display, nil
}

// SetMode sets the conversion direction ("auto" | "en2fa" | "fa2en").
func (a *App) SetMode(mode string) error {
	m := converter.Mode(mode)
	if !converter.ValidMode(m) {
		return fmt.Errorf("حالت نامعتبر: %s", mode)
	}
	a.mu.Lock()
	a.cfg.Mode = string(m)
	err := config.Save(a.cfg)
	a.mu.Unlock()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "settings:changed")
	}
	return err
}

// SetMethod sets how the hotkey acts ("selection" | "clipboard").
func (a *App) SetMethod(method string) {
	if method != configMethodSelection && method != configMethodClipboard {
		return
	}
	a.mu.Lock()
	a.cfg.Method = method
	_ = config.Save(a.cfg)
	a.mu.Unlock()
	if a.tray != nil {
		a.tray.Sync()
	}
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "settings:changed")
	}
}

// SetEnabled turns the global hotkey on or off.
func (a *App) SetEnabled(enabled bool) error {
	a.mu.Lock()
	hotkey := a.cfg.Hotkey
	a.mu.Unlock()

	if enabled {
		if err := a.hotkeys.SetHotkey(hotkey); err != nil {
			a.setHotkeyError(err.Error())
			a.mu.Lock()
			a.cfg.Enabled = false
			_ = config.Save(a.cfg)
			a.mu.Unlock()
			if a.tray != nil {
				a.tray.Sync()
			}
			return err
		}
	} else {
		_ = a.hotkeys.SetHotkey("")
	}

	a.mu.Lock()
	a.cfg.Enabled = enabled
	if enabled {
		a.hotkeyErr = ""
	}
	err := config.Save(a.cfg)
	a.mu.Unlock()
	if a.tray != nil {
		a.tray.Sync()
	}
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "settings:changed")
	}
	return err
}

// ToggleEnabled flips the enabled flag (used by the tray menu).
func (a *App) ToggleEnabled() {
	a.mu.Lock()
	cur := a.cfg.Enabled
	a.mu.Unlock()
	_ = a.SetEnabled(!cur)
}

// SetShiftAsLower toggles whether Shift/caps is ignored during conversion
// (Caps Lock friendly: "SALAM" converts as "salam").
func (a *App) SetShiftAsLower(v bool) error {
	a.mu.Lock()
	a.cfg.ShiftAsLower = v
	err := config.Save(a.cfg)
	a.mu.Unlock()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "settings:changed")
	}
	return err
}

// SetStartWithWindows toggles the Windows Run registry entry.
func (a *App) SetStartWithWindows(enabled bool) error {
	if err := startup.Set(enabled); err != nil {
		return err
	}
	a.mu.Lock()
	a.cfg.StartWithWindows = enabled
	err := config.Save(a.cfg)
	a.mu.Unlock()
	return err
}

// ShowWindow brings the settings window to the front.
func (a *App) ShowWindow() {
	if a.ctx == nil {
		return
	}
	runtime.WindowShow(a.ctx)
	runtime.WindowUnminimise(a.ctx)
}

// HideWindow hides the settings window (keeps running in the tray).
func (a *App) HideWindow() {
	if a.ctx == nil {
		return
	}
	runtime.WindowHide(a.ctx)
}

// Quit exits the application.
func (a *App) Quit() {
	a.quitting.Store(true)
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	} else {
		os.Exit(0)
	}
}

// SuspendHotkey temporarily unregisters the global hotkey while the UI is
// capturing a new key combination. It does NOT change the saved Enabled
// setting, so an interrupted capture can never leave the hotkey permanently
// off. Use ResumeHotkey to restore it.
func (a *App) SuspendHotkey() {
	_ = a.hotkeys.SetHotkey("")
}

// ResumeHotkey re-registers the configured hotkey after SuspendHotkey.
func (a *App) ResumeHotkey() error {
	a.mu.Lock()
	enabled, hk := a.cfg.Enabled, a.cfg.Hotkey
	a.mu.Unlock()
	if !enabled {
		return nil
	}
	if err := a.hotkeys.SetHotkey(hk); err != nil {
		a.setHotkeyError(err.Error())
		return err
	}
	a.mu.Lock()
	a.hotkeyErr = ""
	a.mu.Unlock()
	if a.tray != nil {
		a.tray.Sync()
	}
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "settings:changed")
	}
	return nil
}

// PreviewResult is the playground conversion outcome handed to the UI.
type PreviewResult struct {
	Result    string `json:"result"`
	Direction string `json:"direction"`
	Changed   int    `json:"changed"`
}

// PreviewConvert converts text for the in-app playground. It returns the
// converted text and the direction used ("" when nothing convertible).
func (a *App) PreviewConvert(text string) PreviewResult {
	cfg := a.Config()
	res, n, dir := convertText(text, converter.Mode(cfg.Mode), cfg.ConvertOptions())
	return PreviewResult{Result: res, Direction: string(dir), Changed: n}
}

// convertText converts s and reports the direction actually applied (for the
// UI message). ConvertWith covers both normal and shift-ignored tables; the
// direction comes from ConvertWithDir (mixed when both scripts were present).
func convertText(s string, mode converter.Mode, opt converter.Options) (string, int, converter.Mode) {
	return converter.ConvertWithDir(s, mode, opt)
}

// ConvertNow performs a conversion triggered by the hotkey or tray menu.
// source is "hotkey" or "tray".
func (a *App) ConvertNow(source string) {
	a.convert.Lock()
	defer a.convert.Unlock()

	cfg := a.Config()
	if !cfg.Enabled && source == "hotkey" {
		return
	}

	if cfg.Method == configMethodClipboard {
		a.convertClipboard(cfg)
		return
	}
	a.convertSelection(cfg)
}

func (a *App) convertClipboard(cfg config.Config) {
	text, err := winplat.GetClipboardText()
	if err != nil || strings.TrimSpace(text) == "" {
		a.notify("AltShift", "کلیپ‌بورد خالی است یا متن ندارد.")
		a.emitResult("", "کلیپ‌بورد خالی است.", "")
		return
	}
	out, n, dir := convertText(text, converter.Mode(cfg.Mode), cfg.ConvertOptions())
	if n == 0 {
		a.notify("AltShift", "متن کلیپ‌بورد قابل تبدیل نبود.")
		a.emitResult(text, "قابل تبدیل نبود.", "")
		return
	}
	if err := winplat.SetClipboardText(out); err != nil {
		a.notify("AltShift", "نوشتن در کلیپ‌بورد ناموفق بود.")
		return
	}
	a.flashTray()
	a.emitResult(out, "کلیپ‌بورد تبدیل شد ✓", string(dir))
	a.notify("AltShift", "کلیپ‌بورد تبدیل شد ✓")
}

func (a *App) convertSelection(cfg config.Config) {
	// Remember the user's clipboard so we can restore it afterwards.
	prevClip, _ := winplat.GetClipboardText()

	selected, ok := winplat.CopySelectedText(700 * time.Millisecond)
	if !ok || strings.TrimSpace(selected) == "" {
		a.notify("AltShift", "متنی انتخاب نشده بود؛ اول متن را انتخاب کنید.")
		if prevClip != "" {
			_ = winplat.SetClipboardText(prevClip)
		}
		return
	}
	out, n, dir := convertText(selected, converter.Mode(cfg.Mode), cfg.ConvertOptions())
	if n == 0 {
		a.notify("AltShift", "متن انتخاب‌شده قابل تبدیل نبود.")
		if prevClip != "" {
			_ = winplat.SetClipboardText(prevClip)
		}
		a.emitResult(selected, "قابل تبدیل نبود.", "")
		return
	}
	if err := winplat.SetClipboardText(out); err != nil {
		a.notify("AltShift", "نوشتن در کلیپ‌بورد ناموفق بود.")
		return
	}
	// Let the clipboard settle, then paste over the selection.
	time.Sleep(25 * time.Millisecond)
	winplat.PasteClipboard()
	// Restore the previous clipboard once the paste has landed.
	time.Sleep(180 * time.Millisecond)
	if prevClip != "" && prevClip != out {
		_ = winplat.SetClipboardText(prevClip)
	}
	a.flashTray()
	a.emitResult(out, "متن انتخاب‌شده تبدیل شد ✓", string(dir))
	a.notify("AltShift", "متن انتخاب‌شده تبدیل شد ✓")
}

func (a *App) flashTray() {
	if a.tray != nil {
		a.tray.FlashActive()
	}
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "converted")
	}
}

func (a *App) emitResult(result, message, direction string) {
	a.mu.Lock()
	a.lastResult = result
	a.lastConvertAt = time.Now()
	a.mu.Unlock()
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "convert:result", map[string]interface{}{
			"result":    result,
			"message":   message,
			"direction": direction,
		})
	}
}
