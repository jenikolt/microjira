package seed

import "image/color"

// This file transcribes docs/spec/seed.md (P-22) as Go values: the three
// Projects with their Columns and Tasks, the three Descriptions and the six
// generated images. `0` in an Estimate or in one of the two hour offsets means
// "not set"; a nil DeadlineDays means the Deadline cell is "—".

// recurrenceMonthly is the Recurrence «Каждый месяц» of seed.md "Tasks
// (phases B, C1, P)" (data-model.md 00013 `task_recurrences.kind`).
const recurrenceMonthly = "monthly"

// descriptionA is Description A of seed.md («Купить продукты на неделю»).
const descriptionA = `- [x] Молоко
- [x] Хлеб
- [ ] Яйца
- [ ] Овощи
- [ ] Кофе`

// descriptionB is Description B of seed.md («Починить кран на кухне»). Its
// `{кран.png}` is replaced with the Attachment id when Run writes it.
const descriptionB = `Капает кран на кухне, нужен новый картридж 35 мм.

- [x] Купить картридж
- [ ] Перекрыть воду
- [ ] Заменить картридж

![кран.png](/api/v1/attachments/{кран.png})`

// descriptionC is Description C of seed.md («Написать ТЗ на лендинг»).
const descriptionC = `## Цель

Лендинг для весенней акции. Срок запуска — до конца месяца.

## Блоки

| Блок | Содержание | Готово |
|---|---|---|
| Первый экран | Заголовок и кнопка | да |
| Преимущества | 3 карточки | нет |
| Форма | Имя и телефон | нет |

Референс: [пример](https://example.com)

![макет-лендинга.png](/api/v1/attachments/{макет-лендинга.png})`

