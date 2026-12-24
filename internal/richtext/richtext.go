// Package richtext cleans game descriptions before they are stored, whoever sends them
// (the web editor, the REST API or the MCP tools). Stored descriptions are always safe HTML
// made only of the blocks the game page shows.
package richtext

import (
	"encoding/json"
	"html"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/microcosm-cc/bluemonday"
)

// MaxTextChars is the longest description, counted as visible characters (tags not counted).
const MaxTextChars = 5000

var (
	policy = bluemonday.NewPolicy().AllowElements("p", "br", "h2", "h3", "ul", "ol", "li", "strong", "b", "em", "i", "u")

	// HTML only when it opens with one of the tags the editor (or an MCP client) would send;
	// anything else, such as "<3 ชอบมาก", is plain text.
	htmlStart = regexp.MustCompile(`(?i)^<(p|h[1-6]|ul|ol|li|blockquote|div|strong|b|em|i|u|br)[\s/>]`)
	tag       = regexp.MustCompile(`<[^>]*>`)
	blankLine = regexp.MustCompile(`\n[ \t]*\n`)
	emptyP    = regexp.MustCompile(`^(<p>\s*(<br\s*/?>)?\s*</p>\s*)+$`)
	// The editor leaves an empty paragraph when someone ends with Enter; it would show as a gap.
	trailingP = regexp.MustCompile(`(<p>\s*(<br\s*/?>)?\s*</p>\s*)+$`)
)

// Clean returns the description as safe HTML and its visible length in characters.
// Accepted input: editor HTML, plain text (a blank line starts a paragraph) or the old
// block format {"v":1,"blocks":[...]}.
func Clean(raw string) (cleaned string, textChars int) {
	s := strings.TrimSpace(strings.ReplaceAll(raw, "\r\n", "\n"))
	if s == "" {
		return "", 0
	}
	if text, ok := blocksText(s); ok {
		s = text
	}
	if htmlStart.MatchString(s) {
		cleaned = strings.TrimSpace(policy.Sanitize(s))
	} else {
		cleaned = paragraphs(s)
	}
	if emptyP.MatchString(cleaned) {
		return "", 0
	}
	cleaned = strings.TrimSpace(trailingP.ReplaceAllString(cleaned, ""))
	return cleaned, TextLength(cleaned)
}

// TextLength counts the characters a reader sees in cleaned HTML.
func TextLength(cleanHTML string) int {
	return utf8.RuneCountInString(html.UnescapeString(tag.ReplaceAllString(cleanHTML, "")))
}

func paragraphs(text string) string {
	var b strings.Builder
	for _, p := range blankLine.Split(text, -1) {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		b.WriteString("<p>")
		b.WriteString(strings.ReplaceAll(html.EscapeString(p), "\n", "<br>"))
		b.WriteString("</p>")
	}
	return b.String()
}

// blocksText reads the editor format used before HTML: {"v":1,"blocks":[{"children":[{"text":"…"}]}]}.
func blocksText(s string) (string, bool) {
	if !strings.HasPrefix(s, "{") {
		return "", false
	}
	var doc struct {
		Blocks []struct {
			Children []struct {
				Text string `json:"text"`
			} `json:"children"`
		} `json:"blocks"`
	}
	if err := json.Unmarshal([]byte(s), &doc); err != nil || doc.Blocks == nil {
		return "", false
	}
	parts := make([]string, 0, len(doc.Blocks))
	for _, b := range doc.Blocks {
		var line strings.Builder
		for _, c := range b.Children {
			line.WriteString(c.Text)
		}
		if t := strings.TrimSpace(line.String()); t != "" {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, "\n\n"), true
}
