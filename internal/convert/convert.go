// Package converter converts text that was typed with the wrong keyboard
// layout (Persian <-> English) using the standard Windows US and Persian
// (Farsi) keyboard layouts.
package converter

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Mode selects the conversion direction.
type Mode string

const (
	// ModeAuto converts each whitespace-separated token in the direction its
	// script calls for: tokens with Latin letters become Persian, tokens with
	// Persian letters become English (so texts mixing both mistakes are fixed
	// in one pass), and tokens without letters are left as they are.
	ModeAuto Mode = "auto"
	// ModeEnToFa always converts English-layout text to Persian-layout text.
	ModeEnToFa Mode = "en2fa"
	// ModeFaToEn always converts Persian-layout text to English-layout text.
	ModeFaToEn Mode = "fa2en"
	// ModeMixed is reported by ConvertAuto when the text contained runs of both
	// layouts (e.g. Persian typed on an English layout next to English typed on
	// a Persian layout) and both directions were applied. It is not a
	// selectable mode.
	ModeMixed Mode = "mixed"
)

// ValidMode reports whether m is a known mode.
func ValidMode(m Mode) bool {
	switch m {
	case ModeAuto, ModeEnToFa, ModeFaToEn:
		return true
	}
	return false
}

type keyRow struct {
	enU, enS string // US layout: same key unshifted / shifted
	faU, faS string // Persian layout: same key unshifted / shifted
}

// Standard Windows layouts: 00000409 (US) and 00000429 (Persian / Farsi).
// Verified against ToUnicodeEx with LoadKeyboardLayout("00000429").
var layout = []keyRow{
	{"`", "~", "÷", "×"},
	{"1", "!", "1", "!"},
	{"2", "@", "2", "@"},
	{"3", "#", "3", "#"},
	{"4", "$", "4", "$"},
	{"5", "%", "5", "%"},
	{"6", "^", "6", "^"},
	{"7", "&", "7", "&"},
	{"8", "*", "8", "*"},
	{"9", "(", "9", ")"},
	{"0", ")", "0", "("},
	{"-", "_", "-", "_"},
	{"=", "+", "=", "+"},
	{"q", "Q", "ض", "ً"},
	{"w", "W", "ص", "ٌ"},
	{"e", "E", "ث", "ٍ"},
	{"r", "R", "ق", "ريال"},
	{"t", "T", "ف", "،"},
	{"y", "Y", "غ", "؛"},
	{"u", "U", "ع", ","},
	{"i", "I", "ه", "]"},
	{"o", "O", "خ", "["},
	{"p", "P", "ح", "\\"},
	{"[", "{", "ج", "}"},
	{"]", "}", "چ", "{"},
	{"\\", "|", "پ", "|"},
	{"a", "A", "ش", "َ"},
	{"s", "S", "س", "ُ"},
	{"d", "D", "ی", "ِ"},
	{"f", "F", "ب", "ّ"},
	{"g", "G", "ل", "ۀ"},
	{"h", "H", "ا", "آ"},
	{"j", "J", "ت", "ـ"},
	{"k", "K", "ن", "«"},
	{"l", "L", "م", "»"},
	{";", ":", "ک", ":"},
	{"'", "\"", "گ", "\""},
	{"z", "Z", "ظ", "ة"},
	{"x", "X", "ط", "ي"},
	{"c", "C", "ز", "ژ"},
	{"v", "V", "ر", "ؤ"},
	{"b", "B", "ذ", "إ"},
	{"n", "N", "د", "أ"},
	{"m", "M", "ئ", "ء"},
	{",", "<", "و", "<"},
	{".", ">", ".", ">"},
	{"/", "?", "/", "؟"},
}

