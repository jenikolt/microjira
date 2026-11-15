# microjira — product rules

Source of truth for product behavior. Terms in **bold** are defined in `CONTEXT.md`; use them exactly. Russian strings in «» are UI copy. Strings that this file does not list (aria-labels, tooltips, dialog titles, field labels, editor toolbar labels) are in `docs/design/brief.md` §12.2, approved together with this file. The full dictionary lives in `web/src/i18n/ru.ts` once it exists. Technical conventions live in `docs/spec/architecture.md`. Decisions with lasting trade-offs live in `docs/adr/`.

Each section has an ID (`P-n`). Task files cite these IDs.

A rule marked "(phase X)" is planned and not built yet; X is its phase in P-1. Unmarked rules describe v1 as built. A planned string marked **pending** is new copy that the Owner has not approved yet; brief §12.2 lists it.

## P-1 Scope

- One **Owner** per **Instance** (ADR 0001). No registration, sharing, roles, comments or change history.
- In v1: **Projects**, **Boards** with Owner-defined **Columns**, **Tasks** with **Description**, **Attachments**, **Deadline**, **Estimate**, **Time entries**; Board search and filters; **Agenda**; **Archive**; **Timesheet**; moving a Task to another Project; Telegram **Reminders** and **Digest** with buttons; password login; backups.
- Planned (phases A–D), built in this order after tasks 032–034:
  - phase A: auto-archive of Completed Tasks (P-13);
  - phase R: **Postpone** from the web app (P-7);
  - phase B: **Tags** and **Importance** (P-23);
  - phase C1: the manual **Day plan** with **Pool columns**, **Day rules**, **Day capacity** and **Slack** (P-24);
  - phase T: Telegram quick capture, `/today` and the Reminder button setting (P-26);
  - phase P: **Recurrence** (P-27);
  - phase C2: the **Plan draft** (P-25);
  - phase E: **Statistics** and the kind of a Final column (P-28, P-6);
  - phase D: the **Cycle** and **Conflicts** (P-29).
- Planned (phase M, ADR 0009), after phases A–D: **Agent** access through the MCP endpoint with **Agent tokens** (P-30).
- Later (not planned yet): time slots inside a day (time blocking), a calendar (month) view, Tag colors, Telegram photos as Attachments, a drip CSV import of Cycle data, a start/stop timer, CSV export, a Time entry from the Timesheet, a weekly Bot summary, global search (Ctrl+K), a «start by» Reminder, bot commands other than `/today`, a CLI or stdio client for Agents (ADR 0009), PWA, other UI languages.
- UI language: Russian only. All UI strings come from one dictionary.

## P-2 Projects

- Fields: name (1–60 characters, unique among Projects ignoring case), description (optional, ≤ 2000 characters), color (one of 8: `blue`, `cyan`, `teal`, `green`, `yellow`, `orange`, `red`, `grape`; default `blue`).
- The sidebar lists Projects in manual order (drag & drop on desktop). Each item shows a color dot, the name and a red badge with the number of **Overdue** Tasks (hidden when 0).
- Create and edit use one modal: «Название», «Описание», «Цвет» (swatches). Titles «Новый проект» / «Редактировать проект»; buttons «Создать» / «Сохранить» and «Отмена».
- The Board page title has a Project ⋯ menu: «Редактировать проект», «Архив» (opens P-13), «Удалить проект».
- No Projects at all: the main area shows «Проектов пока нет» and the button «Создать проект».
- A new Project gets three Columns, left to right: «Сделать», «В работе», «Готово». «Готово» is a **Final column**.
- Delete: a confirm modal that requires typing the Project name. Deletion is permanent and removes its Columns, Tasks, Time entries and Attachments (files too).

## P-3 Columns

- Fields: name (1–40 characters, unique within the Project ignoring case), Final flag, **Position**.
- A Project has 1–20 Columns. The last remaining Column cannot be deleted.
- All Column management happens on the Board:
  - header ⋯ menu: «Переименовать» (inline edit), «Финальная колонка» (toggle), «Сдвинуть влево», «Сдвинуть вправо», «Удалить»;
  - a ghost column «+ Колонка» after the last Column;
  - drag & drop of a Column header reorders Columns (desktop).
- A Final column shows a check icon in its header with the tooltip «Задачи в этой колонке считаются выполненными».
- (phase C1) **Pool column**: a Column flag, set with the header ⋯ menu checkbox item «Пул для плана». A Project has at most one Pool column; setting the flag on a Column takes it off the other one. A new Project has none. A Column is never a Pool column and a Final column at once: in a Pool column's menu «Финальная колонка» is disabled, in a Final column's menu «Пул для плана» is disabled. A Pool column shows the `inbox` icon in its header with the tooltip «Задачи из этой колонки предлагаются для плана».
- (phase E) The header ⋯ menu of a Final column also holds its kind (P-6).
- The header shows the Task count (non-Archived Tasks). With an active filter: «3 из 12».
- Delete: if the Column holds any Task (Archived ones count), a dialog «Удалить колонку?» asks for a target Column («Перенести 1 задачу в:» / «Перенести 2 задачи в:» / «Перенести 5 задач в:»). Tasks move to the end of the target in their current order; Completed state is recomputed (P-6). An empty Column is deleted at once, with no dialog.

## P-4 Tasks

- Fields: **Title** (1–200 characters, one line, trimmed), **Description** (Markdown, ≤ 100 000 characters), **Deadline** (optional, P-7), **Estimate** (optional, P-9), Muted flag (default off), Column, Position, created and updated timestamps, `completedAt`, `archivedAt`.
- (phases B, C1, P) More fields: **Plan date** (optional, P-24), **Importance** (optional, P-23), **Tags** (at most 10, P-23), **Recurrence** (optional, P-27).
- Derived for display: **Spent time**, Checklist progress (checked / total **Checklist items** in the Description), Attachment count.
- A **Muted** Task's Card shows a bell-off icon with the tooltip «Не напоминать».
- (phases B, P) Tag chips and the Importance icon on the Card: P-23; the Recurrence icon: P-27.
- New Tasks go to the end of the target Column.
- Create:
  - Quick add: «+ Добавить задачу» at the bottom of each Column opens an inline Title input. Enter creates the Task and keeps the input open for the next one. Esc closes it.
  - Header button «Новая задача» (and shortcut `N`) opens a small dialog: «Название» (required), «Проект» (default: the current Project, else the first Project), «Колонка» (default: first Column). «Создать» creates the Task and opens its modal.
