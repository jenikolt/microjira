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
function serveTags(patchAnswer?: () => Response): Sent {
  const sent: Sent = { patches: [], deletes: [] };

  server.use(
    http.get('/api/v1/tags', () => HttpResponse.json(tags)),
    http.patch('/api/v1/tags/:tagId', async ({ request, params }) => {
      const id = Number(params.tagId);
      const body = (await request.json()) as TagPatch;

      sent.patches.push({ id, body });

      if (patchAnswer !== undefined) {
        return patchAnswer();
      }

      const tag = tags.find((item) => item.id === id) as Tag;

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
async function renderSection(): Promise<void> {
  renderRoute('/settings');

  // The page waits for the settings and the Tags; a loaded suite is slow.
  await screen.findByRole('heading', { level: 2, name: 'Теги' }, { timeout: 5000 });
  await waitFor(
    () => {
      expect(document.querySelectorAll('[data-tag-row]')).toHaveLength(tags.length);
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
});
