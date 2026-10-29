import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { HttpResponse, http } from 'msw';
import { describe, expect, it } from 'vitest';
import type { Problem, Tag, TagPatch } from '../../api/gen/model';
import seedTags from '../../test/fixtures/tags.json';
import { server } from '../../test/msw/server';
import { renderRoute } from '../../test/render';

/** The seed Tags of seed.md "Tags (phase B)", ids in name order (3 «дом», 5 «нет сил»). */
const tags = seedTags as Tag[];

/** What the Tag writes of one test sent. */
interface Sent {
  patches: { id: number; body: TagPatch }[];
  deletes: number[];
}

/**
 * serveTags answers `listTags` with the seed Tags, records `updateTag` and
 * `deleteTag`, and answers a PATCH with `patchAnswer` when one is given.
 */
function serveTags(patchAnswer?: () => Response, list: Tag[] = tags): Sent {
  const sent: Sent = { patches: [], deletes: [] };

  server.use(
    http.get('/api/v1/tags', () => HttpResponse.json(list)),
    http.patch('/api/v1/tags/:tagId', async ({ request, params }) => {
      const id = Number(params.tagId);
      const body = (await request.json()) as TagPatch;

      sent.patches.push({ id, body });

      if (patchAnswer !== undefined) {
        return patchAnswer();
      }

      const tag = list.find((item) => item.id === id) as Tag;

      return HttpResponse.json({ ...tag, ...body });
    }),
    http.delete('/api/v1/tags/:tagId', ({ params }) => {
      sent.deletes.push(Number(params.tagId));

      return new HttpResponse(null, { status: 204 });
    }),
  );

  return sent;
}

/** row is the Tag row of brief 10.5 for one name. */
function row(name: string): HTMLElement {
  const node = document.querySelector<HTMLElement>(`[data-tag-row="${name}"]`);

  if (node === null) {
    throw new Error(`no Tag row ${name}`);
  }

  return node;
}

/** precedes is true when `first` comes before `second` in the document. */
function precedes(first: Node, second: Node): boolean {
  return (first.compareDocumentPosition(second) & Node.DOCUMENT_POSITION_FOLLOWING) !== 0;
}

/** renderSection opens the Settings page and waits for the Tag rows. */
async function renderSection(count = tags.length): Promise<void> {
  renderRoute('/settings');

  // The page waits for the settings and the Tags; a loaded suite is slow.
  await screen.findByRole('heading', { level: 2, name: 'Теги' }, { timeout: 5000 });
  await waitFor(
    () => {
      expect(document.querySelectorAll('[data-tag-row]')).toHaveLength(count);
    },
    { timeout: 5000 },
  );
}

/**
 * TagsSection is the Settings section «Теги» of P-23 and P-18: the Tag list
 * with its details, the edit dialog of brief 9.19 and the delete of 9.20.
 */