- Delete: confirm «Удалить задачу? Записи времени (N) и вложения (M) тоже будут удалены.» Permanent.
- Editing rules and the modal: P-15.

## P-5 Positions and moves

- Order is manual. Drag & drop moves a Card within a Column and between Columns of one Board (desktop only).
- Every Card has a ⋯ menu: «Открыть», «Переместить» → list of the Project's Columns (Task goes to the end), «Выше» / «Ниже» within its Column, «Переместить в проект…» (P-14), «В архив» (P-13, Completed only), «Удалить» (P-4 confirm). This menu is the keyboard and mobile alternative to drag & drop.
- (phase R) The Card ⋯ menu also holds «Перенести срок» (P-7). (phase C1) It also holds «В план…» (P-24).
- While a search or filter is active (P-12), drag & drop is off and a hint says «Сбросьте фильтр, чтобы перетаскивать задачи».
- A failed move rolls the Card back and shows an error notification.

## P-6 Completion (ADR 0002)

- A Task is **Completed** exactly when it is in a Final column.
- Entering a Final column from a non-Final one sets `completedAt` = now. Moving between two Final columns keeps `completedAt`. Leaving to a non-Final column clears `completedAt` and `archivedAt`.
- Setting the Final flag on a Column: every Task in it gets `completedAt` = now. Confirm dialog «Финальная колонка»: «1 задача станет выполненной» / «2 задачи станут выполненными» / «5 задач станут выполненными»; buttons «Подтвердить», «Отмена».
- Removing the Final flag: every Task in it loses `completedAt`; Archived ones lose `archivedAt` and return to the Board. Confirm dialog: «5 задач перестанут быть выполненными» plus «, из них 2 вернутся из архива» when some are Archived (one/few/many forms as in brief §12.2).
- A Final flag change on a Column without Tasks applies at once, with no dialog.
- (phase E) Every Final column has a kind: completion or cancellation. A Column that becomes Final gets the kind completion (the default). The header ⋯ menu of a Final column shows the radio items «Выполнено» / «Отменено». Both kinds make a Task Completed: no Reminders, «В архив» and auto-archive work alike. Only the kind completion counts in Statistics (P-28).
- (phase E) «Готово» (P-8, P-16.4) moves the Task to the leftmost Final column of the kind completion; a Project whose Final columns are all of the kind cancellation counts as having no Final column for «Готово». Moving a Completed Task to another Project (P-14) prefers the first Final column of the kind completion.
- A Completed Task gets no Reminders, is never Overdue, and is not in the Agenda.
- A Completed Card is dimmed (opacity 0.6), shows a check icon, and its Deadline chip is grey. An overrun (P-9) stays red.

## P-7 Deadline and the Owner time zone

- The **Owner time zone** is an IANA name stored in Settings. On the first login it is taken from the browser (`Intl.DateTimeFormat().resolvedOptions().timeZone`). If the browser zone differs from it, the app shows a small hint: «Время показано в поясе Europe/Moscow».
- All dates and times in the UI and in Bot messages use the Owner time zone, never the server or browser zone.
- A Deadline is stored as a local date (`YYYY-MM-DD`) plus an optional local time (`HH:mm`). The absolute moment is derived from them and the Owner time zone. When the time zone changes, every Deadline keeps its date and time on the wall clock, and moments are recomputed.
- Date-only Deadline: the Task is Overdue from 00:00 of the next day.
- A local time that does not exist (DST gap) moves forward by the gap; an ambiguous one (DST overlap) takes the earlier moment.
- Input: a date picker with presets «Сегодня», «Завтра», «Понедельник» (next Monday), «Через неделю», «Убрать», and a toggle «Указать время» with a time input.
- Display: «Сегодня», «Завтра», «Вчера», otherwise «20 окт.» (plus the year if it differs from the current one); with a time: «Сегодня, 14:30», «20 окт., 14:30».
- Colors: Overdue = red; **Due today** = orange; other = default; Completed = grey.
- A Deadline in the past is accepted; the Task is Overdue at once.
- (phase R) **Postpone** from the web app: the menu item «Перенести срок» with the submenu «На завтра», «На понедельник», «Через неделю», in the Card ⋯ menu (P-5), the Agenda row ⋯ menu (P-8) and the Task modal ⋯ menu (P-15). Shown only for a Task that has a Deadline and is not Completed. The targets are those of the presets above: tomorrow, the next Monday (as «Понедельник»), today + 7 days (as «Через неделю»). The time of day is kept.

## P-8 Agenda («Сроки»)

- Route `/` (home page). Sidebar item «Сроки» above the Projects, with a red badge = total Overdue count (hidden when 0).
- Contains Tasks that have a Deadline and are neither Completed nor Archived, from all Projects, in three groups with counts in the headers:
  - «Просрочено»: Deadline passed; oldest first.
  - «Сегодня»: Due today; by time, date-only last.
  - «Скоро»: Deadline date from tomorrow to today + 7 days; grouped by date with sub-headers («Завтра», «Пн, 19 окт.»); timed before date-only, then by time.
  - Ties: Project name, then Title.
- Row: Project color dot and name, Title, Column name, Deadline, Spent time / Estimate (same display and overrun color as the Card, P-9). Click opens the Task modal. Row ⋯ menu: «Готово» (moves the Task to the leftmost Final column, at the end, as P-16.4; hidden when the Project has no Final column).
- (phase R) The row ⋯ menu also holds «Перенести срок» (P-7).
- Empty state: «Ближайших сроков нет».

## P-9 Estimate, Time entries and Spent time

- Only manual **Time entries** in v1. No timer.
- Time entry fields: date (≤ today in the Owner time zone; default today), duration in whole minutes (1–1440), note (optional, ≤ 500 characters).
- Estimate: optional, 1 minute to 999 hours. An empty input clears it.
- Duration input (Estimate and Time entry) is free text plus preset chips. Time entry chips: «+15 мин», «+30 мин», «+1 ч»; Estimate chips: «30 мин», «1 ч», «2 ч», «4 ч», «8 ч». The parser accepts, all case-insensitive and with optional spaces:
  - a bare integer = minutes: `90`;
  - `h:mm`: `1:30`;
  - hours and/or minutes with units `ч`/`h` and `м`/`мин`/`m`: `1ч 30м`, `1h30m`, `2 ч 30 мин`, `45м`;
  - decimal hours with `,` or `.`: `1,5ч`, `1.5h`.
  Anything else, 0, negative or out of range gives a field error («Введите время, например 1ч 30м»).
