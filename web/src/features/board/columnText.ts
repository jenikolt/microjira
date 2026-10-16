import type { Column } from '../../api/gen/model';
import { plural } from '../../i18n/plural';
import { ru } from '../../i18n/ru';
import { format } from '../../i18n/t';

/**
 * moveTasksText is the body of the Column delete dialog (P-3, brief 9.11): the
 * whole phrase of `board.column.moveTasksTo` with the agreed plural forms.
 */
export function moveTasksText(n: number): string {
  return format(plural(n, ru.board.column.moveTasksTo), { n });
}

/**
 * finalChangeText is the body of the Final flag dialog (P-6, brief 9.10): every
 * Task of the Column, and the number of Archived ones that return to the Board
 * when the flag goes off. The archive clause is dropped when none returns.
 */
export function finalChangeText(column: Column): string {
  const total = column.taskCount + column.archivedCount;

  if (!column.isFinal) {
    return format(plural(total, ru.board.column.finalOn), { n: total });
  }

  const text = format(plural(total, ru.board.column.finalOff), { n: total });

  if (column.archivedCount === 0) {
    return text;
  }

  return (
    text +
    format(plural(column.archivedCount, ru.board.column.finalOffArchived), {
      n: column.archivedCount,
    })
  );
}
