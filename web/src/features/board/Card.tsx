// biome-ignore-all lint/a11y/useSemanticElements: the Card root is the button of the Board (Enter opens the Task) but it holds the ⋯ button of its menu, so it cannot be a `<button>`; Part B spreads the sortable attributes of dnd-kit on the same node.
import { Text, Tooltip } from '@mantine/core';
import { BellOff, CircleCheck, ListChecks, Paperclip } from 'lucide-react';
import type { Card as CardModel, Column as ColumnModel } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { useOpenTask } from '../task/useOpenTask';
import classes from './Card.module.css';
import { CardMenu } from './CardMenu';
import { DeadlineChip } from './DeadlineChip';

export interface CardProps {
  card: CardModel;
  columns: ColumnModel[];
  columnCardIds: number[];
}

/**
 * Card is the compact view of a Task on the Board (P-4, brief 7.3): the clamped
 * Title, the meta row, the ⋯ menu and the click that opens the Task (P-15). The
 * whole Card is the drag surface too (014 Part B, A-14.8), so nothing inside it
 * takes the drag: the ⋯ stops its own pointer and key events.
 */
export function Card({ card, columns, columnCardIds }: CardProps) {
  const openTask = useOpenTask();
  const completed = card.completedAt !== null;
  const hasMeta =
    card.deadlineDate !== null || card.checklistTotal > 0 || card.attachmentCount > 0 || card.muted;

  return (
    <div
      className={classes.card}
      role="button"
      tabIndex={0}
      data-completed={completed ? 'true' : undefined}
      onClick={() => openTask(card.id)}
      onKeyDown={(event) => {
        if (event.key === 'Enter') {
          event.preventDefault();
          openTask(card.id);
        }
      }}
    >
      <div className={classes.cardHead}>
        {completed ? <CircleCheck className={classes.cardCheck} size={14} /> : null}
        <Text component="span" className={classes.cardTitle}>
          {card.title}
        </Text>
      </div>
      {hasMeta ? (
        <div className={classes.meta}>
          {card.deadlineDate === null ? null : (
            <DeadlineChip
              deadlineDate={card.deadlineDate}
              deadlineTime={card.deadlineTime}
              completedAt={card.completedAt}
            />
          )}
          {card.checklistTotal > 0 ? (
            <span className={classes.metaItem}>
              <ListChecks size={12} />
              {t('card.checklist', { done: card.checklistDone, total: card.checklistTotal })}
            </span>
          ) : null}
          {card.attachmentCount > 0 ? (
            <span className={classes.metaItem}>
              <Paperclip size={12} />
              {card.attachmentCount}
            </span>
          ) : null}
          {/* Slot 4 is the Spent time / Estimate item of brief 7.4; 018 fills it. */}
          {card.muted ? (
            <Tooltip label={t('task.mute')}>
              <span className={classes.metaItem} role="img" aria-label={t('task.mute')}>
                <BellOff size={12} />
              </span>
            </Tooltip>
          ) : null}
        </div>
      ) : null}
      <CardMenu
        card={card}
        columns={columns}
        columnCardIds={columnCardIds}
        onOpenTask={() => openTask(card.id)}
      />
    </div>
  );
}
