export const ru = {
  app: {
    wordmark: 'microjira',
  },
  nav: {
    agenda: 'Сроки',
    timesheet: 'Журнал времени',
    projects: 'Проекты',
    newProject: 'Проект',
    settings: 'Настройки',
    logout: 'Выйти',
    menu: 'Меню',
  },
  theme: {
    label: 'Тема',
    auto: 'Авто',
    light: 'Светлая',
    dark: 'Тёмная',
  },
  common: {
    close: 'Закрыть',
  },
  notFound: {
    title: 'Страница не найдена',
  },
} as const;

export type Dictionary = typeof ru;
