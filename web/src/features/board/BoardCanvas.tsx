import {
  type CollisionDetection,
  closestCenter,
  closestCorners,
  DndContext,
  type DragEndEvent,
  type DragOverEvent,
  DragOverlay,
  type DragStartEvent,
  type UniqueIdentifier,
} from '@dnd-kit/core';
import { arrayMove, horizontalListSortingStrategy, SortableContext } from '@dnd-kit/sortable';
import { useCallback, useState } from 'react';
import type { Board, Card as CardModel, Column as ColumnModel } from '../../api/gen/model';
import { useDndSensors } from '../../lib/dnd';
import { useIsDesktop } from '../../lib/useIsDesktop';
import { useIsMobile } from '../../lib/useIsMobile';
import { computeMove } from '../projects/reorder';
import { AddColumn } from './AddColumn';
import classes from './board.module.css';
import type { BoardFilterResult } from './boardFilter';
import { CARD_ID_PREFIX, CARD_OVERLAY_PREFIX, Card } from './Card';
import { Column } from './Column';
import { MobileBoard } from './MobileBoard';
import { dropTarget } from './moveCard';
import { useColumnMutations } from './useColumnMutations';
import { useMoveCard } from './useMoveCard';

/** The id prefix of a sortable Column. */
const COLUMN_ID_PREFIX = 'column-';

/**
 * BoardCanvas is the Board canvas of brief 7.1: the Columns of the Project in
 * one row, 12 px apart, with the ghost column after the last one. The canvas
 * scrolls horizontally and each Column scrolls its own Cards. This is the one
 * `DndContext` of the Board (A-14.8, D10): it holds the Columns of 012 and the
 * Cards of 014, which share the sensors of 010 and the four handlers below.
 * With a `filter` (020) every Column draws only its visible Cards and its
 * shown-of-total count, and drag & drop is off for the whole Board (P-5, P-12).
 */
