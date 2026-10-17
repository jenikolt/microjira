// attachments_test.go proves the two A-13 helpers of 017 (AC-2): an image of
// one Attachment is found and removed by its exact id, fenced code and the
// rest of a line survive, and the line itself goes when nothing is left.
package markdown

import "testing"

// TestRemoveAttachmentImages is AC-2: every image of the id goes, the images of
// another id, fenced code and the text around an image stay.
func TestRemoveAttachmentImages(t *testing.T) {
	tests := []struct {
		name string
		md   string
		id   int64
		want string
	}{
		{
			name: "plain_image",
			md:   "до\n![a](/api/v1/attachments/5)\nпосле",
			id:   5,
			want: "до\nпосле",
		},
		{
			name: "image_with_title",
			md:   "![a](/api/v1/attachments/5 \"t\")",
			id:   5,
			want: "",
		},
		{
			name: "other_ids_stay",
			md:   "![a](/api/v1/attachments/15)\n![b](/api/v1/attachments/51)",
			id:   5,
			want: "![a](/api/v1/attachments/15)\n![b](/api/v1/attachments/51)",
		},
		{
			name: "exact_id_only",
			md:   "![5](/api/v1/attachments/5) и ![15](/api/v1/attachments/15)",
			id:   5,
			want: " и ![15](/api/v1/attachments/15)",
		},
		{
			name: "fenced_code_stays",
			md:   "![a](/api/v1/attachments/5)\n```\n![a](/api/v1/attachments/5)\n```\n~~~\n![a](/api/v1/attachments/5)\n~~~",
			id:   5,
			want: "```\n![a](/api/v1/attachments/5)\n```\n~~~\n![a](/api/v1/attachments/5)\n~~~",
		},
		{
			name: "rest_of_line_stays",
			md:   "Референс: ![a](/api/v1/attachments/5) и текст",
			id:   5,
			want: "Референс:  и текст",
		},
		{
			name: "two_images_on_one_line",
			md:   "![a](/api/v1/attachments/5) между ![b](/api/v1/attachments/5 \"t\")",
			id:   5,
			want: " между ",
		},
		{
			name: "empty_line_between_images_stays",
			md:   "![a](/api/v1/attachments/5)\n\nтекст",
			id:   5,
			want: "\nтекст",
		},
		{
			name: "escaped_brackets_in_alt",
			md:   `![a \] b](/api/v1/attachments/5)`,
			id:   5,
			want: "",
		},
		{
			name: "another_url_is_not_an_attachment",
			md:   "![a](https://example.com/api/v1/attachments/5)",
			id:   5,
			want: "![a](https://example.com/api/v1/attachments/5)",
		},
		{
			name: "nothing_to_remove",
			md:   "Просто текст",
			id:   5,
			want: "Просто текст",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := RemoveAttachmentImages(test.md, test.id); got != test.want {
				t.Errorf("RemoveAttachmentImages(%q, %d): got %q, want %q", test.md, test.id, got, test.want)
			}
		})
	}
}

// TestContainsAttachmentImage is AC-2: the answer agrees with the removal, and
// fenced code never counts.
func TestContainsAttachmentImage(t *testing.T) {
	tests := []struct {
		name string
		md   string
		id   int64
		want bool
	}{
		{name: "plain", md: "![a](/api/v1/attachments/5)", id: 5, want: true},
		{name: "with_title", md: "`x` ![a](/api/v1/attachments/5 \"t\")", id: 5, want: true},
		{name: "other_id", md: "![a](/api/v1/attachments/15)", id: 5, want: false},
		{name: "fenced", md: "```\n![a](/api/v1/attachments/5)\n```", id: 5, want: false},
		{name: "tilde_fenced", md: "~~~\n![a](/api/v1/attachments/5)\n~~~", id: 5, want: false},
		{name: "indented_fence", md: "  ```\n  ![a](/api/v1/attachments/5)\n  ```", id: 5, want: false},
		{name: "unclosed_fence", md: "```\n![a](/api/v1/attachments/5)", id: 5, want: false},
		{name: "empty", md: "", id: 5, want: false},
		{
			name: "one_of_two",
			md:   "![a](/api/v1/attachments/15)\n![b](/api/v1/attachments/5)",
			id:   5,
			want: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := ContainsAttachmentImage(test.md, test.id); got != test.want {
				t.Errorf("ContainsAttachmentImage(%q, %d): got %v, want %v", test.md, test.id, got, test.want)
			}
		})
	}
}
