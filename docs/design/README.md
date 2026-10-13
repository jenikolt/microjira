# microjira — design hand-back

Mockups of `brief.md` §13, drawn in Pencil from the brief, `product.md` and `seed.md`.

- Source: `design.pen` (Pencil; workers do not open it, R14).
- Screens: `screens/<ID>.<desktop|mobile>.<light|dark>.png`, 2×, 60 files.
- Canvas layout in `design.pen`: «Components / light» and «Components / dark» on top; below, one row per ID in §13 order; columns = D light, D dark, M light, M dark. Frame name = `<ID> <D|M> <light|dark>`.

## 1. Frames

| ID | Files | Route + query | State | Components (Mantine / Board / Column / Card) | Icons |
|---|---|---|---|---|---|
| 01-login-default | desktop.light, mobile.light | `/login` | logged out | Paper, PasswordInput, Button | eye |
| 02-login-error | desktop.light | `/login` | a wrong password | Paper, PasswordInput (error), Button | eye |
| 03-login-throttled | desktop.light | `/login` | 6th wrong password within 15 min | Paper, PasswordInput (error), Button | eye |
| 10-agenda-default | desktop.light, mobile.light | `/` | seed | AppShell, NavLink, Badge, Burger (mobile), list rows, DeadlineChip | calendar-clock, timer, plus, settings, log-out, sun-moon, calendar, clock, ellipsis, menu |
| 11-agenda-row-menu | desktop.light | `/` | ⋯ of «Купить краску» open | AppShell, list rows, Menu | ellipsis, circle-check |
| 12-agenda-empty | desktop.light | `/` | «Готово» on every Agenda row (own Instance) | AppShell, EmptyState | calendar-check |
| 13-agenda-no-projects | desktop.light | `/` | fresh Instance, no seed | AppShell, EmptyState, Button (disabled «Новая задача») | folder-plus, plus |
| 20-board-work | desktop.light, desktop.dark | `/projects/<Работа>` | seed | AppShell, TextInput, Chip, ActionIcon / Board, Column, Card, ghost column | search, plus, ellipsis, circle-check, calendar, clock, paperclip |
| 21-board-home | desktop.light, mobile.light, mobile.dark | `/projects/<Дом>` | seed | AppShell, Chip, Tabs (mobile) / Board, Column, Card, ghost column | list-checks, paperclip, clock, circle-check |
| 22-board-renovation | desktop.light | `/projects/<Ремонт>` | seed | Chip / Board, Column, Card | bell-off, paperclip, clock |
| 23-board-filter-overdue | desktop.light | `/projects/<Дом>?due=overdue` | chip «Просрочено» clicked | Chip (checked) / Board, Column, Card | check, info |
| 24-board-search-empty | desktop.light | `/projects/<Дом>?q=пылесос` | search without a match | TextInput + CloseButton, EmptyState | search, x, search-x, info |
| 25-board-loading | desktop.light | `/projects/<Работа>` | `getBoard` delayed | Skeleton / Column shells | — |
| 26-board-error | desktop.light | `/projects/<Работа>` | `getBoard` answers 500 | EmptyState, Button | triangle-alert, rotate-cw |
| 27-board-quick-add | desktop.light | `/projects/<Дом>` | «+ Добавить задачу» of «Сделать» clicked | TextInput (focus) / Column | — |
| 28-board-column-menu | desktop.light | `/projects/<Дом>` | ⋯ of «Готово» | Menu (CheckboxItem, divider) / Column | pencil, check, arrow-left, arrow-right, archive, trash-2 |
| 29-board-card-menu | desktop.light, mobile.light | `/projects/<Работа>` | ⋯ of «Написать ТЗ на лендинг», «Переместить» hovered; mobile: tab «Сделать 2» selected first | Menu, Menu.Sub (desktop), Menu.Label (mobile), Tabs / Card | maximize-2, arrow-right-left, arrow-up, arrow-down, folder-input, trash-2, chevron-right |
| 30-board-column-delete | desktop.light | `/projects/<Дом>` | «Удалить» on «Сделать» | Modal (confirm), Select, Button | x, chevron-down |
| 31-board-final-confirm | desktop.light | `/projects/<Дом>` | «Финальная колонка» unchecked on «Готово» | Modal (confirm), Button | x |
| 32-board-archive-all | desktop.light | `/projects/<Дом>` | «Архивировать все» on «Готово» | Modal (confirm), Button | x |
| 33-board-project-menu | desktop.light | `/projects/<Дом>` | Project ⋯ in the header | Menu | pencil, archive, trash-2 |
| 39-card-states | design-only | design-only sheet | — | Card in every state of §7.3 | circle-check, calendar, clock, list-checks, paperclip, bell-off, ellipsis |
| 40-project-new | desktop.light | `/` | «+ Проект» clicked | Modal md, TextInput, Textarea, ColorSwatch, Button | check, x |
| 41-project-delete | desktop.light | `/projects/<Ремонт>` | Project ⋯ → «Удалить проект» | Modal (confirm), TextInput, Button (disabled) | x |
| 50-task-modal | desktop.light, desktop.dark, mobile.light, mobile.dark | `/projects/<Работа>?task=<Написать ТЗ на лендинг>` | Card clicked | Modal 960 / fullScreen, Breadcrumbs, RichTextEditor, Select, Button, Switch, TextInput, Progress, DatePickerInput, Image | editor toolbar §5, calendar, ellipsis, x, plus, pencil, trash-2 |
| 51-task-modal-checklist | desktop.light | `/projects/<Дом>?task=<Починить кран на кухне>` | Card clicked | as 50 + Checkbox (TaskList) | as 50, check |
| 52-task-deadline-picker | desktop.light | as 51 | «Срок» clicked | Popover, DatePicker (presets), Switch, TimeInput | chevron-left, chevron-right |
| 53-task-overrun | desktop.light | `/projects/<Работа>?task=<Обновить презентацию для клиента>` | Card clicked | as 50, Progress (two sections) | as 50 |
| 54-task-conflict | desktop.light | as 50 | Title saved from a second tab, then edited here (own Instance) | as 50 + Alert (orange) | triangle-alert |
| 55-task-archived | desktop.light | `/projects/<Дом>/archive?task=<Вызвать мастера по стиральной машине>` | Archive row clicked | as 50 (read-only) + Alert (gray) | archive, archive-restore |
| 56-task-lightbox | desktop.light | as 50 | thumbnail «макет-лендинга.png» clicked | Modal size auto, Image | x |
| 57-task-delete | desktop.light | as 50 | ⋯ → «Удалить» | Modal (confirm) | x |
| 58-task-move-project | desktop.light | as 50 | ⋯ → «Переместить в проект…» | Modal md, Select ×2 | x, chevron-down |
| 59-task-new | desktop.light | `/projects/<Работа>` | «Новая задача» clicked | Modal md, TextInput (focus), Select ×2, Button (disabled) | x, chevron-down |
| 60-archive-list | desktop.light, mobile.light | `/projects/<Дом>/archive` | seed | TextInput, Table, Button compact-sm | search, archive-restore, trash-2, ellipsis (mobile) |
| 61-archive-empty | desktop.light | `/projects/<Работа>/archive` | seed | TextInput, EmptyState | search, archive |
| 70-timesheet-week | desktop.light, mobile.light | `/time?week=2026-W42` | seed | ActionIcon, Button (disabled), Select, group bars, rows | chevron-left, chevron-right, chevron-down, pencil, trash-2 (mobile) |
| 71-timesheet-empty | desktop.light | `/time?week=2026-W43` | seed | toolbar, EmptyState | timer |
| 80-settings | desktop.light, desktop.dark, mobile.light, mobile.dark | `/settings` | seed; Telegram `linked` (fake Bot API); «Адрес приложения» set; backup dated today 03:00 | Select, TextInput, TimeInput, Switch, Button | circle-check, send, unlink, download, log-out |
| 81-settings-telegram-states | design-only | design-only sheet | — | Telegram section ×5, Loader, QR block | info, triangle-alert, send, unlink |
| 90-not-found | desktop.light | `/nope` | any unknown path | AppShell, EmptyState | file-question-mark |
| 91-banner-offline | desktop.light | `/projects/<Дом>` | network off | Alert (red, radius 0) / Board | triangle-alert |
| 92-banner-new-version | desktop.light | `/projects/<Дом>` | `getMeta` version differs | Alert (blue) + Button compact-sm / Board | info, refresh-cw |
| 93-tz-hint | desktop.light | `/` | browser zone Europe/Berlin | AppShell (sidebar hint), Agenda | info |
| 94-mobile-drawer | mobile.light | `/` | Burger tapped | Drawer, NavLink, ActionIcon | sun-moon, x |