// Options controls how the layout tables are applied.
type Options struct {
	// IgnoreShift treats letter keys as if Shift were not held. When Caps
	// Lock was on, typed text arrives as UPPERCASE Latin letters; with
	// IgnoreShift those convert like their lowercase keys ("SALAM" becomes
	// "سشمشئ") instead of the shifted Persian row (diacritics such as "ُ"
	// and "َ"). In the reverse direction shifted Persian letters (diacritics,
	// "آ", "«" …) become the lowercase English letter of the same key.
	IgnoreShift bool
}

// Separate lookup tables. Multi-character strings (e.g. "ريال", "«") are
// matched greedily (longest first) before single characters.
// The *NoShift tables are used when Options.IgnoreShift is set.
var enToFa, faToEn, enToFaNoShift, faToEnNoShift map[string]string

func isUpperLetter(s string) bool {
	return len(s) == 1 && s[0] >= 'A' && s[0] <= 'Z'
}

func init() {
	n := len(layout)*2 + 16
	enToFa = make(map[string]string, n)
	faToEn = make(map[string]string, n)
	enToFaNoShift = make(map[string]string, n)
	faToEnNoShift = make(map[string]string, n)
	for _, r := range layout {
		put(enToFa, r.enU, r.faU)
		put(enToFa, r.enS, r.faS)
		put(faToEn, r.faU, r.enU)
		put(faToEn, r.faS, r.enS)

		// Shift ignored: a letter key behaves as its unshifted row in both
		// directions, so "A" becomes "ش" instead of "َ" and "آ" becomes "h"
		// instead of "H". Digits and punctuation keep their normal mapping
		// because Caps Lock does not change them.
		faOutS, enOutS := r.faS, r.enS
		if isUpperLetter(r.enS) {
			faOutS, enOutS = r.faU, r.enU
		}
		put(enToFaNoShift, r.enU, r.faU)
		put(enToFaNoShift, r.enS, faOutS)
		put(faToEnNoShift, r.faU, r.enU)
		put(faToEnNoShift, r.faS, enOutS)
	}
	// Space and digits stay themselves.
	put(enToFa, " ", " ")
	put(faToEn, " ", " ")
	put(enToFaNoShift, " ", " ")
	put(faToEnNoShift, " ", " ")
	for d := '0'; d <= '9'; d++ {
		put(enToFa, string(d), string(d))
		put(faToEn, string(d), string(d))
		put(enToFaNoShift, string(d), string(d))
		put(faToEnNoShift, string(d), string(d))
	}
	maxKeyLen = computeMaxKeyLen()
}

func put(m map[string]string, k, v string) {
	if k == "" {
		return
	}
	if _, exists := m[k]; !exists {
		m[k] = v
	}
}

// maxKeyLen is the longest key in any direction (used for greedy matching).
// It is filled inside init() AFTER the lookup tables are built (package-level
// var initializers run before init, so it cannot be computed there).
var maxKeyLen int

func computeMaxKeyLen() int {
	n := 1
	for k := range enToFa {
		if len(k) > n {
			n = len(k)
		}
	}
	for k := range faToEn {
		if len(k) > n {
			n = len(k)
		}
	}
	return n
}

// IsPersianLetter reports whether r is a letter of the Arabic/Persian script
// (main blocks, presentation forms).
func IsPersianLetter(r rune) bool {
	switch {
	case r >= 0x0621 && r <= 0x064A: // Arabic letters
		return true
	case r >= 0x0671 && r <= 0x06D3: // Arabic supplement + Persian letters (پ چ ژ گ ک ی ...)
		return true
	case r >= 0x06FA && r <= 0x06FF:
		return true
	case r >= 0xFB50 && r <= 0xFDFF: // presentation forms A
		return true
	case r >= 0xFE70 && r <= 0xFEFF: // presentation forms B
		return true
	}
	return false
}

// IsArabicDiacritic reports whether r is a diacritic (harakat) or tatweel
// that should not count as a strong signal of the text's language.
func IsArabicDiacritic(r rune) bool {
	switch r {
	case 0x0640, 0x064B, 0x064C, 0x064D, 0x064E, 0x064F, 0x0650, 0x0651, 0x0652, 0x0653, 0x0654, 0x0655, 0x0670:
		return true
	}
	return false
}