- Display everywhere: «2 ч 30 мин», «45 мин», «2 ч», no days (hours may exceed 24: «26 ч 15 мин»).
- Task modal block «Время»: Estimate field; Spent time; a progress bar Spent / Estimate with «Осталось 1 ч 30 мин» or, on overrun, a red section and «Перерасход 30 мин»; the list of Time entries (newest date first) with inline edit and delete (confirm popover); form «Добавить время»: date, duration, note.
- Card: «1 ч 30 мин / 4 ч»; red when Spent time > Estimate; «0 мин / 4 ч» when there is an Estimate and no Time entries; only Spent time when there is no Estimate; hidden when there is neither an Estimate nor Spent time.
- Time entries can be added, edited and deleted on Completed Tasks. On Archived Tasks they are read-only.
- **Timesheet** («Журнал времени», route `/time`):
  - one week Monday–Sunday in the Owner time zone; «‹» / «›» and «Эта неделя»; URL `?week=2026-W42`; week label «12–18 окт.» («28 сент. – 4 окт.» across months; the year only when not the current year);
  - Time entries grouped by day; days without entries are hidden; day header «Пн, 12 окт.» with the day total at the right; rows: Project color dot and name, Task Title (click opens the Task modal), duration, note; inline edit and delete (disabled for Archived Tasks);
  - «Итого за неделю» at the top; a Project filter (Select «Все проекты»);
  - empty state: «За эту неделю записей нет».

## P-10 Description, editor and checklists (ADR 0003)

- WYSIWYG editor; stored as GitHub-flavored Markdown.
- Supported: paragraphs, headings H1–H3, bold, italic, strikethrough, inline code, links, bullet and ordered lists, **Checklist items** (task lists), blockquotes, code blocks, tables, images, horizontal rules.
- Toolbar: bold, italic, strikethrough, inline code, H1–H3, bullet list, ordered list, checklist, quote, code block, link, table, image upload, undo, redo.
- Raw HTML inside Markdown is shown as text. Links: only `http`, `https`, `mailto`, `tel`; they open in a new tab with `rel="noopener noreferrer"`. External `https` images are shown.
- Checklist items are toggled only inside the editor (Task modal), not on Cards or in the Agenda.
- The editor never inserts `data:` URIs. A failed image upload removes its placeholder.

## P-11 Attachments

- Images only: PNG, JPEG, GIF, WebP. The server checks the real type by content; the file name and the client's MIME type are ignored. Max 10 MiB per file, ≤ 20 000 px per side, ≤ 50 megapixels. ≤ 100 Attachments per Task.
- Ways to add:
  - paste, drag & drop or the toolbar button in the editor: creates an Attachment and inserts the image into the Description at the cursor;
  - «Добавить» in the Attachments panel: creates an Attachment without touching the Description.
- While uploading, the editor shows the image dimmed with a spinner (no percentage). At most 3 uploads run at once. The client checks type and size before upload.
- Errors: «Файл больше 10 МБ», «Формат не поддерживается. Можно PNG, JPEG, GIF, WebP», «Изображение слишком большое», «Не удалось загрузить изображение».
- The Attachments panel shows a grid of thumbnails (scaled by the browser), file name and size («24 КБ» below 1 МБ in whole КБ; «1,2 МБ» from 1 МБ with one decimal). Click opens the image full size in a modal.
- Deleting an Attachment deletes the file and removes every image of it from the Description. Confirm text when the image is used in the Description: «Изображение используется в описании и будет удалено оттуда».
- Removing an image from the Description keeps the Attachment.
- Pasting the same image twice creates two Attachments.
- Attachments stay with the Task when it moves to another Project.

## P-12 Board search and filters

- A search field «Поиск» (shortcut `/`) and filter chips: «Просрочено», «Сегодня», «Неделя» (Deadline within the next 7 days), «Без срока». One chip at a time; a click on the checked chip clears it.
- Search matches Title and Description, ignoring case; «ё» equals «е». Search runs on the server; filters run on the client.
- Search and filter state live in the URL (`?q=…&due=overdue|today|week|none`).
- (phase B) A Tag filter: one Tag at a time, combinable with one due chip; a Task matches when it has that Tag. URL `?tag=<id>`. Search does not match Tag names. The Agenda has no Tag filter.
- Non-matching Cards are hidden; Column headers show «3 из 12». Archived Tasks are never shown on the Board.
- Empty result: «Ничего не найдено».

## P-13 Archive

- Only Completed Tasks can be archived:
  - Task modal and Card ⋯ menu: «В архив»;
  - Final column header ⋯ menu: «Архивировать все» (confirm «Архивировать 5 задач?», one/few/many forms).
- Archived Tasks disappear from the Board, Board search, the Agenda and Reminders.
- Archive page `/projects/:id/archive`, title «<Project> / Архив» (the Project name links to the Board): newest archived first, a server-side search field, 50 rows per page with «Показать ещё». Row: Title, completion date, Spent time («—» when 0); actions «Восстановить» and «Удалить».
- An Archived Task opens in the Task modal read-only, with a banner «Задача в архиве» and the buttons «Восстановить» and «Удалить».
- Restore puts the Task at the end of its Column (always a Final column, P-6).
- Empty state: «В архиве пусто».
- (phase A) Auto-archive: Settings section «Архив» (P-18), field «Архивировать выполненные задачи» with the values «Никогда», «Через 3 дня», «Через 7 дней» (default), «Через 14 дней», «Через 30 дней». Help text: «Выполненная задача уходит в архив, если её не меняли столько дней. Проверка — в полночь.»
- (phase A) At local midnight (Owner time zone) every Completed Task that is not Archived becomes Archived when its last change was before 00:00 of the local date N days before today (N = 7: a Task changed on 8 Oct is archived at the midnight that starts 16 Oct). The count starts at the last change of the Task: any field edit, a move (Final → Final included), Restore. Time entries do not reset it. «Никогда» turns auto-archive off. «В архив» and «Архивировать все» stay.
- (phase A) Auto-archive changes the Task like «В архив»: it raises the version number (P-15) and the updated time.
- (phase A) The first midnight after the upgrade archives every older unchanged Completed Task; Restore brings any of them back.

## P-14 Moving a Task to another Project

- Task modal ⋯ menu and Card ⋯ menu: «Переместить в проект…» → dialog with «Проект» and «Колонка».
- Default Column: the first Column; if the Task is Completed, the first Final column of the target Project when it has one.
- The Task goes to the end of the target Column. Completed state follows P-6 (Final → Final keeps `completedAt`).
- Time entries and Attachments move with the Task.
- (phase B) The Tags stay with the Task. (phase C1) The Plan date stays.
- Archived Tasks cannot be moved; the action is hidden for them.