// dataset is the one fixed dataset of seed.md in Sidebar order.
var dataset = []projectSpec{
	{
		Name:  "Дом",
		Color: "teal",
		Columns: []columnSpec{
			{Name: "Сделать", Pool: true},
			{Name: "В работе"},
			{Name: "Готово", Final: true},
		},
		Tasks: []taskSpec{
			{
				Column:       "Сделать",
				Title:        "Оплатить коммунальные услуги",
				Tags:         []string{"дом"},
				DeadlineDays: days(-1),
				Recurrence:   recurrenceMonthly,
			},
			{
				Column:       "Сделать",
				Title:        "Купить продукты на неделю",
				Tags:         []string{"дом"},
				DeadlineDays: days(1),
				Description:  descriptionA,
			},
			{
				Column:   "Сделать",
				Title:    "Записаться к стоматологу",
				Tags:     []string{"здоровье"},
				PlanDays: days(-1),
			},
			{
				Column:       "Сделать",
				Title:        "Разобрать балкон",
				Tags:         []string{"выходной", "дом", "тяжёлое"},
				DeadlineDays: days(5),
				Estimate:     240,
			},
			{
				Column:       "В работе",
				Title:        "Починить кран на кухне",
				Tags:         []string{"дом"},
				PlanDays:     days(0),
				DeadlineDays: days(0),
				DeadlineTime: "18:00",
				Estimate:     60,
				Entries:      []entrySpec{{Days: 0, Minutes: 30, Note: "Купил картридж"}},
				Description:  descriptionB,
				Images: []imageSpec{
					{Name: "кран.png", Top: rgb(0x4dabf7), Bottom: rgb(0x1864ab)},
				},
			},
			{
				Column:            "Готово",
				Title:             "Заменить лампочку в коридоре",
				Tags:              []string{"дом"},
				PlanDays:          days(0),
				Importance:        "low",
				DeadlineDays:      days(-2),
				Estimate:          15,
				Entries:           []entrySpec{{Days: -2, Minutes: 10}},
				CompletedHoursAgo: 48,
			},
			{
				Column:            "Готово",
				Title:             "Вызвать мастера по стиральной машине",
				DeadlineDays:      days(-4),
				DeadlineTime:      "12:00",
				CompletedHoursAgo: 96,
				ArchivedHoursAgo:  24,
			},
		},
	},
	{
		Name:  "Работа",
		Color: "blue",
		Columns: []columnSpec{
			{Name: "Бэклог", Pool: true},
			{Name: "Сделать"},
			{Name: "В работе"},
			{Name: "На проверке"},
			{Name: "Готово", Final: true},
			{Name: "Отменено", Final: true, Cancellation: true},
		},
		Tasks: []taskSpec{
			{
				Column: "Бэклог",
				Title:  "Разобрать входящую почту за сентябрь и ответить на письма от бухгалтерии, юристов и отдела закупок",
				Tags:   []string{"работа"},
			},
			{
				Column:       "Бэклог",
				Title:        "Настроить резервное копирование ноутбука",
				DeadlineDays: days(7),
				Estimate:     120,
			},
			{
				Column:       "Сделать",
				Title:        "Созвон с подрядчиком",
				Tags:         []string{"работа"},
				DeadlineDays: days(0),
				Estimate:     30,
			},
			{
				Column:       "Сделать",
				Title:        "Написать ТЗ на лендинг",
				Tags:         []string{"работа"},
				DeadlineDays: days(1),
				DeadlineTime: "10:00",
				Estimate:     180,
				Entries:      []entrySpec{{Days: -1, Minutes: 45, Note: "Структура"}},
				Description:  descriptionC,
				Images: []imageSpec{
					{Name: "макет-лендинга.png", Top: rgb(0xda77f2), Bottom: rgb(0x862e9c)},
					{Name: "схема.png", Top: rgb(0x69db7c), Bottom: rgb(0x2b8a3e)},
				},
			},
			{
				Column:       "В работе",
				Title:        "Подготовить отчёт за квартал",
				Tags:         []string{"работа"},
				PlanDays:     days(0),
				Importance:   "high",
				DeadlineDays: days(3),
				DeadlineTime: "12:00",
				Estimate:     360,
				Entries: []entrySpec{
					{Days: -1, Minutes: 120, Note: "Собрал данные"},
					{Days: 0, Minutes: 90, Note: "Черновик"},
				},
			},
			{
				Column:       "На проверке",
				Title:        "Обновить презентацию для клиента",
				Tags:         []string{"работа"},
				Importance:   "high",
				DeadlineDays: days(-1),
				DeadlineTime: "15:00",
				Estimate:     120,
				Entries: []entrySpec{
					{Days: -2, Minutes: 120},
					{Days: -1, Minutes: 60, Note: "Правки"},
				},
			},
			{
				Column:            "Готово",
				Title:             "Согласовать отпуск",
				DeadlineDays:      days(-3),
				CompletedHoursAgo: 72,
			},
			{
				Column:            "Отменено",
				Title:             "Перейти на новую CRM",
				Tags:              []string{"работа"},
				CompletedHoursAgo: 120,
			},
		},
	},
	{
		Name:  "Ремонт",
		Color: "orange",
		Columns: []columnSpec{
			{Name: "Идеи"},
			{Name: "Закупка"},
			{Name: "Работы"},
			{Name: "Готово", Final: true},
		},
		Tasks: []taskSpec{
			{
				Column:       "Идеи",
				Title:        "Выбрать плитку для ванной",
				DeadlineDays: days(2),
				PlanDays:     days(0),
				Images: []imageSpec{
					{Name: "плитка-1.png", Top: rgb(0xffd43b), Bottom: rgb(0xe67700)},
					{Name: "плитка-2.png", Top: rgb(0xced4da), Bottom: rgb(0x495057)},
					{Name: "плитка-3.png", Top: rgb(0xffa8a8), Bottom: rgb(0xc92a2a)},
				},
			},
			{
				Column:       "Закупка",
				Title:        "Купить краску",
				DeadlineDays: days(-3),
				Muted:        true,
			},
			{
				Column: "Закупка",
				Title:  "Заказать доставку мебели",
			},
			{
				Column:       "Работы",
				Title:        "Покрасить стены в спальне",
				Tags:         []string{"дача", "тяжёлое"},
				PlanDays:     days(2),
				DeadlineDays: days(4),
				Estimate:     480,
				Entries: []entrySpec{
					{Days: -3, Minutes: 120, Note: "Подготовка"},
					{Days: -2, Minutes: 180, Note: "Первый слой"},
				},
			},
			{
				Column:            "Готово",
				Title:             "Демонтаж старой плитки",
				Tags:              []string{"тяжёлое"},
				DeadlineDays:      days(-6),
				Estimate:          300,
				Entries:           []entrySpec{{Days: -6, Minutes: 330}},
				CompletedHoursAgo: 144,
			},
		},
	},
}

// tags are the Tags of seed.md "Tags (phase B)" in its order, which is name
// order.
var tags = []tagSpec{
	{Name: "выходной"},
	{Name: "дача"},
	{Name: "дом"},
	{Name: "здоровье", Default: "high"},
	{Name: "нет сил", Incompatible: []string{"спорт", "тяжёлое"}},
	{Name: "работа"},
	{Name: "спорт"},
	{Name: "тяжёлое"},
}

