import { describe, expect, it } from 'vitest';
import { plural } from './plural';
import { ru } from './ru';
import { format, type MessageKey, type MessagePaths, t } from './t';

type Probe = MessagePaths<{ d: { u: readonly [string, string]; h: string } }>;
const probeScalar: Probe = 'd.h';
// @ts-expect-error the two-element array leaf must not be a message key
const probeArray: Probe = 'd.u.0';
void probeScalar;
void probeArray;

describe('plural', () => {
  it('plural picks the Russian form', () => {
    const forms = ['задача', 'задачи', 'задач'] as const;

    expect([1, 21].map((n) => plural(n, forms))).toEqual(['задача', 'задача']);
    expect([2, 22].map((n) => plural(n, forms))).toEqual(['задачи', 'задачи']);
    expect([0, 5, 11, 25, 111].map((n) => plural(n, forms))).toEqual([
      'задач',
      'задач',
      'задач',
      'задач',
      'задач',
    ]);
  });
});

describe('dictionary', () => {
  it('t and format', () => {
    expect(t('nav.agenda')).toBe('Сроки');
    expect(t('app.wordmark')).toBe('microjira');
    expect(format('{shown} из {total}', { shown: 3, total: 12 })).toBe('3 из 12');
    expect(format('{a} {b}', { a: 1 })).toBe('1 {b}');
    expect(() => t('nav' as MessageKey)).toThrow('i18n: missing key nav');
  });

  it('keeps every string leaf reachable through t', () => {
    expect(t('nav.timesheet')).toBe('Журнал времени');
    expect(t('nav.projects')).toBe('Проекты');
    expect(t('nav.newProject')).toBe('Проект');
    expect(t('nav.settings')).toBe('Настройки');
    expect(t('nav.logout')).toBe('Выйти');
    expect(t('nav.menu')).toBe('Меню');
    expect(t('theme.label')).toBe('Тема');
    expect(t('theme.auto')).toBe('Авто');
    expect(t('theme.light')).toBe('Светлая');
    expect(t('theme.dark')).toBe('Тёмная');
    expect(t('common.close')).toBe('Закрыть');
    expect(t('dates.today')).toBe('Сегодня');
    expect(t('dates.tomorrow')).toBe('Завтра');
    expect(t('dates.yesterday')).toBe('Вчера');
    expect(t('duration.hours')).toBe('{n} ч');
    expect(t('duration.minutes')).toBe('{n} мин');
    expect(t('notFound.title')).toBe('Страница не найдена');
    expect(ru.app.wordmark).toBe('microjira');
  });
});