## P-15 Task modal

- Opens over the current page; URL gets `?task=<id>`. The link `/tasks/<id>` resolves the Project and opens the Board with the modal. Browser Back closes the modal.
- Layout (desktop): header with breadcrumb «Проект / Колонка», ⋯ menu («Переместить в проект…», «В архив», «Удалить») and close button. Left (≈65%): Title (inline edit), Description editor. Right sidebar (≈35%): «Колонка» (Select), «Срок», «Не напоминать» (switch), «Время» block (P-9), «Вложения» panel (P-11), «Создана», «Выполнена» dates.
- (phases B, C1, P) More property rows: «План» (P-24), «Теги» and «Важность» (P-23), «Повтор» (P-27); their place: brief §8.1. (phase R) The ⋯ menu also holds «Перенести срок» (P-7).
- Mobile: full-screen, one column in the order Title, properties, Description, Время, Вложения.
- Autosave: each field saves on change (text fields on blur and Enter; Description 1 s after the last keystroke and on close). Indicator: «Сохранение…» / «Сохранено» / «Не сохранено» (with retry).
- Version conflicts: every Task has a version number. A save with an old version gets a version conflict (`version_conflict`); the modal shows «Задача изменена в другом окне» with «Загрузить новую версию» and «Перезаписать».
- (phase A) A save on a Task that became Archived meanwhile is not applied: notification «Задача ушла в архив. Изменения не сохранены.»; the modal switches to the read-only Archived view (P-13). This check comes before the version check: a stale save on an Archived Task always gets this notification.
- Refetch on window focus must not replace text the Owner is editing.
- Not found: «Задача не найдена» (modal does not open; notification).

## P-16 Notifications (Telegram)

### P-16.1 Linking

- The bot token is an environment variable (P-18). Without it Settings shows «Бот не настроен» with a hint about `MICROJIRA_TELEGRAM_TOKEN`.
- Settings «Подключить Telegram» creates a one-time code (valid 15 minutes) and shows the link `https://t.me/<bot>?start=<code>` as a button and a QR code. The page checks the status every 2 seconds while waiting.
- The Bot accepts `/start <code>` only in a private chat. A valid code links that chat and the sender (the **Linked chat**) and replies «Готово! Сюда будут приходить напоминания microjira.» An old or used code: «Ссылка устарела. Создайте новую в настройках microjira.» A new link replaces the old one.
- Messages from any other chat get at most one neutral reply to `/start`: «Это личный бот. Доступа нет.» Other messages are ignored. If the Bot is added to a group, it leaves.
- Settings states: «Бот не настроен», «Не подключено», «Ожидание подключения…», «Подключено: <name>», «Бот заблокирован в Telegram», «Токен недействителен». Actions: «Отправить тест», «Отключить».

### P-16.2 What is sent

- Global switch «Уведомления» (default on). When off, nothing is sent; (phase T) the replies of P-26 are still sent.
- **Digest**: daily at «Время дайджеста» (default 09:00), at most once per local date, skipped when every section is empty; (phases C1, C2, D) «План на сегодня», «Предлагаю на сегодня» and the Conflict line count as sections. Sections «Просрочено», «Сегодня», «Завтра»; sorting as in P-8; at most 15 Tasks per section, then «и ещё N». Button: «Открыть «Сроки»» (URL `<public URL>/`).
  - (phase C1) After «Завтра», the section «План на сегодня»: the Titles of today's Day plan that are not Completed, in Day plan order (P-24); at most 15, then «и ещё N».
  - (phase C2) When the Instance built today's Plan draft (P-25), the section «Предлагаю на сегодня» lists the Titles of the draft's placed Tasks in its place, with the same cut, and the Digest gets the buttons «Принять план» (P-16.4) and «Открыть план» (URL `<public URL>/plan`).
  - (phase D) When a Conflict exists (P-29), the line «В плане есть конфликты». The Digest says nothing else about the Cycle.
- **Reminders** for Deadlines with a time only:
  - «before»: at Deadline − lead time. Setting «Напоминать до срока»: «Нет», «15 мин», «1 ч» (default), «3 ч», «1 день».
  - «due»: at the Deadline.
  - No repeats after that; the Digest lists the Task as Overdue.
- Date-only Deadlines get no Reminders; the Digest covers them (Завтра → Сегодня → Просрочено).
- Not sent for Completed, Archived or **Muted** Tasks. Muted Tasks still appear in the Digest.
- No «start by» Reminder in v1.
- **Quiet hours** (default on, 23:00–08:00, editable): messages arrive on time but without sound.
- A Reminder whose moment was already in the past when the Deadline was set is not sent (no instant message for a past Deadline).

### P-16.3 Message content

- HTML formatting; titles are escaped and cut to 200 characters; link previews off.
- before: «⏰ Через 1 ч срок: <b>Title</b>» / «Проект · Колонка» / «Срок: сегодня, 18:00». Buttons: «Готово», «Открыть».
- due: «⚠️ Срок наступил: <b>Title</b>» / «Проект · Колонка». Buttons: «Готово», «На завтра», «Открыть».
- «Открыть» opens `<public URL>/tasks/<id>`.
- (phase T) The buttons of each Reminder kind come from the setting «Кнопки в напоминаниях» (P-26.3); the sets above are its defaults.

### P-16.4 Buttons

- «Готово»: moves the Task to the leftmost Final column of its current Project, at the end. Hidden when the Project has no Final column at send time.
- «На завтра» (**Postpone**): sets the Deadline to tomorrow (Owner time zone), keeping the time of day.
- After a press the Bot answers the button and edits its message: adds a line («✅ Выполнено», «➡️ Перенесено на завтра, 18:00») and removes the buttons.
- Presses are accepted only from the Linked chat. Other outcomes: «Задача удалена», «Уже выполнена», «В проекте нет финальной колонки», «Нет доступа».
- (phase T) More buttons (P-26.3):
  - «Через 1 ч» (**Postpone**): moves a timed Deadline one hour later. New Reminders follow the new Deadline (P-16.5).
  - «Через неделю» (**Postpone**): sets the Deadline date to today + 7 days (as the P-7 preset), keeping the time of day.
  - «Не напоминать»: makes the Task **Muted**.
  - «В план на сегодня»: sets the Plan date to today (P-24).
  - «В следующую колонку»: moves the Task to the end of the Column right of its own; a Final target makes it Completed (P-6). Hidden when the Task is in the last Column at send time.
