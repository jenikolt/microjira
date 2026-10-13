# Demo dataset (`microjira seed`)

One fixed Russian dataset. Used by the `seed` command, by e2e and screenshot tests, and by the Pencil mockups. Rules: `docs/spec/product.md` P-22.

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

## Images

The command generates the Attachment images in code: PNG, 1200×800, a vertical two-color gradient plus three filled circles, no text. Colors are given per file as `top → bottom`.

## Projects

Sidebar order: «Дом», «Работа», «Ремонт».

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

## Expected derived values (tests and mockups rely on them)

At the reference `now`:

- Agenda «Просрочено» (oldest moment first; a date-only Deadline's moment is the end of its day): «Купить краску» (D-3, Ремонт), «Обновить презентацию для клиента» (D-1 15:00, Работа), «Оплатить коммунальные услуги» (D-1, Дом). Total Overdue badge: 3; per Project: Дом 1, Работа 1, Ремонт 1.
- Agenda «Сегодня»: «Починить кран на кухне» (18:00), «Созвон с подрядчиком» (no time).
- Agenda «Скоро»: D+1 «Написать ТЗ на лендинг» (10:00), «Купить продукты на неделю»; D+2 «Выбрать плитку для ванной»; D+3 «Подготовить отчёт за квартал» (12:00); D+4 «Покрасить стены в спальне»; D+5 «Разобрать балкон»; D+7 «Настроить резервное копирование ноутбука».
- Cards: «Купить продукты на неделю» shows checklist 2/5; «Починить кран на кухне» shows 1/3, «30 мин / 1 ч», 1 Attachment; «Обновить презентацию для клиента» shows «3 ч / 2 ч» in red.
- Archive of «Дом»: «Вызвать мастера по стиральной машине».
