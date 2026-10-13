# microjira — product rules

Source of truth for product behavior. Terms in **bold** are defined in `CONTEXT.md`; use them exactly. Russian strings in «» are UI copy. Strings that this file does not list (aria-labels, tooltips, dialog titles, field labels, editor toolbar labels) are in `docs/design/brief.md` §12.2, approved together with this file. The full dictionary lives in `web/src/i18n/ru.ts` once it exists. Technical conventions live in `docs/spec/architecture.md`. Decisions with lasting trade-offs live in `docs/adr/`.

Each section has an ID (`P-n`). Task files cite these IDs.

## P-1 Scope

- One **Owner** per **Instance** (ADR 0001). No registration, sharing, roles, comments or change history.
- In v1: **Projects**, **Boards** with Owner-defined **Columns**, **Tasks** with **Description**, **Attachments**, **Deadline**, **Estimate**, **Time entries**; Board search and filters; **Agenda**; **Archive**; **Timesheet**; moving a Task to another Project; Telegram **Reminders** and **Digest** with buttons; password login; backups.
- Later (not v1): labels, priority, recurring Tasks, calendar view, a start/stop timer, bot commands, PWA, CSV export, other UI languages.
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
- The header shows the Task count (non-Archived Tasks). With an active filter: «3 из 12».
- Delete: if the Column holds any Task (Archived ones count), a dialog «Удалить колонку?» asks for a target Column («Перенести 1 задачу в:» / «Перенести 2 задачи в:» / «Перенести 5 задач в:»). Tasks move to the end of the target in their current order; Completed state is recomputed (P-6). An empty Column is deleted at once, with no dialog.

## P-4 Tasks

- Fields: **Title** (1–200 characters, one line, trimmed), **Description** (Markdown, ≤ 100 000 characters), **Deadline** (optional, P-7), **Estimate** (optional, P-9), Muted flag (default off), Column, Position, created and updated timestamps, `completedAt`, `archivedAt`.
- Derived for display: **Spent time**, Checklist progress (checked / total **Checklist items** in the Description), Attachment count.
- A **Muted** Task's Card shows a bell-off icon with the tooltip «Не напоминать».
- New Tasks go to the end of the target Column.
- Create:
  - Quick add: «+ Добавить задачу» at the bottom of each Column opens an inline Title input. Enter creates the Task and keeps the input open for the next one. Esc closes it.
  - Header button «Новая задача» (and shortcut `N`) opens a small dialog: «Название» (required), «Проект» (default: the current Project, else the first Project), «Колонка» (default: first Column). «Создать» creates the Task and opens its modal.
- Delete: confirm «Удалить задачу? Записи времени (N) и вложения (M) тоже будут удалены.» Permanent.
- Editing rules and the modal: P-15.

## P-5 Positions and moves

- Order is manual. Drag & drop moves a Card within a Column and between Columns of one Board (desktop only).
- Every Card has a ⋯ menu: «Открыть», «Переместить» → list of the Project's Columns (Task goes to the end), «Выше» / «Ниже» within its Column, «Переместить в проект…» (P-14), «В архив» (P-13, Completed only), «Удалить» (P-4 confirm). This menu is the keyboard and mobile alternative to drag & drop.
- While a search or filter is active (P-12), drag & drop is off and a hint says «Сбросьте фильтр, чтобы перетаскивать задачи».
- A failed move rolls the Card back and shows an error notification.

## P-6 Completion (ADR 0002)

- A Task is **Completed** exactly when it is in a Final column.
- Entering a Final column from a non-Final one sets `completedAt` = now. Moving between two Final columns keeps `completedAt`. Leaving to a non-Final column clears `completedAt` and `archivedAt`.
- Setting the Final flag on a Column: every Task in it gets `completedAt` = now. Confirm dialog «Финальная колонка»: «1 задача станет выполненной» / «2 задачи станут выполненными» / «5 задач станут выполненными»; buttons «Подтвердить», «Отмена».
- Removing the Final flag: every Task in it loses `completedAt`; Archived ones lose `archivedAt` and return to the Board. Confirm dialog: «5 задач перестанут быть выполненными» plus «, из них 2 вернутся из архива» when some are Archived (one/few/many forms as in brief §12.2).
- A Final flag change on a Column without Tasks applies at once, with no dialog.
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

## P-8 Agenda («Сроки»)

- Route `/` (home page). Sidebar item «Сроки» above the Projects, with a red badge = total Overdue count (hidden when 0).
- Contains Tasks that have a Deadline and are neither Completed nor Archived, from all Projects, in three groups with counts in the headers:
  - «Просрочено»: Deadline passed; oldest first.
  - «Сегодня»: Due today; by time, date-only last.
  - «Скоро»: Deadline date from tomorrow to today + 7 days; grouped by date with sub-headers («Завтра», «Пн, 19 окт.»); timed before date-only, then by time.
  - Ties: Project name, then Title.
- Row: Project color dot and name, Title, Column name, Deadline, Spent time / Estimate (same display and overrun color as the Card, P-9). Click opens the Task modal. Row ⋯ menu: «Готово» (moves the Task to the leftmost Final column, at the end, as P-16.4; hidden when the Project has no Final column).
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

## P-14 Moving a Task to another Project

- Task modal ⋯ menu and Card ⋯ menu: «Переместить в проект…» → dialog with «Проект» and «Колонка».
- Default Column: the first Column; if the Task is Completed, the first Final column of the target Project when it has one.
- The Task goes to the end of the target Column. Completed state follows P-6 (Final → Final keeps `completedAt`).
- Time entries and Attachments move with the Task.
- Archived Tasks cannot be moved; the action is hidden for them.

