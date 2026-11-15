# Demo dataset (`microjira seed`)

One fixed Russian dataset. Used by the `seed` command, by e2e and screenshot tests, and by the Pencil mockups. Rules: `docs/spec/product.md` P-22.

Items marked (phase A), (phase B), (phase C1), (phase T), (phase P), (phase C2), (phase E), (phase D) or (phase M) are data for planned features: A auto-archive, B Tags and Importance, C1 Day plan, T Telegram quick capture, P Recurrence, C2 Plan draft, E Statistics and Final column kind, D Cycle, M Agent access. Phase R adds no data. The v1 `seed` command writes none of them.

## Time base

- `now` = the moment the command runs. `D+n` = the local date n days after today in the Owner time zone; `D-n` = n days before.
- If the Owner time zone is not set, the command sets `Europe/Moscow`.
- Mockups use the fixed reference `now` = Wednesday 2026-10-14 11:00 Europe/Moscow. So `D-1` = «Вчера» (13 окт.), `D+1` = «Завтра» (15 окт.), `D+5` = «19 окт.».
- `completedAt` / `archivedAt` values are `now` minus the stated number of hours.
- Every Task, Project and Column has `createdAt` = `now` − 240 h (mockups: «Создана 4 окт.»); `updatedAt` = `createdAt` unless a later timestamp above applies.

## Settings written by the command

- Time zone: kept if already set, else `Europe/Moscow`.
- «Уведомления» on; «Время дайджеста» 09:00; «Напоминать до срока» 1 ч; «Тихие часы» on, 23:00–08:00.
- Public URL and Telegram link: unchanged.
- «Время на задачи в день» (Day capacity) 4 ч (phase C1).
- «Архивировать выполненные задачи» «Через 7 дней» (phase A).
- Not written, so the defaults apply: «Задачи из Telegram» resolves to «Дом» · «Сделать», the first Project's Pool column (phase T); «Кнопки в напоминаниях» (phase T); «Учитывать цикл» off and no Cycle data (phase D). Cycle frames are design-only.

## Images

The command generates the Attachment images in code: PNG, 1200×800, a vertical two-color gradient plus three filled circles, no text. Colors are given per file as `top → bottom`.

## Projects

Sidebar order: «Дом», «Работа», «Ремонт».

Tags, Importance, Plan dates, the Recurrence rule and Column flags of these records: see "Planning data".

### 1. «Дом» — color `teal`

Columns: «Сделать», «В работе», «Готово» (Final).

| # | Column | Title | Deadline | Estimate | Time entries (date, minutes, note) | Extra |
|---|---|---|---|---|---|---|
| 1 | Сделать | Оплатить коммунальные услуги | D-1, no time | — | — | — |
| 2 | Сделать | Купить продукты на неделю | D+1, no time | — | — | Description A |
| 3 | Сделать | Записаться к стоматологу | — | — | — | — |
| 4 | Сделать | Разобрать балкон | D+5, no time | 240 | — | — |
| 5 | В работе | Починить кран на кухне | D+0, 18:00 | 60 | D+0, 30, «Купил картридж» | Description B; Attachment «кран.png» (`#4dabf7 → #1864ab`) |
| 6 | Готово | Заменить лампочку в коридоре | D-2, no time | 15 | D-2, 10, — | completedAt now−48 h |
| 7 | Готово | Вызвать мастера по стиральной машине | D-4, 12:00 | — | — | completedAt now−96 h; archivedAt now−24 h |

### 2. «Работа» — color `blue`

Columns: «Бэклог», «Сделать», «В работе», «На проверке», «Готово» (Final), «Отменено» (Final).

