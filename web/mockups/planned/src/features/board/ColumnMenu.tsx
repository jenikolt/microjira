import { ActionIcon, Menu, Tooltip } from '@mantine/core';
import { modals } from '@mantine/modals';
import { notifications } from '@mantine/notifications';
import { errorMessage } from '@product/api/errors';
import { getGetBoardQueryKey } from '@product/api/gen/endpoints/board/board';
import { updateColumn } from '@product/api/gen/endpoints/columns/columns';
import type { Column as ColumnModel, ColumnPatch } from '@product/api/gen/model';
import { useArchiveColumnAction } from '@product/features/archive/useArchiveActions';
import { confirmFinalChange, DeleteColumnModal } from '@product/features/board/ColumnDialogs';
import { useColumnMutations } from '@product/features/board/useColumnMutations';
import { plural } from '@product/i18n/plural';
import { useQueryClient } from '@tanstack/react-query';
import { Archive, ArrowLeft, ArrowRight, Ellipsis, Pencil, Trash } from 'lucide-react';
import { useState } from 'react';
import type { PlannedColumn } from '../../../api/plan';
import type { FinalKind, FinalKindColumn } from '../../../api/stats';
import { ru } from '../../i18n/ru';
import { format, t } from '../../i18n/t';

/*
 * The planned Column ⋯ menu (ADR 0008): the product menu of `web/src` plus the
 * phase C1 item «Пул для плана» of P-3 and brief 9.2 (task 047), with
 * «Финальная колонка» disabled on a Pool column, and the phase E kind of a
 * Final column of P-6 (task 049): «Выполнено» and «Отменено» right under
 * «Финальная колонка». A Column without the planned `isPool` and `finalKind`
 * shows the v1 menu (brief §14 rule 5).
 */

interface ColumnMenuProps {
  column: PlannedColumn & FinalKindColumn;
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
 * the Final flag, the two moves and `common.delete`. Every ⋯ of the app carries
 * the same aria-label and tooltip (D2). A Final flag change or a delete that
 * touches Tasks asks first (P-6, P-3); 021 adds the archive-all item to a Final
 * Column.
 */
export function ColumnMenu({ column, columns, onRename }: ColumnMenuProps) {
  const index = columns.findIndex((item) => item.id === column.id);
  const { moveColumn, setFinal, deleteColumn } = useColumnMutations(column.projectId);
  const archiveColumn = useArchiveColumnAction(column.projectId);
  const [deleting, setDeleting] = useState(false);
  const heldTasks = column.taskCount + column.archivedCount;
  const queryClient = useQueryClient();

  /** P-3: checking the flag moves it to this Column at once, without a dialog. */
  function changePool() {
    updateColumn(column.id, { isPool: column.isPool !== true } as ColumnPatch)
      .catch((error: unknown) => {
        notifications.show({ color: 'red', message: errorMessage(error) });
      })
      .finally(() => {
        void queryClient.invalidateQueries({ queryKey: getGetBoardQueryKey(column.projectId) });
      });
  }

  /** P-6: a kind change applies at once, without a dialog; no Task changes state (12.1 #18). */
  function changeKind(finalKind: FinalKind) {
    updateColumn(column.id, { finalKind } as ColumnPatch)
      .catch((error: unknown) => {
        notifications.show({ color: 'red', message: errorMessage(error) });
      })
      .finally(() => {
        void queryClient.invalidateQueries({ queryKey: getGetBoardQueryKey(column.projectId) });
      });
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
          {/* Phase E (P-6): only on a Final column, no icons; the kind is checked. */}
          {column.isFinal && column.finalKind != null ? (
            <Menu.RadioGroup
              value={column.finalKind}
              onChange={(value) => changeKind(value as FinalKind)}
            >
              <Menu.RadioItem value="completion" closeMenuOnClick>
                {t('board.column.kindCompletion')}
              </Menu.RadioItem>
              <Menu.RadioItem value="cancellation" closeMenuOnClick>
                {t('board.column.kindCancellation')}
              </Menu.RadioItem>
            </Menu.RadioGroup>
          ) : null}
          {/* Phase C1 (P-3): never on a Final column. */}
          {column.isPool === undefined ? null : (
            <Menu.CheckboxItem
              checked={column.isPool}
              disabled={column.isFinal}
              closeMenuOnClick
              onClick={changePool}
            >
              {t('board.column.pool')}
            </Menu.CheckboxItem>
          )}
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
