package base

import (
	"slices"
	"testing"
	"unicode"
)

func TestTextThatIsHiddenIsRefused(t *testing.T) {
	for name, text := range map[string]string{
		"a zero-width space":                     "a\u200bb",
		"a right-to-left override":               "a\u202eb",
		"direction marks":                        "a\u200eb",
		"an Arabic letter mark":                  "a\u061cb",
		"a Hangul filler":                        "a\u3164b",
		"another Hangul filler":                  "a\uffa0b",
		"a soft hyphen":                          "a\u00adb",
		"a combining grapheme joiner":            "a\u034fb",
		"an invisible operator":                  "a\u2063b",
		"a musical control":                      "a\U0001d173b",
		"tags":                                   "a\U000e0041\U000e0042b",
		"selectors that carry bytes on an emoji": "😀\U000e0144\U000e0158",
		"a selector from the other block":        "😀\ufe01",
		"a selector after a letter":              "a\ufe0fb",
		"two selectors":                          "❤\ufe0f\ufe0f",
		"a selector after a plain digit":         "1\ufe0f 2",
		"a joiner between Latin letters":         "a\u200db",
		"a non-joiner between Latin letters":     "a\u200cb",
		"two joiners in Persian":                 "می\u200c\u200cخواهم",
		"two joiners between emoji":              "👨\u200d\u200d💻",
		"a joiner after an emoji":                "👨\u200d run this",
		"a joiner after Arabic punctuation":      "،\u200c",
		"a C1 control":                           "a\u0085b",
		"a noncharacter":                         "a\ufffeb",
		"a flag that does not exist":             "\U0001f3f4\U000e0061\U000e0062\U000e007f",
		"half a flag":                            "\U0001f3f4\U000e0067\U000e0062",
		"tags after a flag":                      "\U0001f3f4\U000e0067\U000e0062\U000e0065\U000e006e\U000e0067\U000e007f\U000e0041",
		"two selectors on an ideograph":          "葛\U000e0100\U000e0101",
		"a selector no ideograph has":            "葛\U000e0120",
		"a selector of ideographs on a letter":   "a\U000e0100",
		"a selector of signs on an ideograph":    "葛\ufe01",
		"a direction mark in an English line":    "run\u200f this",
		"two direction marks":                    "שלום\u200f\u200e",
		"a non-joiner between Latin and Latin":   "PDF\u200cs می",
		"one with no meaning yet":                "a\U000e0fffb",
	} {
		if !Hides(text) {
			t.Errorf("%s passes: %+q", name, text)
		}
		if got := Printable(text); got == text || Hides(got) {
			t.Errorf("%s is printed: %+q", name, got)
		}
	}
	// By property: whatever Unicode says may be left undrawn.
	for _, table := range []*unicode.RangeTable{unicode.Variation_Selector, unicode.Other_Default_Ignorable_Code_Point, unicode.Bidi_Control} {
		for r := rune(0x80); r <= unicode.MaxRune; r++ {
			if unicode.Is(table, r) && !Hides("a"+string(r)+"b") {
				t.Errorf("%U passes", r)
			}
		}
	}
}

func TestRealTextHidesNothing(t *testing.T) {
	for _, text := range []string{
		"¿Qué decidió el equipo? «Migrar» la sesión, mañana… ½ × 2 ≥ 1 €",
		"会话交接：下一步是修复登录页面，“先测试”。",
		"セッションの引き継ぎ：ログインページを直す、次はテスト。ｶﾞ が",
		"세션 인계: 로그인 페이지를 고치고 테스트한다.", "한국어",
		"Передача сессии: исправить страницу входа, затем проверить. Ё ё й",
		"Передача сесії: виправити сторінку входу, п’ять ґанків, їжак",
		"می\u200cخواهم کتاب\u200cها را ببینم", "کتابِ\u200cمن", "ئه\u200cم کتێبه\u200c.",
		"क्\u200dष और क्\u200cष", "র\u200d্যাব", "ශ්\u200dරී ලංකා", "അവന്\u200d വന്നു",
		"👨\u200d💻 👩🏽\u200d🚀 🏳\ufe0f\u200d🌈 ❤\ufe0f\u200d🔥 🕵🏽\u200d♂\ufe0f", "⚠\ufe0f ✔\ufe0e ℹ\ufe0f ‼\ufe0f ↔\ufe0f ©\ufe0f", "1\ufe0f\u20e3 #\ufe0f\u20e3", "👍🏽",
		"همه PDF\u200cها و ۱۲\u200cماهه، 12\u200cماهه، شاخه `main`\u200cها",
		"הקובץ README.md\u200f נבדק", "הקובץ (README.md)\u200f.", "الملف README.md\u200e جاهز", "שלום\u200f!",
		"\U0001f3f4\U000e0067\U000e0062\U000e0065\U000e006e\U000e0067\U000e007f \U0001f3f4\U000e0067\U000e0062\U000e0073\U000e0063\U000e0074\U000e007f\U0001f3f4\U000e0067\U000e0062\U000e0077\U000e006c\U000e0073\U000e007f",
		"奈良県葛\U000e0100城市、辻\U000e0101さん", "你好，\ufe01世界。\ufe00",
		"↗ → ✓ │ ├── ● ━▶", "\u0600\u0661",
	} {
		if Hides(text) || Printable(text) != text {
			t.Errorf("refused: %+q", text)
		}
	}
}

func TestWhereTheHiddenTextIs(t *testing.T) {
	var got []string
	for _, f := range Hidden("inter\u00adnacional y a\"b\u202ec \U000e0041\U000e0042") {
		got = append(got, f.String())
	}
	want := []string{
		`character 6, after "inter": a soft hyphen (U+00AD)`,
		`character 21, after "a'b": a right-to-left override (U+202E)`,
		`character 24, after "a'b?c": 2 invisible characters in a row, the first one a tag, which is a letter that is not drawn (U+E0041)`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q", got)
	}
}
