import { Box, Button, Scroller, Tabs, TextInput } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { errorMessage } from '@product/api/errors';
import { ApiError } from '@product/api/fetcher';
import { getGetBoardQueryKey } from '@product/api/gen/endpoints/board/board';
import { useCreateColumn } from '@product/api/gen/endpoints/columns/columns';
import classes from '@product/features/board/board.module.css';
import type { BoardFilterResult } from '@product/features/board/boardFilter';
import { COLUMN_LIMIT, COLUMN_NAME_MAX_LENGTH } from '@product/features/board/useColumnMutations';
import { useQueryClient } from '@tanstack/react-query';
import { CircleCheck, Inbox, Plus } from 'lucide-react';
import { type ReactNode, useEffect, useRef, useState } from 'react';
import type { PlannedColumn } from '../../../api/plan';
import { t } from '../../i18n/t';

/*
 * The planned mobile Board (ADR 0008): the product tabs of `web/src` plus the
 * phase C1 Pool icon of brief 7.6 (task 047) on the tab of a Pool column. A
 * Column without the planned `isPool` looks as before (brief §14 rule 5).
 */

/**
 * The `Scroller` controls of Mantine carry English aria-labels (brief §15) and
 * no Russian copy is approved for them, so they are hidden from assistive
 * technology and take no width: the tab row uses the whole frame. The tabs stay
 * keyboard reachable through the arrow keys of `Tabs`.
 */
const HIDDEN_CONTROLS = { 'aria-hidden': true, tabIndex: -1, style: { width: 0 } } as const;

interface MobileBoardProps {
  projectId: number;
  /** The Columns of the Board, in Board order. */
  columns: PlannedColumn[];
  /** The filtered counts of 020; `null` = no search and no filter. */
  filter: BoardFilterResult | null;
  /** One Column of the Board, with the props the desktop row passes for it. */
  renderColumn: (column: PlannedColumn) => ReactNode;
}

/**
 * MobileBoard is the Board below 48em (P-19, brief 7.6): the Column tabs in a
 * `Scroller`, the tab `board.column.add` after them, and the one shown Column
 * under the tabs. It is rendered inside the one `DndContext` of the Board and
 * inside the Column `SortableContext` of 012, so a Card keeps the droppable of
 * its Column even though drag & drop is off there (A-14.8); `renderColumn` is
 * how the canvas hands over a Column with exactly the props the desktop row
 * gives it.
 *
 * The first Column is shown first (brief 7.6). A selection is kept by id: a
 * Column that leaves the Board — deleted, or the Project changed — falls back
 * to the first one.
 */
export function MobileBoard({ projectId, columns, filter, renderColumn }: MobileBoardProps) {
  const [selectedId, setSelectedId] = useState<number | null>(null);
  const root = useRef<HTMLDivElement>(null);
  const selected = columns.find((column) => column.id === selectedId);
  const shown = selected ?? columns[0];
  const shownId = shown?.id;

  // The `Scroller` may clip the selected tab: after a programmatic selection
  // (a new Column becomes the shown one) it is brought into view (brief 7.6).
  // `shownId` is the whole point of the effect, so it is listed although the
  // body only reads it through `root`.
  // biome-ignore lint/correctness/useExhaustiveDependencies: the effect follows the shown tab.
  useEffect(() => {
    const tab = root.current?.querySelector('[role="tab"][aria-selected="true"]');

    tab?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
  }, [shownId]);

  if (shown === undefined) {
    return null;
  }

  return (
    <Tabs
      ref={root}
      className={classes.mobileBoard}
      variant="default"
      value={String(shown.id)}
      onChange={(value) => {
        if (value !== null) {
          setSelectedId(Number(value));
        }
      }}
      keepMounted={false}
      // brief 7.6 / frame 21 M: 0 14 tabs and a quiet hover; the row line is
      // `mobileTabs`.
      styles={{
        root: { '--tab-hover-color': 'var(--mj-hover)' },
        list: { flexWrap: 'nowrap' },
        tab: { height: 40, padding: '0 14px' },
      }}
    >
      <Scroller
        classNames={{ content: classes.mobileTabsContent }}
        className={classes.mobileTabs}
        startControlProps={HIDDEN_CONTROLS}
        endControlProps={HIDDEN_CONTROLS}
      >
        <Tabs.List className={classes.mobileTabsList}>
          {columns.map((column) => {
            const count =
              filter === null
                ? String(column.taskCount)
                : t('board.filter.countOf', {
                    shown: filter.shownByColumn.get(column.id) ?? 0,
                    total: filter.totalByColumn.get(column.id) ?? 0,
                  });

            return (
              // brief 7.6 draws the name, the count and the Final icon next to
              // one another; the accessible name joins the first two with a
              // space, so a screen reader does not run them into one word. The
              // Final icon is `aria-hidden` and adds nothing.
              <Tabs.Tab
                key={column.id}
                value={String(column.id)}
                aria-label={`${column.name} ${count}`}
              >
                <span className={classes.mobileTab}>
                  {column.name}
                  <span className={classes.mobileTabCount}>{count}</span>
                  {column.isFinal ? (
                    <CircleCheck size={14} color="var(--mj-final)" aria-hidden />
                  ) : null}
                  {column.isPool === true ? (
                    <Inbox size={14} color="var(--mantine-color-dimmed)" aria-hidden />
                  ) : null}
                </span>
              </Tabs.Tab>
            );
          })}
        </Tabs.List>
        {/* Inside the same `Scroller` as the tab list, so the two sit in one
            row (brief 7.6). It is not a `Tabs.Tab` and not inside the list: a
            non-tab element inside `role="tablist"` breaks the tab pattern. */}
        <AddColumnTab
          projectId={projectId}
          columnCount={columns.length}
          onCreated={setSelectedId}
        />
      </Scroller>
      <Tabs.Panel className={classes.mobilePanel} value={String(shown.id)}>
        {/* The key remounts the Column with the tab, so no form state of the
            previous Column survives the switch. */}
        <Box key={shown.id}>{renderColumn(shown)}</Box>
      </Tabs.Panel>
    </Tabs>
  );
}

