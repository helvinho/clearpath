package tui

import "testing"

func TestWidthHelpers(t *testing.T) {
	colored := "\x1b[1;36mOlá\x1b[0m"
	if got := StripANSI(colored); got != "Olá" {
		t.Fatalf("StripANSI = %q, want Olá", got)
	}
	if got := DisplayWidth(colored); got != 3 {
		t.Fatalf("DisplayWidth = %d, want 3", got)
	}
	if got := DisplayWidth("▸ ★ ✓ ↩ · ›"); got != 11 {
		t.Fatalf("expected width-1 UI glyphs total 11, got %d", got)
	}
	if got := Truncate("Área de Trabalho", 8); got != "Área de…" {
		t.Fatalf("Truncate = %q, want %q", got, "Área de…")
	}
	padded := PadRight(colored, 6)
	if DisplayWidth(padded) != 6 {
		t.Fatalf("PadRight visible width = %d, want 6", DisplayWidth(padded))
	}
}
