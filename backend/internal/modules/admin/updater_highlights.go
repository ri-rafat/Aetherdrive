// Release-notes cleaning for the update checker (split from updater.go to
// respect the <=300-line file rule). Pure functions, no I/O: raw GitHub
// Markdown in, plain text out — fenced blocks dropped, syntax stripped.
package admin

import "strings"

// cleanInline strips inline Markdown/HTML from one line: [text](url) and
// ![alt](url) keep only their label, tags vanish, **/__/*/`/~~ markers go.
func cleanInline(s string) string {
	for {
		open := strings.Index(s, "[")
		mid := strings.Index(s, "](")
		if open < 0 || mid < open {
			break
		}
		end := strings.Index(s[mid:], ")")
		if end < 0 {
			break
		}
		s = s[:open] + s[open+1:mid] + s[mid+end+1:]
	}
	for strings.Contains(s, "<") && strings.Contains(s, ">") {
		a, b := strings.Index(s, "<"), strings.Index(s, ">")
		if b < a {
			break
		}
		s = s[:a] + s[b+1:]
	}
	for _, m := range []string{"**", "__", "~~", "`", "*"} {
		s = strings.ReplaceAll(s, m, "")
	}
	return strings.Join(strings.Fields(s), " ")
}

type cleanedLine struct {
	text           string
	bullet, header bool
}

// cleanReleaseLines normalizes a release body into cleaned lines, dropping
// fenced code blocks (```...```, including an unclosed trailing fence) and
// blank lines, and flagging headings and list bullets.
func cleanReleaseLines(body string) []cleanedLine {
	var out []cleanedLine
	fenced := false
	for _, raw := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(raw)
		if strings.HasPrefix(t, "```") {
			fenced = !fenced
			continue
		}
		if fenced || t == "" {
			continue
		}
		cl := cleanedLine{}
		if strings.HasPrefix(t, "#") {
			if rest := strings.TrimLeft(t, "#"); rest == "" || rest[0] == ' ' || rest[0] == '\t' {
				cl.header, t = true, strings.TrimSpace(rest)
			}
		}
		t = strings.TrimSpace(strings.TrimPrefix(t, ">"))
		for _, p := range []string{"- ", "* ", "+ ", "• "} {
			if strings.HasPrefix(t, p) {
				cl.bullet, t = true, strings.TrimSpace(t[len(p):])
				break
			}
		}
		if !cl.bullet {
			i := 0
			for i < len(t) && t[i] >= '0' && t[i] <= '9' {
				i++
			}
			if i > 0 && i < len(t) && (t[i] == '.' || t[i] == ')') {
				cl.bullet, t = true, strings.TrimSpace(t[i+1:])
			}
		}
		if cl.text = cleanInline(t); cl.text != "" {
			out = append(out, cl)
		}
	}
	return out
}

// firstSentence returns s up to and including its first sentence-ending
// punctuation (or s whole when there is none).
func firstSentence(s string) string {
	for i, r := range s {
		if (r == '.' || r == '!' || r == '?') && (i+1 == len(s) || s[i+1] == ' ') {
			return s[:i+1]
		}
	}
	return s
}

// cleanReleaseNotes joins the cleaned lines (bullets re-prefixed "- ") and
// caps the result at 1200 runes on a newline boundary (word boundary when
// the first line alone is longer) — never mid-word or mid-URL.
func cleanReleaseNotes(body string) string {
	parts := []string{}
	for _, l := range cleanReleaseLines(body) {
		if l.bullet {
			parts = append(parts, "- "+l.text)
		} else {
			parts = append(parts, l.text)
		}
	}
	joined := strings.Join(parts, "\n")
	if len([]rune(joined)) <= 1200 {
		return joined
	}
	cut := string([]rune(joined)[:1200])
	if i := strings.LastIndex(cut, "\n"); i > 0 {
		return strings.TrimSpace(cut[:i])
	}
	return truncateAtWord(joined, 1200)
}