- (phase T) Result lines: a Postpone adds «➡️ Перенесено на <new Deadline>», the Deadline as in P-7 in lower case («➡️ Перенесено на сегодня, 19:00», «➡️ Перенесено на 21 окт.»); «Не напоминать» adds «🔕 Напоминания выключены»; «В план на сегодня» adds «📅 Добавлено в план на сегодня»; «В следующую колонку» adds «➡️ Перемещено в колонку «На проверке»», or «✅ Выполнено» when the target is Final; (phase E) «✅ Выполнено» only for a Final column of the kind completion, while a Final column of the kind cancellation gives the move line («➡️ Перемещено в колонку «Отменено»»). A press on a Task that is already in the last Column gives «Задача уже в последней колонке».
- (phase C2) «Принять план» (Digest, P-16.2) accepts every placed Task of today's Plan draft (P-25) and adds «✅ План принят». When that draft has no placed Task left or its date has passed, the press changes nothing and adds «Черновик плана уже устарел».

### P-16.5 Delivery

- Sent at most once per Reminder; a changed Deadline makes new Reminders.
- After downtime: messages up to 15 minutes late are sent normally; older missed Reminders are collapsed into one message «Пока сервер был недоступен, пропущены напоминания:» with a list; a missed Digest is sent only on the same local date.
- At most one message per 1.1 seconds; Telegram rate-limit answers are respected.
- The Owner blocked the Bot: sending stops, Settings shows «Бот заблокирован в Telegram» until the Owner unblocks it.
- The public URL is rejected in a button: the message is resent with the link as text, and «Отправить тест» reports «Telegram не принимает этот адрес в кнопке — ссылки будут приходить текстом».

## P-17 Login and sessions

- A password is always required. It comes from `MICROJIRA_PASSWORD` or `MICROJIRA_PASSWORD_FILE`; the server does not start without one. Changing it ends all sessions and (phase M) revokes every Agent token (P-30).
- Login page `/login`: one field «Пароль» and «Войти». Errors: «Неверный пароль», «Слишком много попыток. Повторите через N мин.».
- Session lasts 30 days and extends on use. Settings: «Выйти на всех устройствах». Sidebar: «Выйти».
- An expired session sends the Owner to `/login?next=<current path>` and back after login. Unsaved Description text is kept.

## P-18 Settings (`/settings`)

Stored in the database and edited here:

- «Часовой пояс» (searchable Select of IANA names).
- «Адрес приложения» (public URL; prefilled from the browser address on first login). Help text: «Этот адрес открывается из Telegram. Телефон должен иметь доступ к нему (LAN или VPN).»
- Telegram block (P-16.1). (phase T) It also holds «Задачи из Telegram» (P-26.1) and «Кнопки в напоминаниях» (P-26.3).
- «Уведомления»: switch; «Время дайджеста»; «Напоминать до срока»; «Тихие часы» switch with from/to.
- (phase B) «Теги»: the Tag list (P-23).
- (phase A) «Архив»: auto-archive (P-13).
- (phase D) «Цикл» (P-29).
- «Резервные копии»: date of the last automatic copy; «Скачать архив».
- (phase M) «Агенты»: the Agent token list (P-30).
- «Безопасность»: «Выйти на всех устройствах». It ends the sessions only; Agent tokens stay (phase M).
- «О программе»: version.

(phase C1) «Время на задачи в день» is stored with the settings but edited in the «Правила дней» modal (P-24).

The password and the bot token are environment variables only and are never shown. (phase M) An Agent token is stored in the database, and its value is shown once, right after the create (P-30, ADR 0009).

## P-19 Layout and navigation

- Board load error: «Не удалось загрузить доску» with «Повторить».
- Desktop: left sidebar (Agenda, «План» (phase C1), «Журнал времени», «Статистика» (phase E), section «Проекты» with the Projects and «+ Проект», then «Настройки», «Выйти» at the bottom) and a header (page title, search on the Board, «Новая задача», theme toggle «Авто / Светлая / Тёмная»).
- Mobile (< 48em): the sidebar becomes a drawer behind a burger button. The Board shows one Column at a time with scrollable Column tabs; Cards move through the ⋯ menu only. The Task modal is full-screen.
- Routes: `/` (Agenda), `/projects/:projectId` (Board), `/projects/:projectId/archive`, `/plan` (Day plan, phase C1), `/time`, `/stats` (Statistics, phase E), `/settings`, `/login`, `/tasks/:taskId` (redirect), anything else = «Страница не найдена».
- Shortcuts (ignored in inputs and in the editor; work in both keyboard layouts): `/` search, `N` new Task, `Esc` close modal, `Ctrl+Enter` submit the focused form.
- Network loss: banner «Нет связи с сервером», unsaved edits are kept. New server version: banner «Доступна новая версия» with «Обновить».

## P-20 Copy rules

- Impersonal style: «Создать задачу», «Задач пока нет». No «ты» or «вы» in labels.
- Sentence case for buttons and headings. 24-hour time. Dates as in P-7.
- Glossary labels: Срок (Deadline), Оценка (Estimate), Запись времени (Time entry), Затрачено (Spent time), Выполнена (Completed), Просрочена (Overdue), В архиве (Archived), Финальная колонка (Final column), Вложение (Attachment), Описание (Description), Сроки (Agenda), Журнал времени (Timesheet), Архив (Archive).
- Glossary labels of the planned terms: Перенести срок (Postpone, phase R); Тег (Tag), Важность (Importance) (phase B); Пул для плана (Pool column), План (Day plan; also the Plan date row), Правило дня (Day rule), Время на задачи в день (Day capacity), Запас (Slack) (phase C1); Повтор (Recurrence, phase P); Предложенный план (Plan draft, phase C2); Статистика (Statistics, phase E); Цикл (Cycle), Конфликт (Conflict) (phase D); Агент (Agent), Токен (Agent token, inside the section «Агенты») (phase M).
- Owner exceptions (planning session 2026-10-23): the Digest section «Предлагаю на сегодня» (phase C2) uses the first person; «Не сделано» (phases C1, C2) marks a past Plan date of a Task that is not Completed.
- Russian plurals use one/few/many forms: «1 задача», «2 задачи», «5 задач».

## P-21 Backups

- Automatic daily copy at 03:00 Owner time zone; the 7 newest are kept.
- `microjira backup --out <file>` writes the database and Attachments into one archive.
- Settings «Скачать архив» downloads the same archive.
- Restore (documented in README): stop the Instance, replace the data directory, start.

## P-22 Demo data