## P-15 Task modal

- Opens over the current page; URL gets `?task=<id>`. The link `/tasks/<id>` resolves the Project and opens the Board with the modal. Browser Back closes the modal.
- Layout (desktop): header with breadcrumb «Проект / Колонка», ⋯ menu («Переместить в проект…», «В архив», «Удалить») and close button. Left (≈65%): Title (inline edit), Description editor. Right sidebar (≈35%): «Колонка» (Select), «Срок», «Не напоминать» (switch), «Время» block (P-9), «Вложения» panel (P-11), «Создана», «Выполнена» dates.
- Mobile: full-screen, one column in the order Title, properties, Description, Время, Вложения.
- Autosave: each field saves on change (text fields on blur and Enter; Description 1 s after the last keystroke and on close). Indicator: «Сохранение…» / «Сохранено» / «Не сохранено» (with retry).
- Conflicts: every Task has a version number. A save with an old version gets a conflict; the modal shows «Задача изменена в другом окне» with «Загрузить новую версию» and «Перезаписать».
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

- Global switch «Уведомления» (default on). When off, nothing is sent.
- **Digest**: daily at «Время дайджеста» (default 09:00), at most once per local date, skipped when empty. Sections «Просрочено», «Сегодня», «Завтра»; sorting as in P-8; at most 15 Tasks per section, then «и ещё N». Button: «Открыть «Сроки»» (URL `<public URL>/`).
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

### P-16.4 Buttons

- «Готово»: moves the Task to the leftmost Final column of its current Project, at the end. Hidden when the Project has no Final column at send time.
- «На завтра» (**Postpone**): sets the Deadline to tomorrow (Owner time zone), keeping the time of day.
- After a press the Bot answers the button and edits its message: adds a line («✅ Выполнено», «➡️ Перенесено на завтра, 18:00») and removes the buttons.
- Presses are accepted only from the Linked chat. Other outcomes: «Задача удалена», «Уже выполнена», «В проекте нет финальной колонки», «Нет доступа».

### P-16.5 Delivery

- Sent at most once per Reminder; a changed Deadline makes new Reminders.
- After downtime: messages up to 15 minutes late are sent normally; older missed Reminders are collapsed into one message «Пока сервер был недоступен, пропущены напоминания:» with a list; a missed Digest is sent only on the same local date.
- At most one message per 1.1 seconds; Telegram rate-limit answers are respected.
- The Owner blocked the Bot: sending stops, Settings shows «Бот заблокирован в Telegram» until the Owner unblocks it.
- The public URL is rejected in a button: the message is resent with the link as text, and «Отправить тест» reports «Telegram не принимает этот адрес в кнопке — ссылки будут приходить текстом».

## P-17 Login and sessions

- A password is always required. It comes from `MICROJIRA_PASSWORD` or `MICROJIRA_PASSWORD_FILE`; the server does not start without one. Changing it ends all sessions.
- Login page `/login`: one field «Пароль» and «Войти». Errors: «Неверный пароль», «Слишком много попыток. Повторите через N мин.».
- Session lasts 30 days and extends on use. Settings: «Выйти на всех устройствах». Sidebar: «Выйти».
- An expired session sends the Owner to `/login?next=<current path>` and back after login. Unsaved Description text is kept.

## P-18 Settings (`/settings`)

Stored in the database and edited here:

- «Часовой пояс» (searchable Select of IANA names).
- «Адрес приложения» (public URL; prefilled from the browser address on first login). Help text: «Этот адрес открывается из Telegram. Телефон должен иметь доступ к нему (LAN или VPN).»
- Telegram block (P-16.1).
- «Уведомления»: switch; «Время дайджеста»; «Напоминать до срока»; «Тихие часы» switch with from/to.
- «Резервные копии»: date of the last automatic copy; «Скачать архив».
- «Безопасность»: «Выйти на всех устройствах».
- «О программе»: version.

The password and the bot token are environment variables only and are never shown.

## P-19 Layout and navigation

- Board load error: «Не удалось загрузить доску» with «Повторить».
- Desktop: left sidebar (Agenda, «Журнал времени», section «Проекты» with the Projects and «+ Проект», then «Настройки», «Выйти» at the bottom) and a header (page title, search on the Board, «Новая задача», theme toggle «Авто / Светлая / Тёмная»).
- Mobile (< 48em): the sidebar becomes a drawer behind a burger button. The Board shows one Column at a time with scrollable Column tabs; Cards move through the ⋯ menu only. The Task modal is full-screen.
- Routes: `/` (Agenda), `/projects/:projectId` (Board), `/projects/:projectId/archive`, `/time`, `/settings`, `/login`, `/tasks/:taskId` (redirect), anything else = «Страница не найдена».
- Shortcuts (ignored in inputs and in the editor; work in both keyboard layouts): `/` search, `N` new Task, `Esc` close modal, `Ctrl+Enter` submit the focused form.
- Network loss: banner «Нет связи с сервером», unsaved edits are kept. New server version: banner «Доступна новая версия» with «Обновить».

## P-20 Copy rules

- Impersonal style: «Создать задачу», «Задач пока нет». No «ты» or «вы» in labels.
- Sentence case for buttons and headings. 24-hour time. Dates as in P-7.
- Glossary labels: Срок (Deadline), Оценка (Estimate), Запись времени (Time entry), Затрачено (Spent time), Выполнена (Completed), Просрочена (Overdue), В архиве (Archived), Финальная колонка (Final column), Вложение (Attachment), Описание (Description), Сроки (Agenda), Журнал времени (Timesheet), Архив (Archive).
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
