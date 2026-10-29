import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Cycle, CyclePatch, Settings, Tag } from '../../api/gen/model';
import seedTags from '../../test/fixtures/tags.json';
import { server } from '../../test/msw/server';
import { renderRoute } from '../../test/render';

/** The reference `now` of brief 7.7: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = 1791964800000;

/** seed.md "Tags (phase B)", ids in name order: «нет сил» 5. */
const tags = seedTags as unknown as Tag[];
const NO_ENERGY = 5;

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

/** The Cycle of a fresh or seeded Instance (P-29, F-2): off, no data. */
const seedCycle: Cycle = {
  enabled: false,
  usualLengthDays: 28,
  usualPeriodDays: 5,
  periodTagId: null,
  preTagId: null,
  preDays: null,
  periods: [],
  prediction: null,
};

/** The recorded periods of frame 85 (brief 10.5), as the server sends them: newest first. */
const framePeriods: Cycle['periods'] = [
  ['2026-09-16', '2026-09-19'],
  ['2026-08-19', '2026-08-22'],
  ['2026-07-22', '2026-07-25'],
].map(([startDate, endDate], index) => ({
  id: 3 - index,
  startDate,
  endDate,
  createdAt: NOW,
  updatedAt: NOW,
}));

/** The Cycle of frame 85 (brief 10.5): on, 28 and 4 days, «нет сил» on period days. */
const frameCycle: Cycle = {
  ...seedCycle,
  enabled: true,
  usualPeriodDays: 4,
  periodTagId: NO_ENERGY,
  periods: framePeriods,
};

/** What the Cycle writes of one test sent. */
interface Sent {
  patches: CyclePatch[];
  deletes: number;
}

/** serveCycle answers the page with one Cycle and records `updateCycle` and `deleteCycleData`. */
function serveCycle(cycle: Cycle): Sent {
  const sent: Sent = { patches: [], deletes: 0 };
  let current = cycle;

  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get('/api/v1/tags', () => HttpResponse.json(tags)),
    http.get('/api/v1/cycle', () => HttpResponse.json(current)),
    http.patch('/api/v1/cycle', async ({ request }) => {
      const patch = (await request.json()) as CyclePatch;
      sent.patches.push(patch);
      current = { ...current, ...patch };
      return HttpResponse.json(current);
    }),
    http.delete('/api/v1/cycle', () => {
      sent.deletes += 1;
      current = seedCycle;
      return new HttpResponse(null, { status: 204 });
    }),
  );

  return sent;
}

/** renderSection opens the Settings page and waits for the section «Цикл». */
async function renderSection(): Promise<HTMLElement> {
  renderRoute('/settings');

  await screen.findByRole('heading', { level: 2, name: 'Цикл' }, { timeout: 5000 });

  return screen.getByRole('switch', { name: 'Учитывать цикл' });
}

/** precedes is true when `first` comes before `second` in the document. */
function precedes(first: Node, second: Node): boolean {
  return (first.compareDocumentPosition(second) & Node.DOCUMENT_POSITION_FOLLOWING) !== 0;
}

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  vi.setSystemTime(NOW);
});

afterEach(() => {
  vi.useRealTimers();
});

/**
 * CycleSection is the Settings section «Цикл» of P-29 and brief 10.5: the
 * switch, the fields while it is on, «Даты цикла» newest first, and «Удалить
 * все данные цикла» with the confirm of 9.21 while any Cycle data exists.
 */
