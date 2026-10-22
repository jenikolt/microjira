import { Button, Group, Modal, Select, Text } from '@mantine/core';
import { modals } from '@mantine/modals';
import { useState } from 'react';
import type { Column as ColumnModel } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { useModalPresence } from '../../theme/motion';
import { finalChangeText, moveTasksText } from './columnText';
import { useColumnMutations } from './useColumnMutations';

/**
 * confirmFinalChange asks before the Final flag of a Column touches its Tasks
 * (P-6, brief 9.10): the body counts them and `common.confirm` sends it.
 * A Column without Tasks changes at once, so it never reaches this dialog.
 */
export function confirmFinalChange(column: ColumnModel, onConfirm: () => void): void {
  modals.openConfirmModal({
    title: t('board.column.final'),
    size: 'sm',
    children: (
      <Text fz={13} lh="20px">
        {finalChangeText(column)}
      </Text>
    ),
    labels: { confirm: t('common.confirm'), cancel: t('common.cancel') },
    confirmProps: { variant: 'filled' },
    cancelProps: { variant: 'default' },
    onConfirm,
  });
}

interface DeleteColumnModalProps {
  column: ColumnModel;
  columns: ColumnModel[];
  onClose: () => void;
}

/**
 * DeleteColumnModal is the P-3 dialog of a Column that holds Tasks (brief
 * 9.11): the Tasks move to the Column the Owner picks, the first other Column
 * of the Board by default. An empty Column is deleted without this dialog, so
 * the component mounts already open and unmounts when it is done.
 */
export function DeleteColumnModal({ column, columns, onClose }: DeleteColumnModalProps) {
  const { deleteColumn, deleting } = useColumnMutations(column.projectId);
  const others = columns.filter((item) => item.id !== column.id);
  const text = moveTasksText(column.taskCount + column.archivedCount);
  const [target, setTarget] = useState(String(others[0]?.id ?? ''));
  // Brief §16 (041): the dialog runs the Modal open and close paths.
  const presence = useModalPresence(onClose);

  return (
    <Modal
      opened={presence.opened}
      onClose={presence.close}
      onExitTransitionEnd={presence.onExitTransitionEnd}
      size="sm"
      title={t('board.column.deleteTitle')}
    >
      <Text fz={13} lh="20px">
        {text}
      </Text>
      <Select
        mt={12}
        aria-label={text}
        data={others.map((item) => ({ value: String(item.id), label: item.name }))}
        value={target}
        onChange={(value) => setTarget(value ?? target)}
        allowDeselect={false}
      />
      <Group justify="flex-end" gap={8} mt={16}>
        <Button variant="default" onClick={presence.close}>
          {t('common.cancel')}
        </Button>
        <Button
          color="red"
          loading={deleting}
          onClick={() =>
            deleteColumn(column.id, { targetColumnId: Number(target) }, { onSuccess: onClose })
          }
        >
          {t('common.delete')}
        </Button>
      </Group>
    </Modal>
  );
}