export function BoardCanvas({
  board,
  filter = null,
}: {
  board: Board;
  filter?: BoardFilterResult | null;
}) {
  const isDesktop = useIsDesktop();
  const isMobile = useIsMobile();
  const sensors = useDndSensors();
  const handleColumnDragEnd = useColumnDrag(board);
  const { move } = useMoveCard(board.project.id);
  // The Board the canvas draws while a Card is in the air: the server answer
  // stays untouched, so a failed drag starts from a clean Board (A-14.8).
  const [previewCards, setPreviewCards] = useState<CardModel[] | null>(null);
  const [activeCardId, setActiveCardId] = useState<number | null>(null);

  // Below 48em a Card moves through its ⋯ menu only (P-19), and while a search
  // or a filter is active the Board is off limits to drag & drop too (P-5).
  const dragDisabled = !isDesktop || filter !== null;
  const cards = previewCards ?? board.cards;
  const visibleCards =
    filter === null ? cards : cards.filter((card) => filter.visibleIds.has(card.id));
  const cardsByColumn = groupCards(visibleCards);
  const activeCard = cards.find((card) => card.id === activeCardId) ?? null;

  const collisionDetection = useCallback<CollisionDetection>((args) => {
    if (cardNumberOf(args.active.id) === null) {
      return closestCenter(args);
    }

    return closestCorners({
      ...args,
      droppableContainers: args.droppableContainers.filter((container) =>
        isCardArea(container.data.current),
      ),
    });
  }, []);

  /**
   * renderColumn is the one Column of the Board: the desktop row and the mobile
   * tab panel both draw it with exactly these props, so a Column keeps its
   * visible Cards, its filtered count and its quick add on both widths.
   */
  function renderColumn(column: ColumnModel, layout: 'desktop' | 'mobile') {
    return (
      <Column
        column={column}
        columns={board.columns}
        cards={cardsByColumn.get(column.id) ?? []}
        dragDisabled={dragDisabled}
        layout={layout}
        filterCount={
          filter === null
            ? undefined
            : {
                shown: filter.shownByColumn.get(column.id) ?? 0,
                total: filter.totalByColumn.get(column.id) ?? 0,
              }
        }
      />
    );
  }

  function clearDrag() {
    setActiveCardId(null);
    setPreviewCards(null);
  }

  function startDrag(event: DragStartEvent) {
    if (cardNumberOf(event.active.id) === null) {
      return;
    }

    setActiveCardId(cardNumberOf(event.active.id));
    setPreviewCards(board.cards);
  }

  /** While the pointer is over another Column, that Column shows the Card there. */
  function previewDrag(event: DragOverEvent) {
    const over = event.over;

    if (activeCardId === null || over === null) {
      return;
    }

    const area = over.data.current;

    if (!isCardArea(area)) {
      return;
    }

    const columnId = area.columnId;
    const list = cards.filter((card) => card.columnId === columnId);
    const overCardId = cardNumberOf(over.id);
    const index =
      overCardId === null ? list.length : list.findIndex((card) => card.id === overCardId);

    setPreviewCards(previewOrder(cards, activeCardId, columnId, index, board.columns));
  }

  function finishDrag(event: DragEndEvent) {
    const moved = board.cards.find((card) => card.id === activeCardId);
    const final = cards;

    clearDrag();

    if (moved === undefined || event.over === null) {
      return;
    }

    const over = event.over;
    const sameColumn = over.data.current?.columnId === moved.columnId;
    // Within one Column the drop lands on a Card, so the order of the drop is
    // the plain `arrayMove` of that Column.
    const ordered =
      sameColumn && cardNumberOf(over.id) !== null
        ? reorderInColumn(final, moved, over.id, board.columns)
        : final;
    const columnId = columnOf(ordered, moved.id);
    const order = ordered.filter((card) => card.columnId === columnId).map((card) => card.id);
    const before = board.cards.filter((card) => card.columnId === moved.columnId);
    const index = order.indexOf(moved.id);

    // A drop that keeps both the Column and the index sends nothing (P-5).
    if (columnId === moved.columnId && index === before.findIndex((card) => card.id === moved.id)) {
      return;
    }

    move(moved, dropTarget(order, moved.id, columnId));
  }

  function finishColumnDrag(event: DragEndEvent) {
    clearDrag();
    handleColumnDragEnd(event);
  }

  return (
    <div className={classes.canvas}>
      <DndContext
        sensors={sensors}
        collisionDetection={collisionDetection}
        onDragStart={startDrag}
        onDragOver={previewDrag}
        onDragEnd={(event) => {
          if (cardNumberOf(event.active.id) === null) {
            finishColumnDrag(event);
            return;
          }

          finishDrag(event);
        }}
        onDragCancel={clearDrag}
      >
        <SortableContext
          items={board.columns.map((column) => `${COLUMN_ID_PREFIX}${column.id}`)}
          strategy={horizontalListSortingStrategy}
        >
          {/* P-19, brief 7.6: below 48em one Column at a time, with its tabs.
              The mobile Board stays inside this `DndContext` and this
              `SortableContext`, so the droppable of every Column is the one of
              the Board; `dragDisabled` keeps drag & drop off there. */}
          {isMobile ? (
            <MobileBoard
              key={board.project.id}
              projectId={board.project.id}
              columns={board.columns}
              filter={filter}
              renderColumn={(column) => renderColumn(column, 'mobile')}
            />
          ) : (
            board.columns.map((column) => (
              <Column
                key={column.id}
                column={column}
                columns={board.columns}
                cards={cardsByColumn.get(column.id) ?? []}
                dragDisabled={dragDisabled}
                filterCount={
                  filter === null
                    ? undefined
                    : {
                        shown: filter.shownByColumn.get(column.id) ?? 0,
                        total: filter.totalByColumn.get(column.id) ?? 0,
                      }
                }
              />
            ))
          )}
        </SortableContext>
        <DragOverlay>
          {activeCard === null ? null : (
            <Card
              card={activeCard}
              columns={board.columns}
              columnCardIds={cards
                .filter((card) => card.columnId === activeCard.columnId)
                .map((card) => card.id)}
              dragDisabled
              overlay
            />
          )}
        </DragOverlay>
      </DndContext>
      {/* The ghost column of brief 7.2 belongs to the desktop row; below 48em
          `AddColumnTab` in the tab row is the way to add a Column (7.6). */}
      {isMobile ? null : (
        <AddColumn projectId={board.project.id} columnCount={board.columns.length} />
      )}
    </div>
  );
}

