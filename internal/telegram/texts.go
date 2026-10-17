// texts.go holds every string the Bot sends and the one escaper of A-11. The
// strings are Go constants because the Bot speaks outside the SPA dictionary
// (A-14.4): they never reach web/src/i18n/ru.ts.
package telegram

import "strings"

// The four strings of the Bot (Contracts → Telegram behavior). TextLinked is
// also the text of «Отправить тест» (025 reuses it).
const (
	// TextLinked answers a valid /start code and confirms the Linked chat (P-16.1).
	TextLinked = "Готово! Сюда будут приходить напоминания microjira."
	// TextLinkExpired answers an old, used or wrong code (P-16.1).
	TextLinkExpired = "Ссылка устарела. Создайте новую в настройках microjira."
	// TextNoAccess is the one neutral answer to /start from a stranger (P-16.1).
	TextNoAccess = "Это личный бот. Доступа нет."
	// ButtonOpenAgenda is the URL button of the Digest and of the test message
	// (P-16.2); it points at `<public URL>/`.
	ButtonOpenAgenda = "Открыть «Сроки»"
)

// escaper turns the three characters HTML mode reserves into entities (A-11).
// strings.Replacer runs in one pass, so the ampersands it writes are not
// escaped again.
var escaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// EscapeHTML escapes user text for the HTML parse mode (A-11). Only these three
// characters need escaping: Telegram accepts the rest as it is.
func EscapeHTML(s string) string {
	return escaper.Replace(s)
}
