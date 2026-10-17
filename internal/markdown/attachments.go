// attachments.go holds the A-13 helpers that keep a Task Description and its
// Attachments in step: the images of one Attachment are found and removed
// outside fenced code blocks, and the same rule answers whether a Description
// still shows one.
package markdown

import (
	"regexp"
	"strconv"
	"strings"
)

// attachmentImagePattern is one image of an Attachment: `![alt](url)` with an
// optional title. The URL is the relative path of P-11, so the id is the last
// path segment. An alt or title may carry a backslash escape or any character
// but its own closing bracket and a line break.
var attachmentImagePattern = regexp.MustCompile(
	`!\[(?:\\.|[^\]\\\n])*\]\(/api/v1/attachments/(\d+)(?:\s+"(?:\\.|[^"\\\n])*")?\)`,
)

// attachmentImage is one match of attachmentImagePattern in a line.
type attachmentImage struct {
	start, end int
	id         int64
}

// RemoveAttachmentImages removes every image of Attachment id from md and
// returns the result (A-13, P-11). A line that held a match and is blank
// afterwards is dropped with its newline; the rest of such a line stays. Images
// inside fenced code blocks are code, not images, and are never touched.
func RemoveAttachmentImages(md string, id int64) string {
	lines := strings.Split(md, "\n")
	kept := make([]string, 0, len(lines))
	inFence := false

	for _, line := range lines {
		if togglesFence(line) {
			inFence = !inFence
			kept = append(kept, line)

			continue
		}

		if inFence {
			kept = append(kept, line)

			continue
		}

		next, removed := removeAttachmentImages(line, id)
		if removed && strings.TrimSpace(next) == "" {
			continue
		}

		kept = append(kept, next)
	}

	return strings.Join(kept, "\n")
}

// ContainsAttachmentImage reports whether md shows an image of Attachment id
// outside a fenced code block (A-13, P-11).
func ContainsAttachmentImage(md string, id int64) bool {
	inFence := false

	for _, line := range strings.Split(md, "\n") {
		if togglesFence(line) {
			inFence = !inFence

			continue
		}

		if inFence {
			continue
		}

		for _, image := range findAttachmentImages(line) {
			if image.id == id {
				return true
			}
		}
	}

	return false
}

// removeAttachmentImages deletes every image of id from one line and reports
// whether the line held one.
func removeAttachmentImages(line string, id int64) (string, bool) {
	matches := findAttachmentImages(line)
	if len(matches) == 0 {
		return line, false
	}

	var out strings.Builder

	last := 0
	removed := false

	for _, image := range matches {
		if image.id != id {
			continue
		}

		out.WriteString(line[last:image.start])
		last = image.end
		removed = true
	}

	if !removed {
		return line, false
	}

	out.WriteString(line[last:])

	return out.String(), true
}

// findAttachmentImages returns every Attachment image of one line with the
// byte span of the whole image.
func findAttachmentImages(line string) []attachmentImage {
	indexes := attachmentImagePattern.FindAllStringSubmatchIndex(line, -1)
	if len(indexes) == 0 {
		return nil
	}

	images := make([]attachmentImage, 0, len(indexes))

	for _, index := range indexes {
		id, err := strconv.ParseInt(line[index[2]:index[3]], 10, 64)
		if err != nil {
			continue
		}

		images = append(images, attachmentImage{start: index[0], end: index[1], id: id})
	}

	return images
}
