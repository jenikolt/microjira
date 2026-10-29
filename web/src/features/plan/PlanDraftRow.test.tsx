import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { PlanDraftItem, Settings } from '../../api/gen/model';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderWithProviders } from '../../test/render';
import classes from './PlanDraft.module.css';
import { PlanDraftRow } from './PlanDraftRow';

/** The reference `now` of brief 7.7: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = 1791964800000;
const TODAY = '2026-10-14';

const settings: Settings = {
  timeZone: 'Europe/Moscow',
  publicUrl: 'http://localhost:3000',
  notificationsEnabled: true,
  digestTime: '09:00',
  reminderLeadMinutes: 60,
  quietEnabled: true,
  quietFrom: '23:00',
  quietTo: '08:00',
  lastBackupAt: null,
  autoArchiveDays: 7,
  dayCapacityMinutes: 240,
  telegramCaptureProjectId: null,
  telegramCaptureColumnId: null,
  reminderButtonsBefore: [],
  reminderButtonsDue: [],
};

/** seed.md "Tags (phase B)": «работа» is id 6. */
const WORK = 6;
const tagNames = new Map([[WORK, 'работа']]);

/** One draft item; the fields a test does not name are those of a plain seed Task. */
function item(fields: Partial<PlanDraftItem> = {}): PlanDraftItem {
  return {
    taskId: 103,
    title: 'Записаться к стоматологу',
    projectId: 1,
    projectName: 'Дом',
    projectColor: 'teal',
    columnId: 11,
    columnName: 'Сделать',
    placed: true,
    deadlineDate: null,
    deadlineTime: null,
    deadlineAt: null,
    overdue: false,
    estimateMinutes: null,
    spentMinutes: 0,
    workMinutes: 30,
    slackDays: null,
    effectiveImportance: 'normal',
    tagIds: [],
    reason: 'none',
    reasonDate: null,
    reasonTagId: null,
    version: 1,
    ...fields,
  };
}

function renderRow(row: PlanDraftItem) {
  const onAccept = vi.fn();
  const onRemove = vi.fn();
  renderWithProviders(
    <PlanDraftRow
      item={row}
      today={TODAY}
      tagNames={tagNames}
      onOpen={() => undefined}
      onAccept={onAccept}
      onRemove={onRemove}
    />,
  );
  return { row: screen.getByTestId('plan-draft-row'), onAccept, onRemove };
}

/**
 * The reason chip of the row, or `null`. A missed chip carries `data-missed`,
 * which `PlanDraft.module.css` colors with `--mj-overdue` (the test
 * environment applies no stylesheet).
 */
function reasonChip(row: HTMLElement): HTMLElement | null {
  return row.querySelector(`.${classes.reason}`);
}

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  vi.setSystemTime(NOW);
  mockMatchMedia((query) => query === '(min-width: 48em)');
  server.use(http.get('/api/v1/settings', () => HttpResponse.json(settings)));
});

afterEach(() => {
  vi.useRealTimers();
});

describe('PlanDraftRow reason chip', () => {
  it.each<[string, Partial<PlanDraftItem>, string, boolean]>([
    // P-25: the day-month form of P-7, never «Вчера», the year only when not the current one.
    [
      'not done yesterday',
      { reason: 'not_done', reasonDate: '2026-10-13' },
      'Не сделано 13 окт.',
      false,
    ],
    [
      'not done last year',
      { reason: 'not_done', reasonDate: '2025-12-30' },
      'Не сделано 30 дек. 2025',
      false,
    ],
    // P-24: the Slack texts.
    ['slack', { reason: 'slack', slackDays: 2 }, 'Запас 2 д', false],
    ['slack below 0', { reason: 'slack', slackDays: -1 }, 'Не успеть к сроку', true],
    // P-24: «Просрочена» in place of the Slack of an Overdue Task.
    ['overdue', { reason: 'slack', slackDays: 0, overdue: true }, 'Просрочена', true],
    ['high importance', { reason: 'high_importance' }, 'Высокая важность', false],
    ['day tag', { reason: 'day_tag', reasonTagId: WORK }, 'Тег дня: работа', false],
  ])('reads %s', (_name, fields, text, missed) => {
    const { row } = renderRow(item(fields));
    const chip = reasonChip(row);

    expect(chip).toHaveTextContent(text);
    expect(chip?.hasAttribute('data-missed')).toBe(missed);
    expect(within(row).queryByText('Вчера')).toBeNull();
  });

  it('shows no chip for none', () => {
    const { row } = renderRow(item({ reason: 'none' }));

    expect(reasonChip(row)).toBeNull();
  });
});

describe('PlanDraftRow placement', () => {
  it('a placed row has the bar, «Принять» and «Убрать»', async () => {
    const user = userEvent.setup({ delay: null });
    const placed = item({ placed: true });
    const { row, onAccept, onRemove } = renderRow(placed);

    expect(row.querySelector(`.${classes.bar}`)).not.toBeNull();
    expect(within(row).queryByText('Не помещается в день — разбейте задачу')).toBeNull();

    await user.click(within(row).getByRole('button', { name: 'Принять' }));
    await user.click(within(row).getByRole('button', { name: 'Убрать' }));

    expect(onAccept).toHaveBeenCalledWith(placed);
    expect(onRemove).toHaveBeenCalledWith(placed);
  });

  it('a row that is not placed has the warning and only «Убрать»', () => {
    // 12.1 #24: larger than the whole Day capacity.
    const { row } = renderRow(item({ placed: false, estimateMinutes: 300, workMinutes: 300 }));

    expect(row.querySelector(`.${classes.bar}`)).toBeNull();
    expect(within(row).getByText('Не помещается в день — разбейте задачу')).toBeInTheDocument();
    expect(within(row).queryByRole('button', { name: 'Принять' })).toBeNull();
    expect(within(row).getByRole('button', { name: 'Убрать' })).toBeInTheDocument();
  });
});