// tableFor returns the conversion table for an explicit direction.
func tableFor(mode Mode) map[string]string {
	switch mode {
	case ModeEnToFa:
		return enToFa
	case ModeFaToEn:
		return faToEn
	}
	return nil
}

// tokenDirection decides how a single whitespace-separated token should be
// converted in automatic mode:
//
//   - Latin letters in the token -> they were meant to be Persian (typed on
//     the English layout), so convert English -> Persian;
//   - Persian letters in the token -> they were meant to be English (typed on
//     the Persian layout), so convert Persian -> English;
//   - no letters at all (digits, punctuation, symbols) -> leave untouched.
//
// A token that contains both scripts uses the majority; a tie goes to the
// script of the first letter.
func tokenDirection(tok string) Mode {
	return tokenDirectionWith(tok, false)
}

// tokenDirectionWith is tokenDirection with a flag for no-shift mode: text
// typed with Caps Lock on a Persian layout can consist only of diacritics
// (e.g. "َُ" for "sa"), so they count as Persian letters and the token is
// converted back to English.
func tokenDirectionWith(tok string, diacriticsPersian bool) Mode {
	fa, en := 0, 0
	var first Mode
	for _, r := range tok {
		switch {
		case IsPersianLetter(r) || (diacriticsPersian && IsArabicDiacritic(r)):
			fa++
			if first == "" {
				first = ModeFaToEn
			}
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
			en++
			if first == "" {
				first = ModeEnToFa
			}
		}
	}
	switch {
	case fa > en:
		return ModeFaToEn
	case en > fa:
		return ModeEnToFa
	case fa > 0:
		return first
	}
	return ""
}

// convertAuto converts text in automatic mode. Each whitespace-separated token
// is converted on its own, so text that mixes both mistakes (some Persian
// typed on the English layout next to some English typed on the Persian
// layout) is fixed in a single pass: Latin-letter tokens become Persian and
// Persian-letter tokens become English.
func convertAuto(s string) (string, int, Mode) {
	return convertAutoWith(s, enToFa, faToEn, false)
}

func convertAutoWith(s string, enTbl, faTbl map[string]string, diacriticsPersian bool) (string, int, Mode) {
	var b strings.Builder
	b.Grow(len(s)*2 + 8)
	changed := 0
	usedEn, usedFa := false, false
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if unicode.IsSpace(r) || unicode.Is(unicode.Zs, r) {
			b.WriteString(s[i : i+size])
			i += size
			continue
		}
		// Find the end of this token (next whitespace).
		j := i + size
		for j < len(s) {
			r2, sz := utf8.DecodeRuneInString(s[j:])
			if unicode.IsSpace(r2) || unicode.Is(unicode.Zs, r2) {
				break
			}
			j += sz
		}
		tok := s[i:j]
		switch tokenDirectionWith(tok, diacriticsPersian) {
		case ModeEnToFa:
			out, n := convertWith(tok, enTbl)
			b.WriteString(out)
			if n > 0 {
				changed += n
				usedEn = true
			}
		case ModeFaToEn:
			out, n := convertWith(tok, faTbl)
			b.WriteString(out)
			if n > 0 {
				changed += n
				usedFa = true
			}
		default:
			b.WriteString(tok)
		}
		i = j
	}
	switch {
	case changed == 0:
		return b.String(), 0, ""
	case usedEn && usedFa:
		return b.String(), changed, ModeMixed
	case usedEn:
		return b.String(), changed, ModeEnToFa
	default:
		return b.String(), changed, ModeFaToEn
	}
}

