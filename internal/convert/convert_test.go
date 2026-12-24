package converter

import "testing"

func TestEnToFa(t *testing.T) {
	cases := map[string]string{
		"hello":          "اثممخ",
		"Hello World":    "آثممخ ٌخقمی",
		"salam":          "سشمشئ",
		"test 123":       "فثسف 123",
		"a b c":          "ش ذ ز",
		"khobi":          "ناخذه",
		"stack overflow": "سفشزن خرثقبمخص",
		"gmail.com":      "لئشهم.زخئ",
		"[bracket]":      "جذقشزنثفچ",
		"a;l'v":          "شکمگر",
		"Rial":           "ريالهشم",
		"A":              "َ",
		"hi!":            "اه!",
		"hi there":       "اه فاثقث",
		"what's up?":     "صاشفگس عح؟",
		"world":          "صخقمی",
	}
	for in, want := range cases {
		got, _ := Convert(in, ModeEnToFa)
		if got != want {
			t.Errorf("EnToFa(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFaToEn(t *testing.T) {
	cases := map[string]string{
		"سلام":       "sghl",
		"خوبی":       "o,fd",
		"اثممخ":      "hello",
		"صخقمی":      "world",
		"سشمشئ":      "salam",
		"فثسف 123":   "test 123",
		"ش ذ ز":      "a b c",
		"جذقشزنثفچ":  "[bracket]",
		"شکمگر":      "a;l'v",
		"ه":          "i",
		"ه]":         "iI",
		"م":          "l",
		"صاشفگس عح؟": "what's up?",
		"خوه":        "o,i",
	}
	for in, want := range cases {
		got, _ := Convert(in, ModeFaToEn)
		if got != want {
			t.Errorf("FaToEn(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAuto(t *testing.T) {
	cases := []struct {
		in   string
		want string
		dir  Mode
	}{
		{"hello world", "اثممخ صخقمی", ModeEnToFa},
		{"سلام دنیا", "sghl nkdh", ModeFaToEn},
		{"", "", ""},
		{"12345", "12345", ""},
		{"...", "...", ""},
	}
	for _, c := range cases {
		got, _, dir := ConvertAuto(c.in)
		if got != c.want {
			t.Errorf("ConvertAuto(%q) = %q, want %q", c.in, got, c.want)
		}
		if dir != c.dir {
			t.Errorf("ConvertAuto(%q) dir = %q, want %q", c.in, dir, c.dir)
		}
	}
}

func TestAutoMixedLanguages(t *testing.T) {
	// Part typed with the wrong layout each way: Latin-letter tokens are meant
	// to be Persian and Persian-letter tokens are meant to be English. Both
	// must be fixed in a single call.
	cases := []struct {
		in   string
		want string
		dir  Mode
	}{
		// "sghl nkdh" (meant: سلام دنیا) followed by "سلام" (meant: sghl)
		// and "hello" (meant: اثممخ): every token is fixed in one call.
		{"sghl nkdh سلام hello", "سلام دنیا sghl اثممخ", ModeMixed},
		{"sghl سلام", "سلام sghl", ModeMixed},
		{"سلام hello", "sghl اثممخ", ModeMixed},
		{"salam دوست", "سشمشئ n,sj", ModeMixed},
		// Numbers / punctuation tokens stay untouched while letters convert.
		{"123 sghl !!! سلام 456", "123 سلام !!! sghl 456", ModeMixed},
	}
	for _, c := range cases {
		got, _, dir := ConvertAuto(c.in)
		if got != c.want {
			t.Errorf("ConvertAuto(%q) = %q, want %q", c.in, got, c.want)
		}
		if dir != c.dir {
			t.Errorf("ConvertAuto(%q) dir = %q, want %q", c.in, dir, c.dir)
		}
		// Convert with ModeAuto must behave identically.
		got2, n2 := Convert(c.in, ModeAuto)
		if got2 != c.want || n2 == 0 {
			t.Errorf("Convert(%q, ModeAuto) = %q, %d; want %q", c.in, got2, n2, c.want)
		}
	}
}

func TestAutoMixedOnlyLettersToggle(t *testing.T) {
	// A token containing both scripts: majority wins (4 Latin vs 4 Persian is
	// a tie, broken by the first letter -> English -> Persian, where Persian
	// letters are simply not part of that layout's table and stay as-is). The
	// next token is Persian -> English.
	got, _, dir := ConvertAuto("sghlسلام دنیا")
	if got != "سلامسلام nkdh" {
		t.Errorf("got %q (dir %q)", got, dir)
	}
	if dir != ModeMixed {
		t.Errorf("dir = %q, want mixed", dir)
	}
}

func TestRoundTripLowerLetters(t *testing.T) {
	for r := 'a'; r <= 'z'; r++ {
		in := string(r)
		fa, n := Convert(in, ModeEnToFa)
		if n != 1 {
			t.Fatalf("EnToFa(%q) changed %d", in, n)
		}
		back, _ := Convert(fa, ModeFaToEn)
		if back != in {
			t.Errorf("round trip %q -> %q -> %q", in, fa, back)
		}
	}
}

func TestShiftedKeys(t *testing.T) {
	cases := map[string]string{
		"A": "َ",
		"!": "!",
		"?": "؟",
		"R": "ريال",
		"W": "ٌ",
		"H": "آ",
		"e": "ث",
		"E": "ٍ",
		"[": "ج",
		"{": "}",
	}
	for in, want := range cases {
		if got, _ := Convert(in, ModeEnToFa); got != want {
			t.Errorf("EnToFa(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestUnicodeDigitsAndEmojiPreserved(t *testing.T) {
	got, _ := Convert("hello 😀 ۱۲۳", ModeEnToFa)
	if got != "اثممخ 😀 ۱۲۳" {
		t.Errorf("got %q", got)
	}
}

func TestHasConvertible(t *testing.T) {
	if !HasConvertible("hello", ModeAuto) {
		t.Error("hello should be convertible")
	}
	if HasConvertible("", ModeAuto) {
		t.Error("empty should not be convertible")
	}
	if HasConvertible("12345", ModeAuto) {
		t.Error("digits should not be convertible")
	}
}

func TestPhoneNumberUntouched(t *testing.T) {
	got, _ := Convert("09121234567", ModeAuto)
	if got != "09121234567" {
		t.Errorf("phone -> %q", got)
	}
}

func TestIgnoreShiftEnToFa(t *testing.T) {
	opt := Options{IgnoreShift: true}
	cases := map[string]string{
		"SALAM":       "سشمشئ",
		"HELLO WORLD": "اثممخ صخقمی",
		"Hello World": "اثممخ صخقمی", // capital H acts like h -> ا
		"123":         "123",
	}
	for in, want := range cases {
		got, n := ConvertWith(in, ModeAuto, opt)
		if got != want {
			t.Errorf("IgnoreShift auto(%q) = %q, want %q", in, got, want)
		}
		if want != in && n == 0 {
			t.Errorf("IgnoreShift(%q) changed 0", in)
		}
	}
	got, _ := ConvertWith("SALAM", ModeEnToFa, opt)
	if got != "سشمشئ" {
		t.Errorf("IgnoreShift en2fa(SALAM) = %q", got)
	}
	// Without the option uppercase letters are the shifted Persian row
	// (diacritics), which is exactly what the option avoids.
	plain, _ := Convert("SALAM", ModeAuto)
	if plain != "َُ»َء" {
		t.Errorf("plain auto(SALAM) = %q", plain)
	}
}

func TestIgnoreShiftFaToEn(t *testing.T) {
	opt := Options{IgnoreShift: true}
	// Diacritics (typed on the Persian layout while Shift/Caps was held)
	// must come back as their base lowercase English letter.
	cases := map[string]string{
		"سشمشئ": "salam",
		"آ":     "h",
		"ً":     "q",
		"َُ":    "sa",
		" اثممخ ": " hello ",
	}
	for in, want := range cases {
		got, _ := ConvertWith(in, ModeAuto, opt)
		if got != want {
			t.Errorf("IgnoreShift auto(%q) = %q, want %q", in, got, want)
		}
	}
	// Explicit direction uses the same table.
	got, _ := ConvertWith("آ", ModeFaToEn, opt)
	if got != "h" {
		t.Errorf("IgnoreShift fa2en(آ) = %q, want h", got)
	}
	// Without the option آ still maps to shifted H.
	plain, _ := Convert("آ", ModeFaToEn)
	if plain != "H" {
		t.Errorf("plain fa2en(آ) = %q, want H", plain)
	}
}

func TestIgnoreShiftMixed(t *testing.T) {
	opt := Options{IgnoreShift: true}
	got, _, dir := ConvertWithDir("SALAM سلام HELLO", ModeAuto, opt)
	if got != "سشمشئ sghl اثممخ" {
		t.Errorf("got %q", got)
	}
	if dir != ModeMixed {
		t.Errorf("dir = %q, want mixed", dir)
	}
}
