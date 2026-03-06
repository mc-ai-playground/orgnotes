package main

import (
	"fmt"
	"html/template"
	"os/exec"
	"regexp"
	"strings"
)

// ─── Regex patterns for inline org markup ──────────────────────────────────

var (
	reHeading   = regexp.MustCompile(`^(\*+)\s+(.+)$`)
	reBold      = regexp.MustCompile(`\*([^*\n]+)\*`)
	reItalic    = regexp.MustCompile(`/([^/\n]+)/`)
	reUnderline = regexp.MustCompile(`_([^_\n]+)_`)
	reCode      = regexp.MustCompile(`~([^~\n]+)~`)
	reVerbatim  = regexp.MustCompile(`=([^=\n]+)=`)
	reStrike    = regexp.MustCompile(`\+([^+\n]+)\+`)
	reLink      = regexp.MustCompile(`\[\[([^\]]+)\]\[([^\]]+)\]\]`)
	reLinkBare  = regexp.MustCompile(`\[\[([^\]]+)\]\]`)
	reKeyword   = regexp.MustCompile(`^#\+[A-Z_]+:.*$`)
)

// orgToHTML converts org-mode text to HTML using a simple built-in parser.
func orgToHTML(body string) string {
	lines := strings.Split(body, "\n")
	var sb strings.Builder
	inList := false
	inSrc := false
	srcLang := ""
	var srcLines []string

	flushList := func() {
		if inList {
			sb.WriteString("</ul>\n")
			inList = false
		}
	}
	flushSrc := func() {
		if inSrc {
			lang := srcLang
			if lang == "" {
				lang = "text"
			}
			code := template.HTMLEscapeString(strings.Join(srcLines, "\n"))
			sb.WriteString(fmt.Sprintf(`<pre><code class="language-%s">%s</code></pre>`+"\n", lang, code))
			inSrc = false
			srcLang = ""
			srcLines = nil
		}
	}

	for _, raw := range lines {
		line := raw
		upper := strings.ToUpper(strings.TrimSpace(line))

		// Source blocks
		if strings.HasPrefix(upper, "#+BEGIN_SRC") {
			flushList()
			flushSrc()
			inSrc = true
			parts := strings.Fields(strings.TrimSpace(line))
			if len(parts) >= 2 {
				srcLang = strings.ToLower(parts[1])
			}
			continue
		}
		if upper == "#+END_SRC" {
			flushSrc()
			continue
		}
		if inSrc {
			srcLines = append(srcLines, raw)
			continue
		}

		// Example blocks
		if strings.HasPrefix(upper, "#+BEGIN_EXAMPLE") {
			flushList()
			inSrc = true
			srcLang = "text"
			continue
		}
		if upper == "#+END_EXAMPLE" {
			flushSrc()
			continue
		}

		// Keywords / properties  #+KEY: val
		if reKeyword.MatchString(strings.TrimSpace(line)) {
			flushList()
			kv := strings.SplitN(strings.TrimSpace(line), ":", 2)
			key := strings.TrimPrefix(kv[0], "#")
			val := ""
			if len(kv) == 2 {
				val = strings.TrimSpace(kv[1])
			}
			sb.WriteString(fmt.Sprintf(
				`<div class="org-keyword"><span class="kw-key">%s:</span> <span class="kw-val">%s</span></div>`+"\n",
				template.HTMLEscapeString(key), template.HTMLEscapeString(val)))
			continue
		}

		// Horizontal rule
		if strings.TrimSpace(line) == "-----" {
			flushList()
			sb.WriteString("<hr>\n")
			continue
		}

		// Headings  * ** ***
		if m := reHeading.FindStringSubmatch(strings.TrimRight(line, " ")); m != nil {
			flushList()
			level := len(m[1])
			if level > 6 {
				level = 6
			}
			sb.WriteString(fmt.Sprintf("<h%d>%s</h%d>\n", level, inlineOrg(m[2]), level))
			continue
		}

		// Unordered list items
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "+ ") {
			if !inList {
				sb.WriteString("<ul>\n")
				inList = true
			}
			sb.WriteString(fmt.Sprintf("<li>%s</li>\n", inlineOrg(trimmed[2:])))
			continue
		}

		// Ordered list items  1. 2. etc.
		olRe := regexp.MustCompile(`^\d+\.\s+(.+)$`)
		if m := olRe.FindStringSubmatch(trimmed); m != nil {
			flushList()
			sb.WriteString(fmt.Sprintf("<ol><li>%s</li></ol>\n", inlineOrg(m[1])))
			continue
		}

		// Blank line
		if trimmed == "" {
			flushList()
			sb.WriteString("<br>\n")
			continue
		}

		flushList()
		sb.WriteString(fmt.Sprintf("<p>%s</p>\n", inlineOrg(line)))
	}
	flushList()
	flushSrc()
	return sb.String()
}

// inlineOrg applies inline markup (bold, italic, links, …) to an already
// HTML-escaped string.
func inlineOrg(s string) string {
	s = template.HTMLEscapeString(s)
	// Rewrite file: links to internal /note/ URLs
	s = reLink.ReplaceAllStringFunc(s, func(m string) string {
		parts := reLink.FindStringSubmatch(m)
		if len(parts) < 3 { return m }
		href := parts[1]
		if strings.HasPrefix(href, "file:") {
			href = "/note/" + href[5:]
		}
		return `<a href="` + href + `">` + parts[2] + `</a>`
	})
	s = reLinkBare.ReplaceAllStringFunc(s, func(m string) string {
		parts := reLinkBare.FindStringSubmatch(m)
		if len(parts) < 2 { return m }
		href := parts[1]
		if strings.HasPrefix(href, "file:") {
			href = "/note/" + href[5:]
		}
		return `<a href="` + href + `">` + parts[1] + `</a>`
	})
	s = reBold.ReplaceAllString(s, `<strong>$1</strong>`)
	s = reItalic.ReplaceAllString(s, `<em>$1</em>`)
	s = reUnderline.ReplaceAllString(s, `<u>$1</u>`)
	s = reCode.ReplaceAllString(s, `<code>$1</code>`)
	s = reVerbatim.ReplaceAllString(s, `<code>$1</code>`)
	s = reStrike.ReplaceAllString(s, `<del>$1</del>`)
	return s
}

// ─── Pandoc renderer ───────────────────────────────────────────────────────

func pandocAvailable() bool {
	_, err := exec.LookPath("pandoc")
	return err == nil
}

func renderWithPandoc(body string) (string, error) {
	cmd := exec.Command("pandoc", "-f", "org", "-t", "html5", "--no-highlight")
	cmd.Stdin = strings.NewReader(body)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// renderNote renders org-mode body to HTML, preferring pandoc when available.
func renderNote(body string) string {
	if pandocAvailable() {
		if html, err := renderWithPandoc(body); err == nil {
			return html
		}
	}
	return orgToHTML(body)
}
