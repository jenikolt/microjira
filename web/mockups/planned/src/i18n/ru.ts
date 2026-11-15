import { ru as productRu } from '@product/i18n/ru';

/** The product dictionary plus the pending phase M copy of brief 12.2. */
export const ru = {
  ...productRu,
  settings: {
    ...productRu.settings,
    agents: {
      title: 'Агенты',
      description:
        'ИИ-агент работает с проектами и задачами по запросу. Адрес для подключения: {address}',
      created: 'Создан {value}',
      used: 'Использован {value}',
      unused: 'Не использовался',
      revoke: 'Отозвать',
      empty: 'Токенов пока нет',
      create: 'Создать токен',
      limitHint: 'Можно создать до 20 токенов',
      createTitle: 'Новый токен',
      namePlaceholder: 'Например, Claude Code',
      createdTitle: 'Токен создан',
      createdHelp: 'Скопируйте токен сейчас: потом его не будет видно.',
      token: 'Токен',
      command: 'Команда для Claude Code',
      copy: 'Скопировать',
      done: 'Готово',
      revokeTitle: 'Отозвать токен «{name}»?',
      revokeText: 'Агент с этим токеном потеряет доступ.',
    },
  },
  errors: {
    ...productRu.errors,
    too_many_agent_tokens: 'Можно создать не больше 20 токенов',
  },
} as const;

export type Dictionary = typeof ru;
