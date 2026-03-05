package main

import (
	"strings"
	"time"
	"unicode"
)

// Note represents a single org-mode note.
// ID is the filename stem (e.g. "meeting_notes").
// Slug is the URL form (e.g. "meeting-notes").
type Note struct {
	ID        string
	Slug      string
	Title     string
	CreatedAt time.Time
	UpdatedAt time.Time
	Body      string
}

// fileSlug converts a title to a human-friendly filename stem:
// lowercase, unicode letters/digits kept, everything else → underscore,
// consecutive underscores collapsed, leading/trailing stripped,
// truncated to 60 chars at a word boundary, falls back to "untitled".
func fileSlug(title string) string {
	title = strings.TrimSpace(title)
	var b strings.Builder
	prevUnderscore := false
	for _, r := range strings.ToLower(title) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			prevUnderscore = false
		} else if !prevUnderscore {
			b.WriteByte('_')
			prevUnderscore = true
		}
	}
	s := strings.Trim(b.String(), "_")
	if s == "" {
		return "untitled"
	}
	if len(s) > 60 {
		s = s[:60]
		if i := strings.LastIndexByte(s, '_'); i > 20 {
			s = s[:i]
		}
		s = strings.TrimRight(s, "_")
	}
	return s
}

// slugFromStem converts a filename stem to a URL slug (underscores → dashes).
func slugFromStem(stem string) string {
	return strings.ReplaceAll(stem, "_", "-")
}

// stemFromSlug converts a URL slug to a filename stem (dashes → underscores).
func stemFromSlug(slug string) string {
	return strings.ReplaceAll(slug, "-", "_")
}

// titleFromSlug converts a URL slug to a human-readable title.
// "my-cool-note" → "My Cool Note"
func titleFromSlug(slug string) string {
	words := strings.FieldsFunc(slug, func(r rune) bool { return r == '-' || r == '_' })
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	if len(words) == 0 {
		return "Untitled"
	}
	return strings.Join(words, " ")
}

// extractTitle reads #+TITLE: from org content, falling back to the first
// non-empty non-keyword line, then "Untitled".
func extractTitle(body string) string {
	for _, line := range strings.SplitN(body, "\n", 40) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToUpper(line), "#+TITLE:") {
			t := strings.TrimSpace(line[8:])
			if t != "" {
				return t
			}
		}
	}
	for _, line := range strings.SplitN(body, "\n", 40) {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			// Strip org heading stars: "*** Foo" → "Foo"
			if i := strings.IndexFunc(line, func(r rune) bool { return r != '*' }); i > 0 {
				line = strings.TrimSpace(line[i:])
			}
			if len(line) > 60 {
				line = line[:60] + "…"
			}
			return line
		}
	}
	return "Untitled"
}

// extractCreated reads #+CREATED: from org content.
func extractCreated(body string) (time.Time, bool) {
	for _, line := range strings.SplitN(body, "\n", 40) {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(strings.ToUpper(line), "#+CREATED:") {
			continue
		}
		val := strings.TrimSpace(line[10:])
		for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02"} {
			if t, err := time.Parse(layout, val); err == nil {
				return t, true
			}
		}
	}
	return time.Time{}, false
}

// ensureCreatedHeader injects #+CREATED: after the leading keyword block
// if not already present.
func ensureCreatedHeader(body string, t time.Time) string {
	if strings.Contains(strings.ToUpper(body), "#+CREATED:") {
		return body
	}
	created := "#+CREATED: " + t.UTC().Format(time.RFC3339)
	lines := strings.Split(body, "\n")
	// Find insertion point: after the last leading #+KEYWORD line
	insertAt := 0
	for i, l := range lines {
		if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(l)), "#+") {
			insertAt = i + 1
		} else if i > 15 {
			break
		}
	}
	result := make([]string, 0, len(lines)+1)
	result = append(result, lines[:insertAt]...)
	result = append(result, created)
	result = append(result, lines[insertAt:]...)
	return strings.Join(result, "\n")
}
