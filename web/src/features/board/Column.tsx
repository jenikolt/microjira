import { Text, Tooltip } from '@mantine/core';
import { CircleCheck } from 'lucide-react';
import type { Card as CardModel, Column as ColumnModel } from '../../api/gen/model';
import { t } from '../../i18n/t';
import classes from './board.module.css';
import { Card } from './Card';

interface ColumnProps {
  column: ColumnModel;
  columns: ColumnModel[];
  cards: CardModel[];
}

/**
 * Column is one stage of the Board (P-3, brief 7.2): the header with the name,
 * the Task count and the Final icon, then its Cards with 6 px between them. An
 * empty Column is its header alone (brief 7.2). The ⋯ menu, the inline rename
 * and the header drag & drop come in Part B; 030 wraps this in the mobile tabs.
 */
export function Column({ column, cards }: ColumnProps) {
  return (
    <section className={classes.column} aria-label={column.name}>
      <div className={classes.columnHeader}>
        <Text className={classes.columnName}>{column.name}</Text>
        <Text className={classes.columnCount}>{column.taskCount}</Text>
        {column.isFinal ? (
          <Tooltip label={t('board.column.finalTooltip')}>
            <span className={classes.finalIcon}>
              <CircleCheck size={14} />
            </span>
          </Tooltip>
        ) : null}
        <span className={classes.headerSpacer} />
      </div>
      <div className={classes.cardList}>
        {cards.map((card) => (
          <Card key={card.id} card={card} />
        ))}
      </div>
    </section>
  );
}
