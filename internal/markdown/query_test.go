// query_test.go proves the two query-side helpers of A-13: the normalizer that
// makes a query comparable with `tasks.search_text` (AC-2) and the LIKE escaper
// that keeps the metacharacters of a query literal (AC-3).
package markdown

import "testing"

// TestNormalizeQuery is AC-2: lower case and «ё» folded to «е», and nothing
// else — the spaces of a query stay (the client sends it trimmed).
func TestNormalizeQuery(t *testing.T) {
	tests := []struct {
		name string
		q    string
		want string
	}{
		{name: "upper_yo", q: "ЁЛКА", want: "елка"},
		{name: "leading_yo", q: "Ёж", want: "еж"},
		{name: "ascii_lower", q: "ABC def", want: "abc def"},
		{name: "spaces_kept", q: "  Кран ", want: "  кран "},
		{name: "ie_kept", q: "елка", want: "елка"},
		{name: "empty", q: "", want: ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := NormalizeQuery(test.q); got != test.want {
				t.Errorf("NormalizeQuery(%q): got %q, want %q", test.q, got, test.want)
			}
		})
	}
}

// TestEscapeLike is AC-3: every `\`, `%` and `_` gets a backslash in front of
// it, the backslash of the input first, so `\\` is one literal backslash and
// `\%` is one literal percent sign under `ESCAPE '\'` (A-13).
func TestEscapeLike(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "percent", in: `50%`, want: `50\%`},
		{name: "underscore", in: `a_b`, want: `a\_b`},
		{name: "windows_path", in: `c:\dir`, want: `c:\\dir`},
		{name: "escaped_percent", in: `\%`, want: `\\\%`},
		{name: "plain", in: `plain`, want: `plain`},
		{name: "empty", in: ``, want: ``},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := EscapeLike(test.in); got != test.want {
				t.Errorf("EscapeLike(%q): got %q, want %q", test.in, got, test.want)
			}
		})
	}
}
