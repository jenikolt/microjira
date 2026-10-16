import { ActionIcon, Menu, Tooltip } from '@mantine/core';
import { ArrowLeft, ArrowRight, Ellipsis, Pencil, Trash } from 'lucide-react';
import { useState } from 'react';
import type { Column as ColumnModel } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { confirmFinalChange, DeleteColumnModal } from './ColumnDialogs';
import { useColumnMutations } from './useColumnMutations';

interface ColumnMenuProps {
  column: ColumnModel;
  columns: ColumnModel[];
  onRename: () => void;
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
  const [deleting, setDeleting] = useState(false);
  const heldTasks = column.taskCount + column.archivedCount;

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
          <Menu.CheckboxItem checked={column.isFinal} closeMenuOnClick onClick={changeFinal}>
            {t('board.column.final')}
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