## 2. Tokens

Pencil variables have one value per theme axis `mode` (`light`, `dark`).

| Pencil variable | createTheme key or --mj-* | Light | Dark |
|---|---|---|---|
| `fontFamily` | `fontFamily`, `headings.fontFamily` | Inter | Inter |
| `fontSizes.xs/sm/md/lg/xl` | `fontSizes` | 11 / 12 / 13 / 15 / 18 | same |
| `radius.xs/sm/md/lg/xl` | `radius` | 2 / 4 / 6 / 8 / 12 | same |
| `spacing.xs/sm/md/lg/xl` | `spacing` | 10 / 12 / 16 / 20 / 32 | same |
| `--mantine-color-body` | Mantine | `#ffffff` | `#242424` |
| `--mj-sidebar-bg` | `--mj-sidebar-bg` | `#f8f9fa` | `#1f1f1f` |
| `--mj-column-bg` | `--mj-column-bg` | `#f8f9fa` | `#1f1f1f` |
| `--mj-card-bg` | `--mj-card-bg` | `#ffffff` | `#2e2e2e` |
| `--mj-border` | `--mj-border` | `#dee2e6` | `#424242` |
| `--mj-border-hover` | `--mj-border-hover` | `#ced4da` | `#696969` |
| `--mantine-color-text` | Mantine (`black`) | `#212529` | `#c9c9c9` |
| `--mantine-color-dimmed` | Mantine | `#868e96` | `#828282` |
| `--mantine-color-bright` | Mantine | `#212529` | `#ffffff` |
| `--mj-hover` | `--mj-hover` | `#f1f3f5` | `#2e2e2e` |
| `--mj-card-hover` | `--mj-card-hover` | `#f1f3f5` | `#3b3b3b` |
| `--mj-active` | `--mj-active` | `#e9ecef` | `#3b3b3b` |
| `--mj-row-hover` | `--mj-row-hover` | `#f8f9fa` | `#2e2e2e` |
| `--mj-overdue` | `--mj-overdue` | `#fa5252` | `#ff6b6b` |
| `--mj-overdue-bg` | `--mj-overdue-bg` | `#fff5f5` | `rgba(255,107,107,0.15)` |
| `--mj-due-today` | `--mj-due-today` | `#fd7e14` | `#ff922b` |
| `--mj-due-today-bg` | `--mj-due-today-bg` | `#fff4e6` | `rgba(255,146,43,0.15)` |
| `--mj-chip-bg` | `--mj-chip-bg` | `#f1f3f5` | `#3b3b3b` |
| `--mj-final` | `--mj-final` | `#40c057` | `#40c057` |
| `--mj-completed-opacity` | `--mj-completed-opacity` | 0.6 | 0.6 |
| `primary` | `primaryColor` + `primaryShade` | `#228be6` | `#339af0` |
| `--mantine-color-anchor` | Mantine | `#228be6` | `#4dabf7` |
| `badge-red` | Badge color red, filled | `#fa5252` | `#ff6b6b` |
| `dot.<color>` | `--mantine-color-<color>-6` | blue `#228be6`, cyan `#15aabf`, teal `#12b886`, green `#40c057`, yellow `#fab005`, orange `#fd7e14`, red `#fa5252`, grape `#be4bdb` | same |