- `microjira seed` fills an empty database with one fixed Russian dataset. It refuses to run when any Project exists.
- Dates are relative to the moment of seeding, so the Agenda always shows every group.
- The design mockups use exactly this content (`docs/design/brief.md`).
- (phase A) The auto-archive default «Через 7 дней» stays at 7 days or more: the seed's Completed Tasks last changed 48–144 h before seeding and must stay on the Board.
- (phases B, C1) The demo Tags, Pool columns, Day rules and Plan dates are in `docs/spec/seed.md`.
- (phase E) The seed Final column «Отменено» has the kind cancellation.
- (phase D) The seed has no Cycle data.
- (phase M) The seed has two Agent tokens whose values are never shown (`docs/spec/seed.md`), so the «Агенты» list is not empty.

## P-23 Tags and Importance

Planned (phase B).

- **Tags** are global: one set for all Projects, used on Tasks and by Day rules (P-24). Tags have no color: color stays with states and Project dots.
- Tag fields: name (1–40 characters, trimmed, unique ignoring case); default Importance (none, low, normal or high); incompatible Tags («Несовместим с тегами»).
- A Task has at most 10 Tags.
- (phase C1) Which dates suit a Task (a date gets Tags from Day rules, P-24, and, phase D, from the Cycle, P-29):
  - binding: a Tag that at least one Day rule or, (phase D) while «Учитывать цикл» is on, the Cycle mapping uses binds its Tasks. Such a Task suits only dates that carry at least one of its binding Tags. A Tag that no Day rule uses and that no active Cycle mapping uses binds nothing. A Task without Tags suits every date;
  - incompatible: a date that carries Tag X does not suit a Task that has any Tag of X's incompatible list. The direction is Tag of the date → Tags of the Task.
- (phase C1) Tags never block planning by hand; P-24 lists the warnings.
- **Importance** of a Task: «По тегам» (the default: inherit), «Низкая», «Обычная», «Высокая». Effective Importance = the Task value when set, else the highest default Importance of its Tags, else normal.
- Board order never depends on Importance. Importance is the only rating stored on a Task; Slack (P-24) is derived, never stored.
- Card: up to 3 Tag chips in a neutral color, then «+N»; a high effective Importance shows one icon (brief §7.3).
- Task modal (P-15): row «Теги», an input with suggestions, where Enter on a new name creates the Tag; row «Важность», a segmented control with the four values above.
- Board Tag filter and search: P-12. Moving a Task to another Project: P-14.
- Settings section «Теги» (P-18): the Tag list; a Tag opens its edit dialog (name, default Importance, incompatible Tags). Delete asks «Тег используется в 6 задачах и 1 правиле дня. Удалить?» (one/few/many forms: «1 задаче», «2 задачах», «5 задачах»; (phase C1) «1 правиле дня», «2 правилах дня», «5 правилах дня»; a part with 0 is dropped). (phase D) A Tag that the Cycle mapping uses adds the last part «настройках цикла»: «Тег используется в 6 задачах, 1 правиле дня и настройках цикла. Удалить?», «Тег используется в настройках цикла. Удалить?». A Tag that no Task, no Day rule and no Cycle mapping uses is deleted at once, with no dialog. Deleting a Tag removes it from Tasks and from incompatible lists, (phase C1) deletes the Day rules that give it and (phase D) clears it from the Cycle mapping (P-29).

## P-24 Day plan (ADR 0006)

Planned (phase C1).

- **Plan date**: an optional local date of a Task (Owner time zone); empty = not planned. Day granularity, no time slots (P-1 Later). The Task stays in its Column; the Plan date is independent of the Deadline.
- **Pool column**: P-3. The Plan page offers its Tasks for planning.
- **Day rule**: one Tag (P-23) + a set of weekdays and/or a date range (the end is optional: an open range) + an optional own Day capacity. One date is a range of one day. Weekdays or a start date is required. With both, the rule covers the chosen weekdays inside the range. A date carries the Tags of every Day rule that covers it.
- **Day capacity**: the setting «Время на задачи в день» (default 4 ч; a duration as in P-9, from 1 мин to 24 ч). A Day rule may set its own value («Своё время на задачи»), from 0 to 24 ч; 0 means no time for Tasks on that date. For example 2 ч on weekends or 0 on vacation. When rules with their own value cover a date, the smallest of those values applies; otherwise the setting applies.
- **Slack** of a Task: take the dates from today to the Deadline date, both included, whose Day capacity is above 0. Spend the remaining work (Estimate − Spent time, not below 0) over them day by day, up to each date's Day capacity. Slack = the number of dates left. When the dates are not enough, Slack is negative: the missing days at the setting value, rounded up. A Task without a Deadline has no Slack; a Task without an Estimate has remaining work 0. An Overdue Task has no dates left: its Slack is 0 when no work remains, else below 0.
- Slack shows only on the Day plan and the Plan draft (P-25): «Запас 3 д»; below 0: «Не успеть к сроку». An Overdue Task shows «Просрочена» (P-20) in place of its Slack; the order rules (P-24, P-25) still use its Slack value.
- The capacity total of a date sums the remaining work of its Day plan Tasks that are not Completed. A Task without an Estimate counts as 30 min and shows «без оценки». Over capacity shows «6 ч из 4 ч» and blocks nothing.
- A Task whose remaining work exceeds the date's Day capacity: the Plan draft skips it with «Не помещается в день — разбейте задачу» (P-25); planning by hand allows it and shows the same text as a warning.
- Page «План», route `/plan` (P-19), one date at a time:
  - day switcher «‹ Сегодня ›»: «‹» and «›» step one day; the label shows the date as in P-7 («Сегодня», «Завтра», «20 окт.»);
  - day header: the date's Tags and the capacity bar «2 ч 30 мин из 4 ч» (capacity total / Day capacity);
  - button «Правила дней»: a modal with «Время на задачи в день», the Day rule list and an add/edit dialog: Tag, weekday chips «Пн», «Вт», «Ср», «Чт», «Пт», «Сб», «Вс», an optional date range, an optional «Своё время на задачи»;
  - group «Не сделано раньше (N)», only on today: the Tasks from any Column that are not Completed and have a Plan date before today. Each row has «На сегодня» (sets the Plan date to today) and «Убрать из плана» (clears it);
  - group «План (N)»: the Tasks whose Plan date is the shown date; order: effective Importance (high first), then Deadline (none last), then Title. Completed Tasks stay in their date's plan, dimmed;
  - button «Добавить из пула»: a dialog with the not Completed Tasks of every Pool column that have no Plan date, a search field, multi-select and «Добавить», which sets the shown date as their Plan date. Disabled on a past date;
  - a row click opens the Task modal (P-15).