describe('CycleSection', () => {
  it('AC-2 the seed state shows the switch only, and switching on shows the usual values', async () => {
    const user = userEvent.setup({ delay: null });
    const sent = serveCycle(seedCycle);
    const toggle = await renderSection();

    // P-18 order: «Архив», then «Цикл», then «Резервные копии».
    const section = screen.getByRole('heading', { level: 2, name: 'Цикл' });

    expect(precedes(screen.getByRole('heading', { level: 2, name: 'Архив' }), section)).toBe(true);
    expect(
      precedes(section, screen.getByRole('heading', { level: 2, name: 'Резервные копии' })),
    ).toBe(true);

    // 12.1 #28: off and without data, only the switch.
    expect(toggle).not.toBeChecked();
    expect(screen.queryByRole('textbox', { name: 'Обычная длина цикла' })).toBeNull();
    expect(screen.queryByText('Даты цикла')).toBeNull();
    expect(screen.queryByRole('button', { name: 'Удалить все данные цикла' })).toBeNull();

    await user.click(toggle);

    // Every field saves at once: the switch sends `enabled` alone.
    await waitFor(() => {
      expect(sent.patches).toEqual([{ enabled: true }]);
    });
    expect(screen.getByRole('textbox', { name: 'Обычная длина цикла' })).toHaveValue('28');
    expect(screen.getByRole('textbox', { name: 'Обычная длительность' })).toHaveValue('5');
    expect(screen.getByText('Даты цикла')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Удалить все данные цикла' })).toBeNull();
  });

  it('AC-2 lists the periods of frame 85 newest first', async () => {
    serveCycle(frameCycle);
    await renderSection();

    await waitFor(() => {
      expect(document.querySelectorAll('[data-cycle-period]')).toHaveLength(3);
    });
    expect(
      Array.from(document.querySelectorAll('[data-cycle-period]')).map((node) => node.textContent),
    ).toEqual(['16–19 сент.', '19–22 авг.', '22–25 июля']);
    expect(screen.getByRole('textbox', { name: 'Обычная длительность' })).toHaveValue('4');
  });

  it('AC-3 asks before it deletes every Cycle datum', async () => {
    const user = userEvent.setup({ delay: null });
    const sent = serveCycle(frameCycle);
    await renderSection();

    await user.click(await screen.findByRole('button', { name: 'Удалить все данные цикла' }));

    // brief 9.21: size sm, the title, the approved text, «Отмена» and a red «Удалить».
    let dialog = await screen.findByRole('dialog', { name: 'Удалить все данные цикла?' });

    expect(
      within(dialog).getByText(
        'Данные цикла будут удалены навсегда. Ежедневные резервные копии хранят их до 7 дней, скачанные архивы — до их удаления.',
      ),
    ).toBeInTheDocument();
    expect(
      document
        .querySelector<HTMLElement>('.mantine-Modal-root')
        ?.style.getPropertyValue('--modal-size'),
    ).toBe('var(--modal-size-sm)');

    const confirm = within(dialog).getByRole('button', { name: 'Удалить' });

    expect(confirm.style.getPropertyValue('--button-bg')).toContain('red');

    // «Отмена» closes the dialog and sends nothing.
    await user.click(within(dialog).getByRole('button', { name: 'Отмена' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });
    expect(sent.deletes).toBe(0);

    // «Удалить» sends `deleteCycleData`; afterwards the seed state has no data.
    await user.click(screen.getByRole('button', { name: 'Удалить все данные цикла' }));
    dialog = await screen.findByRole('dialog', { name: 'Удалить все данные цикла?' });
    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }));

    await waitFor(() => {
      expect(sent.deletes).toBe(1);
    });
    await waitFor(() => {
      expect(screen.queryByRole('button', { name: 'Удалить все данные цикла' })).toBeNull();
    });
    expect(sent.patches).toEqual([]);
  });

  it('AC-3 the delete button shows with the switch off while data exists', async () => {
    // 12.1 #28: a mapping Tag alone, with the switch off.
    serveCycle({ ...seedCycle, periodTagId: NO_ENERGY });
    await renderSection();

    expect(
      await screen.findByRole('button', { name: 'Удалить все данные цикла' }),
    ).toBeInTheDocument();
    expect(screen.queryByText('Даты цикла')).toBeNull();
  });

  it('the Tag mapping takes an existing Tag, ignoring case, and never a new name', async () => {
    const user = userEvent.setup({ delay: null });
    const sent = serveCycle({ ...seedCycle, enabled: true });
    await renderSection();

    const field = await screen.findByRole('combobox', { name: 'Дни менструации → тег …' });

    // P-23: only the Task modal creates a Tag, so a new name is not taken.
    await user.type(field, 'отпуск{Enter}');

    expect(sent.patches).toEqual([]);
    expect(field.parentElement?.querySelector('.mantine-Pill-root')).toBeNull();

    await user.clear(field);
    await user.type(field, 'НЕТ СИЛ{Enter}');

    await waitFor(() => {
      expect(sent.patches).toEqual([{ periodTagId: NO_ENERGY }]);
    });
    expect(field.parentElement?.querySelector('.mantine-Pill-root')).toHaveTextContent('нет сил');
  });

  it('AC-3 the delete button shows with the switch off while a period exists', async () => {
    serveCycle({ ...seedCycle, periods: framePeriods.slice(0, 1) });
    await renderSection();

    expect(
      await screen.findByRole('button', { name: 'Удалить все данные цикла' }),
    ).toBeInTheDocument();
    expect(screen.queryByText('Даты цикла')).toBeNull();
  });
});

