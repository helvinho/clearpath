package i18n

import (
	"runtime"
	"testing"
)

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
	if pt.LangCode != LangPT || pt.SearchHint == "" || len(pt.HelpKeys) == 0 {
		t.Fatalf("unexpected PT messages: %+v", pt)
	}
	en := Get("en")
	if en.LangCode != LangEN || en.SearchHint == "" || len(en.HelpKeys) != len(pt.HelpKeys) {
		t.Fatalf("unexpected EN messages: %+v", en)
	}
	if NextLang(LangPT) != LangEN {
		t.Errorf("NextLang(pt) should be en")
	}
	if NextLang(LangEN) != LangPT {
		t.Errorf("NextLang(en) should be pt")
	}
}

func TestLangFromLocale(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"C", ""},
		{"C.UTF-8", ""},
		{"POSIX", ""},
		{"pt_BR.UTF-8", LangPT},
		{"pt-PT", LangPT},
		{"PT", LangPT},
		{"en_US.UTF-8", LangEN},
		{"en-GB", LangEN},
		{"es_ES.UTF-8", LangEN},
		{"de_DE", LangEN},
	}
	for _, tc := range cases {
		if got := LangFromLocale(tc.in); got != tc.want {
			t.Errorf("LangFromLocale(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestHelpCatalogsArePopulated(t *testing.T) {
	for _, lang := range []string{LangPT, LangEN} {
		msg := Get(lang)
		if len(msg.CLIHelpUsage) == 0 || len(msg.CLIHelpCommands) == 0 || len(msg.CLIHelpFlags) == 0 {
			t.Fatalf("%s help catalog is incomplete: %+v", lang, msg)
		}
	}
}

func TestSystemLangFromEnv(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("SystemLang uses the Windows user locale API")
	}
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "pt_BR.UTF-8")
	if got := SystemLang(); got != LangPT {
		t.Fatalf("SystemLang() with LANG=pt_BR.UTF-8 = %q, want pt", got)
	}
	t.Setenv("LANG", "en_US.UTF-8")
	if got := SystemLang(); got != LangEN {
		t.Fatalf("SystemLang() with LANG=en_US.UTF-8 = %q, want en", got)
	}
	t.Setenv("LC_ALL", "pt_BR.UTF-8")
	if got := SystemLang(); got != LangPT {
		t.Fatalf("LC_ALL should take precedence, got %q", got)
	}
	t.Setenv("LC_ALL", "")
	t.Setenv("LANG", "C.UTF-8")
	if got := SystemLang(); got != "" {
		t.Fatalf("neutral locale should return empty, got %q", got)
	}
}
