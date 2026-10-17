import { closestCenter, DndContext, type DragEndEvent, type UniqueIdentifier } from '@dnd-kit/core';
import { horizontalListSortingStrategy, SortableContext } from '@dnd-kit/sortable';
import type { Board, Card as CardModel } from '../../api/gen/model';
import { useDndSensors } from '../../lib/dnd';
import { computeMove } from '../projects/reorder';
import { AddColumn } from './AddColumn';
import classes from './board.module.css';
import { Column } from './Column';
import { useColumnMutations } from './useColumnMutations';

/** The id prefix of a sortable Column; 014 adds `card-` to the same context. */
const COLUMN_ID_PREFIX = 'column-';

/**
 * BoardCanvas is the Board canvas of brief 7.1: the Columns of the Project in
 * one row, 12 px apart, with the ghost column after the last one. The canvas
 * scrolls horizontally and each Column scrolls its own Cards. This is the one
 * `DndContext` of the Board (A-14.8, D10): 014 adds the Cards to it and 030
 * reads it for the mobile tabs.
 */
export function BoardCanvas({ board }: { board: Board }) {
  const sensors = useDndSensors();
  const handleDragEnd = useColumnDrag(board);
  const cardsByColumn = groupCards(board.cards);

  return (
    <div className={classes.canvas}>
      <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={handleDragEnd}>
        <SortableContext
          items={board.columns.map((column) => `${COLUMN_ID_PREFIX}${column.id}`)}
          strategy={horizontalListSortingStrategy}
        >
          {board.columns.map((column) => (
            <Column
              key={column.id}
              column={column}
              columns={board.columns}
              cards={cardsByColumn.get(column.id) ?? []}
            />
          ))}
        </SortableContext>
      </DndContext>
      <AddColumn projectId={board.project.id} columnCount={board.columns.length} />
    </div>
  );
}

/**
 * useColumnDrag is the drop rule of the Board (A-14.8, D10): the one handler the
 * `DndContext` gets on `onDragEnd`. It reads the Column ids of a finished drag,
 * turns them into the placement of 010's `computeMove` and hands that to the
 * optimistic move, which is also what the ⋯ menu does.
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
