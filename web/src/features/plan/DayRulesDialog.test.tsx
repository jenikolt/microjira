import type { QueryClient } from '@tanstack/react-query';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type {
  DayRule,
  DayRuleCreate,
  DayRulePatch,
  Settings,
  SettingsPatch,
  Tag,
  TagCreate,
} from '../../api/gen/model';
import seedTags from '../../test/fixtures/tags.json';
import { server } from '../../test/msw/server';
import { mockMatchMedia, renderWithProviders } from '../../test/render';
import { DayRulesDialog } from './DayRulesDialog';

/** The reference `now` of brief 7.7: Wed 2026-10-14 11:00 Europe/Moscow. */
const NOW = 1791964800000;

/** seed.md "Settings written by the command": the Day capacity 240 min. */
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
  dayCapacityMinutes: 240,
  autoArchiveDays: 7,
  telegramCaptureProjectId: null,
  telegramCaptureColumnId: null,
  reminderButtonsBefore: [],
  reminderButtonsDue: [],
};

/** seed.md "Tags (phase B)", ids in name order: «выходной» 1, «дача» 2, «дом» 3, «работа» 6. */
const tags = seedTags as unknown as Tag[];

/** seed.md "Day rules (phase C1)", in creation order. */
const rules: DayRule[] = [
  {
    id: 1,
    tagId: 6,
    weekdays: [1, 2, 3, 4, 5],
    startDate: null,
    endDate: null,
    capacityMinutes: null,
    createdAt: 1791100800000,
    updatedAt: 1791100800000,
  },
  {
    id: 2,
    tagId: 1,
    weekdays: [6, 7],
    startDate: null,
    endDate: null,
    capacityMinutes: 120,
    createdAt: 1791100800000,
    updatedAt: 1791100800000,
  },
  {
    id: 3,
    tagId: 2,
    weekdays: [],
    startDate: '2026-10-16',
    endDate: '2026-10-18',
    capacityMinutes: null,
    createdAt: 1791100800000,
    updatedAt: 1791100800000,
  },
];

/** What the writes of one test sent. */
interface Sent {
  settings: SettingsPatch[];
  created: DayRuleCreate[];
  patches: { id: number; body: DayRulePatch }[];
  deletes: number[];
  tags: TagCreate[];
}

/** serveRules answers the dialog with the seed and records every write. */
function serveRules(createAnswer?: () => Response): Sent {
  const sent: Sent = { settings: [], created: [], patches: [], deletes: [], tags: [] };

  server.use(
    http.get('/api/v1/settings', () => HttpResponse.json(settings)),
    http.patch('/api/v1/settings', async ({ request }) => {
      const body = (await request.json()) as SettingsPatch;
      sent.settings.push(body);
      return HttpResponse.json({ ...settings, ...body });
    }),
    http.get('/api/v1/tags', () => HttpResponse.json(tags)),
    http.post('/api/v1/tags', async ({ request }) => {
      const body = (await request.json()) as TagCreate;
      sent.tags.push(body);
      const tag: Tag = { ...tags[0], id: 9, name: body.name, taskCount: 0, dayRuleCount: 0 };
      return HttpResponse.json(tag, { status: 201 });
    }),
    http.get('/api/v1/day-rules', () => HttpResponse.json(rules)),
    http.post('/api/v1/day-rules', async ({ request }) => {
      const body = (await request.json()) as DayRuleCreate;
      sent.created.push(body);
      if (createAnswer !== undefined) {
        return createAnswer();
      }
      const rule: DayRule = {
        id: 4,
        weekdays: [],
        startDate: null,
        endDate: null,
        capacityMinutes: null,
        createdAt: NOW,
        updatedAt: NOW,
        ...body,
      };
      return HttpResponse.json(rule, { status: 201 });
    }),
    http.patch('/api/v1/day-rules/:ruleId', async ({ request, params }) => {
      const id = Number(params.ruleId);
      const body = (await request.json()) as DayRulePatch;
      sent.patches.push({ id, body });
      return HttpResponse.json({ ...rules.find((rule) => rule.id === id), ...body });
    }),
    http.delete('/api/v1/day-rules/:ruleId', ({ params }) => {
      sent.deletes.push(Number(params.ruleId));
      return new HttpResponse(null, { status: 204 });
    }),
  );

  return sent;
}

/** The rule row of one Tag name. */
function ruleRow(name: string): HTMLElement {
  const node = document.querySelector<HTMLElement>(`[data-day-rule="${name}"]`);

  if (node === null) {
    throw new Error(`no Day rule row ${name}`);
  }

  return node;
}

const clients: QueryClient[] = [];

/** The dialog of brief 9.17 once its rules have loaded. */
async function renderDialog() {
  const { queryClient } = renderWithProviders(<DayRulesDialog opened onClose={vi.fn()} />);
  clients.push(queryClient);
  await waitFor(() => {
    expect(document.querySelectorAll('[data-day-rule]')).toHaveLength(rules.length);
  });
  // The capacity field remounts once the settings arrive.
  await waitFor(() => {
    expect(screen.getByRole('textbox', { name: 'Время на задачи в день' })).toHaveValue('4 ч');
  });
}

