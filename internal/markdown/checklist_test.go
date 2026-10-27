// checklist_test.go proves the UncheckAll half of AC-4 of task 057: the copy of
// a Recurrence starts with every Checklist item open (P-27, A-13).
package markdown

import "testing"

// descriptionB5 is Description B of seed.md with the id 5 for «кран.png».
const descriptionB5 = "Капает кран на кухне, нужен новый картридж 35 мм.\n" +
	"\n" +
	"- [x] Купить картридж\n" +
	"- [ ] Перекрыть воду\n" +
	"- [ ] Заменить картридж\n" +
	"\n" +
	"![кран.png](/api/v1/attachments/5)"

// TestUncheckAll is AC-4, UncheckAll.
func TestUncheckAll(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "description_B_and_a_fence",
			in:   descriptionB5 + "\n\n```\n- [x] code\n```\n",
			want: "Капает кран на кухне, нужен новый картридж 35 мм.\n" +
				"\n" +
				"- [ ] Купить картридж\n" +
				"- [ ] Перекрыть воду\n" +
				"- [ ] Заменить картридж\n" +
				"\n" +
				"![кран.png](/api/v1/attachments/5)" +
				"\n\n```\n- [x] code\n```\n",
		},
		{
			name: "markers_case_and_crlf",
			in:   "* [X] a\r\n  + [x]\r\n- [x]b\n-[x] c\n~~~\n- [X] d\n~~~\n1. [x] e",
			want: "* [ ] a\r\n  + [ ]\r\n- [x]b\n-[x] c\n~~~\n- [X] d\n~~~\n1. [x] e",
		},
		{
			name: "nothing_to_change",
			in:   "plain text [x] inside",
			want: "plain text [x] inside",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := UncheckAll(tc.in)
			if got != tc.want {
				t.Errorf("UncheckAll(%q):\n got %q\nwant %q", tc.in, got, tc.want)
			}

			if total, done := CountChecklist(got); done != 0 {
				t.Errorf("CountChecklist after UncheckAll: %d of %d done, want 0", done, total)
			}
		})
	}
}
