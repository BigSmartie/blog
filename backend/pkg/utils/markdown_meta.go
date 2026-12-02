package utils

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	reFencedCode = regexp.MustCompile("(?s)```.*?```")
	reInlineCode = regexp.MustCompile("`([^`\n]+)`")
	reMdImage    = regexp.MustCompile(`!\[[^\]]*\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	reMdLink     = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	reHeading    = regexp.MustCompile(`(?m)^#{1,6}\s+`)
	reHtmlTag    = regexp.MustCompile(`<[^>]+>`)
	reMdSymbols  = regexp.MustCompile(`[>*_~\-|]+`)
	reMultiSpace = regexp.MustCompile(`\s+`)
)

// StripMarkdownPlain converts Markdown text into clean single-line plain text.
func StripMarkdownPlain(content string) string {
	if strings.TrimSpace(content) == "" {
		return ""
	}
	s := reFencedCode.ReplaceAllString(content, " ")
	s = reInlineCode.ReplaceAllString(s, "$1")
	s = reMdImage.ReplaceAllString(s, " ")
	s = reMdLink.ReplaceAllString(s, "$1")
	s = reHeading.ReplaceAllString(s, "")
	s = reHtmlTag.ReplaceAllString(s, " ")
	s = reMdSymbols.ReplaceAllString(s, " ")
	s = reMultiSpace.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

// ExtractSummary returns customSummary if provided, otherwise truncates plain text from content.
func ExtractSummary(content string, customSummary string, maxRunes int) string {
	if maxRunes <= 0 {
		maxRunes = 140
	}
	custom := strings.TrimSpace(customSummary)
	if custom != "" {
		runes := []rune(custom)
		if len(runes) > maxRunes {
			return strings.TrimSpace(string(runes[:maxRunes])) + "..."
		}
		return custom
	}

	plain := StripMarkdownPlain(content)
	if plain == "" {
		return ""
	}
	runes := []rune(plain)
	if len(runes) <= maxRunes {
		return plain
	}
	return strings.TrimSpace(string(runes[:maxRunes])) + "..."
}

// CountMarkdownWords counts readable non-whitespace characters in Markdown content.
func CountMarkdownWords(content string) int {
	if strings.TrimSpace(content) == "" {
		return 0
	}
	// Strip markdown syntax except code bodies so technical posts count accurately
	s := reMdImage.ReplaceAllString(content, "")
	s = reMdLink.ReplaceAllString(s, "$1")
	s = reHeading.ReplaceAllString(s, "")
	count := 0
	for _, r := range s {
		if !unicode.IsSpace(r) {
			count++
		}
	}
	return count
}

// ExtractFirstImage returns the first Markdown image URL if present.
func ExtractFirstImage(content string) string {
	m := reMdImage.FindStringSubmatch(content)
	if len(m) >= 2 {
		return strings.TrimSpace(m[1])
	}
	return ""
}