| # | Column | Title | Deadline | Estimate | Time entries | Extra |
|---|---|---|---|---|---|---|
| 1 | Бэклог | Разобрать входящую почту за сентябрь и ответить на письма от бухгалтерии, юристов и отдела закупок | — | — | — | long Title (clamp test) |
| 2 | Бэклог | Настроить резервное копирование ноутбука | D+7, no time | 120 | — | — |
| 3 | Сделать | Созвон с подрядчиком | D+0, no time | 30 | — | — |
| 4 | Сделать | Написать ТЗ на лендинг | D+1, 10:00 | 180 | D-1, 45, «Структура» | Description C; Attachments «макет-лендинга.png» (`#da77f2 → #862e9c`), «схема.png» (`#69db7c → #2b8a3e`) |
| 5 | В работе | Подготовить отчёт за квартал | D+3, 12:00 | 360 | D-1, 120, «Собрал данные»; D+0, 90, «Черновик» | — |
| 6 | На проверке | Обновить презентацию для клиента | D-1, 15:00 | 120 | D-2, 120, —; D-1, 60, «Правки» | overrun +1 ч |
| 7 | Готово | Согласовать отпуск | D-3, no time | — | — | completedAt now−72 h |
| 8 | Отменено | Перейти на новую CRM | — | — | — | completedAt now−120 h |

### 3. «Ремонт» — color `orange`

Columns: «Идеи», «Закупка», «Работы», «Готово» (Final).

| # | Column | Title | Deadline | Estimate | Time entries | Extra |
|---|---|---|---|---|---|---|
| 1 | Идеи | Выбрать плитку для ванной | D+2, no time | — | — | Attachments «плитка-1.png» (`#ffd43b → #e67700`), «плитка-2.png» (`#ced4da → #495057`), «плитка-3.png» (`#ffa8a8 → #c92a2a`) |
| 2 | Закупка | Купить краску | D-3, no time | — | — | Muted |
| 3 | Закупка | Заказать доставку мебели | — | — | — | — |
| 4 | Работы | Покрасить стены в спальне | D+4, no time | 480 | D-3, 120, «Подготовка»; D-2, 180, «Первый слой» | — |
| 5 | Готово | Демонтаж старой плитки | D-6, no time | 300 | D-6, 330, — | completedAt now−144 h |

## Descriptions

Description A («Купить продукты на неделю»):

```markdown
- [x] Молоко
- [x] Хлеб
- [ ] Яйца
- [ ] Овощи
- [ ] Кофе
```

Description B («Починить кран на кухне»):

```markdown
Капает кран на кухне, нужен новый картридж 35 мм.

- [x] Купить картридж
- [ ] Перекрыть воду
- [ ] Заменить картридж

![кран.png](/api/v1/attachments/{кран.png})
```

Description C («Написать ТЗ на лендинг»):

```markdown
## Цель

Лендинг для весенней акции. Срок запуска — до конца месяца.

## Блоки

| Блок | Содержание | Готово |
|---|---|---|
| Первый экран | Заголовок и кнопка | да |
| Преимущества | 3 карточки | нет |
| Форма | Имя и телефон | нет |

Референс: [пример](https://example.com)

![макет-лендинга.png](/api/v1/attachments/{макет-лендинга.png})
```

`{name}` is replaced with the id of the Attachment created for that file.

## Planning data

New values on the records above. No new Project, Column, Task, Time entry or Attachment. New records: 8 Tags and 3 Day rules.

### Columns

- Pool columns (phase C1): «Сделать» of «Дом», «Бэклог» of «Работа». «Ремонт» has none.
- Final column kind (phase E): «Отменено» of «Работа» is cancellation; the three «Готово» columns are completion.

### Tags (phase B)

In name order. «—» = not set.

| Tag | Default Importance | Incompatible Tags |
|---|---|---|
| выходной | — | — |
| дача | — | — |
| дом | — | — |
| здоровье | high | — |
| нет сил | — | спорт, тяжёлое |
| работа | — | — |
| спорт | — | — |
| тяжёлое | — | — |

«нет сил» and «спорт» are on no Task and in no Day rule; the Tag edit dialog of «нет сил» shows its incompatible Tags.

### Day rules (phase C1)

In creation order. Day capacity setting: 240 min (4 ч, under "Settings written by the command").

| # | Tag | Weekdays | Date range | Own Day capacity |
|---|---|---|---|---|
| 1 | работа | Пн, Вт, Ср, Чт, Пт | — | — |
| 2 | выходной | Сб, Вс | — | 120 (2 ч) |
| 3 | дача | — | D+2 – D+4 | — |

Weekdays are real weekdays, while the date range moves with `now`. Mockups: D+2 – D+4 = Fri 16 – Sun 18 Oct.

