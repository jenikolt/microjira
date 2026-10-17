import { Calendar } from 'lucide-react';
import { type DeadlineState, deadlineState, formatDeadline } from '../../lib/dates';
import { useOwnerTimeZone } from '../settings/ownerTimeZone';
import classes from './Card.module.css';

/**
 * The text color of every Deadline state (brief 7.3, P-7). The Deadline button
 * of the Task modal (015) reuses it, so the two places never drift apart.
 */
export const DEADLINE_TEXT_COLOR: Record<DeadlineState, string> = {
  overdue: 'var(--mj-overdue)',
  today: 'var(--mj-due-today)',
  none: 'var(--mantine-color-text)',
  completed: 'var(--mantine-color-dimmed)',
};

export interface DeadlineChipProps {
  deadlineDate: string | null;
  deadlineTime: string | null;
  completedAt: number | null;
}

/**
 * DeadlineChip is the Deadline item of a Card meta row (brief 7.3, P-7): a
 * calendar icon and the Deadline text, red when Overdue, orange when due today,
 * grey when Completed. The state also lands in `data-state` for the tests and
 * for the Deadline button of 015. The current moment is read at render, so a
 * Board that is refetched shows a Deadline that just passed.
 */
export function DeadlineChip({ deadlineDate, deadlineTime, completedAt }: DeadlineChipProps) {
  const timeZone = useOwnerTimeZone();
  const now = Date.now();
  const state = deadlineState({ deadlineDate, deadlineTime, completedAt }, timeZone, now);

  return (
    <span className={classes.chip} data-state={state} style={{ color: DEADLINE_TEXT_COLOR[state] }}>
      <Calendar size={12} />
      {deadlineDate === null ? null : formatDeadline(deadlineDate, deadlineTime, timeZone, now)}
    </span>
  );
}
