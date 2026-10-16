import type { Board, Card as CardModel } from '../../api/gen/model';
import { AddColumn } from './AddColumn';
import classes from './board.module.css';
import { Column } from './Column';

/**
 * BoardCanvas is the Board canvas of brief 7.1: the Columns of the Project in
 * one row, 12 px apart, with the ghost column after the last one. The canvas
 * scrolls horizontally and each Column scrolls its own Cards. The one
 * `DndContext` of the Board lives here from Part B on (A-14.8, D10); 014 adds
 * the Cards to it and 030 reads it for the mobile tabs.
 */
export function BoardCanvas({ board }: { board: Board }) {
  const cardsByColumn = groupCards(board.cards);

  return (
    <div className={classes.canvas}>
      {board.columns.map((column) => (
        <Column
          key={column.id}
          column={column}
          columns={board.columns}
          cards={cardsByColumn.get(column.id) ?? []}
        />
      ))}
      <AddColumn projectId={board.project.id} columnCount={board.columns.length} />
    </div>
  );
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