describe('TagsSection', () => {
  it('AC-6 lists the seed Tags with their details', async () => {
    serveTags();
    await renderSection();

    // P-18 order: «Уведомления», then «Теги», then «Архив».
    const section = screen.getByRole('heading', { level: 2, name: 'Теги' });

    expect(precedes(screen.getByRole('heading', { level: 2, name: 'Уведомления' }), section)).toBe(
      true,
    );
    expect(precedes(section, screen.getByRole('heading', { level: 2, name: 'Архив' }))).toBe(true);

    // seed.md "Tags (phase B)": the 8 Tags in name order.
    expect(
      Array.from(document.querySelectorAll('[data-tag-row]')).map((node) =>
        node.getAttribute('data-tag-row'),
      ),
    ).toEqual(['выходной', 'дача', 'дом', 'здоровье', 'нет сил', 'работа', 'спорт', 'тяжёлое']);

    // brief 10.5: the details of the two Tags that have any.
    expect(within(row('здоровье')).getByText('Важность по умолчанию: Высокая')).toBeInTheDocument();
    expect(
      within(row('нет сил')).getByText('Несовместим с тегами: спорт, тяжёлое'),
    ).toBeInTheDocument();
    expect(row('дом').textContent).toBe('дом');
  });

  it('AC-6 edit dialog saves the changed name only', async () => {
    const user = userEvent.setup();
    const sent = serveTags();
    await renderSection();

    await user.click(screen.getByRole('button', { name: 'нет сил' }));

    // brief 9.19: the title, the name, «Нет» and the two incompatible Tags.
    const dialog = await screen.findByRole('dialog', { name: 'Редактировать тег' });
    const name = within(dialog).getByRole('textbox', { name: 'Название' });

    expect(name).toHaveValue('нет сил');
    expect(within(dialog).getByRole('radio', { name: 'Нет' })).toBeChecked();
    expect(
      Array.from(dialog.querySelectorAll('.mantine-Pill-root')).map((pill) => pill.textContent),
    ).toEqual(['спорт', 'тяжёлое']);

    await user.clear(name);
    await user.type(name, 'без сил');
    await user.click(within(dialog).getByRole('button', { name: 'Сохранить' }));

    // A-7: only the changed field goes out.
    await waitFor(() => {
      expect(sent.patches).toEqual([{ id: 5, body: { name: 'без сил' } }]);
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Редактировать тег' })).toBeNull();
    });
  });

  it('AC-6 a taken name shows the field error', async () => {
    const user = userEvent.setup();
    const problem: Problem = {
      type: 'about:blank',
      title: 'name_taken',
      status: 409,
      code: 'name_taken',
    };
    serveTags(() =>
      HttpResponse.json(problem, {
        status: 409,
        headers: { 'Content-Type': 'application/problem+json' },
      }),
    );
    await renderSection();

    await user.click(screen.getByRole('button', { name: 'нет сил' }));

    const dialog = await screen.findByRole('dialog', { name: 'Редактировать тег' });
    const name = within(dialog).getByRole('textbox', { name: 'Название' });

    await user.clear(name);
    await user.type(name, 'Спорт');
    await user.click(within(dialog).getByRole('button', { name: 'Сохранить' }));

    // P-23: the name is unique ignoring case; the error sits under «Название».
    await waitFor(() => {
      expect(name).toHaveAccessibleDescription('Тег с таким названием уже есть');
    });
    expect(name).toHaveAttribute('aria-invalid', 'true');
    expect(screen.getByRole('dialog', { name: 'Редактировать тег' })).toBeInTheDocument();
  });

  it('AC-7 delete asks for a used Tag and deletes an unused one at once', async () => {
    const user = userEvent.setup();
    const sent = serveTags();
    await renderSection();

    // P-23: one/few/many forms of the Task part (seed.md "Tag use (phase B)").
    for (const [tag, text] of [
      ['здоровье', 'Тег используется в 1 задаче. Удалить?'],
      ['тяжёлое', 'Тег используется в 3 задачах. Удалить?'],
    ] as const) {
      await user.click(within(row(tag)).getByRole('button', { name: 'Удалить' }));

      const dialog = await screen.findByRole('dialog');

      expect(within(dialog).getByText(text)).toBeInTheDocument();

      await user.click(within(dialog).getByRole('button', { name: 'Отмена' }));
      await waitFor(() => {
        expect(screen.queryByRole('dialog')).toBeNull();
      });
    }

    expect(sent.deletes).toEqual([]);

    // brief 9.20: «дом» (5 Tasks) asks, and «Удалить» deletes it.
    await user.click(within(row('дом')).getByRole('button', { name: 'Удалить' }));

    const dialog = await screen.findByRole('dialog');

    expect(within(dialog).getByText('Тег используется в 5 задачах. Удалить?')).toBeInTheDocument();

    await user.click(within(dialog).getByRole('button', { name: 'Удалить' }));

    await waitFor(() => {
      expect(sent.deletes).toEqual([3]);
    });
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).toBeNull();
    });

    // «нет сил» is on no Task: it is deleted at once, with no dialog.
    await user.click(within(row('нет сил')).getByRole('button', { name: 'Удалить' }));

    await waitFor(() => {
      expect(sent.deletes).toEqual([3, 5]);
    });
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('the delete question counts the Day rules', async () => {
    const user = userEvent.setup();
    // seed.md "Tag use (phase B)", Tasks / Day rules: «выходной» 1 / 1, «дача»
    // 1 / 1, «работа» 6 / 1; every other Tag is in no Day rule.
    const dayRules: Record<string, number> = { выходной: 1, дача: 1, работа: 1 };
    const withRules = tags.map((tag) => ({ ...tag, dayRuleCount: dayRules[tag.name] ?? 0 }));
    const sent = serveTags(undefined, withRules);
    await renderSection();

    // AC-19: P-23, the Task part and the Day rule part joined with «и».
    for (const [tag, text] of [
      ['работа', 'Тег используется в 6 задачах и 1 правиле дня. Удалить?'],
      ['дача', 'Тег используется в 1 задаче и 1 правиле дня. Удалить?'],
    ] as const) {
      await user.click(within(row(tag)).getByRole('button', { name: 'Удалить' }));

      const dialog = await screen.findByRole('dialog');

      expect(within(dialog).getByText(text)).toBeInTheDocument();

      await user.click(within(dialog).getByRole('button', { name: 'Отмена' }));
      await waitFor(() => {
        expect(screen.queryByRole('dialog')).toBeNull();
      });
    }

    // «спорт» (0 / 0) is deleted at once.
    await user.click(within(row('спорт')).getByRole('button', { name: 'Удалить' }));

    await waitFor(() => {
      expect(sent.deletes).toEqual([7]);
    });
    expect(screen.queryByRole('dialog')).toBeNull();
  });

  it('a Tag in a Day rule only still asks', async () => {
    const user = userEvent.setup();
    // A typed Tag of no seed row: on no Task and in one Day rule.
    const rest: Tag = {
      ...tags[0],
      id: 9,
      name: 'отпуск',
      taskCount: 0,
      dayRuleCount: 1,
    };
    const sent = serveTags(undefined, [...tags, rest]);
    await renderSection(tags.length + 1);

    await user.click(within(row('отпуск')).getByRole('button', { name: 'Удалить' }));

    const dialog = await screen.findByRole('dialog');

    expect(
      within(dialog).getByText('Тег используется в 1 правиле дня. Удалить?'),
    ).toBeInTheDocument();
    expect(sent.deletes).toEqual([]);
  });

  it('AC-4 the delete question names the Cycle mapping last', async () => {
    const user = userEvent.setup();
    // Typed Tags of no seed row (the seed has no Cycle data, P-29): «работа»
    // 6 / 1 with the Cycle mapping, «нет сил» used by the Cycle only, and
    // «дача» 1 / 0 without it.
    const list = tags.map((tag) => {
      switch (tag.name) {
        case 'работа':
          return { ...tag, taskCount: 6, dayRuleCount: 1, usedByCycle: true };
        case 'нет сил':
          return { ...tag, taskCount: 0, dayRuleCount: 0, usedByCycle: true };
        case 'дача':
          return { ...tag, taskCount: 6, dayRuleCount: 1, usedByCycle: false };
        default:
          return { ...tag, dayRuleCount: 0, usedByCycle: false };
      }
    });
    const sent = serveTags(undefined, list);
    await renderSection();

    // P-23 (phase D): «настройках цикла» is the last part, joined with «и».
    for (const [tag, text] of [
      ['работа', 'Тег используется в 6 задачах, 1 правиле дня и настройках цикла. Удалить?'],
      ['нет сил', 'Тег используется в настройках цикла. Удалить?'],
      ['дача', 'Тег используется в 6 задачах и 1 правиле дня. Удалить?'],
    ] as const) {
      await user.click(within(row(tag)).getByRole('button', { name: 'Удалить' }));

      const dialog = await screen.findByRole('dialog');

      expect(within(dialog).getByText(text)).toBeInTheDocument();

      await user.click(within(dialog).getByRole('button', { name: 'Отмена' }));
      await waitFor(() => {
        expect(screen.queryByRole('dialog')).toBeNull();
      });
    }

    expect(sent.deletes).toEqual([]);

    // «спорт» (0 / 0, no Cycle mapping) is deleted at once.
    await user.click(within(row('спорт')).getByRole('button', { name: 'Удалить' }));

    await waitFor(() => {
      expect(sent.deletes).toEqual([7]);
    });
    expect(screen.queryByRole('dialog')).toBeNull();
  });
});