func convertWith(s string, table map[string]string) (string, int) {
	var b strings.Builder
	b.Grow(len(s) * 2 + 8)
	changed := 0
	for i := 0; i < len(s); {
		maxL := maxKeyLen
		if rem := len(s) - i; rem < maxL {
			maxL = rem
		}
		matched := false
		for l := maxL; l >= 1; l-- {
			if out, ok := table[s[i:i+l]]; ok {
				if out != s[i:i+l] {
					changed += len([]rune(s[i : i+l]))
				}
				b.WriteString(out)
				i += l
				matched = true
				break
			}
		}
		if !matched {
			// Unknown byte (UTF-8 continuation, emoji, unsupported symbol):
			// copy exactly one rune unchanged.
			r, size := decodeRune(s[i:])
			b.WriteRune(r)
			i += size
		}
	}
	return b.String(), changed
}

// decodeRune decodes the first UTF-8 rune of s. Invalid bytes are returned
// as RuneError consuming one byte.
func decodeRune(s string) (rune, int) {
	return utf8.DecodeRuneInString(s)
}

// Convert converts s using the given mode and returns the result together
// with the number of symbols that actually changed. ModeAuto converts every
// token in the direction its own script calls for (see convertAuto).
func Convert(s string, mode Mode) (string, int) {
	return ConvertWith(s, mode, Options{})
}

// ConvertWith is Convert with explicit options (see Options.IgnoreShift).
func ConvertWith(s string, mode Mode, opt Options) (string, int) {
	res, n, _ := ConvertWithDir(s, mode, opt)
	return res, n
}

// ConvertWithDir is ConvertWith plus the direction that was applied
// (ModeEnToFa, ModeFaToEn, ModeMixed, a single explicit mode, or "" when
// nothing was convertible).
func ConvertWithDir(s string, mode Mode, opt Options) (string, int, Mode) {
	if s == "" {
		return s, 0, ""
	}
	if opt.IgnoreShift {
		return convertNoShift(s, mode)
	}
	if mode == ModeAuto || mode == "" {
		return convertAuto(s)
	}
	table := tableFor(mode)
	if table == nil {
		return s, 0, ""
	}
	out, n := convertWith(s, table)
	if n == 0 {
		return out, 0, ""
	}
	return out, n, mode
}

func tableForNoShift(mode Mode) map[string]string {
	switch mode {
	case ModeEnToFa:
		return enToFaNoShift
	case ModeFaToEn:
		return faToEnNoShift
	}
	return nil
}

// convertNoShift converts s with the Shift-ignoring tables (Caps Lock
// correction). Auto mode works token by token exactly like convertAuto, only
// with the tables: latin tokens become unshifted Persian ("SALAM" -> "سشمشئ")
// and Persian tokens become lowercase English, so diacritics typed with Caps
// Lock on ("آ" "«" "ّ" …) turn back into their base letters ("h" "k" "f")
// instead of uppercase Latin ("H" "K" "F").
func convertNoShift(s string, mode Mode) (string, int, Mode) {
	if mode == ModeAuto || mode == "" {
		return convertAutoWith(s, enToFaNoShift, faToEnNoShift, true)
	}
	table := tableForNoShift(mode)
	if table == nil {
		return s, 0, ""
	}
	out, n := convertWith(s, table)
	if n == 0 {
		return out, 0, ""
	}
	return out, n, mode
}

// ConvertAuto converts s with automatic per-token direction detection and
// reports which direction was used: ModeEnToFa, ModeFaToEn, ModeMixed when
// both directions were applied, or "" when nothing could be converted.
func ConvertAuto(s string) (result string, changed int, dir Mode) {
	if s == "" {
		return s, 0, ""
	}
	return convertAuto(s)
}

// HasConvertible reports whether s has anything the converter would change.
func HasConvertible(s string, mode Mode) bool {
	return HasConvertibleWith(s, mode, Options{})
}

// HasConvertibleWith is HasConvertible with explicit options.
func HasConvertibleWith(s string, mode Mode, opt Options) bool {
	_, n := ConvertWith(s, mode, opt)
	return n > 0
}
