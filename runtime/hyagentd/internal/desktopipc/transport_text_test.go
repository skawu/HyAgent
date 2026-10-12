package desktopipc

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTrimForTransportKeepsUTF8AtByteBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		value string
		limit int
		want  string
	}{
		{"ascii", "abcdef", 4, "abcd…"},
		{"chinese split", "中文目标", 4, "中…"},
		{"chinese exact", "中文目标", 6, "中文…"},
		{"emoji split", "🚀启动工作", 5, "🚀…"},
		{"zero budget", "中文", 0, "…"},
		{"untruncated", "中文", 6, "中文"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := trimForTransport(tt.value, tt.limit)
			if got != tt.want {
				t.Fatalf("trimmed %q at %d bytes: got %q, want %q", tt.value, tt.limit, got, tt.want)
			}
			if !utf8.ValidString(got) {
				t.Fatal("projection returned invalid UTF-8")
			}
			if strings.Contains(got, "\uFFFD") {
				t.Fatal("transport must not introduce replacement characters")
			}
		})
	}
}
