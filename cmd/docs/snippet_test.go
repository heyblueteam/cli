package docs

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSnippetKeepsValidUTF8(t *testing.T) {
	text := strings.Repeat("—é", 200) + " record " + strings.Repeat("—é", 200)
	for pad := 0; pad < 4; pad++ {
		got := snippet(strings.Repeat("a", pad)+text, "record", []string{"record"})
		if !utf8.ValidString(got) {
			t.Fatalf("pad %d: invalid UTF-8 snippet %q", pad, got)
		}
		if !strings.Contains(got, "record") {
			t.Fatalf("pad %d: snippet missing match: %q", pad, got)
		}
	}
}
