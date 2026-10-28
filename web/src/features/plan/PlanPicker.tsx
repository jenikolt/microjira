import { Center, Modal } from '@mantine/core';
import { DatePicker, type DatePickerPreset } from '@mantine/dates';
import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { errorMessage } from '../../api/errors';
import { getGetAgendaQueryKey } from '../../api/gen/endpoints/agenda/agenda';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import { getGetTaskQueryKey, updateTask } from '../../api/gen/endpoints/tasks/tasks';
import type { Card } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { calendarLabelFormats, todayLocal } from '../../lib/dates';
import { useOwnerTimeZone } from '../settings/ownerTimeZone';
import { deadlinePresets } from '../task/deadlinePresets';
import { invalidatePlanQueries } from './planCache';

/*
 * The `task.plan` picker (P-24, brief 8.6): the Task modal row `task.plan`
 * shows it in a Popover, the Card ⋯ item `card.toPlan` in a Modal.
 */

/**
 * planPresets are the presets of brief 8.6: the Deadline presets of P-7
 * without `deadline.inWeek` — today, tomorrow, the next Monday and the clearing
 * `null`.
 */
export function planPresets(tz: string, now: number): DatePickerPreset<'default'>[] {
  const [today, tomorrow, monday, , clear] = deadlinePresets(tz, now);

  return [today, tomorrow, monday, clear];
}

interface PlanPickerProps {
  /** The Plan date (LocalDate); `null` = not planned. */
  value: string | null;
  /** A pick or a preset; `null` clears the Plan date. */
  onPick: (date: string | null) => void;
}

/**
 * PlanPicker is the `DatePicker` of brief 8.6: the presets on the left, the
 * month and weekday labels of 8.2, and the past days disabled, because a Plan
 * date set by hand is today or later (P-24). There is no time: a Plan date is
 * a day.
 */
export function PlanPicker({ value, onPick }: PlanPickerProps) {
  const timeZone = useOwnerTimeZone();
  const now = Date.now();

  return (
    <DatePicker
      value={value}
      minDate={todayLocal(timeZone, now)}
      presets={planPresets(timeZone, now)}
      {...calendarLabelFormats}
      onChange={onPick}
    />
  );
}

/** A Card as `card.toPlan` needs it; the Plan date is optional until the contract close. */
export type PlanCard = Pick<Card, 'id' | 'projectId' | 'version' | 'planDate'>;

interface PlanPickerModalProps {
  card: PlanCard;
  onClose: () => void;
}

/**
 * PlanPickerModal is the Card ⋯ item `card.toPlan` (brief 8.6, 12.1 #26): the
 * picker in a centered Modal titled `task.plan`, because a Menu item has no anchor
 * for a Popover once the menu closes. A pick saves the Plan date and closes.
 */
export function PlanPickerModal({ card, onClose }: PlanPickerModalProps) {
  const queryClient = useQueryClient();

  function pick(date: string | null) {
    onClose();
    updateTask(card.id, { version: card.version, planDate: date })
      .catch((error: unknown) => {
        notifications.show({ color: 'red', message: errorMessage(error) });
      })
      .finally(() => {
        void queryClient.invalidateQueries({ queryKey: getGetTaskQueryKey(card.id) });
        void queryClient.invalidateQueries({ queryKey: getGetBoardQueryKey(card.projectId) });
        void queryClient.invalidateQueries({ queryKey: getGetAgendaQueryKey() });
        invalidatePlanQueries(queryClient);
      });
  }

  return (
    <Modal opened size="auto" centered title={t('task.plan')} onClose={onClose}>
      <Center>
        <PlanPicker value={card.planDate ?? null} onPick={pick} />
      </Center>
    </Modal>
  );
}
