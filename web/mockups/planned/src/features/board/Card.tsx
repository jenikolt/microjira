// biome-ignore-all lint/a11y/useSemanticElements: the Card root is the button of the Board (Enter opens the Task, Space starts a drag) but it holds the ⋯ button of its menu, so it cannot be a `<button>`; the sortable attributes of dnd-kit carry the same role.
import { useSortable } from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import { Text, Tooltip } from '@mantine/core';
import type { Column as ColumnModel } from '@product/api/gen/model';
import { CARD_ID_PREFIX, CARD_OVERLAY_PREFIX } from '@product/features/board/Card';
import classes from '@product/features/board/Card.module.css';
import { DeadlineChip } from '@product/features/board/DeadlineChip';
import { useOpenTask } from '@product/features/task/useOpenTask';
import { SpentEstimate } from '@product/features/time/SpentEstimateItem';
import { spentEstimateView } from '@product/features/time/spentEstimate';
import { sortableTransition, useReducedMotion } from '@product/theme/motion';
import { BellOff, ChevronsUp, CircleCheck, ListChecks, Paperclip, Repeat } from 'lucide-react';
import { useCallback } from 'react';
import type { RecurrenceCardField } from '../../../api/recurrence';
import { type PlannedCard, tagNames, useListTags } from '../../../api/tags';
import { t } from '../../i18n/t';
import { CardMenu } from './CardMenu';
import tagClasses from './CardTags.module.css';

/*
 * The planned Card (ADR 0008): the product Card of `web/src` plus the phase B
 * parts of brief 7.3 (task 046): the Importance icon first in the meta row and
 * the Tag row under it (P-23); the phase P Recurrence icon of 7.3 (task 048,
 * P-27) before the Muted icon. A Card without the planned fields renders as
 * the product one (brief §14 rule 5).
 */

export { CARD_ID_PREFIX, CARD_OVERLAY_PREFIX };

/**
 * The hover and press springs of Card.module.css (brief §16). The inline
 * transition of dnd-kit replaces the stylesheet one, so it carries them too.
 */
const PRESS_TRANSITION = 'translate var(--mj-spring-snappy), scale var(--mj-spring-snappy)';

/** P-23: at most 3 Tag chips, then «+N» for the rest. */
const MAX_TAG_CHIPS = 3;

export interface CardProps {
  card: PlannedCard & RecurrenceCardField;
  columns: ColumnModel[];
  columnCardIds: number[];
  /** Drag & drop of this Card is off (below 48em, or while a filter is active). */
  dragDisabled: boolean;
  /** True for the copy inside the `DragOverlay` of the Board (brief 7.3). */
  overlay?: boolean;
}

/**
 * CardTags is the Tag row of brief 7.3 (phase B): up to 3 pill chips in name
 * order, then «+N» whose Tooltip lists the other names, comma-separated.
 */
function CardTags({ tagIds, afterMeta }: { tagIds: number[]; afterMeta: boolean }) {
  const tags = useListTags();
  const names = tagNames(tags.data);
  const ordered = tagIds.map((id) => names.get(id)).filter((name) => name !== undefined);

  if (ordered.length === 0) {
    return null;
  }

  const shown = ordered.slice(0, MAX_TAG_CHIPS);
  const rest = ordered.slice(MAX_TAG_CHIPS);

  return (
    <div className={tagClasses.tags} data-after-meta={afterMeta ? 'true' : undefined}>
      {shown.map((name) => (
        <span key={name} className={tagClasses.tag}>
          {name}
        </span>
      ))}
      {rest.length === 0 ? null : (
        <Tooltip label={rest.join(', ')}>
          <span className={tagClasses.tag}>{t('card.moreTags', { n: rest.length })}</span>
        </Tooltip>
      )}
    </div>
  );
}

/**
 * Card is the compact view of a Task on the Board (P-4, brief 7.3): the clamped
 * Title, the meta row, (phase B) the Tag row, the ⋯ menu, the click that opens
 * the Task (P-15) and the drag surface. The root is both the sortable node and
 * its own activator node (D10, brief §2), so Space on the ⋯ never starts a
 * drag; the ⋯ stops its own click, key and pointer events. With a
 * `DragOverlay` the source Card stays as the dashed placeholder of its place.
 */
