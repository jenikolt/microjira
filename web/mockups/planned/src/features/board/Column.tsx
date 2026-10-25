import { useDroppable } from '@dnd-kit/core';
import { SortableContext, useSortable, verticalListSortingStrategy } from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import { Text, TextInput, Tooltip } from '@mantine/core';
import type { Card as CardModel, Column as ColumnModel } from '@product/api/gen/model';
import classes from '@product/features/board/board.module.css';
import { QuickAdd } from '@product/features/board/QuickAdd';
import {
  COLUMN_NAME_MAX_LENGTH,
  useColumnMutations,
} from '@product/features/board/useColumnMutations';
import { sortableTransition, useReducedMotion } from '@product/theme/motion';
import { CircleCheck, Inbox } from 'lucide-react';
import { useState } from 'react';
import type { PlannedColumn } from '../../../api/plan';
import { t } from '../../i18n/t';
import { CARD_ID_PREFIX, Card } from './Card';
import { ColumnMenu } from './ColumnMenu';
import poolClasses from './PoolIcon.module.css';

/*
 * The planned Column (ADR 0008): the product Column of `web/src` plus the
 * phase C1 Pool icon of P-3 and brief 7.2 (task 047) in the place of the Final
 * icon. A Column without the planned `isPool` looks as before (brief §14 rule 5).
 */

/** The id of the droppable Card list of a Column; an empty Column takes a drop too. */
export const CARDS_ID_PREFIX = 'cards-';

interface ColumnProps {
  column: PlannedColumn;
  columns: ColumnModel[];
  cards: CardModel[];
  /**
   * Drag & drop of this Column header and of its Cards is off: below 48em, or
   * while a search or a filter is active (P-5, A-14.8). The Board canvas owns
   * the rule.
   */
  dragDisabled: boolean;
  /** While a search or a filter hides Cards: the count reads shown of total. */
  filterCount?: { shown: number; total: number };
  /**
   * The layout of the Column (brief 7.2, 7.6): `desktop` is the 300 px box of
   * the Board row; `mobile` is the full-width Column of the one shown tab, 16 px
   * side padding, a 36 px header without the count. Everything else — the Card
   * list, the droppable, the ⋯ menu, the quick add — is the same on both.
   */
  layout?: 'desktop' | 'mobile';
}

/**
 * Column is one Column of the Board (P-3, brief 7.2): the header with the name,
 * the Task count, the Final icon and the ⋯ menu, then its Cards with 6 px
 * between them and the quick add under the last one. An empty Column is its
 * header and the quick add. The Card list is the droppable of A-14.8, so a Card
 * drops into an empty Column as well; the header is the drag surface of the
 * Column, so Space on the ⋯ button or in the rename input never starts a drag,
 * and the Column does not drag while the rename input is open. 030 wraps this in
 * the mobile Column tabs.
 */
