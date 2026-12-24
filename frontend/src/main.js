// AltShift settings frontend (plain JS, no build step).
//
// The Go backend is exposed by Wails as window.go.main.App.*
// To keep the page usable in a plain browser preview (where window.go is
// absent), every backend call goes through safe() below.

const IS_WAILS = typeof window !== "undefined" && !!window.go && !!window.go.main && !!window.go.main.App;

const $ = (id) => document.getElementById(id);

function api() {
    return window.go.main.App;
}

function reportError(err) {
    console.error(err);
    toast(err && err.message ? err.message : String(err), true);
}

function toast(message, isError) {
    const el = $("toast");
    el.textContent = message;
    el.classList.toggle("error", !!isError);
    el.classList.add("show");
    clearTimeout(toast._t);
    toast._t = setTimeout(() => el.classList.remove("show"), 2600);
}

// ---------------- state ----------------
let settings = {
    hotkey: "Ctrl+Alt+K",
    hotkeyRegistered: "Ctrl+Alt+K",
    hotkeyOK: true,
    hotkeyError: "",
    mode: "auto",
    method: "selection",
    enabled: true,
    startWithWindows: false,
    shiftAsLower: false,
};

const MODE_HINTS = {
    auto: "هر کلمه جداگانه تشخیص داده می‌شود؛ متن ترکیبی فارسی و انگلیسی هم در یک بار درست می‌شود.",
    en2fa: "هر متن انگلیسی/لاتین همیشه به حروف فارسی تبدیل می‌شود.",
    fa2en: "هر متن فارسی همیشه به حروف انگلیسی تبدیل می‌شود.",
};

const METHOD_HINTS = {
    selection: "متن انتخاب‌شده کپی، تبدیل و در همان محل جایگزین می‌شود (کلیپ‌بورد قبلی حفظ می‌شود).",
    clipboard: "فقط متن داخل کلیپ‌بورد تبدیل و جایگزین می‌شود؛ به انتخاب متن کاری ندارد.",
};

// ---------------- rendering ----------------
function render() {
    const display = $("hotkeyDisplay");
    if (!capturing) {
        const pretty = (settings.hotkeyRegistered || settings.hotkey).split("+").join(" + ");
        display.textContent = pretty;
    }
    display.classList.toggle("capturing", capturing);

    // direction segmented
    for (const b of $("modeGroup").querySelectorAll("button")) {
        b.setAttribute("aria-checked", String(b.dataset.mode === settings.mode));
    }
    $("modeHint").textContent = MODE_HINTS[settings.mode] || "";

    // method segmented
    for (const b of $("methodGroup").querySelectorAll("button")) {
        b.setAttribute("aria-checked", String(b.dataset.method === settings.method));
    }
    $("methodHint").textContent = METHOD_HINTS[settings.method] || "";

    $("enabledToggle").checked = !!settings.enabled;
    $("startupToggle").checked = !!settings.startWithWindows;
    $("shiftToggle").checked = !!settings.shiftAsLower;

    const pill = $("statusPill");
    const dot = $("statusDot");
    const text = $("statusText");
    pill.classList.toggle("off", !settings.enabled);
    if (!settings.enabled) {
        text.textContent = "غیرفعال";
    } else if (settings.hotkeyOK === false) {
        text.textContent = "خطا در ثبت کلید";
        pill.classList.add("error");
    } else {
        text.textContent = "فعال";
        pill.classList.remove("error");
    }

    const errEl = $("hotkeyError");
    if (settings.hotkeyOK === false && settings.hotkeyError) {
        errEl.textContent = settings.hotkeyError;
        errEl.hidden = false;
    } else {
        errEl.hidden = true;
    }
}

async function refresh() {
    if (!IS_WAILS) {
        render();
        return;
    }
    try {
        settings = await api().GetSettings();
    } catch (err) {
        console.error(err);
    }
    render();
}

// ---------------- hotkey capture ----------------
let capturing = false;

const MODIFIER_KEYS = new Set(["Control", "Alt", "Shift", "Meta", "OS", "AltGraph"]);