export function Card({ card, columns, columnCardIds, dragDisabled, overlay = false }: CardProps) {
  const openTask = useOpenTask();
  const completed = card.completedAt !== null;
  const tagIds = card.tagIds ?? [];
  // Phase B: only a high effective Importance shows; low and normal show nothing.
  const high = card.effectiveImportance === 'high';
  // Phase P: only a Task with a Recurrence shows the icon.
  const recurring = card.hasRecurrence === true;
  // Item 4 of brief 7.3 counts: a Card whose only meta item is the Spent time
  // and Estimate pair still renders its meta row (P-9).
  const hasTime = spentEstimateView(card.spentMinutes, card.estimateMinutes) !== null;
  const hasMeta =
    high ||
    card.deadlineDate !== null ||
    card.checklistTotal > 0 ||
    card.attachmentCount > 0 ||
    hasTime ||
    recurring ||
    card.muted;
  const reducedMotion = useReducedMotion();
  const {
    setNodeRef,
    setActivatorNodeRef,
    attributes,
    listeners,
    transform,
    transition,
    isDragging,
  } = useSortable({
    id: overlay ? `${CARD_OVERLAY_PREFIX}${card.id}` : `${CARD_ID_PREFIX}${card.id}`,
    // The overlay copy carries its own type, so the collision rule of the
    // Board ignores it while the Card is in the air.
    data: { type: overlay ? 'card-overlay' : 'card', columnId: card.columnId },
    disabled: overlay || dragDisabled,
    // Brief §16: the sibling Cards slide on `ease.inOut`.
    transition: sortableTransition(reducedMotion),
  });

  const setRef = useCallback(
    (node: HTMLElement | null) => {
      setNodeRef(node);
      setActivatorNodeRef(node);
    },
    [setNodeRef, setActivatorNodeRef],
  );

  // The sensor listener of the Card (`Space` picks it up) and the `Enter` of
  // `open` live on the same node, so the sensor one is forwarded by hand: a
  // plain `onKeyDown` prop would replace it and no drag would ever start.
  const dragKeyDown = listeners?.onKeyDown as
    | ((event: React.KeyboardEvent<HTMLElement>) => void)
    | undefined;

  return (
    <div
      ref={overlay ? undefined : setRef}
      className={classes.card}
      role="button"
      tabIndex={0}
      data-completed={completed ? 'true' : undefined}
      data-dragging={isDragging && !overlay ? 'true' : undefined}
      data-overlay={overlay ? 'true' : undefined}
      style={{
        // The source Card keeps its place; the Card in the air moves instead.
        transform: CSS.Transform.toString(isDragging ? null : transform),
        transition: transition === undefined ? undefined : `${transition}, ${PRESS_TRANSITION}`,
      }}
      {...(overlay ? {} : attributes)}
      {...(overlay ? {} : listeners)}
      onClick={overlay ? undefined : () => openTask(card.id)}
      onKeyDown={(event) => {
        dragKeyDown?.(event);

        if (!overlay && event.key === 'Enter') {
          event.preventDefault();
          openTask(card.id);
        }
      }}
    >
      <div className={classes.cardHead}>
        {completed ? <CircleCheck className={classes.cardCheck} size={14} /> : null}
        {/* Mantine's Text rule loads after the module and resets size and weight. */}
        <Text component="span" fz="md" lh="md" fw={500} className={classes.cardTitle}>
          {card.title}
        </Text>
      </div>
      {hasMeta ? (
        <div className={classes.meta}>
          {/* Phase B: the Importance icon goes first, in text color (brief 7.3, §5). */}
          {high ? (
            <Tooltip label={t('card.highImportance')}>
              <span
                className={`${classes.metaItem} ${tagClasses.importance}`}
                role="img"
                aria-label={t('card.highImportance')}
              >
                <ChevronsUp size={12} />
              </span>
            </Tooltip>
          ) : null}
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
          {/* Slot 4 is the Spent time / Estimate item of brief 7.4. */}
          {hasTime ? (
            <SpentEstimate
              className={classes.metaItem}
              spentMinutes={card.spentMinutes}
              estimateMinutes={card.estimateMinutes}
            />
          ) : null}
          {/* Phase P: the Recurrence icon between items 4 and 5 of brief 7.3. */}
          {recurring ? (
            <Tooltip label={t('task.recurrence')}>
              <span className={classes.metaItem} role="img" aria-label={t('task.recurrence')}>
                <Repeat size={12} />
              </span>
            </Tooltip>
          ) : null}
          {card.muted ? (
            <Tooltip label={t('task.mute')}>
              <span className={classes.metaItem} role="img" aria-label={t('task.mute')}>
                <BellOff size={12} />
              </span>
            </Tooltip>
          ) : null}
        </div>
      ) : null}
      {tagIds.length === 0 ? null : <CardTags tagIds={tagIds} afterMeta={hasMeta} />}
      {overlay ? null : (
        <CardMenu
          card={card}
          columns={columns}
          columnCardIds={columnCardIds}
          onOpenTask={() => openTask(card.id)}
        />
      )}
    </div>
  );
}
