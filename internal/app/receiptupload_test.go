package app

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSanitizeNameShortensLongNames(t *testing.T) {
	for _, stem := range []string{strings.Repeat("ü", 100), "x" + strings.Repeat("ü", 100)} {
		got := sanitizeName(stem+".pdf", ".pdf")
		if len(got) > maxNameBytes || !utf8.ValidString(got) || !strings.HasSuffix(got, "ü.pdf") {
			t.Errorf("%d bytes, valid %v: %q", len(got), utf8.ValidString(got), got)
		}
	}
	if got := sanitizeName("a."+strings.Repeat("b", 200), ".pdf"); len(got) != maxNameBytes {
		t.Errorf("long extension: %d bytes", len(got))
	}
}
