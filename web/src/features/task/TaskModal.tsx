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
import { Archive, Ellipsis, Trash, TriangleAlert, X } from 'lucide-react';
import { useRef, useState } from 'react';
import { errorMessage } from '../../api/errors';
import { getGetAgendaQueryKey } from '../../api/gen/endpoints/agenda/agenda';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import { getListProjectsQueryKey } from '../../api/gen/endpoints/projects/projects';
import { deleteTask, getGetTaskQueryKey } from '../../api/gen/endpoints/tasks/tasks';
import type { Task } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { formatMomentDate } from '../../lib/dates';
import { useIsDesktop } from '../../lib/useIsDesktop';
import type { AppFrameSizes } from '../../theme/theme';
import { ArchivedBanner } from '../archive/ArchivedBanner';
import { useArchiveTaskAction, useRestoreTaskAction } from '../archive/useArchiveActions';
import { AttachmentsPanel } from '../attachments/AttachmentsPanel';
import { DescriptionEditor } from '../editor/DescriptionEditor';
import { useOwnerTimeZone } from '../settings/ownerTimeZone';
import { TimeBlock } from '../time/TimeBlock';
import { openDeleteTaskConfirm } from './openDeleteTaskConfirm';
import { TaskProperties } from './TaskProperties';
import { TitleField } from './TitleField';
import { useTaskAutosave } from './useTaskAutosave';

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
  const timeZone = useOwnerTimeZone();
  const queryClient = useQueryClient();
  const autosave = useTaskAutosave(task);
  const archive = useArchiveTaskAction();
  const restore = useRestoreTaskAction();
  const [titleEditing, setTitleEditing] = useState(false);
  const [descriptionEditing, setDescriptionEditing] = useState(false);
  const descriptionFlushRef = useRef<(() => void) | null>(null);
  const now = Date.now();
  // P-13: an Archived Task opens read-only, with the banner and `common.delete`
  // as the only menu item; the Title is plain text and no field ever saves.
  const archived = task.archivedAt !== null;
  // P-13, brief 8.1: the `archive.toArchive` item is offered only for a Completed
  // Task that is not Archived; any other Task has no such item, and the server
  // answers 409 `task_not_completed` for it.
  const archivable = task.completedAt !== null && !archived;
  // P-19: `Esc` in the Title input or in the Description must not close the dialog.
  const fieldEditing = titleEditing || descriptionEditing;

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
          {/* An Archived or non-Completed Task only deletes (P-13, brief 8.1).
              022 adds the move to another Project before the archive item, and
              this group then gains the leading divider; today the archive item
              is the first item, so a divider here would open the menu. The
              divider below belongs to the items that are really there and never
              doubles. */}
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
        <ActionIcon aria-label={t('common.close')} onClick={onClose}>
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

  // The banner of an Archived Task sits at the top of the left pane, or of the
  // single column below 48em (P-13, brief 8.1).
  const banner = archived ? (
    <ArchivedBanner onRestore={() => restore(task.id)} onDelete={confirmDelete} />
  ) : null;

  return (
    <Modal
      opened
      onClose={onClose}
      size={taskModalWidth}
      radius={desktop ? 'md' : 0}
      padding={0}
      yOffset={48}
      fullScreen={!desktop}
      withCloseButton={false}
      closeOnEscape={!fieldEditing}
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
    </Modal>
  );
}
