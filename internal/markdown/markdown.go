// Package markdown holds the server-side Markdown helpers of A-13: the
// Checklist count, the search text of a Task and the two normalizers 020
// shares. It is pure Go: no database, no clock and no HTML.
package markdown

import (
	"regexp"
	"strings"
)

// checklistItemPattern is the Checklist item of A-13: a list marker, a
// checkbox and a space or the end of the line behind it. `-[ ] a` and
// `- [] a` are not items.
var checklistItemPattern = regexp.MustCompile(`^\s*[-*+]\s+\[( |x|X)\](\s|$)`)

// fenceMarkers open and close the fenced code blocks A-13 never counts.
var fenceMarkers = [2]string{"```", "~~~"}

// markdownPunctuation is the ASCII punctuation set of A-13: a backslash before
// one of these characters is a Markdown escape and not part of the text.
const markdownPunctuation = `!"#$%&'()*+,-./:;<=>?@[\]^_` + "`" + `{|}~`

// htmlEntities is the one entity table of A-13. One Replacer pass decodes every
// entity of the input once, so `&amp;lt;` becomes `&lt;` and never `<`.
var htmlEntities = strings.NewReplacer(
	"&amp;", "&",
	"&lt;", "<",
	"&gt;", ">",
	"&quot;", "\"",
	"&#39;", "'",
)

// CountChecklist counts the Checklist items of a Markdown Description (A-13,
// P-4): every line matching `^\s*[-*+]\s+\[( |x|X)\](\s|$)` outside a fenced
// code block is one item, and an `x` or `X` item is done. A line whose
// left-trimmed text starts with ``` or ~~~ toggles the fence and is never an
// item.
func CountChecklist(md string) (int, int) {
	total, done := 0, 0
	inFence := false

	for _, line := range strings.Split(md, "\n") {
		line = strings.TrimSuffix(line, "\r")

		if togglesFence(line) {
			inFence = !inFence

			continue
		}

		if inFence {
			continue
		}

		matches := checklistItemPattern.FindStringSubmatch(line)
		if matches == nil {
			continue
		}

		total++

		if matches[1] != " " {
			done++
		}
	}

	return total, done
}

// togglesFence reports whether a line opens or closes a fenced code block: its
// left-trimmed text starts with ``` or ~~~ (A-13).
func togglesFence(line string) bool {
	trimmed := strings.TrimLeft(line, " \t")

	return strings.HasPrefix(trimmed, fenceMarkers[0]) || strings.HasPrefix(trimmed, fenceMarkers[1])
}

// SearchText returns the `search_text` of a Task (A-13, data-model.md): the
// Title and the Description with their Markdown escapes and entities resolved,
// lower-cased and with «ё» folded to «е». 020 searches this column.
func SearchText(title, desc string) string {
	return normalize(unescape(title + "\n" + desc))
}

// normalize is the one form a search compares (A-13, D7): lower case, and every
// «ё» (U+0451) folded to «е» (U+0435). SQLite's lower() folds no Cyrillic, so
// both the stored text and a query go through here. 020 reuses it.
func normalize(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), "ё", "е")
}

// unescape drops the Markdown backslash escapes of a text and decodes its HTML
// entities (A-13, D7): a backslash before an ASCII punctuation character goes,
// and the five entities of htmlEntities become their characters. A backslash
// before anything else — `\n` in a Description, say — stays.
func unescape(s string) string {
	var out strings.Builder

	out.Grow(len(s))

	for index := 0; index < len(s); index++ {
		if s[index] == '\\' && index+1 < len(s) && strings.IndexByte(markdownPunctuation, s[index+1]) >= 0 {
			index++

			out.WriteByte(s[index])

			continue
		}

		out.WriteByte(s[index])
	}

	return htmlEntities.Replace(out.String())
}