### Tasks (phases B, C1, P)

Tags in name order. Importance «—» = not set on the Task («По тегам»). A Task not in this table has no Tags, no Importance, no Plan date and no Recurrence.

| Project | Title | Tags | Importance | Plan date | Recurrence |
|---|---|---|---|---|---|
| Дом | Оплатить коммунальные услуги | дом | — | — | «Каждый месяц» |
| Дом | Купить продукты на неделю | дом | — | — | — |
| Дом | Записаться к стоматологу | здоровье | — | D-1 | — |
| Дом | Разобрать балкон | выходной, дом, тяжёлое | — | — | — |
| Дом | Починить кран на кухне | дом | — | D+0 | — |
| Дом | Заменить лампочку в коридоре | дом | low | D+0 | — |
| Работа | Разобрать входящую почту за сентябрь и ответить на письма от бухгалтерии, юристов и отдела закупок | работа | — | — | — |
| Работа | Созвон с подрядчиком | работа | — | — | — |
| Работа | Написать ТЗ на лендинг | работа | — | — | — |
| Работа | Подготовить отчёт за квартал | работа | high | D+0 | — |
| Работа | Обновить презентацию для клиента | работа | high | — | — |
| Работа | Перейти на новую CRM | работа | — | — | — |
| Ремонт | Выбрать плитку для ванной | — | — | D+0 | — |
| Ремонт | Покрасить стены в спальне | дача, тяжёлое | — | D+2 | — |
| Ремонт | Демонтаж старой плитки | тяжёлое | — | — | — |

- Plan dates are local dates (`D±n`). The command writes the past Plan date D-1 directly; the UI sets only today or later.
- No seed Task is Completed today, so the Completed Task in today's Day plan is «Заменить лампочку в коридоре» (completedAt now−48 h, two days before its Plan date).
- The Archived «Вызвать мастера по стиральной машине» has no Tags and no Plan date.

### Agent tokens (phase M)

Two Agent tokens, so that the Settings section «Агенты» shows both row kinds (P-30). Each value is 32 fresh random bytes; the command never prints it, so no one can use these tokens. A demo Instance then shows the list without a working secret.

| Name | createdAt | lastUsedAt | Shown at the reference `now` |
|---|---|---|---|
| Claude Code | `now` − 240 h | `now` − 18 min | «Создан 4 окт.», «Использован сегодня, 10:42» |
| Codex | `now` − 48 h | `null` | «Создан 12 окт.», «Не использовался» |

Creation order (the list order): «Claude Code», «Codex».

## Expected derived values (tests and mockups rely on them)

At the reference `now`:

- Agenda «Просрочено» (oldest moment first; a date-only Deadline's moment is the end of its day): «Купить краску» (D-3, Ремонт), «Обновить презентацию для клиента» (D-1 15:00, Работа), «Оплатить коммунальные услуги» (D-1, Дом). Total Overdue badge: 3; per Project: Дом 1, Работа 1, Ремонт 1.
- Agenda «Сегодня»: «Починить кран на кухне» (18:00), «Созвон с подрядчиком» (no time).
- Agenda «Скоро»: D+1 «Написать ТЗ на лендинг» (10:00), «Купить продукты на неделю»; D+2 «Выбрать плитку для ванной»; D+3 «Подготовить отчёт за квартал» (12:00); D+4 «Покрасить стены в спальне»; D+5 «Разобрать балкон»; D+7 «Настроить резервное копирование ноутбука».
- Cards: «Купить продукты на неделю» shows checklist 2/5; «Починить кран на кухне» shows 1/3, «30 мин / 1 ч», 1 Attachment; «Обновить презентацию для клиента» shows «3 ч / 2 ч» in red.
- Archive of «Дом»: «Вызвать мастера по стиральной машине».

Planned features, also at the reference `now`. Weekday Day rules and ISO weeks depend on the weekday of `now`, so the date Tags, Day capacity, Slack and Statistics values hold only there.

- Day capacity and date Tags (phase C1): D+0, D+1 and D+5 to D+7: 4 ч, «работа». D+2 (Fri 16 Oct): 4 ч, «дача», «работа». D+3 and D+4 (Sat, Sun): 2 ч («выходной» rule), «выходной», «дача». Date Tags are listed in name order.
- Today's Day plan (phase C1), D+0:
  - Header: date Tag «работа»; capacity «3 ч 30 мин из 4 ч» = 2 ч 30 мин («Подготовить отчёт за квартал»: 6 ч − 3 ч 30 мин) + 30 мин («Починить кран на кухне»: 1 ч − 30 мин) + 30 мин («Выбрать плитку для ванной»: no Estimate, marked «без оценки»). The Completed «Заменить лампочку в коридоре» adds nothing.
  - «Не сделано раньше (1)»: «Записаться к стоматологу» (Plan date D-1; high Importance from «здоровье»; no Deadline, so no Slack).
  - «План (4)», in this order: «Подготовить отчёт за квартал» (high; «Запас 3 д»), «Починить кран на кухне» («Запас 0 д»), «Выбрать плитку для ванной» («Запас 3 д»), «Заменить лампочку в коридоре» (Completed, dimmed; low; no Slack).
  - No warning line: every planned Task that is not Completed suits D+0 by its Tags and is planned on or before its Deadline date. The Completed «Заменить лампочку в коридоре» (Plan date D+0, after its Deadline D-2) shows none, because a Completed Task shows no warning (P-24).
- Slack (phase C1), with the Day capacity above:
  - «Подготовить отчёт за квартал»: 4 dates (D+0 to D+3); 2 ч 30 мин fits into D+0; 3 left: «Запас 3 д».
  - «Починить кран на кухне»: 1 date (D+0, timed Deadline); 30 мин fits into it; 0 left. 0 is not below 0, so «Запас 0 д».
  - «Выбрать плитку для ванной»: 3 dates (D+0 to D+2); no Estimate, so nothing to place; 3 left: «Запас 3 д».
  - «Покрасить стены в спальне»: 5 dates (D+0 to D+4); 3 ч fits into D+0; 4 left: «Запас 4 д».
  - No seed Task on a Day plan shows «Не успеть к сроку».
- Other Day plans (phase C1): D-1 («Вчера»): «Записаться к стоматологу». D+1 («Завтра»): empty. D+2: «Покрасить стены в спальне» («Запас 4 д»), capacity «3 ч из 4 ч». D+3 and later: empty.
- Pool columns (phase C1): «Сделать» of «Дом» and «Бэклог» of «Работа» show the `inbox` icon; their counts stay 4 and 2. «Добавить из пула» lists 5 Tasks, in sidebar order and then Position: «Оплатить коммунальные услуги», «Купить продукты на неделю», «Разобрать балкон» (3 of «Сделать»; «Записаться к стоматологу» has a Plan date); «Разобрать входящую почту за сентябрь…», «Настроить резервное копирование ноутбука» (2 of «Бэклог»).
- Digest and `/today` (phases C1, T): «План на сегодня»: «Подготовить отчёт за квартал», «Починить кран на кухне», «Выбрать плитку для ванной» (the Completed «Заменить лампочку в коридоре» is left out). `/today` «Сегодня срок»: «Починить кран на кухне», «Созвон с подрядчиком».
- Plan draft (phase C2), rules of product.md P-25:
  - «Предложить план» on D+1 («Завтра»; empty Day plan, 4 ч): «Разобрать балкон» is left out (its binding Tag «выходной» is not on D+1). All five candidates fit, 4 ч in total. Tasks in order, with their reason chip: «Записаться к стоматологу» «Не сделано 13 окт.»; «Оплатить коммунальные услуги» «Просрочена» (Overdue: the label stands in place of the Slack, P-24; no Estimate, so nothing to place and Slack 0 for the order); «Купить продукты на неделю» «Запас 2 д»; «Настроить резервное копирование ноутбука» «Запас 7 д»; «Разобрать входящую почту за сентябрь…» «Тег дня: работа».
  - «Предложить план» on today: the Day plan already uses 3 ч 30 мин, so only «Записаться к стоматологу» (30 мин, «Не сделано 13 окт.») is placed.
- Column ⋯ menus (phases C1, E): «Пул для плана» is checked on the two Pool columns and disabled on every Final column; «Финальная колонка» is disabled on the two Pool columns. «Отменено» has «Отменено» selected; the three «Готово» columns have «Выполнено» selected.
- Card Tag chips (phase B), in name order, at most 3, so no Card shows «+N»:
  - «Дом»: «Оплатить коммунальные услуги» «дом»; «Купить продукты на неделю» «дом»; «Записаться к стоматологу» «здоровье»; «Разобрать балкон» «выходной», «дом», «тяжёлое»; «Починить кран на кухне» «дом»; «Заменить лампочку в коридоре» «дом».
  - «Работа»: «работа» on «Разобрать входящую почту…», «Созвон с подрядчиком», «Написать ТЗ на лендинг», «Подготовить отчёт за квартал», «Обновить презентацию для клиента», «Перейти на новую CRM».
  - «Ремонт»: «Покрасить стены в спальне» «дача», «тяжёлое»; «Демонтаж старой плитки» «тяжёлое».
  - No chips: «Настроить резервное копирование ноутбука», «Согласовать отпуск», «Выбрать плитку для ванной», «Купить краску», «Заказать доставку мебели», and the Archived «Вызвать мастера по стиральной машине».
- Importance (phase B): the high icon shows on «Записаться к стоматологу» (from «здоровье»), «Подготовить отчёт за квартал» and «Обновить презентацию для клиента» (Task value). Task modal «Важность»: «Высокая» on the two Tasks with the Task value high, «Низкая» on «Заменить лампочку в коридоре», «По тегам» on every other Task.
- Tag use (phase B), Tasks / Day rules: «выходной» 1 / 1, «дача» 1 / 1, «дом» 5 / 0, «здоровье» 1 / 0, «нет сил» 0 / 0, «работа» 6 / 1, «спорт» 0 / 0, «тяжёлое» 3 / 0. No Archived Task has a Tag, so the counts are the same with or without them. Frame 83 (delete «работа»): «Тег используется в 6 задачах и 1 правиле дня. Удалить?».
- Tag filter (phase B): Board «Дом» with `?tag=<дом>`: «Сделать» «3 из 4» («Записаться к стоматологу» hidden), «В работе» «1 из 1», «Готово» «1 из 1».
- Recurrence (phase P): the Card «Оплатить коммунальные услуги» shows `repeat`; its Task modal «Повтор» reads «Каждый месяц». Completing it creates one copy: Deadline 2026-11-13, no time (D-1 plus one month); Tags «дом»; no Estimate, no Plan date; at the end of «Сделать» of «Дом».
- Auto-archive (phase A): no seed Task qualifies. The oldest unchanged Completed Task, «Демонтаж старой плитки», changed 144 h (6 days) ago, so the Archive of «Дом» stays as above.
- Statistics (phase E): every seed Time entry and completion falls in W41 (5–11 Oct) or W42 (12–18 Oct).
  - «Время по тегам»: W41 «тяжёлое» 7 ч 30 мин, «дача» 2 ч; W42 «работа» 7 ч 15 мин, «дача» 3 ч, «тяжёлое» 3 ч, «дом» 40 мин. «Покрасить стены в спальне» counts in full for «дача» and for «тяжёлое». «Без тегов»: 0 in both weeks.
  - «По проектам»: W41 «Ремонт» 7 ч 30 мин; W42 «Работа» 7 ч 15 мин, «Ремонт» 3 ч, «Дом» 40 мин (the W42 values together = the Timesheet total of W42, «10 ч 55 мин», brief 10.4).
  - «Выполнено за неделю»: W41 3 («Демонтаж старой плитки», «Вызвать мастера по стиральной машине», «Согласовать отпуск»); W42 1 («Заменить лампочку в коридоре»). «Перейти на новую CRM» (W41) is in a cancellation column and does not count.
  - «Точность оценок»: October, 2 Tasks («Заменить лампочку в коридоре» 10 мин / 15 мин, «Демонтаж старой плитки» 5 ч 30 мин / 5 ч); median of 0.67 and 1.10 = 0.88.
  - «Выполнено после срока»: 0 of 3 in W41, 0 of 1 in W42. Every Completed seed Task with a Deadline was Completed before it.
