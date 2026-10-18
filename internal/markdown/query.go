// query.go holds the two query-side helpers of a Board search (A-13, P-12): the
// normalizer that makes a query comparable with `tasks.search_text`, and the
// LIKE escaper that keeps `%`, `_` and `\` of a query literal. 021 reuses both
// for the Archive search.
package markdown

import "strings"

// NormalizeQuery returns the form a search compares with search_text (A-13,
// D7): lower case and every «ё» (U+0451) folded to «е» (U+0435). The query side
// does these two steps only — the Markdown unescaping of SearchText happens on
// the stored side.
func NormalizeQuery(q string) string {
	return normalize(q)
}

// EscapeLike escapes the LIKE metacharacters of a pattern (A-13): every `\`,
// `%` and `_` is prefixed with `\`, the backslash first, so the escapes it adds
// are never escaped again. The caller passes the result to SQLite as
// `... LIKE '%' || ? || '%' ESCAPE '\'`.
func EscapeLike(s string) string {
	var out strings.Builder

	out.Grow(len(s))

	for index := 0; index < len(s); index++ {
		switch s[index] {
		case '\\', '%', '_':
			out.WriteByte('\\')
		}

		out.WriteByte(s[index])
	}

	return out.String()
}
