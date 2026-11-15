# microjira — design hand-back

Mockups of `brief.md` §13 in the «macOS glass» look (brief §2). Since 2026-10-25 (ADR 0008) they are pages of the mockup app `web/mockups/`: the real product pages on fixtures recorded from `seed.md`, at the seed `now`. Brief §14 says how a design session works and what it hands back.

- Source: the mockup app. A frame is an entry in the registry `web/mockups/src/frames/`; a planned feature (phases A–D) is a planned override under `web/mockups/planned/`; the answers come from `web/mockups/fixtures/` (root `README.md`, section «Макеты»).
- Archive (ADR 0008): `design.pen`, `design_old.pen`, `design_experiment2.pen` and `*.bak`. No session opens any `docs/design/*.pen` (R14, an archive rule).
- Screens: the repo keeps no PNG (Owner decision, 2026-10-23). `go tool task mockups:shots` writes one PNG per registered frame variant into the git-ignored `web/mockups/__screens__/`.
- Gallery: `go tool task mockups`, one row per ID in §13 order; columns = D light, D dark, M light, M dark. Frame name = `<ID> <D|M> <light|dark>`.

## 1. Frames

The Files column lists the variants a frame has: the registry registers only these, `web/mockups/src/frames/registry.test.ts` checks it, and the A-15 screenshot spec captures exactly these, except the planned rows (State starts with `(phase X)`) of a phase the product does not have yet. They are not committed files. `design-only` marks a sheet with its own element. A row stays where it is: the table order is the §13 order, and the registry follows it.