interface AddColumnTabProps {
  projectId: number;
  columnCount: number;
  /** The new Column becomes the shown one (brief 7.6). */
  onCreated: (columnId: number) => void;
}

/**
 * AddColumnTab is the `board.column.add` item of the mobile tab row (P-3, brief
 * 7.6): a plus and the label, in the same `Scroller` as the tabs. It hides at
 * the 20-Column limit. A click opens the name input, Enter adds the Column at
 * the end and selects its tab, Esc closes the input, and a blur closes it only
 * when it is empty (012's rule for the ghost column).
 */
export function AddColumnTab({ projectId, columnCount, onCreated }: AddColumnTabProps) {
  const queryClient = useQueryClient();
  const [opened, setOpened] = useState(false);
  const [name, setName] = useState('');
  const [error, setError] = useState<string | null>(null);
  // The ref is declared before the early return of the 20-Column limit, so the
  // hook order is the same on every render.
  const creating = useRef(false);

  // 012's `createColumn` writes the name and the Board of the Project; here the
  // answer is read too, because the new Column becomes the shown tab, so the
  // call is made through the generated hook of the same operation. The 409
  // `name_taken` goes back into the input (D4), every other failure is the A-7
  // notification of brief 7.2.
  const create = useCreateColumn({
    mutation: {
      onSuccess: () => {
        void queryClient.invalidateQueries({ queryKey: getGetBoardQueryKey(projectId) });
      },
      onError: (failure) => {
        if (failure instanceof ApiError && failure.code === 'name_taken') {
          setError(t('board.column.nameTaken'));
          return;
        }

        notifications.show({ color: 'red', message: errorMessage(failure) });
      },
      onSettled: () => {
        creating.current = false;
      },
    },
  });

  if (columnCount >= COLUMN_LIMIT) {
    return null;
  }

  function close() {
    setOpened(false);
    setName('');
    setError(null);
  }

  function add() {
    const trimmed = name.trim();

    // A second Enter while the first request is in the air is ignored.
    if (trimmed === '' || creating.current) {
      return;
    }

    creating.current = true;
    create.mutate(
      { projectId, data: { name: trimmed } },
      {
        onSuccess: (column) => {
          close();
          onCreated(column.id);
        },
      },
    );
  }

  if (!opened) {
    return (
      <Button
        className={classes.mobileTabAdd}
        variant="subtle"
        color="gray"
        size="compact-sm"
        leftSection={<Plus size={14} />}
        onClick={() => setOpened(true)}
      >
        {t('board.column.add')}
      </Button>
    );
  }

  return (
    <TextInput
      className={classes.mobileTabInput}
      size="sm"
      value={name}
      onChange={(event) => {
        setName(event.currentTarget.value);
        setError(null);
      }}
      onKeyDown={(event) => {
        if (event.key === 'Enter') {
          add();
        }

        if (event.key === 'Escape') {
          close();
        }
      }}
      onBlur={() => {
        if (name.trim() === '') {
          close();
        }
      }}
      placeholder={t('board.column.namePlaceholder')}
      aria-label={t('board.column.namePlaceholder')}
      maxLength={COLUMN_NAME_MAX_LENGTH}
      error={error}
      autoFocus
    />
  );
}
