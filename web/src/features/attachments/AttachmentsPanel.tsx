import {
  ActionIcon,
  AspectRatio,
  Box,
  Button,
  FileButton,
  Group,
  Image,
  Loader,
  Popover,
  SimpleGrid,
  Stack,
  Text,
  UnstyledButton,
} from '@mantine/core';
import { useFocusWithin, useHover, useMediaQuery } from '@mantine/hooks';
import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { Plus, Trash, TriangleAlert } from 'lucide-react';
import { useCallback, useState } from 'react';
import { errorMessage } from '../../api/errors';
import {
  deleteAttachment,
  getListAttachmentsQueryKey,
  useListAttachments,
} from '../../api/gen/endpoints/attachments/attachments';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import { getGetTaskQueryKey } from '../../api/gen/endpoints/tasks/tasks';
import type { Attachment, Task } from '../../api/gen/model';
import { t } from '../../i18n/t';
import type { TaskAutosave } from '../task/useTaskAutosave';
import { AttachmentLightbox } from './AttachmentLightbox';
import { formatFileSize, IMAGE_TYPES, uploadErrorMessage } from './uploadRules';
import { useAttachmentUpload } from './useAttachmentUpload';

/** P-11: a Task holds at most 100 Attachments; the control is disabled at 100. */
const MAX_PER_TASK = 100;

export interface AttachmentsPanelProps {
  task: Task;
  autosave: TaskAutosave;
  /** Saves the pending Description before a delete rewrites it (P-11, P-15). */
  flushDescription: () => void;
}

interface AttachmentTileProps {
  attachment: Attachment;
  /** An Archived Task is read-only: no trash (brief 8.1, P-13). */
  readOnly: boolean;
  onDelete: (attachment: Attachment) => void;
}

/**
 * AttachmentTile is one item of the panel grid (brief 8.1): a 3/2 thumbnail, the
 * file name at 12/18 on one line and the size at 11/16 dimmed. The thumbnail is
 * the button that opens the lightbox; the trash is a sibling of that button,
 * absolutely positioned over the thumbnail, because a button inside a button is
 * invalid DOM. It is visible on hover and focus-within, and always on a touch
 * layout (brief 8.1, design spec §8.4).
 */
function AttachmentTile({ attachment, readOnly, onDelete }: AttachmentTileProps) {
  const hovered = useHover();
  const focusWithin = useFocusWithin();
  // A touch layout has no hover, so its trash is always visible (brief 8.1).
  const touch = useMediaQuery('(hover: none)');
  const [confirming, setConfirming] = useState(false);
  const [lightbox, setLightbox] = useState(false);

  const setRef = useCallback(
    (node: HTMLElement | null) => {
      hovered.ref(node);
      focusWithin.ref(node);
    },
    [hovered.ref, focusWithin.ref],
  );

  const showDelete = !readOnly && (touch || hovered.hovered || focusWithin.focused || confirming);

  return (
    <Box ref={setRef} style={{ position: 'relative' }}>
      {readOnly ? null : (
        <Popover
          width={260}
          position="bottom-end"
          withArrow
          shadow="md"
          opened={confirming}
          onChange={setConfirming}
        >
          <Popover.Target>
            <ActionIcon
              size="sm"
              radius={4}
              aria-label={t('common.delete')}
              onClick={() => setConfirming(true)}
              style={{
                position: 'absolute',
                top: 4,
                right: 4,
                zIndex: 1,
                backgroundColor: 'var(--mj-card-bg)',
                opacity: showDelete ? 1 : 0,
              }}
            >
              <Trash size={14} />
            </ActionIcon>
          </Popover.Target>
          <Popover.Dropdown>
            <Stack gap="xs">
              <Text fz="md" lh="md">
                {t('attachments.deleteConfirm')}
              </Text>
              {attachment.usedInDescription ? (
                <Text fz="sm" lh="sm" c="dimmed">
                  {t('attachments.usedInDescription')}
                </Text>
              ) : null}
              <Group justify="flex-end" gap="xs">
                <Button size="compact-sm" variant="default" onClick={() => setConfirming(false)}>
                  {t('common.cancel')}
                </Button>
                <Button
                  size="compact-sm"
                  color="red"
                  onClick={() => {
                    setConfirming(false);
                    onDelete(attachment);
                  }}
                >
                  {t('common.delete')}
                </Button>
              </Group>
            </Stack>
          </Popover.Dropdown>
        </Popover>
      )}
      <UnstyledButton
        aria-label={attachment.fileName}
        onClick={() => setLightbox(true)}
        style={{ display: 'block', width: '100%', textAlign: 'left' }}
      >
        <Stack gap={4}>
          <AspectRatio ratio={3 / 2}>
            <Image
              src={attachment.url}
              alt={attachment.fileName}
              radius={4}
              fit="cover"
              style={{ border: '1px solid var(--mj-border)' }}
            />
          </AspectRatio>
          <Text fz="sm" lh="sm" truncate>
            {attachment.fileName}
          </Text>
          <Text fz="xs" lh="xs" c="dimmed">
            {formatFileSize(attachment.sizeBytes)}
          </Text>
        </Stack>
      </UnstyledButton>
      {lightbox ? (
        <AttachmentLightbox attachment={attachment} onClose={() => setLightbox(false)} />
      ) : null}
    </Box>
  );
}