| ID | Files | Route + query | State | Components (Mantine / Board / Column / Card) | Icons |
|---|---|---|---|---|---|
| 01-login-default | desktop.light, mobile.light | `/login` | logged out | Paper, PasswordInput, Button | eye |
| 02-login-error | desktop.light | `/login` | a wrong password | Paper, PasswordInput (error), Button | eye |
| 03-login-throttled | desktop.light | `/login` | 6th wrong password within 15 min | Paper, PasswordInput (error), Button | eye |
| 10-agenda-default | desktop.light, mobile.light | `/` | seed; (phase C1) sidebar «План»; (phase E) sidebar «Статистика» | AppShell, NavLink, Badge, Burger (mobile), list rows, DeadlineChip | calendar-clock, calendar-days, timer, chart-column, plus, settings, log-out, sun-moon, calendar, clock, ellipsis, menu |
| 11-agenda-row-menu | desktop.light | `/` | ⋯ of «Купить краску» open; (phase R) «Перенести срок» after «Готово», sub-menu closed | AppShell, list rows, Menu, Menu.Sub | ellipsis, circle-check, calendar-chevrons-right, chevron-right |
| 12-agenda-empty | desktop.light | `/` | «Готово» on every Agenda row (own Instance) | AppShell, EmptyState | calendar-check |
| 13-agenda-no-projects | desktop.light | `/` | fresh Instance, no seed | AppShell, EmptyState, Button (disabled «Новая задача») | folder-plus, plus |
| 14-plan-today | desktop.light, desktop.dark, mobile.light, mobile.dark | `/plan` | (phase C1) seed: 10.7 Day plan data on today; (phase C2) «Предложить план» drawn, no draft | AppShell, ActionIcon, Button, Progress (Root, Section), list rows, DeadlineChip, Tag chips | chevron-left, chevron-right, sparkles, calendar-cog, list-plus, chevrons-up, circle-check, calendar, calendar-days |
| 15-plan-empty | desktop.light | `/plan` | (phase C1) «›» clicked once: «Завтра» | AppShell, ActionIcon, Button, Progress (empty track), EmptyState | chevron-left, chevron-right, sparkles, calendar-cog, calendar-days, list-plus |
| 16-plan-draft | desktop.light | `/plan` | (phase C2) «›» clicked once, then «Предложить план»: 10.7 Plan draft data on «Завтра» | AppShell, ActionIcon, Button, Progress (empty track), list rows, DeadlineChip, reason chips (Tag chip shape) | chevron-left, chevron-right, sparkles, calendar-cog, check-check, chevrons-up, calendar, list-plus |
| 17-plan-add-pool | desktop.light | `/plan` | (phase C1) «Добавить из пула» clicked, «Разобрать балкон» and «Настроить резервное копирование ноутбука» checked | Modal md, TextInput, ScrollArea, Checkbox, Button, DeadlineChip | search, calendar, x |
| 18-plan-day-rules | desktop.light | `/plan` | (phase C1) «Правила дней» clicked, then the pencil of «выходной» | Modal md ×2 (9.18 one layer up, centered), TextInput, ActionIcon, Tooltip, Button, TagsInput (Pill), Chip.Group, Chip, DatePickerInput | pencil, trash, plus, x, check |
| 19-plan-conflicts | design-only | design-only (`/plan`, today) | (phase D) the design-only data of brief 10.7: the frame 85 Cycle predicts «нет сил» on 14–17 Oct; «Оплатить коммунальные услуги» planned on today, «Разобрать входящую почту…» on «Завтра» with «тяжёлое» | AppShell, ActionIcon, Button, Progress (Root, Section), list rows, DeadlineChip, Tag chips, Conflicts header bar (`--mantine-color-orange-light`) | chevron-left, chevron-right, sparkles, calendar-cog, triangle-alert, list-plus, chevrons-up, circle-check, calendar |
| 20-board-work | desktop.light, desktop.dark | `/projects/<Работа>` | seed; (phase B) the Tag rows «работа», the Importance icon on «Подготовить отчёт за квартал» and «Обновить презентацию для клиента», the Tag filter «Все теги»; (phase C1) the Pool icon on «Бэклог» | AppShell, TextInput, Chip, Select, ActionIcon, Tooltip / Board, Column (Pool icon), Card (Tag row), ghost column | search, plus, ellipsis, circle-check, calendar, clock, paperclip, tag, chevron-down, chevrons-up, inbox |
| 21-board-home | desktop.light, mobile.light, mobile.dark | `/projects/<Дом>` | seed; (phase B) the Tag rows of seed.md, the Importance icon on «Записаться к стоматологу», the Tag filter after the chips (mobile: in the scrolling chips row); (phase C1) the Pool icon on «Сделать», also in the mobile tab «Сделать 4»; (phase P) repeat on «Оплатить коммунальные услуги» | AppShell, Chip, Select, Tabs (mobile), Tooltip / Board, Column (Pool icon), Card (Tag row, Recurrence icon), ghost column | list-checks, paperclip, clock, circle-check, tag, chevron-down, chevrons-up, inbox, repeat |
| 22-board-renovation | desktop.light | `/projects/<Ремонт>` | seed; (phase B) Tag rows on «Покрасить стены в спальне» and «Демонтаж старой плитки», the Tag filter | Chip, Select / Board, Column, Card (Tag row) | bell-off, paperclip, clock, tag, chevron-down |
| 23-board-filter-overdue | desktop.light | `/projects/<Дом>?due=overdue` | chip «Просрочено» clicked | Chip (checked) / Board, Column, Card | check, info |
| 24-board-search-empty | desktop.light | `/projects/<Дом>?q=пылесос` | search without a match | TextInput + CloseButton, EmptyState | search, x, search-x, info |
| 25-board-loading | desktop.light | `/projects/<Работа>` | `getBoard` delayed | Skeleton / Column shells | — |
| 26-board-error | desktop.light | `/projects/<Работа>` | `getBoard` answers 500 | EmptyState, Button | triangle-alert, rotate-cw |
| 27-board-quick-add | desktop.light | `/projects/<Дом>` | «+ Добавить задачу» of «Сделать» clicked | TextInput (focus) / Column | — |
| 28-board-column-menu | desktop.light | `/projects/<Дом>` | ⋯ of «Готово»; (phase C1) «Пул для плана» disabled; (phase E) «Выполнено» checked and «Отменено» under «Финальная колонка» | Menu (CheckboxItem, RadioGroup, RadioItem, divider) / Column (Pool icon) | pencil, check, arrow-left, arrow-right, archive, trash-2, inbox |
| 29-board-card-menu | desktop.light, mobile.light | `/projects/<Работа>` | ⋯ of «Написать ТЗ на лендинг», «Переместить» hovered; mobile: tab «Сделать 2» selected first; (phase R) «Перенести срок» after «Открыть» (mobile: label and three inline items); (phase C1) «В план…» after «Перенести срок» | Menu, Menu.Sub (desktop), Menu.Label (mobile), Tabs / Column (Pool icon), Card | maximize-2, calendar-chevrons-right, calendar-plus, inbox, arrow-right-left, arrow-up, arrow-down, folder-input, trash-2, chevron-right |
| 30-board-column-delete | desktop.light | `/projects/<Дом>` | «Удалить» on «Сделать» | Modal (confirm), Select, Button | x, chevron-down |
| 31-board-final-confirm | desktop.light | `/projects/<Дом>` | «Финальная колонка» unchecked on «Готово» | Modal (confirm), Button | x |
| 32-board-archive-all | desktop.light | `/projects/<Дом>` | «Архивировать все» on «Готово» | Modal (confirm), Button | x |
| 33-board-project-menu | desktop.light | `/projects/<Дом>` | Project ⋯ in the header | Menu | pencil, archive, trash-2 |
| 34-board-tag-filter | desktop.light | `/projects/<Дом>?tag=<дом>` | (phase B) Tag «дом» chosen in the Tag filter | Chip, Select (value, CloseButton) / Board, Column, Card | tag, x, info, chevrons-up, calendar, list-checks, paperclip, clock, circle-check |
| 35-card-postpone | desktop.light | `/projects/<Дом>` | (phase R) ⋯ of «Оплатить коммунальные услуги», «Перенести срок» hovered | Menu, Menu.Sub / Card | maximize-2, calendar-chevrons-right, arrow-right-left, arrow-up, arrow-down, folder-input, trash-2, chevron-right |
| 36-column-menu-pool | desktop.light | `/projects/<Дом>` | (phase C1) ⋯ of «Сделать» | Menu (CheckboxItem, divider) / Column (Pool icon) | pencil, check, arrow-left, arrow-right, trash-2, inbox |
| 39-card-states | design-only | design-only sheet | (phase B) every Card with its Tag row, the Importance icon on «Обновить презентацию для клиента», the no-meta Card «Заказать доставку мебели», «Разобрать балкон» with «выходной», «дача», «дом», «+2»; (phase P) repeat on «Оплатить коммунальные услуги» | Card in every state of §7.3, Tooltip («+N») | circle-check, calendar, clock, list-checks, paperclip, bell-off, ellipsis, chevrons-up, repeat |
| 40-project-new | desktop.light | `/` | «+ Проект» clicked | Modal md, TextInput, Textarea, ColorSwatch, Button | check, x |
| 41-project-delete | desktop.light | `/projects/<Ремонт>` | Project ⋯ → «Удалить проект» | Modal (confirm), TextInput, Button (disabled) | x |
| 45-task-tags | desktop.light | `/projects/<Работа>?task=<Написать ТЗ на лендинг>` | (phase B) Card clicked, «Теги» input clicked, «д» typed | as 50 + TagsInput (Pill, Combobox dropdown), SegmentedControl | as 50 |
| 46-task-plan-picker | desktop.light | `/projects/<Работа>?task=<Написать ТЗ на лендинг>` | (phase C1) Card clicked, «План» clicked | as 50 + Popover, DatePicker (presets, `minDate`) | as 50 + calendar-days, chevron-left, chevron-right |
| 47-task-recurrence | desktop.light | `/projects/<Дом>?task=<Оплатить коммунальные услуги>` | (phase P) Card clicked, «Повтор» clicked | as 50 + Popover, Radio.Group | as 50 |
| 48-task-auto-archived | desktop.light | `/projects/<Дом>?task=<Заменить лампочку в коридоре>` | (phase A) Card clicked; Card ⋯ → «В архив» in a second tab; the Title edited here and saved with Enter | as 55 + Notification (red) | archive, archive-restore, triangle-alert |
| 50-task-modal | desktop.light, desktop.dark, mobile.light, mobile.dark | `/projects/<Работа>?task=<Написать ТЗ на лендинг>` | Card clicked; (phase P) «Повтор» «Без повтора»; (phase C1) «План» «Не запланирована»; (phase B) «Важность» «По тегам», «Теги» «работа» | Modal 960 / fullScreen, Breadcrumbs, RichTextEditor, Select, Button, Switch, TextInput, Progress, DatePickerInput, Image, (phase B) SegmentedControl, TagsInput (Pill) | editor toolbar §5, calendar, (phase P) repeat, calendar-days, ellipsis, x, plus, pencil, trash-2 |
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
| 72-stats-default | desktop.light, desktop.dark, mobile.light | `/stats` | (phase E) seed: 10.8 Statistics data, «8 недель», «По проектам» off | AppShell, SegmentedControl, Switch, SimpleGrid, Statistics blocks (glass), BarChart (`@mantine/charts`, stacked and single), custom legend | chart-column |
| 73-stats-empty | desktop.light | `/stats` | (phase E) fresh Instance, no seed | AppShell, SegmentedControl, EmptyState | chart-column |
| 80-settings | desktop.light, desktop.dark, mobile.light, mobile.dark | `/settings` | seed; Telegram `linked` (fake Bot API); «Адрес приложения» set; backup dated today 03:00; (phase A) «Архив» after «Уведомления», auto-archive «Через 7 дней» (`autoArchiveDays: 7` in the frame's settings answer); (phase B) «Теги» after «Уведомления», the 8 seed Tags; (phase T) in the Telegram section «Задачи из Telegram» «Дом» · «Сделать» and «Кнопки в напоминаниях» with the P-16.3 defaults; (phase D) «Цикл» after «Архив», «Учитывать цикл» off, no Cycle data; (phase M) «Агенты» between «Резервные копии» and «Безопасность», the two seed Agent tokens | Select, TextInput, TimeInput, Switch, Button, (phase B) ActionIcon, (phase T) Input.Wrapper, SimpleGrid, bot button items (ActionIcon sm), (phase M) Agent token rows (ActionIcon) | circle-check, send, unlink, download, log-out, (phase B) trash, (phase T) arrow-left, arrow-right, x, (phase M) plus, trash |
| 81-settings-telegram-states | design-only | design-only sheet | — | Telegram section ×5, Loader, QR block | info, triangle-alert, send, unlink |
| 82-settings-tag-edit | desktop.light | `/settings` | (phase B) seed, the «нет сил» row clicked | Modal md, TextInput, SegmentedControl, MultiSelect (Pill), Button | x, chevron-down |
| 83-settings-tag-delete | desktop.light | `/settings` | (phase B) seed, trash of «работа» | Modal (confirm, no title), Button | x |
| 84-settings-bot-buttons | design-only | design-only sheet | (phase T) the Telegram section, `linked`, with the frame 84 data of brief 10.5 | Telegram section, Input.Wrapper, Select, SimpleGrid, bot button items (ActionIcon sm) | circle-check, send, unlink, arrow-left, arrow-right, x, chevron-down |
| 85-settings-cycle | design-only | design-only sheet | (phase D) the «Цикл» section on, with the frame 85 data of brief 10.5 | Switch, NumberInput (rightSection «д»), Input.Wrapper, period rows (ActionIcon sm, Tooltip), Button, TagsInput (Pill), NumberInput | plus, trash, pencil, x, chevron-up, chevron-down |
| 86-settings-agent-token-new | desktop.light | `/settings` | (phase M) seed, «Создать токен» clicked, «Cursor» typed | Modal md, TextInput (focus), Button (enabled) | x |
| 87-settings-agent-token-created | design-only | design-only (`/settings`) | (phase M) 9.23 with the fixed frame 87 value and the Claude Code command | Modal md, TextInput read-only ×2 with copy ActionIcon, Button | x, copy |
| 88-settings-agent-token-revoke | desktop.light | `/settings` | (phase M) seed, trash of «Codex» | Modal sm (confirm), Button | x, trash |
| 90-not-found | desktop.light | `/nope` | any unknown path | AppShell, EmptyState | file-question-mark |
| 91-banner-offline | desktop.light | `/projects/<Дом>` | network off | Alert (red, radius 0) / Board | triangle-alert |
| 92-banner-new-version | desktop.light | `/projects/<Дом>` | `getMeta` version differs | Alert (blue) + Button compact-sm / Board | info, refresh-cw |
| 93-tz-hint | desktop.light | `/` | browser zone Europe/Berlin | AppShell (sidebar hint), Agenda | info |
| 94-mobile-drawer | mobile.light | `/` | Burger tapped; (phase C1) «План» after «Сроки»; (phase E) «Статистика» after «Журнал времени» | Drawer, NavLink, ActionIcon | sun-moon, x, calendar-clock, calendar-days, timer, chart-column |

## 2. Tokens

The theme reference: every token of `web/src/theme` with its light and dark value. The Name column holds short names of the tokens. An 8-digit hex is `#RRGGBBAA`. Brief §3 says how code applies each one; on a conflict brief §3 wins.

| Name | createTheme key or --mj-* | Light | Dark |
|---|---|---|---|
| `fontFamily` | `fontFamily`, `headings.fontFamily` | Inter | Inter |
| `fontSizes.xs/sm/md/lg/xl` | `fontSizes` | 11 / 12 / 13 / 15 / 18 | same |
| `radius.xs/sm/md/lg/xl` | `radius` | 4 / 6 / 8 / 10 / 14 | same |
| `spacing.xs/sm/md/lg/xl` | `spacing` | 10 / 12 / 16 / 20 / 32 | same |
| `--mantine-color-body` | Mantine | `#FFFFFFB8` | `#1C1C1EB3` |
| `--mj-sidebar-bg` | `--mj-sidebar-bg` | `#F5F5F7A6` | `#2C2C2E99` |
| `--mj-column-bg` | `--mj-column-bg` | `#FFFFFF52` | `#FFFFFF0D` |
| `--mj-card-bg` | `--mj-card-bg` | `#FFFFFFD9` | `#3A3A3CB3` |
| `--mj-border` | `--mj-border` | `#0000001A` | `#FFFFFF1A` |
| `--mj-border-hover` | `--mj-border-hover` | `#00000029` | `#FFFFFF2E` |
| `--mantine-color-text` | Mantine (`black`; dark via resolver) | `#1D1D1F` | `#F5F5F7` |
| `--mantine-color-dimmed` | Mantine (resolver) | `#6E6E73` | `#98989D` |
| `--mantine-color-bright` | Mantine (resolver) | `#000000` | `#FFFFFF` |
| `--mj-hover` | `--mj-hover` | `#0000000A` | `#FFFFFF12` |
| `--mj-card-hover` | `--mj-card-hover` | `#FFFFFFF2` | `#48484ACC` |
| `--mj-active` | `--mj-active` | `#00000012` | `#FFFFFF1F` |
| `--mj-row-hover` | `--mj-row-hover` | `#FFFFFF80` | `#FFFFFF0D` |
| `--mj-overdue` | `--mj-overdue` | `#FF3B30` | `#FF453A` |
| `--mj-overdue-bg` | `--mj-overdue-bg` | `#FF3B301A` | `#FF453A2E` |
| `--mj-due-today` | `--mj-due-today` | `#FF9500` | `#FF9F0A` |
| `--mj-due-today-bg` | `--mj-due-today-bg` | `#FF95001F` | `#FF9F0A2E` |
| `--mj-chip-bg` | `--mj-chip-bg` | `#7878801F` | `#7878803D` |
| `--mj-final` | `--mj-final` | `#34C759` | `#30D158` |
| `--mj-completed-opacity` | `--mj-completed-opacity` | 0.6 | 0.6 |
| `primary` | `primaryColor` + `primaryShade` over the custom blue tuple | `#007AFF` | `#0A84FF` |
| `primary-hover` | blue.7 (light); `--mantine-color-blue-filled-hover` (dark) | `#0066D6` | `#409CFF` |
| `primary-light` | `--mantine-color-blue-light` | `#007AFF1F` | `#0A84FF33` |
| `--mantine-color-anchor` | Mantine (blue.6 light, blue.4 dark) | `#007AFF` | `#409CFF` |
| `badge-red` | Badge color red, filled (red tuple) | `#FF3B30` | `#FF453A` |
| `--mantine-color-error` | Mantine (resolver) | `#FF3B30` | `#FF453A` |
| `red-light` | `--mantine-color-red-light` | `#FF3B301A` | `#FF453A2E` |
| `orange-light` | `--mantine-color-orange-light` | `#FF95001F` | `#FF9F0A2E` |
| `orange-text` | `--mantine-color-orange-text` | `#C93400` | `#FF9F0A` |
| `gray-light` | `--mantine-color-gray-light` | `#7878801F` | `#7878803D` |
| `input-bg` | `--mj-input-bg` | `#FFFFFFCC` | `#FFFFFF14` |
| `input-border` | `--mj-input-border` | `#0000001F` | `#FFFFFF1F` |
| `input-disabled-bg` | `--mj-input-disabled-bg` | `#7878801A` | `#FFFFFF0A` |
| `default-btn-text` | `--mantine-color-default-color` | `#1D1D1F` | `#F5F5F7` |
| `default-btn-hover` | `--mantine-color-default-hover` | `#FFFFFFF2` | `#FFFFFF1F` |
| `dropdown-bg` | `--mj-dropdown-bg` | `#F6F6F8CC` | `#2C2C2EC7` |
| `dropdown-border` | not used by code (frames use `glass-edge`) | `#FFFFFFB3` | `#FFFFFF24` |
| `switch-track` | `--mj-switch-track` | `#7878803D` | `#78788052` |
| `switch-border` | not used (transparent) | `#00000000` | `#00000000` |
| `skeleton` | `--mj-skeleton` | `#7878801F` | `#FFFFFF14` |
| `progress-track` | `--mj-progress-track` | `#7878801F` | `#FFFFFF1A` |
| `scroll-thumb` | `--mj-scroll-thumb` | `#00000033` | `#FFFFFF40` |
| `chart-1` … `chart-6` (phase E) | `--mj-chart-1` … `--mj-chart-6` (planned theme override, `web/mockups/planned/src/theme/theme.ts`) | 1 `#2A78D6`, 2 `#EB6834`, 3 `#1BAF7A`, 4 `#EDA100`, 5 `#E87BA4`, 6 `#6250D6` | 1 `#3987E5`, 2 `#D95926`, 3 `#199E70`, 4 `#C98500`, 5 `#D55181`, 6 `#9085E9` |
| `chart-other` (phase E) | `--mj-chart-other` (planned) | `#8E8E93` | `#8E8E93` |
| `chart-none` (phase E) | `--mj-chart-none` (planned) | `#AEAEB2` | `#636366` |
| `overlay` | `--mj-overlay` | `#00000026` | `#00000066` |
| `white` | `white` | `#ffffff` | `#ffffff` |
| `glass-edge` | `--mj-glass-edge` | `#FFFFFFA6` | `#FFFFFF1F` |
| `glass-shadow` | `--mj-glass-shadow` | `#1F26471F` | `#00000073` |
| `window-stroke` | none: mockup window chrome (brief §2) | `#00000026` | `#FFFFFF26` |
| `wall.1` … `wall.9` | `--mj-wall-1` … `--mj-wall-9` | `#E8EEF8`, `#EFEAF6`, `#F6ECF0`, `#E3EAF6`, `#ECE9F5`, `#F6EBE8`, `#E4EFF3`, `#EAE8F6`, `#F6F0E6` | `#15171E`, `#1A1720`, `#1D161C`, `#161A24`, `#1A1924`, `#1F181D`, `#151B20`, `#191722`, `#1C1719` |
| `dot.<color>` | `--mj-dot-<color>` | blue `#007AFF`, cyan `#32ADE6`, teal `#30B0C7`, green `#34C759`, yellow `#FFCC00`, orange `#FF9500`, red `#FF3B30`, grape `#AF52DE` | blue `#0A84FF`, cyan `#64D2FF`, teal `#40CBE0`, green `#30D158`, yellow `#FFD60A`, orange `#FF9F0A`, red `#FF453A`, grape `#BF5AF2` |

## 3. Deviations from brief.md

A deviation keeps its number, because documents cite it. The deviations of the Pencil frames are marked as history (ADR 0008).

1. None (resolved 2026-10-22: brief §14 now names `design.pen`, not `microjira.pen`).
2. (History, ADR 0008: a limit of the Pencil frames; the mockup frames render the product code.) The Pencil Lucide set has no `clock`. The frames use `clock-3`; code keeps `Clock` (§5).
3. (History, ADR 0008: a limit of the Pencil frames; the mockup frames render the product code.) Pencil has no dashed stroke. The ghost column and the drag placeholder have a solid 1 px border.
4. The Pencil variables that brief §3.2 maps to Mantine variables or to new `--mj-*` names (`primary-hover`, `input-bg`, `dropdown-bg`, `overlay`, …) are listed in section 2 with their target. `dropdown-border`, `switch-border` and `window-stroke` have no code target.
5. The Task modal (50–54, 56–58) is drawn at its maximum height of 804 px. The panes are clipped where the app would scroll them, so «Создана» in the right pane is below the fold. Frame 55 is 430 px high because the Archived Task content is short.
6. (History, ADR 0008: a limit of the Pencil frames; the mockup frames render the product code.) The Card 3-line clamp is drawn as truncated text with «…».
7. The QR block in 81 is a placeholder pattern, not a real encoding of the link.
8. (History, ADR 0008: a limit of the Pencil frames; the mockup frames render the product code.) `Loader` xs is drawn as a 270° arc.
9. The DatePicker in 52 shows weekend days in red, which is the stock Mantine style.
10. 80 desktop is 1036 px high (the brief says about 1120): the frame height equals the content height.
11. Window chrome (glass, 2026-10-22): every desktop frame has a 12 px outer radius and a 1 px `window-stroke` border, and the sidebar top row draws the macOS «traffic lights» with 84 px of left padding. All of it is mockup decoration: the app has no window chrome and no traffic lights (brief §2, Owner decision D3); the wordmark sits 16 px from the panel edge.
12. (History, ADR 0008: a limit of the Pencil frames; the mockup frames render the product code.) Wallpaper: the frames fill with a Pencil 3×3 mesh gradient (inner point at 42 % / 58 %). CSS has no mesh gradient; brief §2 sets the radial-gradient approximation, so the app's wallpaper differs slightly from the PNGs.
13. (History, ADR 0008: a limit of the Pencil frames; the mockup frames render the product code.) Blur: the PNGs show `background_blur` as Pencil renders it, and Pencil has no `saturate`. The app's `backdrop-filter: blur() saturate(180%)` looks only approximately the same; compare fills, edges, radii and shadows, not the exact blur.
14. The mobile Drawer in 94 is the desktop sidebar panel: 232 px wide, floating 8 px from the edges, radius 14. The v1 brief had a 280 px edge-to-edge Drawer; brief §3.3 and §6.2 now follow the frame; the Owner confirmed 232 on 2026-10-22.
15. The sidebar top row is 52 px high in the frames (v1: 48 px); brief §6.1 follows the frame; the Owner confirmed 52 on 2026-10-22.
16. (phase A) Frame 48 has no second tab: the «В архив» of the other tab is the recorded instance `task-archived` (seed, then the archive request), whose PATCH answers 409 `task_archived`; the Task reads as Archived only after that PATCH (the override `after`). The edit is « (v2)» appended to the Title, as in 54 (brief §13 gives no text; it does not show, because the Title returns to the server value). The Owner approved this on 2026-10-25 (task 045 part A).
17. A notification in a frame never closes by itself (`autoClose={false}` in the frame page), so the still frame shows it (48). The app closes it after Mantine's 4 s.
18. (phase B) The planned Tag data reaches only the frames whose registry entry lists phase `B` (20, 21, 22, 34, 39 and the Part B frames): the fixture API adds `tagIds`, `importance` and `effectiveImportance` (api-planned.md B/5, B/6) to the recorded Board and Task answers and answers `listTags` from `web/mockups/planned/data/tags.ts`. Every other frame keeps its v1 look: no Tag row, no Importance icon, no Tag filter (brief §14 rule 5). The Tag ids follow the name order (1 «выходной» … 8 «тяжёлое»); seed.md gives no ids, and they never show. The Owner approved this on 2026-10-25 (task 046 part A).
19. (phase B) The clearable Tag filter `Select` shows its clear button next to the stock chevron while a Tag is chosen (34): stock Mantine 9.7.2.
20. (phase B) Frames 82 and 83 are full-page captures, as 80: the `play` click scrolls the page to the row, and the transparent desktop header (task 066) would cover «Настройки». The dialogs are the same.
21. (phase B) The «Теги» `TagsInput` (45, 50) keeps its empty text field on a second line under the pills: stock Mantine 9.7.2 gives the field a 100 px minimum width, and the 184 px control column leaves less beside a pill. On mobile the Tag details in 80 are cut with an ellipsis by the 160 px name column of 10.5. The Owner kept both on 2026-10-25 (task 046 part B).
22. (phase C1) The Day rule editor 9.18 is a second `Modal` one layer up (`zIndex` modal + 1), centered, with the only overlay; 9.17 keeps its place under it without its own overlay, Esc and focus trap. The stock `Modal.Stack` of Mantine 9.7.2 hides the lower Modal, so frame 18 could not show 9.17 under 9.18 (brief §13). The Owner approved this on 2026-10-26 (task 047 part A).
23. (phase C1) The planned Day plan data reaches only the frames whose registry entry lists phase `C1`: the fixture API answers `getDayPlan`, `listPoolTasks`, `listDayRules` (and `listTags`) from `web/mockups/planned/data/plan.ts` and adds `dayCapacityMinutes` to `getSettings` (api-planned.md C1/9, C1/12, C1/19). The Day rule ids follow creation order (seed.md gives none); the Slack values are the seed.md "Slack (phase C1)" values, not computed. The sidebar item «План» shows on every frame with the sidebar (brief §13). The shown date of the Plan page lives in the page state, not in the URL: P-19 gives only `/plan`. The Owner approved this on 2026-10-26 (task 047 part A).
24. (phase T) The planned Telegram settings reach only the frames whose settings answer carries them: 80, 82, 83 and 84 answer `getSettings` from the registry with `telegramCaptureProjectId`, `telegramCaptureColumnId`, `reminderButtonsBefore` and `reminderButtonsDue` (api-planned.md T/2); the «Дом» Board of the «Колонка» Select is the `seed` recording, because the `settings-linked` Instance records no Board (same Columns and ids). Sheet 81 renders the same section override and keeps its v1 look: the additions show only in the `linked` state (12.1 #20). The Reminder button names have their own keys `settings.telegram.button.<ReminderButton>`; a project picked in «Задачи из Telegram» takes its Pool column, else its first Column (P-26.1). A disabled arrow ActionIcon keeps the stock Mantine 9.7.2 disabled background. The Owner approved this on 2026-10-26 (task 048 part A).
25. (phase P) The planned Recurrence reaches only the frames whose registry entry lists phase `P` (21, 39, 47, 50): the fixture API adds `hasRecurrence` to the Cards of a recorded Board and `recurrence` to a recorded Task (api-planned.md P/2, P/3) from `web/mockups/planned/data/recurrence.ts`; only «Оплатить коммунальные услуги» has one («Каждый месяц», seed.md). Frames 20, 45 and 46 keep their approved look without the Recurrence. Frame 47 needed the `seed` recordings of that Task (`getTask`, its Time entries and Attachments), added to `requests.json` and written by `go tool task mockups:fixtures`. The N field of 8.7 has «Число дней» as its aria-label, not as a visible label. The Owner approved this on 2026-10-26 (task 048 part B).
26. (phase C2) The planned Plan draft reaches only the frames whose registry entry lists phase `C2` (14, 16): the fixture API answers the POST `buildPlanDraft` (api-planned.md C2/2, C2/3) from `web/mockups/planned/data/plan.ts`, and the Plan page puts the answer into the Day plan of its date (`draft`, C2/4) without a new request. seed.md derives the drafts of D+0 and D+1 only, so «Предложить план» on another date shows no draft; every draft Task is placed. The Slack values and reason chips are the seed.md "Plan draft (phase C2)" values, not computed. The reason chip «Просрочена» and «Не успеть к сроку» keep the `--mantine-color-blue-light` fill; only the text is `--mj-overdue` (brief 10.7 names only the text color). The Owner approved this on 2026-10-26 (task 049 part A).
27. (phase E) The planned Statistics reach only the frames whose registry entry lists phase `E` (28, 72, 73): the fixture API answers `getStatistics` (api-planned.md E/9, E/10) from `web/mockups/planned/data/stats.ts`, with the seed.md "Statistics" values, and an Instance without Projects (73, fresh) with zeros; `listTags` names the Tag series; `finalKind` (E/2) joins the Columns of a recorded Board. Frame 72 is a full-page capture, as 80: the four blocks are taller than 900 px, and AC-3 of task 049 shows all four. Values the brief lacks: the lowest y tick of «Время по тегам» reads «0 мин» (P-9); the y ticks are four steps of whole hours (0–16 ч), of whole Tasks (0–4) and 0, 50, 100 % (more steps of 50 above 100 %); on mobile only the x ticks that fit show («24 авг.», «7 сент.», «21 сент.», «12 окт.»); the «Точность оценок» tooltip lists the month, «88 %» and «2 задачи». The sidebar item «Статистика» shows on every frame with the sidebar (brief §13). `@mantine/charts` 9.7.2 and `recharts` 3.10.1 are the A-2 pins the Owner chose for this task; only the lazy `/stats` route imports them. The Owner approved this on 2026-10-26 (task 049 part B).
28. (phase D) Phase D has no seed data (P-22, P-29: the seed writes no Cycle data). Every frame reads the Cycle off and empty: the fixture API answers `getCycle` (api-planned.md D/2, D/4) with the seed state recorded on the `settings-linked` Instance (`usualPeriodDays` 5, the F-2 default; before task 077, `web/mockups/planned/data/cycle.ts`). Frame 85 answers it with the frame 85 data of brief 10.5 through its override. The frame 85 data gives no prediction band; two recorded cycles of 28 days give ±1 day (P-29), which shows on no frame. A frame whose registry entry lists phase `D` (19) gets on `/plan` the design-only data of brief 10.7: «нет сил» on 14–17 Oct with `predictedTagIds` (D/7), the design-only Plan dates and Tag, the warnings «План позже срока» and «Несовместимо с тегом дня» of those rows, and `listPlanConflicts` (D/10, D/11) with the two Conflicts. A frame with phase `C1` but not `D` gets no Conflicts. Since task 077 the seed Cycle comes from the recorded `getCycle` of the `settings-linked` Instance (80, 82, 83) and the empty Conflicts from the recorded `listPlanConflicts` of the `seed` Instance (14–19); the data of 19 and 85 is the frames design data of `web/mockups/src/frames/designData.ts`, served through the overrides of those two frames (task 077).
29. (phase D) `PlanConflict` (api-planned.md D/11) has no warnings, but a Conflict row shows the warning line (10.7). The row reads the warnings of its Task from `getDayPlan` of its Plan date: one request per Plan date. The Owner kept this on 2026-10-26 (task 050); the web task of phase D follows it, or proposes `warnings` on `PlanConflict` to the contract. The product row `web/src/features/plan/ConflictRow.tsx` reads them this way (task 077).
30. (phase D) The Cycle date rows show July as «22–25 июля», not «22–25 июл.» of brief 10.5: the product writes the P-7 month form through dayjs `ru`, and `web/src/lib/dates.test.tsx` pins «15 июля». The brief now reads «июля». The Owner approved this on 2026-10-26 (task 050).
31. (phase D) The two 200 px `TagsInput`s of the Cycle mapping set the field `min-width` to 40 px. The stock 100 px pushed the input to a second line next to the pill «нет сил» (frame 85). The Owner approved this on 2026-10-26 (task 050).
32. (phase D) A Cycle date row is deleted by its trash at once, with no confirm: brief 10.5 gives it no question, and no string for one is approved. Its pencil and trash show on hover and focus-within, as the Time entry rows, so frame 85 (a desktop frame without a pointer) shows only the dates. The Owner approved this on 2026-10-26 (task 050).
33. (phase M) The Agent token ids are 1 «Claude Code», 2 «Codex» and 3 «Cursor» in creation order: seed.md gives no ids, and api-planned.md M/4 requires them. They never show. The list and create/revoke state use `web/mockups/planned/data/agentTokens.ts` and local state because the phase M server operations do not exist yet; no fixture recording changes. Frame 87 uses the fixed token value of brief 9.23. The Owner approved this on 2026-11-15 (task 080).

## 4. Copy from brief §12.2

The frames use only strings from `product.md` and from brief §12.2. They also use the reused existing strings that §12.2 lists under "Existing strings reused". Brief §12.2 is the single source for this copy. It is not duplicated here, so the two lists cannot drift apart.
