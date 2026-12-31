package admin

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestCompareSemver(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.1.0", "1.2.0", -1},
		{"1.2.0", "1.1.0", 1},
		{"v1.1.0", "1.1.0", 0},
		{"v1.10.0", "v1.2.0", 1},
		{"1.1", "1.1.0", 0},
		{"2.0.0", "1.9.9", 1},
		{"v1.1.0-beta", "1.1.0", 0},
	}
	for _, c := range cases {
		if got := compareSemver(c.a, c.b); got != c.want {
			t.Errorf("compareSemver(%q,%q)=%d want %d", c.a, c.b, got, c.want)
		}
	}
}

// The About "Software updates" card must never show raw Markdown or a URL
// chopped mid-token (the v1.1.0 bug: 500-rune dump ending "curl -fsSL http").
func TestCleanReleaseHighlights(t *testing.T) {
	body := "## What's New in **v1.2.0**\n" +
		"**AetherDrive v1.2.0** makes thumbnail generation much faster and fixes a sharing bug. More prose here.\n\n" +
		"### Highlights\n" +
		"- **Faster** thumbnails with `parallel` rendering for large libraries\n" +
		"- Fixed a **sharing** link expiry bug (see https://github.com/ri-rafat/Aetherdrive/releases/tag/v1.2.0)\n" +
		"- See the full notes at https://github.com/ri-rafat/Aetherdrive/releases/tag/v1.2.0 for every detail of this build\n" +
		"1. Numbered **step** one\n" +
		"2. Numbered step two\n" +
		"- Sixth bullet must be dropped by the cap\n" +
		"```bash\ncurl -fsSL https://example.com/a/rather/long/install/path/install.sh | sudo bash\n```\n" +
		"After fence **bold** tail.\n"
	summary, highlights := cleanReleaseHighlights(body)
	notes := cleanReleaseNotes(body)

	for _, tok := range []string{"##", "**", "```", "curl -fsSL"} {
		if strings.Contains(summary, tok) || strings.Contains(notes, tok) {
			t.Errorf("token %q leaked into summary/notes: %q / %q", tok, summary, notes)
		}
		for _, h := range highlights {
			if strings.Contains(h, tok) {
				t.Errorf("token %q leaked into highlight %q", tok, h)
			}
		}
	}
	if want := "AetherDrive v1.2.0 makes thumbnail generation much faster and fixes a sharing bug."; summary != want {
		t.Errorf("summary = %q, want %q", summary, want)
	}
	if len(highlights) != 5 {
		t.Errorf("len(highlights) = %d, want 5 (cap): %v", len(highlights), highlights)
	}
	if !strings.HasPrefix(highlights[0], "Faster thumbnails") {
		t.Errorf("highlights[0] = %q, want ** stripped", highlights[0])
	}
	for _, s := range append([]string{summary}, highlights...) {
		for _, f := range strings.Fields(s) {
			if f == "http" || f == "https" || f == "https:" || f == "http:" {
				t.Errorf("partial URL token %q in %q", f, s)
			}
		}
	}
	if utf8.RuneCountInString(summary) > 180 {
		t.Errorf("summary over 180 runes: %d", utf8.RuneCountInString(summary))
	}
	for _, h := range highlights {
		if utf8.RuneCountInString(h) > 140 {
			t.Errorf("highlight over 140 runes: %q", h)
		}
	}
	if utf8.RuneCountInString(notes) > 1200 {
		t.Errorf("notes over 1200 runes: %d", utf8.RuneCountInString(notes))
	}
}

func TestCleanReleaseEdgeCases(t *testing.T) {
	if s, h := cleanReleaseHighlights(""); s != "" || len(h) != 0 {
		t.Errorf("empty body: got %q %v", s, h)
	}
	if s, _ := cleanReleaseHighlights("```bash\ncurl -fsSL https://example.invalid/x\n"); s != "" {
		t.Errorf("unclosed fence leaked into summary: %q", s)
	}
	long := strings.Repeat("word ", 100) + "https://github.com/ri-rafat/Aetherdrive/releases/tag/v1.2.0"
	s, h := cleanReleaseHighlights("## H\n" + long + "\n- " + long)
	if utf8.RuneCountInString(s) > 180 {
		t.Errorf("long summary over cap: %d", utf8.RuneCountInString(s))
	}
	for _, f := range strings.Fields(s) {
		if strings.Contains(f, "://") && !strings.HasSuffix(f, "v1.2.0") {
			t.Errorf("summary ends in partial URL token %q (%q)", f, s)
		}
	}
	if len(h) > 0 && utf8.RuneCountInString(h[0]) > 140 {
		t.Errorf("long highlight over cap: %q", h[0])
	}
	if got := truncateAtWord("https://example.com/very/long/path", 10); got != "" {
		t.Errorf("single over-long token should drop whole, got %q", got)
	}
}
