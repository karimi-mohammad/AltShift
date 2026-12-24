# AltShift

**تبدیل سریع متن بین کیبورد فارسی و انگلیسی — وقتی با چیدمان اشتباه تایپ شده.**

یک برنامه‌ی سبک ویندوز (System Tray) که با یک کلید میانبر، متن انتخاب‌شده را بین فارسی و انگلیسی جابه‌جا می‌کند. مثلاً «sghl nkdh» را به «سلام دنیا» و «سلام» را به «sghl» تبدیل می‌کند.

<p align="center">
  <img src="build/appicon.png" width="160" alt="AltShift"/>
</p>

## ویژگی‌ها

- **کلید میانبر سراسری** (پیش‌فرض `Ctrl+Alt+K`) — در هر برنامه‌ای کار می‌کند؛ قابل تغییر از تنظیمات.
- **تشخیص خودکار جهت تبدیل** — هر کلمه بر اساس خطش تشخیص داده می‌شود؛ متن ترکیبی فارسی و انگلیسی هم در یک بار درست می‌شود.
- **جهت دستی** — همیشه «انگلیسی ← فارسی» یا «فارسی ← انگلیسی».
- **دو روش کار** — جایگزینی متن انتخاب‌شده (کپی، تبدیل و Paste در همان محل) یا فقط کلیپ‌بورد.
- **گزینه‌ی «Shift را نادیده بگیر (مخصوص Caps Lock)»** — اگر هنگام تایپ Caps Lock یا Shift روشن بوده، حروف مثل حالت عادی تبدیل می‌شوند؛ مثلاً `SALAM` به «سشمشئ» تبدیل می‌شود نه به اعراب.
- **اجرا در شروع ویندوز** — به‌صورت خودکار در System Tray.
- **رابط فارسی و راست‌به‌چپ** با تم سرمه‌ای/کهربایی الهام‌گرفته از ایکون برنامه.
- **بدون وابستگی خارجی در زمان اجرا** — یک فایل exe، clipboard و SendInput خالص Win32.

## نصب و استفاده

### نسخه‌ی آماده

فایل `AltShift.exe` را از بخش Releases همین مخزن گیت‌هاب دانلود و اجرا کنید. WebView2 روی ویندوز ۱۰/۱۱ معمولاً از قبل نصب است.

### ساخت از سورس

پیش‌نیازها:

- [Go](https://go.dev/) 1.26 یا جدیدتر
- [Wails CLI v2](https://wails.io/docs/gettingstarted/installation) (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`)
- WebView2 Runtime (روی ویندوز ۱۰/۱۱ پیش‌نصب است)

```powershell
wails build
```

خروجی: `build\bin\AltShift.exe`. برای ساخت نصب‌کننده (NSIS):

```powershell
wails build -nsis
```

برای توسعه‌ی زنده:

```powershell
wails dev
```

## نحوه‌ی کار

1. در هر برنامه‌ای متن را انتخاب کنید (یا به کلیپ‌بورد کپی کنید).
2. کلید میانبر را بزنید.
3. متن دوباره در همان محل جایگزین می‌شود (کلیپ‌بورد قبلی حفظ می‌شود) و آیکون Tray یک لحظه سبز می‌شود.

تنظیمات در `%APPDATA%\AltShift\config.json` ذخیره می‌شود.

## ساختار پروژه

```
main.go                  نقطه‌ی ورود Wails و embed شدن فرانت‌اند
app.go                   کنترلر اصلی: تنظیمات، تبدیل، نوتیفیکیشن
tray_windows.go          آیکون و منوی System Tray
internal/
  convert/               جدول‌های چیدمان US و فارسی (00000429) و منطق تبدیل
  config/                بارگذاری و ذخیره‌ی تنظیمات
  winplat/               Win32: RegisterHotKey، SendInput، Clipboard
  startup/               ثبت اجرای خودکار در رجیستری ویندوز
frontend/src/            رابط کاربری (HTML/CSS/JS خالص، بدون build step)
icons/                   طراحی‌های ایکون + اسکریپت تولید (ایکون فعال: 03-bilingual-glyphs-dark)
build/                   فایل‌های ساخت Wails و خروجی exe
```

## لایسنس

این پروژه تحت [لایسنس MIT](LICENSE) منتشر شده است — استفاده، تغییر و توزیع آزاد است، به شرط نگه‌داشتن نام نویسنده و متن لایسنس.

**نقل‌قول با ذکر منبع:** اگر از این پروژه یا بخشی از کد آن در پروژه‌ی خودتان استفاده کردید، لطفاً نام نویسنده (**Mohammad Karimi**) و لینک همین مخزن را ذکر کنید.

### وابستگی‌ها

- [Wails v2](https://github.com/wailsapp/wails) — MIT
- [energye/systray](https://github.com/energye/systray) — Apache-2.0
- [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) — BSD-3-Clause
- فونت [Vazirmatn](https://github.com/rastikerdar/vazirmatn) — SIL Open Font License 1.1