- Other ways to plan: the Task modal row «План», a date picker with the presets «Сегодня», «Завтра», «Понедельник», «Убрать» and past dates disabled; the Card ⋯ menu item «В план…», which opens the same picker.
- Planning by hand is never blocked. The Task's row in the Day plan shows a warning when the date does not suit it: «Не подходит по тегам: дача» (a binding Tag of the Task that the date lacks, P-23), «Несовместимо с тегом дня: нет сил» (a Tag of the date whose incompatible list holds a Tag of the Task), «План позже срока» (the Plan date is after the Deadline date). A Completed Task shows no warning. Over capacity shows in the day header.
- Lifecycle: the Plan date never changes by itself. Completion keeps it; moving to another Project keeps it (P-14); leaving a Pool column keeps it. The Bot «На завтра» changes only the Deadline. Archived Tasks are in no Day plan. Any Task can be planned by hand, in any Column; a Plan date set by hand is today or later.
- Digest section «План на сегодня»: P-16.2. The Agenda stays as in P-8.
- Mobile: the same page in one column, without drag & drop.

## P-25 Plan draft (ADR 0006)

Planned (phase C2).

- The Instance proposes a **Plan draft** for one date, today or later.
- Candidates: Tasks that are neither Completed nor Archived and either have a Plan date before today (any Column) or are in a Pool column and have no Plan date (as «Добавить из пула», P-24). So a Task planned for today or later is never a candidate. Tasks that do not suit the date by Tags (P-23) are left out.
- Order: (1) a Plan date before today; (2) Slack 0 or below, lowest first; (3) effective Importance, high first; (4) Slack, lowest first, no Deadline last; (5) created first.
- Fill: the Tasks already in the date's Day plan use their part of the Day capacity first. Then each candidate, in order, is placed when its remaining work (30 min without an Estimate) fits in the capacity left. A Task larger than the whole Day capacity is listed with the P-24 text and not placed.
- Each Task of the draft shows at most one reason chip, the first that applies: «Не сделано 21 окт.» (a Plan date before today; the chip shows that date in the day-month form of P-7, with the year only when it is not the current one, never «Вчера»); the Slack when it is 0 or below (P-24); «Высокая важность»; «Тег дня: дача» (a binding Tag of the Task that the date carries); else the Slack («Запас 1 д») when the Task has a Deadline; otherwise no chip.
- Plan page button «Предложить план» (today or a later date) builds the draft. The draft block has «Принять всё» and, per Task, «Принять» and «Убрать». Accept sets the Plan date; «Убрать» takes the Task out of the draft and leaves it as it is. «Принять всё» and «Принять план» (P-16.4) accept every placed Task; a Task that is not placed is never accepted. The Instance never moves an accepted Task.
- Morning: at «Время дайджеста», when today's Day plan is empty, the Instance builds today's draft; the Digest shows it (P-16.2).
- One draft per date: a new draft replaces the old one. A draft is discarded once no placed Task is left in it (each accepted or removed) or its date has passed.

## P-26 Telegram: quick capture, `/today`, Reminder buttons

Planned (phase T). Messages from other chats keep the P-16.1 rules. Replies to quick capture and `/today` are answers: they are sent even while «Уведомления» is off (P-16.2).

### P-26.1 Quick capture

- A plain text message from the Linked chat creates a Task. A message that starts with `/` is a command, not a Task; commands other than `/start` and `/today` are ignored.
- The first line, trimmed and cut to 200 characters, becomes the Title; the other lines become the Description.
- A `#word` in the first line that matches an existing Tag name (ignoring case) attaches that Tag and is removed from the Title. An unknown `#word` stays in the text. When the Title would be empty, the first line stays as typed. A `#word` ends at a space, so a Tag whose name has a space cannot be attached this way.
- Target: the setting «Задачи из Telegram» in the Telegram section (P-18), a Project and a Column. Default: the Pool column of the first Project (sidebar order), else its first Column. When the chosen Column no longer exists, the default applies. The Task goes to the end of the Column. With no Project, no Task is created and the Bot replies «Сначала создайте проект в microjira».
- Reply: «✅ Создана: <b>Title</b>» / «Проект · Колонка», with the buttons «Открыть» and «В план на сегодня» (P-16.4).
- Telegram photos are not imported (P-1 Later).

### P-26.2 `/today`

- `/today` from the Linked chat replies with two lists: «План на сегодня» (as the Digest section, P-16.2) and «Сегодня срок» (the Due today Tasks, as the Digest section «Сегодня»). At most 15 Titles per list, then «и ещё N». With both lists empty: «На сегодня ничего нет».

### P-26.3 Reminder buttons

- Setting «Кнопки в напоминаниях» in the Telegram section (P-18): for each Reminder kind, «До срока» (before) and «Срок наступил» (due), the Owner picks and orders up to 6 buttons, shown 2 per row, from: «Готово», «На завтра», «Через 1 ч», «Через неделю», «Не напоминать», «В план на сегодня», «В следующую колонку», «Открыть». The defaults are the P-16.3 sets. No button moves a Task to a chosen Column.
- What each button does and the line it adds: P-16.4.

## P-27 Recurrence

Planned (phase P).

- Task modal row «Повтор» (P-15). The Card of a Task with a **Recurrence** shows the `repeat` icon.
- Rules: «Каждый день»; «По дням недели» (the weekday chips of P-24); «Каждый месяц» (the same day number; a month without that day uses its last day); «Через N дней после выполнения» (one/few/many forms: «Через 1 день после выполнения», «Через 2 дня после выполнения», «Через 5 дней после выполнения»).
- The copy is created when the Task becomes Completed. One copy per Task, ever: leaving the Final column and completing again creates no second copy.
- Next Deadline: a calendar rule takes the next matching date after the previous Deadline date, and keeps going while that date is before today. «Каждый месяц» keeps one day number: the day of the Deadline when the Recurrence is set (or of the first Deadline set after it), carried by every copy. A shorter month uses its last day, and the next month goes back to that day number (31 Jan → 28 Feb → 31 Mar). «Через N дней после выполнения» gives the completion date + N days. The time of day is kept. No Deadline → the copy has none.
- The copy carries the Title, the Description (every Checklist item unchecked), the Attachments (files copied; the image links in the Description point at the copies), the Tags, Importance, Estimate, Muted and the Recurrence. It does not carry the Time entries or the Plan date.
- The copy goes to the end of the Project's Pool column, else of its first Column.