export function Column({
  column,
  columns,
  cards,
  dragDisabled,
  filterCount,
  layout = 'desktop',
}: ColumnProps) {
  const { renameColumn } = useColumnMutations(column.projectId);
  const [renaming, setRenaming] = useState(false);
  const [name, setName] = useState(column.name);
  const [error, setError] = useState<string | null>(null);
  const reducedMotion = useReducedMotion();

  const {
    attributes,
    listeners,
    setNodeRef,
    setActivatorNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({
    id: `column-${column.id}`,
    disabled: dragDisabled || renaming,
    // Brief §16: a Column reorder slides on `ease.inOut`.
    transition: sortableTransition(reducedMotion),
  });

  // The mobile Column of brief 7.6 is remounted per shown tab (`key`), so the
  // rename state never carries a name from another Column.
  const { setNodeRef: setListRef } = useDroppable({
    id: `${CARDS_ID_PREFIX}${column.id}`,
    data: { type: 'cards', columnId: column.id },
  });
  const cardIds = cards.map((card) => card.id);

  function startRename() {
    setName(column.name);
    setError(null);
    setRenaming(true);
  }

  function cancelRename() {
    setRenaming(false);
    setName(column.name);
    setError(null);
  }

  function save(trimmed: string) {
    if (trimmed === column.name) {
      cancelRename();
      return;
    }

    renameColumn(column.id, trimmed, {
      onSuccess: () => setRenaming(false),
      onNameTaken: () => setError(t('board.column.nameTaken')),
    });
  }

  /** Enter: an empty name does nothing, an unchanged one only leaves the input. */
  function submit() {
    const trimmed = name.trim();

    if (trimmed === '') {
      return;
    }

    save(trimmed);
  }

  /** A blur with an empty value restores the name; otherwise it saves (brief 7.2). */
  function blur() {
    const trimmed = name.trim();

    if (trimmed === '') {
      cancelRename();
      return;
    }

    save(trimmed);
  }

  return (
    <section
      ref={setNodeRef}
      className={layout === 'mobile' ? `${classes.column} ${classes.columnMobile}` : classes.column}
      aria-label={column.name}
      style={{
        transform: CSS.Transform.toString(transform),
        transition,
        opacity: isDragging ? 0.5 : undefined,
      }}
    >
      <div
        ref={setActivatorNodeRef}
        className={
          layout === 'mobile'
            ? `${classes.columnHeader} ${classes.columnHeaderMobile}`
            : classes.columnHeader
        }
        {...attributes}
        {...listeners}
      >
        {renaming ? (
          <TextInput
            className={classes.columnNameInput}
            size="xs"
            value={name}
            onChange={(event) => {
              setName(event.currentTarget.value);
              setError(null);
            }}
            onKeyDown={(event) => {
              if (event.key === 'Enter') {
                submit();
              }

              if (event.key === 'Escape') {
                cancelRename();
              }
            }}
            onBlur={blur}
            error={error}
            maxLength={COLUMN_NAME_MAX_LENGTH}
            aria-label={t('board.column.rename')}
            autoFocus
            onFocus={(event) => event.currentTarget.select()}
          />
        ) : (
          // Mantine's Text rule loads after the module and resets size and weight.
          <Text fz="md" lh="md" fw={600} className={classes.columnName}>
            {column.name}
          </Text>
        )}
        {/* brief 7.6: on mobile the count lives on the Column's tab. */}
        {layout === 'mobile' ? null : (
          <Text fz="sm" lh="sm" className={classes.columnCount}>
            {filterCount === undefined
              ? column.taskCount
              : t('board.filter.countOf', { shown: filterCount.shown, total: filterCount.total })}
          </Text>
        )}
        {column.isFinal ? (
          <Tooltip label={t('board.column.finalTooltip')}>
            <span className={classes.finalIcon}>
              <CircleCheck size={14} />
            </span>
          </Tooltip>
        ) : null}
        {/* Phase C1: a Column is never both a Final and a Pool column (P-3). */}
        {column.isPool === true ? (
          <Tooltip label={t('board.column.poolTooltip')}>
            <span className={poolClasses.poolIcon}>
              <Inbox size={14} />
            </span>
          </Tooltip>
        ) : null}
        <span className={classes.headerSpacer} />
        <ColumnMenu column={column} columns={columns} onRename={startRename} />
      </div>
      <div
        ref={setListRef}
        className={
          layout === 'mobile' ? `${classes.cardList} ${classes.cardListMobile}` : classes.cardList
        }
      >
        <SortableContext
          items={cardIds.map((id) => `${CARD_ID_PREFIX}${id}`)}
          strategy={verticalListSortingStrategy}
        >
          {cards.map((card) => (
            <Card
              key={card.id}
              card={card}
              columns={columns}
              columnCardIds={cardIds}
              dragDisabled={dragDisabled}
            />
          ))}
        </SortableContext>
        <QuickAdd projectId={column.projectId} columnId={column.id} />
      </div>
    </section>
  );
}
