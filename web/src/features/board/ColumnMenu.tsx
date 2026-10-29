import { ActionIcon, Menu, Tooltip } from '@mantine/core';
import { modals } from '@mantine/modals';
import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { Archive, ArrowLeft, ArrowRight, Ellipsis, Pencil, Trash } from 'lucide-react';
import { useState } from 'react';
import { errorMessage } from '../../api/errors';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import { updateColumn } from '../../api/gen/endpoints/columns/columns';
import { getListPoolTasksQueryKey } from '../../api/gen/endpoints/plan/plan';
import type { Column as ColumnModel, FinalKind } from '../../api/gen/model';
import { plural } from '../../i18n/plural';
import { ru } from '../../i18n/ru';
import { format, t } from '../../i18n/t';
import { useArchiveColumnAction } from '../archive/useArchiveActions';
import { confirmFinalChange, DeleteColumnModal } from './ColumnDialogs';
import { useColumnMutations } from './useColumnMutations';

interface ColumnMenuProps {
  column: ColumnModel;
  columns: ColumnModel[];
  onRename: () => void;
}

/**
 * confirmArchiveAll asks before every non-Archived Task of a Final column is
 * Archived (P-13, brief 9.13): the whole `archive.archiveAllTitle` phrase of the
 * Column's Task count, `common.cancel`, and the filled `archive.toArchive`.
 * `modals.openConfirmModal` renders outside the QueryClientProvider (A-14.1),
 * so the owner of the hook passes its own confirm as a closure.
 */
export function confirmArchiveAll(column: ColumnModel, onConfirm: () => void): void {
  modals.openConfirmModal({
    title: format(plural(column.taskCount, ru.archive.archiveAllTitle), { n: column.taskCount }),
    size: 'sm',
    labels: { confirm: t('archive.toArchive'), cancel: t('common.cancel') },
    confirmProps: { variant: 'filled' },
    cancelProps: { variant: 'default' },
    onConfirm,
  });
}

/**
 * ColumnMenu is the one ⋯ of a Column (P-3, brief 9.2): `board.column.rename`,
 * the Final flag with the kind of a Final column (P-6: `board.column.kindCompletion`
 * or `board.column.kindCancellation`), the Pool flag `board.column.pool` (a Column is never both),
 * the two moves and `common.delete`. Every ⋯ of the app carries the same
 * aria-label and tooltip (D2). A Final flag change or a delete that
 * touches Tasks asks first (P-6, P-3); 021 adds the archive-all item to a Final
 * Column.
 */
