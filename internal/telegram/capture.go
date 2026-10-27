// capture.go reads one quick capture message of the Linked chat (P-26.1): the
// Title, the Description and the Tags of its `#words`. It is pure: the Tag
// names come in as an argument, and no clock, database or Bot state reaches it.
package telegram

import (
	"strings"
	"unicode"
)

// maxCaptureTags is the most Tags one capture attaches (F-7 (a)): the first 10
// matching `#words` attach, the rest stay in the Title.
const maxCaptureTags = 10

// Capture is the Task one message describes (P-26.1). The zero Capture means
// the message holds no non-space character and creates nothing.
type Capture struct {
	Title       string
	Description string
	TagIDs      []int64
}

// ParseCapture splits one message into its Task (P-26.1). tagKeys maps each
// `tags.name_key` to the Tag id. The first line that holds a non-space
// character gives the Title: a word `#x` whose lower-case x is a Tag key
// attaches that Tag (once, in word order, at most 10) and leaves the Title; any
// other word stays, an unknown `#word` too. When no word stays, the Title is the
// first line trimmed, as typed. The Title is cut to 200 runes. The lines after
// the first line, trimmed, are the Description.
func ParseCapture(text string, tagKeys map[string]int64) Capture {
	lines := strings.Split(text, "\n")

	first := -1

	for index, line := range lines {
		if strings.IndexFunc(line, func(r rune) bool { return !unicode.IsSpace(r) }) >= 0 {
			first = index

			break
		}
	}

	if first < 0 {
		return Capture{}
	}

	line := strings.TrimSpace(lines[first])

	var (
		words  []string
		tagIDs []int64
		seen   = make(map[int64]bool)
	)

	for _, word := range strings.Fields(line) {
		// A Tag that attached already takes its repeats out of the Title too;
		// a new Tag past the tenth stays in it (F-7 (a)).
		if id, ok := captureTag(word, tagKeys); ok && (seen[id] || len(tagIDs) < maxCaptureTags) {
			if !seen[id] {
				seen[id] = true
				tagIDs = append(tagIDs, id)
			}

			continue
		}

		words = append(words, word)
	}

	title := strings.Join(words, " ")
	if title == "" {
		title = line
	}

	if runes := []rune(title); len(runes) > maxTitleRunes {
		title = string(runes[:maxTitleRunes])
	}

	return Capture{
		Title:       title,
		Description: strings.TrimSpace(strings.Join(lines[first+1:], "\n")),
		TagIDs:      tagIDs,
	}
}

// captureTag answers the Tag id of one `#word`, when its lower-case name is a
// Tag key (P-26.1).
func captureTag(word string, tagKeys map[string]int64) (int64, bool) {
	name, ok := strings.CutPrefix(word, "#")
	if !ok || name == "" {
		return 0, false
	}

	id, ok := tagKeys[strings.ToLower(name)]

	return id, ok
}
