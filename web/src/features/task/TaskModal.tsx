import {
  ActionIcon,
  Alert,
  Box,
  Breadcrumbs,
  Button,
  Flex,
  Group,
  Menu,
  Modal,
  Stack,
  Text,
  Tooltip,
  useMantineTheme,
} from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { Archive, Ellipsis, FolderInput, Trash, TriangleAlert, X } from 'lucide-react';
import { useRef, useState } from 'react';
import { errorMessage } from '../../api/errors';
import { getGetAgendaQueryKey } from '../../api/gen/endpoints/agenda/agenda';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import {
  getListProjectsQueryKey,
  useListProjects,
} from '../../api/gen/endpoints/projects/projects';
import { deleteTask, getGetTaskQueryKey } from '../../api/gen/endpoints/tasks/tasks';
import type { Task } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { formatMomentDate } from '../../lib/dates';
import { useIsDesktop } from '../../lib/useIsDesktop';
import { useIsTouchLayout } from '../../lib/useIsMobile';
import { useModalPresence } from '../../theme/motion';
import type { AppFrameSizes } from '../../theme/theme';
import { ArchivedBanner } from '../archive/ArchivedBanner';
import { useArchiveTaskAction, useRestoreTaskAction } from '../archive/useArchiveActions';
import { AttachmentsPanel } from '../attachments/AttachmentsPanel';
import { PostponeItems } from '../board/CardMenu';
import { DescriptionEditor } from '../editor/DescriptionEditor';
import { useOwnerTimeZone } from '../settings/ownerTimeZone';
import { TimeBlock } from '../time/TimeBlock';
import { MoveToProjectDialog } from './MoveToProjectDialog';
import { otherProjects } from './moveToProjectDefaults';
import { openDeleteTaskConfirm } from './openDeleteTaskConfirm';
import { TaskProperties } from './TaskProperties';
import { TitleField } from './TitleField';
import { useTaskAutosave } from './useTaskAutosave';
import { useTaskModalEscape } from './useTaskModalEscape';

/** The `theme.other` numbers this modal reads (brief 3.3); the frame keys belong to the theme. */
type TaskModalSizes = AppFrameSizes & {
  taskModalWidth: number;
  taskModalSidebarWidth: number;
};

export interface TaskModalProps {
  task: Task;
  onClose: () => void;
}

/** One `task.createdAt` / `task.completedAt` row: label 12/18 dimmed + value 12/18 (brief 8.1). */
function DateRow({ label, value }: { label: string; value: string }) {
  return (
    <Group gap="xs" wrap="nowrap">
      <Text fz="sm" lh="sm" c="dimmed">
        {label}
      </Text>
      <Text fz="sm" lh="sm">
        {value}
      </Text>
    </Group>
  );
}

/**
 * TaskModal is the Task of P-15 (brief 8.1, 8.3): the header with the breadcrumb
 * `task.projectName` / `task.columnName`, the autosave indicator, the ⋯ menu and the close button;
 * the Title and the Description on the left; the properties and the dates on the
 * right. It owns the autosave engine and hands it to every field, so 016 (the
 * Description editor), 017 (the Attachments panel) and 018 (the Time block) plug
 * into the same queue. The Archive mode of 021 and the move-to-project item of 022
 * add themselves to these panes.
 */