function keyNameFromEvent(e) {
    const code = e.code || "";
    // Letters
    if (code.startsWith("Key")) return code.slice(3).toUpperCase();
    // Digits (top row)
    if (code.startsWith("Digit")) return code.slice(5);
    // Function keys
    if (/^F([1-9]|1[0-9]|2[0-4])$/.test(code)) return code;
    // Numpad digits
    if (code.startsWith("Numpad") && /\d$/.test(code)) return code.slice(6);
    // Symbols by physical key
    const symbols = {
        Semicolon: ";", Equal: "=", Comma: ",", Minus: "-", Period: ".", Slash: "/",
        Backquote: "`", BracketLeft: "[", Backslash: "\\", BracketRight: "]", Quote: "'",
    };
    if (symbols[code]) return symbols[code];
    // Named keys
    const named = {
        Space: "Space", Tab: "Tab", Enter: "Enter", NumpadEnter: "Enter",
        Backspace: "Backspace", Insert: "Insert", Delete: "Delete",
        Home: "Home", End: "End", PageUp: "PageUp", PageDown: "PageDown",
        ArrowUp: "Up", ArrowDown: "Down", ArrowLeft: "Left", ArrowRight: "Right",
        PrintScreen: "PrintScreen", Pause: "Pause", ScrollLock: "ScrollLock",
        NumLock: "NumLock", CapsLock: "CapsLock",
    };
    return named[code] || "";
}

function modifiersFromEvent(e) {
    const mods = [];
    if (e.ctrlKey) mods.push("Ctrl");
    if (e.altKey) mods.push("Alt");
    if (e.shiftKey) mods.push("Shift");
    if (e.metaKey) mods.push("Win");
    return mods;
}

function prettyMods(mods) {
    return mods.map((m) => (m === "Space" ? "Space" : m)).join(" + ");
}

// Capture only starts when the user explicitly clicks the hotkey box. It
// suspends the registered hotkey in memory (without touching the saved
// "enabled" setting) and always resumes it when capture ends — on Esc, on
// choosing a combination, or when the window loses focus — so a key grab can
// never stay stuck.
function startCapture() {
    if (capturing) return;
    capturing = true;
    $("captureHint").hidden = false;
    $("hotkeyError").hidden = true;

    // Temporarily release the current hotkey so the combination being
    // pressed is not swallowed by Windows itself.
    if (IS_WAILS) {
        api().SuspendHotkey().catch(() => {});
    }
    render();
    toast("ترکیب جدید را فشار دهید…");
}

function stopCapture(resume) {
    if (!capturing) return;
    capturing = false;
    $("captureHint").hidden = true;
    if (resume && IS_WAILS) {
        api().ResumeHotkey().then(refresh).catch(() => refresh());
    }
    render();
}

function onCaptureKeyDown(e) {
    if (!capturing) return;
    e.preventDefault();
    e.stopPropagation();

    if (e.key === "Escape" || e.code === "Escape") {
        stopCapture(true);
        toast("تغییر کلید میانبر لغو شد.");
        return;
    }
    if (MODIFIER_KEYS.has(e.key)) {
        // Show pressed modifiers live.
        $("hotkeyDisplay").textContent = prettyMods(modifiersFromEvent(e)) || "…";
        return;
    }
    const key = keyNameFromEvent(e);
    if (!key) return;
    const mods = modifiersFromEvent(e);
    if (mods.length === 0) {
        $("hotkeyError").textContent = "حداقل یکی از Ctrl، Alt یا Win را نگه دارید.";
        $("hotkeyError").hidden = false;
        return;
    }
    if (mods.length === 1 && mods[0] === "Shift" && key.length === 1) {
        $("hotkeyError").textContent = "ترکیب Shift + حرف امن نیست؛ Ctrl یا Alt را هم اضافه کنید.";
        $("hotkeyError").hidden = false;
        return;
    }
    const spec = [...mods, key].join("+");
    capturing = false;
    $("captureHint").hidden = true;
    applyHotkey(spec);
}

async function applyHotkey(spec) {
    capturing = false;
    $("captureHint").hidden = true;
    if (!IS_WAILS) {
        settings.hotkey = spec;
        settings.hotkeyRegistered = spec;
        render();
        return;
    }
    try {
        const canonical = await api().SetHotkey(spec);
        toast("کلید میانبر ذخیره شد: " + (canonical || spec));
    } catch (err) {
        reportError(err);
    }
    // Re-register the (new or previous) hotkey that capture suspended.
    await api().ResumeHotkey().catch(() => {});
    settings = await api().GetSettings().catch(() => settings);
    render();
}

// ---------------- playback (test box) ----------------
async function runTestConvert() {
    const input = $("testInput").value;
    const out = $("testResult");
    if (!input.trim()) {
        out.className = "playground-result show empty";
        out.textContent = "اول یک متن بنویسید.";
        return;
    }
    if (!IS_WAILS) {
        out.className = "playground-result show empty";
        out.textContent = "این بخش داخل برنامه فعال است.";
        return;
    }
    try {
        const { result, direction, changed } = await api().PreviewConvert(input);
        if (!changed) {
            out.className = "playground-result show empty";
            out.textContent = "چیزی برای تبدیل پیدا نشد.";
            return;
        }
        out.className = "playground-result show";
        const dirLabel = direction === "fa2en" ? "فارسی ← انگلیسی" : direction === "en2fa" ? "انگلیسی ← فارسی" : direction === "mixed" ? "ترکیبی (هر دو جهت)" : "";
        out.textContent = result;
        if (dirLabel) {
            toast("جهت: " + dirLabel);
        }
    } catch (err) {
        reportError(err);
    }
}

