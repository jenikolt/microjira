import { ru as productRu } from '@product/i18n/ru';

/**
 * The planned dictionary (ADR 0008): the product dictionary plus the strings of
 * the planned phases, in the mockup build only. Each phase task adds its keys
 * here; the web task of the phase moves them into `web/src/i18n/ru.ts`.
 */
export const ru = {
  ...productRu,
  nav: {
    ...productRu.nav,
    // Phase C1 (P-19, P-24, brief 6.1).
    plan: 'План',
    // Phase E (P-19, P-28, brief 6.1).
    stats: 'Статистика',
  },
  // Phase C1 (P-24, brief 9.16–9.18, 10.7, 12.2).
  plan: {
    previousDay: 'Предыдущий день',
    nextDay: 'Следующий день',
    suggest: 'Предложить план',
    dayRules: 'Правила дней',
    capacity: '{total} из {capacity}',
    notDone: 'Не сделано раньше ({n})',
    planned: 'План ({n})',
    toToday: 'На сегодня',
    unplan: 'Убрать из плана',
    addFromPool: 'Добавить из пула',
    slack: 'Запас {n} д',
    slackMissed: 'Не успеть к сроку',
    overdue: 'Просрочена',
    noEstimate: 'без оценки',
    empty: 'На этот день задач нет',
    warningAfterDeadline: 'План позже срока',
    warningMissingTags: 'Не подходит по тегам: {tags}',
    warningIncompatible: 'Несовместимо с тегом дня: {tags}',
    warningTooLarge: 'Не помещается в день — разбейте задачу',
    warningSeparator: ' · ',
    poolEmpty: 'В пулах нет задач',
    poolColumn: '{project} · {column}',
    add: 'Добавить',
    dayCapacity: 'Время на задачи в день',
    rulesEmpty: 'Правил пока нет',
    rule: 'Правило дня',
    newRule: 'Новое правило дня',
    deleteRule: 'Удалить правило?',
    ruleTag: 'Тег',
    weekdays: 'Дни недели',
    weekdayNames: ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс'],
    weekdaySeparator: ', ',
    detailSeparator: ' · ',
    start: 'Начало',
    end: 'Конец',
    noEnd: 'Без конца',
    openRange: 'с {date}',
    ownCapacity: 'Своё время на задачи',
    // Phase C2 (P-25, brief 10.7, 12.2).
    draft: 'Предложенный план',
    draftEmpty: 'Нечего предложить',
    acceptAll: 'Принять всё',
    accept: 'Принять',
    remove: 'Убрать',
    reasonNotDone: 'Не сделано {date}',
    reasonDayTag: 'Тег дня: {tag}',
    // Phase D (P-29, brief 10.7): the predicted Tags and the Conflicts block.
    predictedTag: '≈ {tag}',
    conflicts: 'Конфликты ({n})',
    moveTo: 'Перенести на {date}',
    toPool: 'Вернуть в пул',
    cancelTask: 'Отменить',
  },
  board: {
    ...productRu.board,
    column: {
      ...productRu.board.column,
      // Phase C1 (P-3, brief 7.2, 9.2).
      pool: 'Пул для плана',
      poolTooltip: 'Задачи из этой колонки предлагаются для плана',
      // Phase E (P-6, brief 9.2): the kind of a Final column.
      kindCompletion: 'Выполнено',
      kindCancellation: 'Отменено',
    },
    filter: {
      ...productRu.board.filter,
      // Phase B (P-12, brief 7.1, 12.2).
      allTags: 'Все теги',
      tagFilter: 'Фильтр по тегу',
    },
  },
  card: {
    ...productRu.card,
    // Phase B (P-23, brief 7.3): the Importance icon and the «+N» Tag chip.
    highImportance: 'Высокая важность',
    moreTags: '+{n}',
    // Phase C1 (P-5, P-24, brief 9.3).
    toPlan: 'В план…',
  },
  settings: {
    ...productRu.settings,
    telegram: {
      ...productRu.settings.telegram,
      // Phase T (P-26.1, P-26.3, brief 10.5, 12.2).
      capture: 'Задачи из Telegram',
      reminderButtons: 'Кнопки в напоминаниях',
      reminderButtonsHelp: 'До 6 кнопок, по две в ряд',
      before: 'До срока',
      due: 'Срок наступил',
      addButton: 'Добавить кнопку',
      // The P-26.3 buttons, by their `ReminderButton` value (api-planned.md T/1).
      button: {
        done: 'Готово',
        tomorrow: 'На завтра',
        plus_hour: 'Через 1 ч',
        week: 'Через неделю',
        mute: 'Не напоминать',
        plan_today: 'В план на сегодня',
        next_column: 'В следующую колонку',
        open: 'Открыть',
      },
    },
    // Phase B (P-23, brief 9.19, 9.20, 10.5, 12.2).
    tags: {
      title: 'Теги',
      empty: 'Тегов пока нет',
      defaultImportance: 'Важность по умолчанию',
      incompatible: 'Несовместим с тегами',
      detail: '{label}: {value}',
      detailSeparator: ' · ',
      editTitle: 'Редактировать тег',
      nameTaken: 'Тег с таким названием уже есть',
      deleteText: 'Тег используется в {parts}. Удалить?',
      partsAnd: ' и ',
      partsComma: ', ',
      deleteTasks: ['{n} задаче', '{n} задачах', '{n} задачах'],
      // Phase C1 (P-23): the Day rule part of the same text.
      deleteDayRules: ['{n} правиле дня', '{n} правилах дня', '{n} правилах дня'],
    },
    // Phase D (P-29, brief 9.21, 10.5, 12.2).
    cycle: {
      title: 'Цикл',
      enabled: 'Учитывать цикл',
      usualLength: 'Обычная длина цикла',
      usualPeriod: 'Обычная длительность',
      // The P-24 day unit of «Запас 3 д».
      dayUnit: 'д',
      dates: 'Даты цикла',
      addStart: 'Начало цикла',
      periodTag: 'Дни менструации → тег …',
      preTag: [
        'За {n} день до начала → тег …',
        'За {n} дня до начала → тег …',
        'За {n} дней до начала → тег …',
      ],
      deleteAll: 'Удалить все данные цикла',
      deleteTitle: 'Удалить все данные цикла?',
      deleteText:
        'Данные цикла будут удалены навсегда. Ежедневные резервные копии хранят их до 7 дней, скачанные архивы — до их удаления.',
    },
    // Phase A (P-13, P-18, brief 10.5).
    archive: {
      title: 'Архив',
      autoArchive: 'Архивировать выполненные задачи',
      autoArchiveHelp:
        'Выполненная задача уходит в архив, если её не меняли столько дней. Проверка — в полночь.',
      never: 'Никогда',
      days3: 'Через 3 дня',
      days7: 'Через 7 дней',
      days14: 'Через 14 дней',
      days30: 'Через 30 дней',
    },
  },
  task: {
    ...productRu.task,
    // Phase A (P-15, brief 8.9).
    archivedMeanwhile: 'Задача ушла в архив. Изменения не сохранены.',
    // Phase B (P-23, brief 8.1, 8.8, 12.2).
    importance: 'Важность',
    importanceInherit: 'По тегам',
    importanceLow: 'Низкая',
    importanceNormal: 'Обычная',
    importanceHigh: 'Высокая',
    tags: 'Теги',
    addTag: 'Добавить тег',
    tooManyTags: 'Не больше 10 тегов',
    // Phase C1 (P-24, brief 8.1, 8.6, 12.2).
    plan: 'План',
    notPlanned: 'Не запланирована',
    // Phase P (P-27, brief 7.3, 8.1, 8.7, 12.2).
    recurrence: 'Повтор',
    noRecurrence: 'Без повтора',
    recurrenceDaily: 'Каждый день',
    recurrenceWeekdays: 'По дням недели',
    recurrenceMonthly: 'Каждый месяц',
    recurrenceAfter: [
      'Через {n} день после выполнения',
      'Через {n} дня после выполнения',
      'Через {n} дней после выполнения',
    ],
    recurrenceDays: 'Число дней',
  },
  // Phase E (P-28, brief 10.8, 12.2); «0 из 3» is `board.filter.countOf`.
  stats: {
    weeks4: '4 недели',
    weeks8: '8 недель',
    weeks12: '12 недель',
    timeByTags: 'Время по тегам',
    byProjects: 'По проектам',
    multiTagNote: 'Задача с несколькими тегами учитывается целиком в каждом теге',
    completedPerWeek: 'Выполнено за неделю',
    completedLate: 'Выполнено после срока',
    estimateAccuracy: 'Точность оценок',
    other: 'Другое',
    untagged: 'Без тегов',
    noData: 'Нет данных за этот период',
    tooLittleData: 'Пока мало данных',
    percent: '{n} %',
    taskCount: ['{n} задача', '{n} задачи', '{n} задач'],
  },
  // Phase R (P-7, brief 9.15); «Через неделю» is `deadline.inWeek`.
  postpone: {
    title: 'Перенести срок',
    tomorrow: 'На завтра',
    nextMonday: 'На понедельник',
  },
} as const;

export type Dictionary = typeof ru;
