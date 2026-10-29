import { describe, expect, it } from 'vitest';
import type { Column, Project } from '../../api/gen/model';
import { defaultTargetColumnId, otherProjects } from './moveToProjectDefaults';

/** One Project of the sidebar (P-2); `position` decides the sidebar order. */
function project(id: number, name: string, position: number): Project {
  return {
    id,
    name,
    description: '',
    color: 'blue',
    position,
    overdueCount: 0,
    createdAt: 1,
    updatedAt: 1,
  };
}

/** One Column of a Board (P-3); `position` decides the Board order. */
function column(
  id: number,
  projectId: number,
  name: string,
  position: number,
  isFinal = false,
  isPool = false,
): Column {
  return {
    id,
    projectId,
    name,
    isFinal,
    position,
    taskCount: 0,
    archivedCount: 0,
    isPool,
    finalKind: isFinal ? (name === 'Отменено' ? 'cancellation' : 'completion') : null,
  };
}

/** The three Projects of the seed, in the sidebar order of seed.md. */
const home = project(1, 'Дом', 0);
const work = project(2, 'Работа', 1);
const repair = project(3, 'Ремонт', 2);

/** The Columns of «Работа» (seed.md): six, «Готово» and «Отменено» are Final. */
const workColumns: Column[] = [
  column(21, 2, 'Бэклог', 0, false, true),
  column(22, 2, 'Сделать', 1),
  column(23, 2, 'В работе', 2),
  column(24, 2, 'На проверке', 3),
  column(25, 2, 'Готово', 4, true),
  column(26, 2, 'Отменено', 5, true),
];

/** The Columns of «Ремонт» (seed.md): one Final column, «Готово». */
const repairColumns: Column[] = [
  column(31, 3, 'Идеи', 0),
  column(32, 3, 'Закупка', 1),
  column(33, 3, 'Работы', 2),
  column(34, 3, 'Готово', 3, true),
];

/** The Columns of «Дом» (seed.md): three, «Готово» is Final. */
const homeColumns: Column[] = [
  column(11, 1, 'Сделать', 0, false, true),
  column(12, 1, 'В работе', 1),
  column(13, 1, 'Готово', 2, true),
];

describe('moveToProjectDefaults', () => {
  it('other projects and default column', () => {
    // AC-7: the current Project is dropped and the order is `position`.
    expect(otherProjects([home, work, repair], work.id).map((item) => item.name)).toEqual([
      'Дом',
      'Ремонт',
    ]);

    // The API order is not trusted; `position` decides.
    expect(otherProjects([repair, work, home], home.id).map((item) => item.name)).toEqual([
      'Работа',
      'Ремонт',
    ]);

    // One Project only: nothing to choose (brief 9.1 disables the item then).
    expect(otherProjects([home], home.id)).toEqual([]);
    expect(otherProjects([], home.id)).toEqual([]);

    // A Task that is not Completed takes the first Column of the target.
    expect(defaultTargetColumnId(homeColumns, false)).toBe(11);
    expect(defaultTargetColumnId(workColumns, false)).toBe(21);

    // A Completed Task takes the first *Final* column, in Board order: «Готово»,
    // not «Отменено» (P-14, P-16.4).
    expect(defaultTargetColumnId(workColumns, true)).toBe(25);
    expect(defaultTargetColumnId(repairColumns, true)).toBe(34);
    expect(defaultTargetColumnId(homeColumns, true)).toBe(13);

    // Without a Final column a Completed Task takes the first Column too.
    const openColumns = [column(41, 4, 'Идеи', 0), column(42, 4, 'Работы', 1)];

    expect(defaultTargetColumnId(openColumns, true)).toBe(41);

    // A Project without a Column has no default.
    expect(defaultTargetColumnId([], false)).toBeNull();
    expect(defaultTargetColumnId([], true)).toBeNull();
  });

  it('prefers a completion column', () => {
    const kind = (item: Column, finalKind: Column['finalKind']): Column => ({ ...item, finalKind });
    const open = column(51, 5, 'A', 0);
    const cancelled = kind(column(52, 5, 'Отменено', 1, true), 'cancellation');
    const done = kind(column(53, 5, 'Готово', 2, true), 'completion');

    // AC-3 (P-6, P-14): a cancellation column before it does not win.
    expect(defaultTargetColumnId([kind(open, null), cancelled, done], true)).toBe(53);

    // Only cancellation columns: the first of them.
    const cancelledToo = kind(column(54, 5, 'Отклонено', 2, true), 'cancellation');

    expect(defaultTargetColumnId([kind(open, null), cancelled, cancelledToo], true)).toBe(52);

    // No Final column: the first Column.
    expect(defaultTargetColumnId([kind(open, null), kind(column(55, 5, 'B', 1), null)], true)).toBe(
      51,
    );

    // A Task that is not Completed: the first Column.
    expect(defaultTargetColumnId([kind(open, null), cancelled, done], false)).toBe(51);
  });
});