// dayRules are the Day rules of seed.md "Day rules (phase C1)" in creation
// order: «работа» on Пн–Пт, «выходной» on Сб, Вс with its own Day capacity of
// 2 ч, «дача» on D+2 – D+4.
var dayRules = []dayRuleSpec{
	{Tag: "работа", Weekdays: 0b0011111},
	{Tag: "выходной", Weekdays: 0b1100000, Capacity: days(120)},
	{Tag: "дача", StartDays: days(2), EndDays: days(4)},
}

// dayRuleSpec is one Day rule of the dataset (P-24): its Tag name, the weekday
// bitmask of day_rules.weekdays (bit n−1 = ISO weekday n), the date range as
// `D+n` offsets (nil = no range, a nil EndDays = an open range) and its own Day
// capacity in minutes (nil = none).
type dayRuleSpec struct {
	Tag       string
	Weekdays  int64
	StartDays *int
	EndDays   *int
	Capacity  *int
}

// tagSpec is one Tag of the dataset: its name, its default Importance ("" is
// the "—" cell) and the names of its incompatible Tags (P-23).
type tagSpec struct {
	Name         string
	Default      string
	Incompatible []string
}

// projectSpec is one Project of the dataset with its Columns and Tasks.
type projectSpec struct {
	Name    string
	Color   string
	Columns []columnSpec
	Tasks   []taskSpec
}

// columnSpec is one Column of a Project; Final marks a Final column (P-6),
// Pool a Pool column (P-3, phase C1), and Cancellation a Final column of the
// kind cancellation (P-6, phase E); every other Column stores completion.
type columnSpec struct {
	Name         string
	Final        bool
	Pool         bool
	Cancellation bool
}

// taskSpec is one Task row of seed.md. An empty Description or Images list, a
// nil DeadlineDays, a zero Estimate and zero hour offsets mean the cell is "—".
type taskSpec struct {
	Column            string
	Title             string
	DeadlineDays      *int
	DeadlineTime      string
	Estimate          int
	Entries           []entrySpec
	Description       string
	Images            []imageSpec
	CompletedHoursAgo int
	ArchivedHoursAgo  int
	Muted             bool
	// Tags are the Tag names of the Task in name order (phase B).
	Tags []string
	// Importance is the Task's own Importance; "" is the "—" cell (NULL,
	// «По тегам», phase B).
	Importance string
	// PlanDays is the `D+n` offset of the Plan date; nil is the "—" cell (phase
	// C1).
	PlanDays *int
	// Recurrence is the kind of the Recurrence (P-27); "" is none (phase P).
	// Only `monthly` («Каждый месяц») occurs, and it takes the day of the
	// Task's Deadline date.
	Recurrence string
}

// entrySpec is one Time entry of a Task: the local date `D+Days`, the minutes
// and the note (an empty note is the "—" cell of seed.md).
type entrySpec struct {
	Days    int
	Minutes int
	Note    string
}

// imageSpec is one generated Attachment: its file name and the two colors of
// its vertical gradient, `top → bottom`.
type imageSpec struct {
	Name   string
	Top    color.RGBA
	Bottom color.RGBA
}

// days answers the `D+n` / `D-n` offset of a Deadline, Plan date or Day rule
// cell, and the minutes of an own Day capacity.
func days(n int) *int {
	return &n
}

// rgb builds an opaque color from the `#rrggbb` value of seed.md "Images".
func rgb(hex uint32) color.RGBA {
	return color.RGBA{R: uint8(hex >> 16), G: uint8(hex >> 8), B: uint8(hex), A: 0xff}
}

// agentTokenSpec is one Agent token of seed.md "Agent tokens (phase M)": the
// name, the `createdAt` offset in hours and the `lastUsedAt` offset in minutes
// (0 = never used, the "—" cell). The value itself is fresh random bytes on
// every run and is never stored or shown.
type agentTokenSpec struct {
	Name               string
	CreatedHoursAgo    int
	LastUsedMinutesAgo int
}

// agentTokens are the two tokens of seed.md in creation order (P-30).
var agentTokens = []agentTokenSpec{
	{Name: "Claude Code", CreatedHoursAgo: 240, LastUsedMinutesAgo: 18},
	{Name: "Codex", CreatedHoursAgo: 48},
}
