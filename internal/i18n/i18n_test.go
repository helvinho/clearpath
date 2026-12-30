package i18n

import "testing"

func TestNormalizeLang(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", LangPT},
		{"pt", LangPT},
		{"pt-BR", LangPT},
		{"PT_br", LangPT},
		{"en", LangEN},
		{"en-US", LangEN},
		{"EN", LangEN},
		{"fr", LangPT},
	}
	for _, tc := range cases {
		if got := NormalizeLang(tc.in); got != tc.want {
			t.Errorf("NormalizeLang(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestGetAndNextLang(t *testing.T) {
	pt := Get("pt")
	if pt.LangCode != LangPT || pt.TabBrowse == "" || pt.EnterCurrentDir == "" {
		t.Fatalf("unexpected PT messages: %+v", pt)
	}
	en := Get("en")
	if en.LangCode != LangEN || en.TabBrowse == "" || en.EnterCurrentDir == "" {
		t.Fatalf("unexpected EN messages: %+v", en)
	}
	if NextLang(LangPT) != LangEN {
		t.Errorf("NextLang(pt) should be en")
	}
	if NextLang(LangEN) != LangPT {
		t.Errorf("NextLang(en) should be pt")
	}
}
