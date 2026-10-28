import { ActionIcon, Box, Menu, Tooltip } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { errorMessage } from '@product/api/errors';
import { getGetAgendaQueryKey } from '@product/api/gen/endpoints/agenda/agenda';
import { getGetBoardQueryKey } from '@product/api/gen/endpoints/board/board';
import {
  getListProjectsQueryKey,
  useListProjects,
} from '@product/api/gen/endpoints/projects/projects';
import { getGetTaskQueryKey, useDeleteTask } from '@product/api/gen/endpoints/tasks/tasks';
import type { Card as CardModel, Column as ColumnModel } from '@product/api/gen/model';
import { useArchiveTaskAction } from '@product/features/archive/useArchiveActions';
import classes from '@product/features/board/Card.module.css';
import { PostponeItems } from '@product/features/board/CardMenu';
import { neighborMove } from '@product/features/board/moveCard';
import { useMoveCard } from '@product/features/board/useMoveCard';
import { MoveToProjectDialog } from '@product/features/task/MoveToProjectDialog';
import { otherProjects } from '@product/features/task/moveToProjectDefaults';
import { openDeleteTaskConfirm } from '@product/features/task/openDeleteTaskConfirm';
import { useIsTouchLayout } from '@product/lib/useIsMobile';
import { useQueryClient } from '@tanstack/react-query';
import {
  Archive,
  ArrowDown,
  ArrowRightLeft,
  ArrowUp,
  CalendarPlus,
  Ellipsis,
  FolderInput,
  Maximize2,
  Trash,
} from 'lucide-react';
import { useState } from 'react';
import type { PlanDateField } from '../../../api/plan';
import { PlanPickerModal } from '../../../features/plan/PlanPicker';
import { t } from '../../i18n/t';

export { PostponeItems, type PostponeTask } from '@product/features/board/CardMenu';

/*
 * The planned Card ⋯ menu (ADR 0008): the product menu of `web/src` plus
 * (phase C1, task 047) «В план…» of P-24 and brief 9.3, 8.6 under «Перенести
 * срок»; a Card without the planned `planDate` shows no such item (brief §14
 * rule 5).
 */

interface CardMenuProps {
  card: CardModel & PlanDateField;
  columns: ColumnModel[];
  columnCardIds: number[];
  onOpenTask: () => void;
}

/**
 * CardMenu is the one ⋯ of a Card (P-5, brief 9.3): `card.open`, `card.move`
 * with the Project's Columns, `card.up`, `card.down`, `task.moveToProject`,
 * `archive.toArchive` for a Completed Card and the red `common.delete` behind
 * the P-4 confirm. It is the keyboard and mobile alternative to drag & drop, so
 * every move goes through 014's `useMoveCard` — the same optimistic path a drop
 * takes; 030 adds the inline Column list of the touch layout.
 */