/**
 * useColumnDrag is the drop rule of the Columns of the Board (A-14.8, D10): the
 * handler the `DndContext` gets for a finished Column drag. It reads the Column
 * ids, turns them into the placement of 010's `computeMove` and hands that to
 * the optimistic move, which is also what the ⋯ menu does.
 */
export function useColumnDrag(board: Board): (event: DragEndEvent) => void {
  const { moveColumnOptimistic } = useColumnMutations(board.project.id);
  const columnIds = board.columns.map((column) => column.id);

  return (event) => {
    const active = columnId(event.active.id);
    const over = event.over === null ? null : columnId(event.over.id);

    if (active === null || over === null) {
      return;
    }

    const result = computeMove(columnIds, active, over);

    if (result === null) {
      return;
    }

    moveColumnOptimistic(active, { placement: result.placement, afterColumnId: result.afterId });
  };
}

/** columnId reads the id of a sortable Column; anything else answers null. */
function columnId(value: UniqueIdentifier): number | null {
  const text = String(value);

  if (!text.startsWith(COLUMN_ID_PREFIX)) {
    return null;
  }

  const id = Number(text.slice(COLUMN_ID_PREFIX.length));

  return Number.isNaN(id) ? null : id;
}

/** cardNumberOf reads the id of a sortable Card; the overlay copy is not one. */
function cardNumberOf(value: UniqueIdentifier): number | null {
  const text = String(value);

  if (!text.startsWith(CARD_ID_PREFIX) || text.startsWith(CARD_OVERLAY_PREFIX)) {
    return null;
  }

  const id = text.slice(CARD_ID_PREFIX.length);

  return /^\d+$/.test(id) ? Number(id) : null;
}

/** The data of a droppable a Card may land on: a Card or the list of a Column. */
interface CardArea {
  type: string;
  columnId: number;
}

/** isCardArea answers whether a droppable takes a Card (brief 7.3, A-14.8). */
function isCardArea(data: unknown): data is CardArea {
  if (typeof data !== 'object' || data === null) {
    return false;
  }

  const { type, columnId } = data as Partial<CardArea>;

  return (type === 'card' || type === 'cards') && typeof columnId === 'number';
}

/**
 * previewOrder is the Board the canvas draws while the Card is over another
 * Column: the Card leaves its Column and enters the hovered one at `index`.
 */
function previewOrder(
  cards: CardModel[],
  cardId: number,
  columnId: number,
  index: number,
  columns: ColumnModel[],
): CardModel[] {
  const moved = cards.find((card) => card.id === cardId);

  if (moved === undefined) {
    return cards;
  }

  const byColumn = groupCards(cards.filter((card) => card.id !== cardId));
  const list = byColumn.get(columnId) ?? [];

  list.splice(Math.min(Math.max(index, 0), list.length), 0, moved);

  return flatten(byColumn, columns);
}

/** reorderInColumn moves one Card to the place of another within one Column. */
function reorderInColumn(
  cards: CardModel[],
  moved: CardModel,
  overId: UniqueIdentifier,
  columns: ColumnModel[],
): CardModel[] {
  const over = cardNumberOf(overId);
  const list = cards.filter((card) => card.columnId === moved.columnId);
  const from = list.findIndex((card) => card.id === moved.id);
  const to = list.findIndex((card) => card.id === over);

  if (from === -1 || to === -1) {
    return cards;
  }

  const byColumn = groupCards(cards);
  byColumn.set(moved.columnId, arrayMove(list, from, to));

  return flatten(byColumn, columns);
}

/** columnOf answers the Column the Card is in, or -1 when it is gone. */
function columnOf(cards: CardModel[], cardId: number): number {
  return cards.find((card) => card.id === cardId)?.columnId ?? -1;
}

/** flatten puts the Columns in Board order, each with its own Cards in order. */
function flatten(byColumn: Map<number, CardModel[]>, columns: ColumnModel[]): CardModel[] {
  return columns.flatMap((column) => byColumn.get(column.id) ?? []);
}

/** groupCards groups the Cards of the Board by Column and keeps the API order. */
function groupCards(cards: CardModel[]): Map<number, CardModel[]> {
  const byColumn = new Map<number, CardModel[]>();

  for (const card of cards) {
    const list = byColumn.get(card.columnId);

    if (list === undefined) {
      byColumn.set(card.columnId, [card]);
    } else {
      list.push(card);
    }
  }

  return byColumn;
}
