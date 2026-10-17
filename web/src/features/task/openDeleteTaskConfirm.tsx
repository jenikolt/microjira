import { Text } from '@mantine/core';
import { modals } from '@mantine/modals';
import { t } from '../../i18n/t';

/** What the P-4 confirm names: the Time entries and Attachments of one Task. */
export interface DeleteTaskCounts {
  timeEntryCount: number;
  attachmentCount: number;
}

/**
 * openDeleteTaskConfirm asks the P-4 question before a Task is deleted (brief
 * 9.12): `task.deleteTitle`, the sentence with the two counts, `common.cancel`
 * and the red `common.delete`. A delete is permanent, so every place that
 * deletes a Task goes through this one confirm — the Card ⋯ menu (014), the Task
 * modal and the Archive (015, 021).
 */
export function openDeleteTaskConfirm(counts: DeleteTaskCounts, onConfirm: () => void): void {
  modals.openConfirmModal({
    size: 'sm',
    title: t('task.deleteTitle'),
    children: (
      <Text fz="md" lh="md">
        {t('task.deleteText', {
          timeEntries: counts.timeEntryCount,
          attachments: counts.attachmentCount,
        })}
      </Text>
    ),
    labels: { confirm: t('common.delete'), cancel: t('common.cancel') },
    confirmProps: { color: 'red' },
    onConfirm,
  });
}
