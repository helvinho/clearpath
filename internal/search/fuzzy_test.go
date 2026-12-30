package search

import "testing"

func TestFold(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"Músicas", "musicas"},
		{"Área de Trabalho", "area de trabalho"},
		{"Configuração", "configuracao"},
		{"Vídeos", "videos"},
		{"Ação-Rápida", "acao-rapida"},
		{"ma\u0301quina", "maquina"}, // decomposed combining acute
	}
	for _, tc := range cases {
		if got := Fold(tc.in); got != tc.want {
			t.Errorf("Fold(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestMatchRanking(t *testing.T) {
	ok, _ := Match("", "Qualquer")
	if !ok {
		t.Fatal("empty query should match everything")
	}

	ok, _ = Match("musica", "Músicas")
	if !ok {
		t.Fatal("musica should match Músicas")
	}

	ok, _ = Match("area", "Área de Trabalho")
	if !ok {
		t.Fatal("area should match Área de Trabalho")
	}

	ok, _ = Match("xyz", "Downloads")
	if ok {
		t.Fatal("xyz should not match Downloads")
	}

	_, exact := Match("proj", "proj")
	_, prefix := Match("proj", "Projetos")
	_, word := Match("proj", "meus-projetos")
	_, sub := Match("proj", "xxprojetos")
	_, seq := Match("prj", "Projetos")

	if !(exact > prefix && prefix > word && word > sub && sub > seq && seq > 0) {
		t.Fatalf("unexpected ranking order: exact=%d prefix=%d word=%d sub=%d seq=%d", exact, prefix, word, sub, seq)
	}
}