export function TaskModal({ task, onClose }: TaskModalProps) {
  const { taskModalWidth, taskModalSidebarWidth } = useMantineTheme().other as TaskModalSizes;
  const desktop = useIsDesktop();
  const touch = useIsTouchLayout();
  const timeZone = useOwnerTimeZone();
  const queryClient = useQueryClient();
  const projects = useListProjects();
  const autosave = useTaskAutosave(task);
  const archive = useArchiveTaskAction();
  const restore = useRestoreTaskAction();
  // 031: the fields still report their focus, but the modal no longer reads it.
  // `useTaskModalEscape` decides from the event target, so one `Esc` in a
  // Popover, a stacked confirm or an inline edit never closes the whole modal.
  const [, setTitleEditing] = useState(false);
  const [, setDescriptionEditing] = useState(false);
  const [moving, setMoving] = useState(false);
  const descriptionFlushRef = useRef<(() => void) | null>(null);
  const now = Date.now();
  // P-13: an Archived Task opens read-only, with the banner and `common.delete`
  // as the only menu item; the Title is plain text and no field ever saves.
  const archived = task.archivedAt !== null;
  // P-13, brief 8.1: the `archive.toArchive` item is offered only for a Completed
  // Task that is not Archived; any other Task has no such item, and the server
  // answers 409 `task_not_completed` for it.
  const archivable = task.completedAt !== null && !archived;
  // P-7, brief 8.1, 9.15: `postpone.title` only for a Task with a Deadline that
  // is neither Completed nor Archived.
  const postponable = task.deadlineDate !== null && task.completedAt === null && !archived;
  // Brief §16 (041): a close by the Owner runs the close path first and leaves
  // the Task (`onClose`) when it ends; delete and move leave at once.
  const presence = useModalPresence(onClose);
  const close = presence.close;
  // P-19: the one `Esc` rule of this modal; Mantine's own listener is off below.
  useTaskModalEscape(true, close);
  // A Task with nowhere to go leaves the item off (brief 9.1). An Archived Task
  // cannot be moved at all (P-14), so the item is hidden for it.
  const canMove =
    task.archivedAt === null && otherProjects(projects.data ?? [], task.projectId).length > 0;

  async function remove(): Promise<void> {
    try {
      await deleteTask(task.id);
      queryClient.removeQueries({ queryKey: getGetTaskQueryKey(task.id) });

      for (const queryKey of [
        getGetBoardQueryKey(task.projectId),
        getGetAgendaQueryKey(),
        getListProjectsQueryKey(),
      ]) {
        void queryClient.invalidateQueries({ queryKey }, { cancelRefetch: false });
      }
      onClose();
    } catch (error) {
      notifications.show({
        color: 'red',
        icon: <TriangleAlert size={16} />,
        message: errorMessage(error),
      });
    }
  }

  const header = (
    <Flex
      h={48}
      p="0 8px 0 16px"
      align="center"
      gap="sm"
      style={{ borderBottom: '1px solid var(--mj-border)', flexShrink: 0 }}
    >
      <Breadcrumbs
        separator="/"
        separatorMargin={4}
        style={{ flex: 1, minWidth: 0, flexWrap: 'nowrap', overflow: 'hidden' }}
      >
        <Text fz="sm" lh="sm" c="dimmed" truncate>
          {task.projectName}
        </Text>
        <Text fz="sm" lh="sm" c="dimmed" truncate>
          {task.columnName}
        </Text>
      </Breadcrumbs>
      {/* P-13: an Archived Task shows no autosave indicator at all (brief 8.1). */}
      {archived ? null : (
        <>
          <Text
            aria-live="polite"
            fz="sm"
            lh="sm"
            c={autosave.status === 'error' ? undefined : 'dimmed'}
            style={
              autosave.status === 'error' ? { color: 'var(--mantine-color-error)' } : undefined
            }
          >
            {autosave.status === 'saving'
              ? t('task.saving')
              : autosave.status === 'error'
                ? t('task.notSaved')
                : t('task.saved')}
          </Text>
          {autosave.status === 'error' && !autosave.conflict ? (
            <Button size="compact-xs" variant="subtle" onClick={autosave.retry}>
              {t('common.retry')}
            </Button>
          ) : null}
        </>
      )}
      <Menu width={220} position="bottom-end">
        <Menu.Target>
          <Tooltip label={t('common.actions')}>
            <ActionIcon aria-label={t('common.actions')}>
              <Ellipsis size={16} />
            </ActionIcon>
          </Tooltip>
        </Menu.Target>
        <Menu.Dropdown>
          {/* `postpone.title` comes first (P-7, 9.15). The pick goes through the
              autosave of the modal: it queues behind a field save on the wire
              and sends the `version` the modal holds, and the answer refreshes
              the Task, the Board and the Agenda as every field save does. */}
          {postponable ? (
            <PostponeItems
              task={task}
              touch={touch}
              onPostpone={(date) => {
                void autosave.save({ deadlineDate: date, deadlineTime: task.deadlineTime });
              }}
            />
          ) : null}
          {/* 022's move item, then the 021 archive item for a
              Completed Task; the divider belongs to the items that are really
              there, so a menu of one item never opens with one (P-13, brief 8.1). */}
          {task.archivedAt === null ? (
            <Menu.Item
              leftSection={<FolderInput size={16} />}
              disabled={!canMove}
              onClick={() => setMoving(true)}
            >
              {t('task.moveToProject')}
            </Menu.Item>
          ) : null}
          {archivable ? (
            <>
              <Menu.Item leftSection={<Archive size={16} />} onClick={() => archive(task.id)}>
                {t('archive.toArchive')}
              </Menu.Item>
              <Menu.Divider />
            </>
          ) : null}
          <Menu.Item color="red" leftSection={<Trash size={16} />} onClick={confirmDelete}>
            {t('common.delete')}
          </Menu.Item>
        </Menu.Dropdown>
      </Menu>
      <Tooltip label={t('common.close')}>
        <ActionIcon aria-label={t('common.close')} onClick={close}>
          <X size={16} />
        </ActionIcon>
      </Tooltip>
    </Flex>
  );

  function confirmDelete(): void {
    openDeleteTaskConfirm(
      { timeEntryCount: task.timeEntryCount, attachmentCount: task.attachmentCount },
      () => {
        void remove();
      },
    );
  }

  const conflictAlert = autosave.conflict ? (
    <Alert
      variant="light"
      color="orange"
      icon={<TriangleAlert size={16} />}
      title={t('task.conflict')}
    >
      <Group gap="xs">
        <Button size="compact-sm" onClick={autosave.reloadLatest}>
          {t('task.loadLatest')}
        </Button>
        <Button size="compact-sm" variant="default" onClick={autosave.overwrite}>
          {t('task.overwrite')}
        </Button>
      </Group>
    </Alert>
  ) : null;

  const dates = (
    <Stack gap={4}>
      <DateRow
        label={t('task.createdAt')}
        value={formatMomentDate(task.createdAt, timeZone, now)}
      />
      {task.completedAt === null ? null : (
        <DateRow
          label={t('task.completedAt')}
          value={formatMomentDate(task.completedAt, timeZone, now)}
        />
      )}
    </Stack>
  );

  const properties = <TaskProperties task={task} autosave={autosave} />;
  // 017: a delete of an Attachment saves the pending Description first (P-11).
  const flushDescription = () => descriptionFlushRef.current?.();
  const attachmentsPanel = (
    <AttachmentsPanel task={task} autosave={autosave} flushDescription={flushDescription} />
  );

  // The Estimate is a field of the Task, so it saves through the one autosave
  // engine of the modal; the Time entries have their own mutations (P-9, P-15).
  const timeBlock = (
    <TimeBlock
      task={task}
      onEstimateSave={(minutes) => autosave.save({ estimateMinutes: minutes })}
    />
  );

  const title = archived ? (
    <Box
      data-field="title"
      style={{
        fontSize: 20,
        lineHeight: '28px',
        fontWeight: 600,
        overflowWrap: 'anywhere',
        whiteSpace: 'pre-wrap',
      }}
    >
      {task.title}
    </Box>
  ) : (
    <TitleField task={task} autosave={autosave} onEditingChange={setTitleEditing} />
  );
  // 017 uses `descriptionFlushRef` to save the pending Description before it uploads an image.
  const description = (
    <DescriptionEditor
      task={task}
      autosave={autosave}
      onEditingChange={setDescriptionEditing}
      flushRef={descriptionFlushRef}
      readOnly={archived}
    />
  );
  // 9.9: the dialog is rendered by the component that owns the menu, never
  // through `modals.open`, whose content sits outside the QueryClientProvider.
  // The answer is already in the Task cache, so the breadcrumb of the modal
  // shows the new Project and Column of the breadcrumb without a reload.
  const moveDialog = moving ? (
    <MoveToProjectDialog
      taskId={task.id}
      projectId={task.projectId}
      completed={task.completedAt !== null}
      onClose={() => setMoving(false)}
    />
  ) : null;

  // The banner of an Archived Task sits at the top of the left pane, or of the
  // single column below 48em (P-13, brief 8.1).
  const banner = archived ? (
    <ArchivedBanner onRestore={() => restore(task.id)} onDelete={confirmDelete} />
  ) : null;

  return (
    <Modal
      opened={presence.opened}
      onClose={close}
      onExitTransitionEnd={presence.onExitTransitionEnd}
      size={taskModalWidth}
      radius={desktop ? 'xl' : 0}
      padding={0}
      yOffset={48}
      fullScreen={!desktop}
      withCloseButton={false}
      closeOnEscape={false}
      data-mj-task-modal="true"
      aria-label={task.title}
    >
      <Box
        style={{
          display: 'flex',
          flexDirection: 'column',
          maxHeight: desktop ? 'calc(100dvh - 96px)' : undefined,
          height: desktop ? undefined : '100%',
        }}
      >
        {header}
        {desktop ? (
          <Flex align="stretch">
            <Box
              style={{
                flex: 1,
                minWidth: 0,
                minHeight: 0,
                overflowY: 'auto',
                padding: '16px 24px 24px',
              }}
            >
              <Stack gap="sm">
                {banner}
                {conflictAlert}
                {title}
                {description}
              </Stack>
            </Box>
            <Box
              w={taskModalSidebarWidth}
              bg="var(--mj-sidebar-bg)"
              style={{
                minHeight: 0,
                overflowY: 'auto',
                padding: 16,
                borderLeft: '1px solid var(--mj-border)',
              }}
            >
              <Stack gap="lg">
                {properties}
                {timeBlock}
                {attachmentsPanel}
                {dates}
              </Stack>
            </Box>
          </Flex>
        ) : (
          <Box style={{ padding: 16 }}>
            <Stack gap="sm">
              {banner}
              {conflictAlert}
              {title}
              {properties}
              {description}
              {timeBlock}
              {attachmentsPanel}
              {dates}
            </Stack>
          </Box>
        )}
      </Box>
      {moveDialog}
    </Modal>
  );
}
