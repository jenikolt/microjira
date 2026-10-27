// capture_test.go proves the quick capture parser and its reply of P-26.1
// (056 AC-1, AC-2): the Title, the Description and the Tags of one message, and
// the text and keyboard the Bot answers with.
package telegram

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// TestParseCapture is AC-1 (P-26.1, F-7 (a)).
func TestParseCapture(t *testing.T) {
	home := map[string]int64{"дом": 1}

	// eleven are the Tag keys t0…t10 with the ids 100…110 (F-7).
	eleven := make(map[string]int64, 11)
	elevenWords := make([]string, 0, 11)

	for index := range 11 {
		eleven[fmt.Sprintf("t%d", index)] = int64(100 + index)
		elevenWords = append(elevenWords, fmt.Sprintf("#t%d", index))
	}

	long := strings.Repeat("я", 250)

	cases := []struct {
		name    string
		text    string
		tagKeys map[string]int64
		want    Capture
	}{
		{
			name:    "the AC-1 message",
			text:    "Купить хлеб #дом #нет\nмолоко 2 л",
			tagKeys: home,
			want:    Capture{Title: "Купить хлеб #нет", Description: "молоко 2 л", TagIDs: []int64{1}},
		},
		{
			name:    "only a Tag keeps the line as the Title",
			text:    "#дом",
			tagKeys: home,
			want:    Capture{Title: "#дом", TagIDs: []int64{1}},
		},
		{
			name:    "the case of a Tag is ignored",
			text:    "Позвонить #Дом",
			tagKeys: home,
			want:    Capture{Title: "Позвонить", TagIDs: []int64{1}},
		},
		{
			name:    "a 250-character line keeps its first 200",
			text:    long,
			tagKeys: home,
			want:    Capture{Title: strings.Repeat("я", 200)},
		},
		{
			name:    "eleven matching Tags attach ten",
			text:    "Задача " + strings.Join(elevenWords, " "),
			tagKeys: eleven,
			want: Capture{
				Title:  "Задача #t10",
				TagIDs: []int64{100, 101, 102, 103, 104, 105, 106, 107, 108, 109},
			},
		},
		{
			name:    "a repeated Tag attaches once and leaves the Title",
			text:    "Убрать #дом кухню #ДОМ",
			tagKeys: home,
			want:    Capture{Title: "Убрать кухню", TagIDs: []int64{1}},
		},
		{
			name:    "the first line is the first one with a character",
			text:    "\n   \n  Купить  хлеб \n\n  строка 1\nстрока 2  \n\n",
			tagKeys: home,
			want:    Capture{Title: "Купить хлеб", Description: "строка 1\nстрока 2"},
		},
		{
			name:    "a Tag in the Description stays there",
			text:    "Купить\n#дом",
			tagKeys: home,
			want:    Capture{Title: "Купить", Description: "#дом"},
		},
		{
			name:    "a Tag name with a space never matches",
			text:    "Нет #сил",
			tagKeys: map[string]int64{"нет сил": 7},
			want:    Capture{Title: "Нет #сил"},
		},
		{
			name:    "a bare hash stays",
			text:    "Купить # хлеб",
			tagKeys: map[string]int64{"": 9},
			want:    Capture{Title: "Купить # хлеб"},
		},
		{
			name:    "a text of spaces is the zero Capture",
			text:    " \n\t\n ",
			tagKeys: home,
			want:    Capture{},
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got := ParseCapture(test.text, test.tagKeys)

			if got.Title != test.want.Title {
				t.Errorf("Title: got %q, want %q", got.Title, test.want.Title)
			}

			if got.Description != test.want.Description {
				t.Errorf("Description: got %q, want %q", got.Description, test.want.Description)
			}

			if !slices.Equal(got.TagIDs, test.want.TagIDs) {
				t.Errorf("TagIDs: got %v, want %v", got.TagIDs, test.want.TagIDs)
			}
		})
	}
}

// TestCaptureReply is the reply of AC-2 (P-26.1): the Title, the Project and
// Column, «Открыть» and «В план на сегодня» in one row; no Tag in the text.
func TestCaptureReply(t *testing.T) {
	outcome := CaptureOutcome{
		Kind:        CaptureCreated,
		TaskID:      42,
		Title:       "Позвонить маме",
		ProjectName: "Дом",
		ColumnName:  "Сделать",
	}

	t.Run("with a public URL", func(t *testing.T) {
		out := RenderCaptured(outcome, "http://192.168.1.10:8080")

		if want := "✅ Создана: <b>Позвонить маме</b>\nДом · Сделать"; out.Text != want {
			t.Errorf("text: got %q, want %q", out.Text, want)
		}

		want := [][]Button{{
			{Text: "Открыть", URL: "http://192.168.1.10:8080/tasks/42"},
			{Text: "В план на сегодня", Data: "v1:plantoday:42"},
		}}
		if !keyboardEqual(out.Keyboard, want) {
			t.Errorf("keyboard: got %+v, want %+v", out.Keyboard, want)
		}

		if out.Silent {
			t.Error("silent: got true, want false (the sender decides)")
		}
	})

	t.Run("without a public URL", func(t *testing.T) {
		out := RenderCaptured(outcome, "")

		want := [][]Button{{{Text: "В план на сегодня", Data: "v1:plantoday:42"}}}
		if !keyboardEqual(out.Keyboard, want) {
			t.Errorf("keyboard: got %+v, want %+v", out.Keyboard, want)
		}
	})

	t.Run("the names are escaped", func(t *testing.T) {
		out := RenderCaptured(CaptureOutcome{
			Kind: CaptureCreated, TaskID: 1, Title: "a<b>&c", ProjectName: "P&1", ColumnName: "<C>",
		}, "")

		if want := "✅ Создана: <b>a&lt;b&gt;&amp;c</b>\nP&amp;1 · &lt;C&gt;"; out.Text != want {
			t.Errorf("text: got %q, want %q", out.Text, want)
		}
	})
}

// keyboardEqual compares two keyboards row by row.
func keyboardEqual(got, want [][]Button) bool {
	return slices.EqualFunc(got, want, func(left, right []Button) bool { return slices.Equal(left, right) })
}
