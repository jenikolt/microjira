// markdown_test.go proves the A-13 helpers: the Checklist count over fences,
// markers and indentation (AC-1 of task 013) and the search text with its
// escapes and entities.
package markdown

import "testing"

// descriptionA and descriptionB are the two seed Descriptions (docs/spec/seed.md).
const (
	descriptionA = "- [x] Молоко\n- [x] Хлеб\n- [ ] Яйца\n- [ ] Овощи\n- [ ] Кофе"
	descriptionB = "Капает кран на кухне, нужен новый картридж 35 мм.\n\n" +
		"- [x] Купить картридж\n- [ ] Перекрыть воду\n- [ ] Заменить картридж\n\n" +
		"![кран.png](/api/v1/attachments/1)"
)

// TestCountChecklist is AC-1.
func TestCountChecklist(t *testing.T) {
	tests := []struct {
		name      string
		md        string
		wantTotal int
		wantDone  int
	}{
		{name: "seed_description_a", md: descriptionA, wantTotal: 5, wantDone: 2},
		{name: "seed_description_b", md: descriptionB, wantTotal: 3, wantDone: 1},
		{name: "empty", md: "", wantTotal: 0, wantDone: 0},
		{name: "no_items", md: "## Цель\n\nТекст без списка.", wantTotal: 0, wantDone: 0},
		{name: "markers_and_indent", md: "  - [x] индент\n* [X] звёздочка\n+ [ ] плюс", wantTotal: 3, wantDone: 2},
		{name: "item_at_the_end", md: "- [ ] обрезка\n- [ ]", wantTotal: 2, wantDone: 0},
		{name: "not_items", md: "-[ ] нет пробела\n- [] нет места\n- [x]нет пробела после", wantTotal: 0, wantDone: 0},
		{
			name:      "backtick_fence",
			md:        "- [x] снаружи\n```\n- [ ] внутри\n- [x] внутри\n```\n- [ ] снаружи",
			wantTotal: 2,
			wantDone:  1,
		},
		{
			name:      "tilde_fence",
			md:        "- [x] снаружи\n~~~\n- [ ] внутри\n~~~\n- [ ] снаружи",
			wantTotal: 2,
			wantDone:  1,
		},
		{
			name:      "indented_fence",
			md:        "- [x] снаружи\n  ~~~\n  - [ ] внутри\n  ~~~\n- [ ] снаружи",
			wantTotal: 2,
			wantDone:  1,
		},
		{
			name:      "unclosed_fence",
			md:        "- [x] снаружи\n```\n- [ ] внутри",
			wantTotal: 1,
			wantDone:  1,
		},
		{name: "carriage_returns", md: "- [x] один\r\n- [ ] два\r\n", wantTotal: 2, wantDone: 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			total, done := CountChecklist(test.md)

			if total != test.wantTotal || done != test.wantDone {
				t.Errorf("CountChecklist(%q): got (%d, %d), want (%d, %d)",
					test.md, total, done, test.wantTotal, test.wantDone)
			}
		})
	}
}

// TestSearchText is AC-1.
func TestSearchText(t *testing.T) {
	tests := []struct {
		name  string
		title string
		desc  string
		want  string
	}{
		{
			name:  "cyrillic_yo",
			title: "Ёлка",
			desc:  "Описание ЁЖ",
			want:  "елка\nописание еж",
		},
		{
			name:  "escapes_and_entities",
			title: "snake\\_case",
			desc:  "a &amp; b &lt;c&gt; \\*x\\*",
			want:  "snake_case\na & b <c> *x*",
		},
		{
			name:  "one_pass_over_entities",
			title: "&amp;lt;",
			desc:  "&#39;\\&quot;",
			want:  "&lt;\n'\"",
		},
		{
			name:  "escapes_are_not_reentered",
			title: "a\\\\_b",
			desc:  "\\n",
			want:  "a\\_b\n\\n",
		},
		{
			name:  "no_field_is_empty",
			title: "",
			desc:  "",
			want:  "\n",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := SearchText(test.title, test.desc); got != test.want {
				t.Errorf("SearchText(%q, %q): got %q, want %q", test.title, test.desc, got, test.want)
			}
		})
	}
}
