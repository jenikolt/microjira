import { Center, Modal } from '@mantine/core';
import { DatePicker, type DatePickerPreset } from '@mantine/dates';
import { notifications } from '@mantine/notifications';
import { errorMessage } from '@product/api/errors';
import { getGetAgendaQueryKey } from '@product/api/gen/endpoints/agenda/agenda';
import { getGetBoardQueryKey } from '@product/api/gen/endpoints/board/board';
import { getGetTaskQueryKey, updateTask } from '@product/api/gen/endpoints/tasks/tasks';
import type { TaskPatch } from '@product/api/gen/model';
import { useOwnerTimeZone } from '@product/features/settings/ownerTimeZone';
import { deadlinePresets } from '@product/features/task/deadlinePresets';
import { calendarLabelFormats, todayLocal } from '@product/lib/dates';
import { useQueryClient } from '@tanstack/react-query';
import type { PlanDateField } from '../../api/plan';
import { t } from '../../src/i18n/t';

/*
 * The «План» picker of phase C1 (ADR 0008, task 047; P-24, brief 8.6): the
 * Task modal row «План» shows it in a Popover, the Card ⋯ item «В план…» in a
 * Modal. The web task of phase C1 moves it into `web/src/features/task/`.
 */

/**
 * planPresets are the presets of brief 8.6: the Deadline presets of P-7
 * without «Через неделю» — today, tomorrow, the next Monday and the clearing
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

/** A Card as «В план…» needs it. */
export type PlanCard = PlanDateField & {
  id: number;
  projectId: number;
  version: number;
};

interface PlanPickerModalProps {
  card: PlanCard;
  onClose: () => void;
}

/**
 * PlanPickerModal is the Card ⋯ item «В план…» (brief 8.6, 12.1 #26): the
 * picker in a centered Modal titled «План», because a Menu item has no anchor
 * for a Popover once the menu closes. A pick saves the Plan date and closes.
 */
export function PlanPickerModal({ card, onClose }: PlanPickerModalProps) {
  const queryClient = useQueryClient();

  function pick(date: string | null) {
    onClose();
    updateTask(card.id, { version: card.version, planDate: date } as TaskPatch)
      .catch((error: unknown) => {
        notifications.show({ color: 'red', message: errorMessage(error) });
      })
      .finally(() => {
        void queryClient.invalidateQueries({ queryKey: getGetTaskQueryKey(card.id) });
        void queryClient.invalidateQueries({ queryKey: getGetBoardQueryKey(card.projectId) });
        void queryClient.invalidateQueries({ queryKey: getGetAgendaQueryKey() });
        // Every Day plan: the old and the new Plan date both change.
        void queryClient.invalidateQueries({ queryKey: ['/api/v1/plan'] });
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