## P-28 Statistics

Planned (phase E).

- Page «Статистика», route `/stats` (P-19).
- Period: «4 недели», «8 недель» (default), «12 недель»; ISO weeks (Monday–Sunday) in the Owner time zone, the current week included.
- A Task counts as Completed here only in a Final column of the kind completion (P-6). Archived Tasks count in every block.
- Blocks:
  - «Время по тегам»: Spent time per week (by Time entry date) as stacked bars: the 6 Tags with the most Spent time in the period, «Другое» and «Без тегов». The toggle «По проектам» shows Projects in place of Tags. A Task with several Tags counts in full for each of them; the page says so;
  - «Выполнено за неделю»: Tasks Completed per week;
  - «Точность оценок»: per month, the median of Spent time / Estimate over the Completed Tasks that have an Estimate, with the number of those Tasks;
  - «Выполнено после срока»: per week, the share of the Completed Tasks with a Deadline that became Completed after it.
- No streaks, no single productivity score, no better or worse wording.

## P-29 Cycle (ADR 0007)

Planned (phase D).

- Settings section «Цикл» (P-18), off by default: switch «Учитывать цикл». While it is off, the Cycle gives no Tags and makes no Conflicts.
- Data: period start dates, each with an optional end date. The fields «Обычная длина цикла» and «Обычная длительность» are used until at least 3 cycles are recorded. A cycle is recorded once the next start date is logged, so 3 cycles need 4 start dates.
- Prediction: the cycle length is the median of the last 3–6 cycle lengths; cycles longer than 99 days are ignored. A predicted start date has a band of ±1 day when the standard deviation is below 1.5 days, else ±2 days. The band gives no Tags: only the predicted days themselves carry the Cycle Tags. The Instance predicts 3 cycles ahead.
- Tag mapping, chosen by the Owner: «Дни менструации → тег …» and, optional, «За N дней до начала → тег …» (one/few/many forms: «За 1 день до начала → тег …», «За 2 дня до начала → тег …», «За 5 дней до начала → тег …»). Recorded and predicted dates carry these Tags like Day rules (P-24). The Day plan header marks predicted Tags «≈».
- **Conflicts**: when the prediction shifts or a start date is logged, Tasks that are not Completed, have a Plan date today or later (accepted Plan draft dates included) and no longer suit their Tags (P-23) are Conflicts. The Plan page lists them in the block «Конфликты (N)» with the actions «Перенести на 23 окт.» (sets the Plan date to the nearest date from today on that suits the Task; the Deadline does not change; the date as in P-7, in lower case: «Перенести на завтра», «Перенести на 23 окт.»; it looks no further than the last predicted date and is hidden when no date there suits), «Вернуть в пул» (clears the Plan date) and «Отменить» (moves the Task to the end of the leftmost Final column of the kind cancellation; hidden when the Project has none). A Conflict ends when the Owner takes one of its actions or changes the Task's Plan date or Tags, when the Task suits its date again, or when its Plan date passes. Nothing happens automatically.
- Privacy: Telegram never shows Cycle data or Cycle Tags; the Digest may say only «В плане есть конфликты» (P-16.2). The data lives in the database and in backups; README says so and recommends HTTPS or a VPN. No encryption at rest.
- «Удалить все данные цикла», after a confirm, deletes the Cycle data from the database at once. The automatic daily copies (P-21) keep it until they rotate out, up to 7 days; pre-migration copies and downloaded archives keep it until they are deleted (ADR 0007).
- The seed has no Cycle data (P-22).

## P-30 Agent access (ADR 0009)

Planned (phase M). The technical surface is `docs/spec/mcp.md`.

- An **Agent** works with the Instance on the Owner's request through the MCP endpoint `<Адрес приложения>/mcp`, with an **Agent token** in the `Authorization: Bearer` header. Only Agents that reach the Instance over the LAN, a VPN or the Owner's own address are supported; cloud connectors that need a public HTTPS address and OAuth are not (ADR 0005).
- Agent tokens:
  - The Owner creates them in the Settings section «Агенты» (P-18). Fields: name (1–100 characters, unique among Agent tokens ignoring case), created, last used (empty until the first request). At most 20 tokens.
  - The value is shown once: in the dialog right after the create, together with the address of the endpoint and a ready connection command for Claude Code. The Instance stores only a hash and cannot show the value again; a lost token is revoked and a new one created.
  - Revoke: after a confirm, the token stops working at once, and the Agent's next request is refused. A revoked token is gone from the list; its name is free again.
  - A password change revokes every Agent token (P-17). «Выйти на всех устройствах» does not.
- An Agent can:
  - read the Projects with their Columns, a Board, a Task with its Attachments (the images too) and Time entries, the Board search, the Agenda and the Timesheet;
  - create a Project, which gets the three Columns of P-2;
  - create a Task, change it, move it to another Column or Project, complete it, archive and restore it;
  - add an image Attachment to a Task (P-11 limits);
  - add and change Time entries.
- An Agent cannot delete anything: Projects, Columns, Tasks, Attachments and Time entries stay. It does not change Columns, a Project after its create, Settings or Agent tokens.
- Every Agent action follows the rules of the web app (P-2 to P-15) and gives the same results: a Completed, archived or moved Task looks the same however it got there. An edit of the Title or the Description carries the version the Agent read (A-7); a stale version is refused, and the Agent reads the Task again.
- An Agent's change carries no author mark and leaves no history (P-1). The Owner sees only the token's last use.
- Copy (all **pending**, brief 10.5 and 12.2; the Owner approves it in the design task of phase M):
  - section «Агенты»; description «ИИ-агент работает с проектами и задачами по запросу. Адрес для подключения: <Адрес приложения>/mcp»;
  - list row: the name, «Создан 4 окт.», «Использован сегодня, 10:42» or «Не использовался» (dates as P-7); trash ActionIcon «Отозвать»; empty list: «Токенов пока нет»;
  - Button «Создать токен», hidden at 20 tokens, with the hint «Можно создать до 20 токенов»;
  - create dialog «Новый токен»: field «Название», placeholder «Например, Claude Code»; buttons «Отмена», «Создать»;
  - created dialog «Токен создан»: «Скопируйте токен сейчас: потом его не будет видно.»; fields «Токен» and «Команда для Claude Code» (read only, each with «Скопировать»); button «Готово»;
  - revoke confirm «Отозвать токен «Claude Code»?»; «Агент с этим токеном потеряет доступ.»; buttons «Отмена», «Отозвать»;
  - error of the 21st token: «Можно создать не больше 20 токенов».