/**
 * AttachmentsPanel is the Attachments block of the Task modal (P-11, brief 8.1):
 * a title row with the Add button and a pending loader, and a two-column grid of
 * thumbnails. Add creates Attachments without touching the Description; the
 * trash asks in a popover before it deletes one, and a delete goes through the
 * Task autosave queue so it never races a save (P-11, P-15).
 */
export function AttachmentsPanel({ task, autosave, flushDescription }: AttachmentsPanelProps) {
  const queryClient = useQueryClient();
  const { uploadFile, pending } = useAttachmentUpload(task);
  const { data } = useListAttachments(task.id);
  const attachments = data ?? [];
  const archived = task.archivedAt !== null;
  const atLimit = task.attachmentCount >= MAX_PER_TASK;

  function addFiles(files: File[]): void {
    for (const file of files) {
      void uploadFile(file).catch((error: unknown) => {
        notifications.show({
          color: 'red',
          icon: <TriangleAlert size={16} />,
          message: uploadErrorMessage(error),
        });
      });
    }
  }

  async function removeAttachment(attachment: Attachment): Promise<void> {
    try {
      flushDescription();
      await autosave.runExclusive(async () => {
        const saved = await deleteAttachment(attachment.id);
        queryClient.setQueryData(getGetTaskQueryKey(saved.id), saved);
      });

      for (const queryKey of [
        getListAttachmentsQueryKey(task.id),
        getGetBoardQueryKey(task.projectId),
      ]) {
        void queryClient.invalidateQueries({ queryKey }, { cancelRefetch: false });
      }
    } catch (error) {
      notifications.show({
        color: 'red',
        icon: <TriangleAlert size={16} />,
        message: errorMessage(error),
      });
    }
  }

  return (
    <Stack gap={8}>
      <Group h={26} gap="xs" wrap="nowrap">
        <Text component="h3" fz={14} lh="20px" fw={600} m={0}>
          {t('attachments.title')}
        </Text>
        <Group gap="xs" ml="auto" wrap="nowrap">
          {pending > 0 ? <Loader size="xs" /> : null}
          {archived ? null : (
            <FileButton
              multiple
              accept={IMAGE_TYPES.join(',')}
              onChange={addFiles}
              disabled={atLimit}
            >
              {(props) => (
                <Button
                  {...props}
                  size="compact-sm"
                  variant="subtle"
                  leftSection={<Plus size={16} />}
                  disabled={atLimit}
                >
                  {t('attachments.add')}
                </Button>
              )}
            </FileButton>
          )}
        </Group>
      </Group>
      {attachments.length > 0 ? (
        <SimpleGrid cols={2} spacing={8}>
          {attachments.map((attachment) => (
            <AttachmentTile
              key={attachment.id}
              attachment={attachment}
              readOnly={archived}
              onDelete={(target) => {
                void removeAttachment(target);
              }}
            />
          ))}
        </SimpleGrid>
      ) : null}
    </Stack>
  );
}