/** The editor of brief 9.18, by its title. */
function editor(title: string): HTMLElement {
  return screen.getByRole('dialog', { name: title });
}

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
  vi.setSystemTime(NOW);
  mockMatchMedia((query) => query === '(min-width: 48em)');
});

afterEach(async () => {
  // A refetch still on the wire when the test ends is an unhandled abort.
  for (const client of clients) {
    await waitFor(() => {
      expect(client.isFetching()).toBe(0);
    });
  }
  clients.length = 0;
  vi.useRealTimers();
});

describe('DayRulesDialog', () => {
  it('lists the seed rules and opens one in the editor', async () => {
    const user = userEvent.setup({ delay: null });
    serveRules();

    await renderDialog();

    // AC-15: the Day capacity and the three rules in creation order.
    expect(screen.getByRole('dialog', { name: 'Правила дней' })).toBeInTheDocument();
    expect(
      [...document.querySelectorAll('[data-day-rule]')].map((node) =>
        node.getAttribute('data-day-rule'),
      ),
    ).toEqual(['работа', 'выходной', 'дача']);
    expect(within(ruleRow('работа')).getByText('Пн, Вт, Ср, Чт, Пт')).toBeInTheDocument();
    expect(within(ruleRow('выходной')).getByText('Сб, Вс · 2 ч')).toBeInTheDocument();
    expect(within(ruleRow('дача')).getByText('16–18 окт.')).toBeInTheDocument();

    // The pencil of «выходной»: «Правило дня» with the pill, Сб and Вс, no dates and «2 ч».
    await user.click(within(ruleRow('выходной')).getByRole('button', { name: 'Изменить' }));
    const form = await screen.findByRole('dialog', { name: 'Правило дня' });

    expect(within(form).getByText('выходной')).toBeInTheDocument();
    for (const day of ['Пн', 'Вт', 'Ср', 'Чт', 'Пт']) {
      expect(within(form).getByRole('checkbox', { name: day })).not.toBeChecked();
    }
    expect(within(form).getByRole('checkbox', { name: 'Сб' })).toBeChecked();
    expect(within(form).getByRole('checkbox', { name: 'Вс' })).toBeChecked();
    expect(within(form).getByRole('button', { name: 'Начало' })).toHaveTextContent('');
    expect(within(form).getByRole('button', { name: 'Конец' })).toBeDisabled();
    expect(within(form).getByRole('textbox', { name: 'Своё время на задачи' })).toHaveValue('2 ч');
  });

  it('saves the day capacity on blur and enter', async () => {
    const user = userEvent.setup({ delay: null });
    const sent = serveRules();

    await renderDialog();
    const field = screen.getByRole('textbox', { name: 'Время на задачи в день' });

    // AC-16: «3 ч» + blur saves 180 min.
    await user.clear(field);
    await user.type(field, '3 ч');
    await user.tab();

    await waitFor(() => {
      expect(sent.settings).toEqual([{ dayCapacityMinutes: 180 }]);
    });

    // Out of 1 min – 24 h or no duration: the error, and nothing is sent.
    for (const value of ['25 ч', '0', 'abc']) {
      await user.clear(field);
      await user.type(field, `${value}{Enter}`);

      expect(screen.getByText('Введите время, например 1ч 30м')).toBeInTheDocument();
    }

    // An unchanged value sends nothing either.
    await user.clear(field);
    await user.type(field, '4 ч{Enter}');

    expect(screen.queryByText('Введите время, например 1ч 30м')).toBeNull();
    expect(sent.settings).toEqual([{ dayCapacityMinutes: 180 }]);
  });

  it('creates a rule', async () => {
    const user = userEvent.setup({ delay: null });
    const sent = serveRules();

    await renderDialog();
    await user.click(screen.getByRole('button', { name: 'Правило дня' }));
    const form = await screen.findByRole('dialog', { name: 'Новое правило дня' });
    const create = within(form).getByRole('button', { name: 'Создать' });

    // AC-17: «Создать» waits for the Tag and a weekday or «Начало»; «Конец» for «Начало».
    expect(create).toBeDisabled();
    expect(within(form).getByRole('button', { name: 'Конец' })).toBeDisabled();

    await user.type(within(form).getByRole('combobox', { name: 'Тег' }), 'дом{Enter}');

    expect(within(form).getByText('дом')).toBeInTheDocument();
    expect(create).toBeDisabled();

    await user.click(within(form).getByRole('checkbox', { name: 'Сб' }));
    expect(create).toBeEnabled();

    await user.type(within(form).getByRole('textbox', { name: 'Своё время на задачи' }), '0');
    await user.click(create);

    await waitFor(() => {
      expect(sent.created).toEqual([{ tagId: 3, weekdays: [6], capacityMinutes: 0 }]);
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Новое правило дня' })).toBeNull();
    });
    expect(sent.tags).toEqual([]);
  });

  it('a start date alone enables create and the end', async () => {
    const user = userEvent.setup({ delay: null });
    serveRules();

    await renderDialog();
    await user.click(screen.getByRole('button', { name: 'Правило дня' }));
    const form = await screen.findByRole('dialog', { name: 'Новое правило дня' });

    await user.type(within(form).getByRole('combobox', { name: 'Тег' }), 'дача{Enter}');
    await user.click(within(form).getByRole('button', { name: 'Начало' }));
    await user.click(await screen.findByRole('button', { name: '20 октября 2026' }));

    expect(within(form).getByRole('button', { name: 'Конец' })).toBeEnabled();
    expect(within(form).getByRole('button', { name: 'Создать' })).toBeEnabled();
  });

  it('enter on a new name creates the tag', async () => {
    const user = userEvent.setup({ delay: null });
    const sent = serveRules();

    await renderDialog();
    await user.click(screen.getByRole('button', { name: 'Правило дня' }));
    const form = await screen.findByRole('dialog', { name: 'Новое правило дня' });

    // AC-17, 12.1 #19: Enter on «отпуск» creates the Tag and selects it.
    await user.type(within(form).getByRole('combobox', { name: 'Тег' }), 'отпуск{Enter}');

    await waitFor(() => {
      expect(sent.tags).toEqual([{ name: 'отпуск' }]);
    });
    expect(await within(form).findByText('отпуск')).toBeInTheDocument();

    await user.click(within(form).getByRole('checkbox', { name: 'Пн' }));
    await user.click(within(form).getByRole('button', { name: 'Создать' }));

    await waitFor(() => {
      expect(sent.created).toEqual([{ tagId: 9, weekdays: [1] }]);
    });
  });

  it('an invalid own capacity sends nothing', async () => {
    const user = userEvent.setup({ delay: null });
    const sent = serveRules();

    await renderDialog();
    await user.click(screen.getByRole('button', { name: 'Правило дня' }));
    const form = await screen.findByRole('dialog', { name: 'Новое правило дня' });

    await user.type(within(form).getByRole('combobox', { name: 'Тег' }), 'дом{Enter}');
    await user.click(within(form).getByRole('checkbox', { name: 'Сб' }));
    await user.type(within(form).getByRole('textbox', { name: 'Своё время на задачи' }), '25 ч');
    await user.click(within(form).getByRole('button', { name: 'Создать' }));

    expect(within(form).getByText('Введите время, например 1ч 30м')).toBeInTheDocument();
    expect(sent.created).toEqual([]);
  });

  it('a 400 shows the field errors', async () => {
    const user = userEvent.setup({ delay: null });
    serveRules(() =>
      HttpResponse.json(
        {
          type: 'about:blank',
          title: 'Bad',
          status: 400,
          code: 'validation_failed',
          errors: { weekdays: 'out_of_range' },
        },
        { status: 400 },
      ),
    );

    await renderDialog();
    await user.click(screen.getByRole('button', { name: 'Правило дня' }));
    const form = await screen.findByRole('dialog', { name: 'Новое правило дня' });

    await user.type(within(form).getByRole('combobox', { name: 'Тег' }), 'дом{Enter}');
    await user.click(within(form).getByRole('checkbox', { name: 'Сб' }));
    await user.click(within(form).getByRole('button', { name: 'Создать' }));

    expect(await within(form).findByText('Недопустимое значение')).toBeInTheDocument();
    expect(editor('Новое правило дня')).toBeInTheDocument();
  });

  it('edits and deletes a rule', async () => {
    const user = userEvent.setup({ delay: null });
    const sent = serveRules();

    await renderDialog();

    // AC-18: «выходной» to «Сб» only sends the weekdays and nothing else (A-7).
    await user.click(within(ruleRow('выходной')).getByRole('button', { name: 'Изменить' }));
    const form = await screen.findByRole('dialog', { name: 'Правило дня' });

    await user.click(within(form).getByRole('checkbox', { name: 'Вс' }));
    await user.click(within(form).getByRole('button', { name: 'Сохранить' }));

    await waitFor(() => {
      expect(sent.patches).toEqual([{ id: 2, body: { weekdays: [6] } }]);
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Правило дня' })).toBeNull();
    });

    // The trash asks «Удалить правило?»; «Удалить» sends `deleteDayRule`.
    await user.click(within(ruleRow('дача')).getByRole('button', { name: 'Удалить' }));
    const question = await screen.findByText('Удалить правило?');
    const confirm = question.parentElement as HTMLElement;

    await user.click(within(confirm).getByRole('button', { name: 'Удалить' }));

    await waitFor(() => {
      expect(sent.deletes).toEqual([3]);
    });
  });

  it('an unchanged rule sends nothing', async () => {
    const user = userEvent.setup({ delay: null });
    const sent = serveRules();

    await renderDialog();
    await user.click(within(ruleRow('дача')).getByRole('button', { name: 'Изменить' }));
    const form = await screen.findByRole('dialog', { name: 'Правило дня' });

    await user.click(within(form).getByRole('button', { name: 'Сохранить' }));

    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Правило дня' })).toBeNull();
    });
    expect(sent.patches).toEqual([]);
  });
});