/**
 * serveLinked answers one Instance whose Tags and Cycle hang together as on
 * the server (P-23): `usedByCycle` follows the mapping, and a Tag delete
 * clears it from the mapping. It counts the reads of each list.
 */
function serveLinked(cycle: Cycle) {
  const reads = { tags: 0, cycle: 0 };
  const sent: Sent & { tagDeletes: number[] } = { patches: [], deletes: 0, tagDeletes: [] };
  let current = cycle;
  let list = tags.map((tag) => ({ ...tag, dayRuleCount: 0 }));

  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.get('/api/v1/tags', () => {
      reads.tags += 1;
      return HttpResponse.json(
        list.map((tag) => ({
          ...tag,
          usedByCycle: tag.id === current.periodTagId || tag.id === current.preTagId,
        })),
      );
    }),
    http.get('/api/v1/cycle', () => {
      reads.cycle += 1;
      return HttpResponse.json(current);
    }),
    http.patch('/api/v1/cycle', async ({ request }) => {
      const patch = (await request.json()) as CyclePatch;
      sent.patches.push(patch);
      current = { ...current, ...patch };
      return HttpResponse.json(current);
    }),
    http.delete('/api/v1/tags/:tagId', ({ params }) => {
      const id = Number(params.tagId);
      sent.tagDeletes.push(id);
      list = list.filter((tag) => tag.id !== id);
      current = {
        ...current,
        periodTagId: current.periodTagId === id ? null : current.periodTagId,
        preTagId: current.preTagId === id ? null : current.preTagId,
      };
      return new HttpResponse(null, { status: 204 });
    }),
  );

  return { reads, sent };
}

/**
 * The sections «Теги» and «Цикл» share one page, so a write in one refetches
 * what the other reads (P-23 phase D).
 */
describe('CycleSection and the Tags section', () => {
  it('a Tag mapped in the Cycle asks before it is deleted, and its delete empties the mapping', async () => {
    const user = userEvent.setup({ delay: null });
    const { reads, sent } = serveLinked({ ...seedCycle, enabled: true });
    await renderSection();

    const tagRow = await waitFor(() => {
      const node = document.querySelector<HTMLElement>('[data-tag-row="нет сил"]');
      expect(node).not.toBeNull();
      return node as HTMLElement;
    });
    const field = screen.getByRole('combobox', { name: 'Дни менструации → тег …' });
    const tagReads = reads.tags;

    await user.type(field, 'нет сил{Enter}');

    // The Cycle write refetches the Tags, which now carry `usedByCycle`.
    await waitFor(() => {
      expect(sent.patches).toEqual([{ periodTagId: NO_ENERGY }]);
    });
    await waitFor(() => {
      expect(reads.tags).toBeGreaterThan(tagReads);
    });

    // «нет сил» has no Task and no Day rule, so only the mapping makes it ask.
    await user.click(within(tagRow).getByRole('button', { name: 'Удалить' }));

    const dialog = await screen.findByRole('dialog');

    expect(
      within(dialog).getByText('Тег используется в настройках цикла. Удалить?'),
    ).toBeInTheDocument();

    const cycleReads = reads.cycle;

    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }));

    // The Tag delete refetches the Cycle, whose mapping the server cleared.
    await waitFor(() => {
      expect(sent.tagDeletes).toEqual([NO_ENERGY]);
    });
    await waitFor(() => {
      expect(reads.cycle).toBeGreaterThan(cycleReads);
    });
    await waitFor(() => {
      expect(field.parentElement?.querySelector('.mantine-Pill-root')).toBeNull();
    });
  });
});