export function ColumnMenu({ column, columns, onRename }: ColumnMenuProps) {
  const index = columns.findIndex((item) => item.id === column.id);
  const { moveColumn, setFinal, setFinalKind, deleteColumn } = useColumnMutations(column.projectId);
  // Optional in the schema until the contract close; `null` on a Column that is not Final.
  const finalKind = column.finalKind ?? null;
  const archiveColumn = useArchiveColumnAction(column.projectId);
  const [deleting, setDeleting] = useState(false);
  const heldTasks = column.taskCount + column.archivedCount;
  const queryClient = useQueryClient();

  /** P-3: checking the flag moves it to this Column at once, without a dialog. */
  function changePool() {
    updateColumn(column.id, { isPool: column.isPool !== true })
      .catch((error: unknown) => {
        notifications.show({ color: 'red', message: errorMessage(error) });
      })
      .finally(() => {
        void queryClient.invalidateQueries({ queryKey: getGetBoardQueryKey(column.projectId) });
        // The pool of the Plan page follows the flag.
        void queryClient.invalidateQueries({ queryKey: getListPoolTasksQueryKey() });
      });
  }

  /** P-6: a kind change applies at once, without a dialog; no Task changes state (12.1 #18). */
  function changeKind(value: FinalKind) {
    setFinalKind(column.id, value);
  }

  function archiveAll() {
    // The unfiltered count of the Column: a Board filter never changes it (P-3).
    confirmArchiveAll(column, () => archiveColumn(column.id));
  }

  function changeFinal() {
    const isFinal = !column.isFinal;

    // A Column without Tasks changes at once, with no dialog (P-6).
    if (heldTasks === 0) {
      setFinal(column.id, isFinal);
      return;
    }

    confirmFinalChange(column, () => setFinal(column.id, isFinal));
  }

  function remove() {
    if (heldTasks === 0) {
      deleteColumn(column.id);
      return;
    }

    setDeleting(true);
  }

  function moveLeft() {
    const anchor = columns[index - 2];

    if (index === 0) {
      return;
    }

    if (index === 1 || anchor === undefined) {
      moveColumn(column.id, { placement: 'start' });
      return;
    }

    moveColumn(column.id, { placement: 'after', afterColumnId: anchor.id });
  }

  function moveRight() {
    const anchor = columns[index + 1];

    if (anchor === undefined) {
      return;
    }

    moveColumn(column.id, { placement: 'after', afterColumnId: anchor.id });
  }

  // The menu never takes the focus back to its trigger: the rename item opens
  // an input in the header, and a returned focus would blur it at once (7.2).
  return (
    <>
      <Menu width={220} position="bottom-end" returnFocus={false}>
        <Menu.Target>
          <Tooltip label={t('common.actions')}>
            <ActionIcon size={28} aria-label={t('common.actions')}>
              <Ellipsis size={16} />
            </ActionIcon>
          </Tooltip>
        </Menu.Target>
        <Menu.Dropdown>
          <Menu.Item leftSection={<Pencil size={16} />} onClick={onRename}>
            {t('board.column.rename')}
          </Menu.Item>
          {/* Mantine renders the check of a CheckboxItem in the leading slot;
              `closeMenuOnClick` closes the menu like every other item (9.2). */}
          <Menu.CheckboxItem
            checked={column.isFinal}
            disabled={column.isPool === true}
            closeMenuOnClick
            onClick={changeFinal}
          >
            {t('board.column.final')}
          </Menu.CheckboxItem>
          {/* P-6: only on a Final column, no icons; the kind is checked. */}
          {column.isFinal && finalKind !== null ? (
            <Menu.RadioGroup value={finalKind} onChange={(value) => changeKind(value as FinalKind)}>
              <Menu.RadioItem value="completion" closeMenuOnClick>
                {t('board.column.kindCompletion')}
              </Menu.RadioItem>
              <Menu.RadioItem value="cancellation" closeMenuOnClick>
                {t('board.column.kindCancellation')}
              </Menu.RadioItem>
            </Menu.RadioGroup>
          ) : null}
          {/* P-3: never on a Final column. */}
          <Menu.CheckboxItem
            checked={column.isPool === true}
            disabled={column.isFinal}
            closeMenuOnClick
            onClick={changePool}
          >
            {t('board.column.pool')}
          </Menu.CheckboxItem>
          <Menu.Divider />
          <Menu.Item
            leftSection={<ArrowLeft size={16} />}
            disabled={index === 0}
            onClick={moveLeft}
          >
            {t('board.column.moveLeft')}
          </Menu.Item>
          <Menu.Item
            leftSection={<ArrowRight size={16} />}
            disabled={index === columns.length - 1}
            onClick={moveRight}
          >
            {t('board.column.moveRight')}
          </Menu.Item>
          {/* Only a Final column archives all of its Tasks (P-13, brief 9.2). */}
          {column.isFinal ? (
            <Menu.Item
              leftSection={<Archive size={16} />}
              disabled={column.taskCount === 0}
              onClick={archiveAll}
            >
              {t('archive.archiveAll')}
            </Menu.Item>
          ) : null}
          <Menu.Divider />
          <Menu.Item
            color="red"
            leftSection={<Trash size={16} />}
            disabled={columns.length === 1}
            onClick={remove}
          >
            {t('common.delete')}
          </Menu.Item>
        </Menu.Dropdown>
      </Menu>
      {deleting ? (
        <DeleteColumnModal column={column} columns={columns} onClose={() => setDeleting(false)} />
      ) : null}
    </>
  );
}