## 3. Deviations from brief.md

1. The Pencil source is `design.pen`, not `microjira.pen` (the Owner created the file under this name). Rename it if the brief name is required.
2. The Pencil Lucide set has no `clock`. The frames use `clock-3`; code keeps `Clock` (§5).
3. Pencil has no dashed stroke. The ghost column and the drag placeholder have a solid 1 px border.
4. Extra Pencil variables model stock Mantine colors that §3 does not list: `primary-hover`, `primary-light`, `red-light`, `orange-light`, `orange-text`, `gray-light`, `--mantine-color-error`, `input-bg`, `input-border`, `input-disabled-bg`, `default-btn-text`, `default-btn-hover`, `dropdown-bg`, `dropdown-border`, `switch-track`, `switch-border`, `skeleton`, `progress-track`, `scroll-thumb`, `overlay`, `white`. Code uses the Mantine defaults, not these variables.
5. The Task modal (50–54, 56–58) is drawn at its maximum height of 804 px. The panes are clipped where the app would scroll them, so «Создана» in the right pane is below the fold. Frame 55 is 430 px high because the Archived Task content is short.
6. The Card 3-line clamp is drawn as truncated text with «…».
7. The QR block in 81 is a placeholder pattern, not a real encoding of the link.
8. `Loader` xs is drawn as a 270° arc.
9. The DatePicker in 52 shows weekend days in red, which is the stock Mantine style.
10. 80 desktop is 1036 px high (the brief says about 1120): the frame height equals the content height.

## 4. Copy from brief §12.2

The frames use only strings from `product.md` and from brief §12.2. They also use the reused existing strings that §12.2 lists under "Existing strings reused". Brief §12.2 is the single source for this copy. It is not duplicated here, so the two lists cannot drift apart.