export function CardMenu({ card, columns, columnCardIds, onOpenTask }: CardMenuProps) {
  const queryClient = useQueryClient();
  const { move } = useMoveCard(card.projectId);
  const archive = useArchiveTaskAction();
  const projects = useListProjects();
  const touch = useIsTouchLayout();
  const [opened, setOpened] = useState(false);
  const [moving, setMoving] = useState(false);
  const [planning, setPlanning] = useState(false);

  // A Card is never Archived, so the item is always available on the Board; it
  // is off while the Task has nowhere to go (brief 9.1).
  const canMove = otherProjects(projects.data ?? [], card.projectId).length > 0;

  /** The cache rule of every Task change (A-14.3); a delete refetches too. */
  const invalidateTask = () => {
    void queryClient.invalidateQueries({ queryKey: getGetTaskQueryKey(card.id) });
    void queryClient.invalidateQueries({ queryKey: getGetBoardQueryKey(card.projectId) });
    void queryClient.invalidateQueries({ queryKey: getGetAgendaQueryKey() });
    void queryClient.invalidateQueries({ queryKey: getListProjectsQueryKey() });
  };

  const remove = useDeleteTask({
    mutation: {
      onError: (error) => {
        notifications.show({ color: 'red', message: errorMessage(error) });
      },
      onSettled: invalidateTask,
    },
  });

  const up = neighborMove(columnCardIds, card.id, card.columnId, 'up');
  const down = neighborMove(columnCardIds, card.id, card.columnId, 'down');

  const stop = (event: { stopPropagation: () => void }) => {
    event.stopPropagation();
  };

  function confirmDelete() {
    openDeleteTaskConfirm(
      { timeEntryCount: card.timeEntryCount, attachmentCount: card.attachmentCount },
      () => remove.mutate({ taskId: card.id }),
    );
  }

  // The wrapper stops `click`, `keydown` and `pointerdown` on the way to the
  // Card (brief 7.3): the portaled dropdown bubbles through the same React tree,
  // so one wrapper covers the ⋯ and every item of the menu. It is a Mantine Box
  // and not a bare div, because the Card around it is one large button and the
  // wrapper itself is not a control.
  return (
    <Box
      className={classes.cardMenu}
      data-menu-open={opened ? 'true' : undefined}
      onClick={stop}
      onPointerDown={stop}
      onKeyDown={stop}
    >
      <Menu width={220} position="bottom-end" opened={opened} onChange={setOpened}>
        <Menu.Target>
          <Tooltip label={t('common.actions')}>
            <ActionIcon
              className={classes.cardMenuButton}
              size="sm"
              aria-label={t('common.actions')}
              // brief 7.3: on the Card the hover is `--mj-card-hover`; component
              // vars beat the theme ActionIcon vars, a module class does not.
              vars={() => ({ root: { '--ai-hover': 'var(--mj-card-hover)' } })}
            >
              <Ellipsis size={14} />
            </ActionIcon>
          </Tooltip>
        </Menu.Target>
        <Menu.Dropdown>
          <Menu.Item leftSection={<Maximize2 size={16} />} onClick={onOpenTask}>
            {t('card.open')}
          </Menu.Item>
          {/* P-7: only a Task with a Deadline that is not Completed. */}
          {card.deadlineDate === null || card.completedAt !== null ? null : (
            <PostponeItems task={card} touch={touch} />
          )}
          {/* Phase C1 (P-24): every Card, Completed ones too. */}
          {card.planDate === undefined ? null : (
            <Menu.Item leftSection={<CalendarPlus size={16} />} onClick={() => setPlanning(true)}>
              {t('card.toPlan')}
            </Menu.Item>
          )}
          {/* brief 9.3: `Menu.Sub` opens only on hover or ArrowRight, so a touch
              layout lists the Columns inline under the `card.move` label. */}
          {touch ? (
            <>
              <Menu.Label>{t('card.move')}</Menu.Label>
              {columns.map((column) => (
                <Menu.Item
                  key={column.id}
                  closeMenuOnClick
                  disabled={column.id === card.columnId}
                  onClick={() => move(card, { columnId: column.id, placement: 'end' })}
                >
                  {column.name}
                </Menu.Item>
              ))}
            </>
          ) : (
            <Menu.Sub>
              <Menu.Sub.Target>
                <Menu.Sub.Item leftSection={<ArrowRightLeft size={16} />}>
                  {t('card.move')}
                </Menu.Sub.Item>
              </Menu.Sub.Target>
              {/* The sub-dropdown of brief 9.3: 180 px, Column names only. */}
              <Menu.Sub.Dropdown w={180}>
                {columns.map((column) => (
                  <Menu.Item
                    key={column.id}
                    closeMenuOnClick
                    disabled={column.id === card.columnId}
                    onClick={() => move(card, { columnId: column.id, placement: 'end' })}
                  >
                    {column.name}
                  </Menu.Item>
                ))}
              </Menu.Sub.Dropdown>
            </Menu.Sub>
          )}
          <Menu.Item
            leftSection={<ArrowUp size={16} />}
            disabled={up === null}
            onClick={() => up !== null && move(card, up)}
          >
            {t('card.up')}
          </Menu.Item>
          <Menu.Item
            leftSection={<ArrowDown size={16} />}
            disabled={down === null}
            onClick={() => down !== null && move(card, down)}
          >
            {t('card.down')}
          </Menu.Item>
          {/* The group after `card.up` / `card.down`: the move to another
              Project (022) and the Archive item of a Completed Card (021). The
              divider belongs to the items that are really there, so it never
              opens the dropdown and never doubles (brief 9.3). */}
          <Menu.Divider />
          <Menu.Item
            leftSection={<FolderInput size={16} />}
            disabled={!canMove}
            onClick={() => setMoving(true)}
          >
            {t('task.moveToProject')}
          </Menu.Item>
          {card.completedAt === null ? null : (
            <Menu.Item leftSection={<Archive size={16} />} onClick={() => archive(card.id)}>
              {t('archive.toArchive')}
            </Menu.Item>
          )}
          <Menu.Divider />
          <Menu.Item color="red" leftSection={<Trash size={16} />} onClick={confirmDelete}>
            {t('common.delete')}
          </Menu.Item>
        </Menu.Dropdown>
      </Menu>
      {/* 9.9: the dialog lives next to the menu that opens it, never in `modals.open`. */}
      {moving ? (
        <MoveToProjectDialog
          taskId={card.id}
          projectId={card.projectId}
          completed={card.completedAt !== null}
          onClose={() => setMoving(false)}
        />
      ) : null}
      {planning ? <PlanPickerModal card={card} onClose={() => setPlanning(false)} /> : null}
    </Box>
  );
}
