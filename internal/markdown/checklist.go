// checklist.go holds UncheckAll, the Checklist rewrite of a Recurrence copy
// (P-27): the copy starts with every item open.
package markdown

import "strings"

// UncheckAll rewrites the `x` or `X` of every Checklist item of md to a space
// (A-13, P-27): the items are the lines CountChecklist counts, outside fenced
// code blocks. No other byte changes, so a line ending, the marker and the text
// of an item stay as they are.
func UncheckAll(md string) string {
	lines := strings.Split(md, "\n")
	inFence := false

	for index, line := range lines {
		if togglesFence(line) {
			inFence = !inFence

			continue
		}

		if inFence {
			continue
		}

		match := checklistItemPattern.FindStringSubmatchIndex(line)
		if match == nil || line[match[2]:match[3]] == " " {
			continue
		}

		lines[index] = line[:match[2]] + " " + line[match[3]:]
	}

	return strings.Join(lines, "\n")
}