// ---------------- event wiring ----------------
function wire() {
    const hk = $("hotkeyDisplay");
    // Only an explicit click starts capture (never focus/Tab/hover).
    hk.addEventListener("click", startCapture);
    window.addEventListener("keydown", onCaptureKeyDown, true);
    // Any way of leaving the window cancels capture and restores the hotkey.
    window.addEventListener("blur", () => stopCapture(true));
    document.addEventListener("visibilitychange", () => {
        if (document.hidden) stopCapture(true);
    });

    $("btnResetHotkey").addEventListener("click", () => {
        applyHotkey("Ctrl+Alt+K");
    });

    const btnQuit = $("btnQuit");
    if (btnQuit) {
        btnQuit.addEventListener("click", () => {
            if (IS_WAILS) api().Quit().catch(() => {});
        });
    }

    $("modeGroup").addEventListener("click", async (e) => {
        const btn = e.target.closest("button[data-mode]");
        if (!btn) return;
        const mode = btn.dataset.mode;
        if (IS_WAILS) {
            try {
                await api().SetMode(mode);
            } catch (err) {
                reportError(err);
                return;
            }
        }
        settings.mode = mode;
        render();
    });

    $("methodGroup").addEventListener("click", async (e) => {
        const btn = e.target.closest("button[data-method]");
        if (!btn) return;
        const method = btn.dataset.method;
        if (IS_WAILS) {
            try {
                await api().SetMethod(method);
            } catch (err) {
                reportError(err);
                return;
            }
        }
        settings.method = method;
        render();
    });

    $("enabledToggle").addEventListener("change", async (e) => {
        if (!IS_WAILS) {
            settings.enabled = e.target.checked;
            render();
            return;
        }
        try {
            await api().SetEnabled(e.target.checked);
            settings = await api().GetSettings();
        } catch (err) {
            reportError(err);
            settings = await api().GetSettings().catch(() => settings);
        }
        render();
    });

    $("startupToggle").addEventListener("change", async (e) => {
        const want = e.target.checked;
        if (!IS_WAILS) {
            settings.startWithWindows = want;
            render();
            return;
        }
        try {
            await api().SetStartWithWindows(want);
            toast(want ? "اجرا در شروع ویندوز فعال شد." : "اجرا در شروع ویندوز غیرفعال شد.");
        } catch (err) {
            reportError(err);
        }
        settings = await api().GetSettings().catch(() => settings);
        render();
    });

    $("shiftToggle").addEventListener("change", async (e) => {
        const want = e.target.checked;
        if (!IS_WAILS) {
            settings.shiftAsLower = want;
            render();
            return;
        }
        try {
            await api().SetShiftAsLower(want);
            toast(want ? "نادیده گرفتن Shift فعال شد." : "نادیده گرفتن Shift غیرفعال شد.");
        } catch (err) {
            reportError(err);
        }
        settings = await api().GetSettings().catch(() => settings);
        render();
    });

    $("btnTestConvert").addEventListener("click", runTestConvert);
    $("testInput").addEventListener("keydown", (e) => {
        if (e.key === "Enter" && (e.ctrlKey || e.metaKey)) {
            e.preventDefault();
            runTestConvert();
        }
    });
}

// ---------------- live updates from Go ----------------
function subscribe() {
    if (!IS_WAILS || !window.runtime) return;
    try {
        window.runtime.EventsOn("settings:changed", () => refresh());
        window.runtime.EventsOn("hotkey:error", (msg) => {
            toast(msg || "خطا در ثبت کلید میانبر", true);
            refresh();
        });
        window.runtime.EventsOn("convert:result", (data) => {
            if (!data) return;
            if (data.result) {
                const out = $("testResult");
                out.className = "playground-result show";
                out.textContent = data.result;
            }
            if (data.message) {
                toast(data.message, /ناموفق|خالی|نبود/.test(data.message));
            }
        });
        window.runtime.EventsOn("converted", () => {
            // refresh status in case enabled/hotkey changed elsewhere
            refresh();
        });
    } catch (err) {
        console.warn("events unavailable", err);
    }
}

window.addEventListener("DOMContentLoaded", () => {
    wire();
    subscribe();
    refresh();
});
