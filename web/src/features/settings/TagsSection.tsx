import {
  ActionIcon,
  Box,
  Button,
  Group,
  Modal,
  MultiSelect,
  SegmentedControl,
  Stack,
  Text,
  TextInput,
  Title,
  UnstyledButton,
} from '@mantine/core';
import { useForm } from '@mantine/form';
import { useHover, useMergedRef } from '@mantine/hooks';
import { modals } from '@mantine/modals';
import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { Trash } from 'lucide-react';
import { useState } from 'react';
import { errorMessage, fieldErrorMessage } from '../../api/errors';
import { ApiError } from '../../api/fetcher';
import { getGetCycleQueryKey } from '../../api/gen/endpoints/cycle/cycle';
import {
  deleteTag,
  getListTagsQueryKey,
  updateTag,
  useListTags,
} from '../../api/gen/endpoints/tags/tags';
import type { Importance, Tag, TagPatch } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { useIsTouchLayout } from '../../lib/useIsMobile';
import { useRowActionsVisible } from '../time/TimeEntryRow';
import { IMPORTANCE_LABELS, NO_IMPORTANCE, tagDetails, tagUseParts, tagUseText } from './tagUse';

/** The name column of a Tag row (brief 10.5). */
const TAG_NAME_WIDTH = 160;
/** P-23: a Tag name has 1 to 40 characters. */
const TAG_NAME_MAX_LENGTH = 40;

/**
 * TagsSection is the Settings section of the Tags (P-23, brief 10.5): one row
 * per Tag in name order; a row opens the Tag edit dialog (9.19), its trash
 * deletes an unused Tag at once and asks first for a used one (9.20). There is
 * no create button: a Tag is created where it is used. The markup of the
 * section is the `Section` of `SettingsPage.tsx`: an h2 title, 12 px, then the
 * rows.
 */
export function TagsSection() {
  const tags = useListTags();
  const [editing, setEditing] = useState<Tag | null>(null);

  if (tags.data === undefined) {
    return null;
  }

  const names = new Map(tags.data.map((tag) => [tag.id, tag.name]));

  return (
    <Box>
      <Title order={2}>{t('settings.tags.title')}</Title>
      <Stack gap={12} mt={12}>
        {tags.data.length === 0 ? (
          <Text fz={13} lh="20px" c="dimmed">
            {t('settings.tags.empty')}
          </Text>
        ) : (
          <Box>
            {tags.data.map((tag) => (
              <TagRow
                key={tag.id}
                tag={tag}
                details={tagDetails(tag, names)}
                onEdit={() => setEditing(tag)}
              />
            ))}
          </Box>
        )}
        <Modal
          opened={editing !== null}
          onClose={() => setEditing(null)}
          size="md"
          title={t('settings.tags.editTitle')}
        >
          {editing === null ? null : (
            <TagForm
              key={editing.id}
              tag={editing}
              tags={tags.data}
              onClose={() => setEditing(null)}
            />
          )}
        </Modal>
      </Stack>
    </Box>
  );
}

/** One Tag row of brief 10.5: 40 px, the name and details as one button, the trash beside it. */
function TagRow({ tag, details, onEdit }: { tag: Tag; details: string; onEdit: () => void }) {
  const queryClient = useQueryClient();
  const touch = useIsTouchLayout();
  const { hovered, ref: hoverRef } = useHover<HTMLDivElement>();
  const { ref: actionsRef, visible } = useRowActionsVisible<HTMLDivElement>();
  const ref = useMergedRef(hoverRef, actionsRef);

  function remove() {
    deleteTag(tag.id)
      .catch((failure: unknown) => {
        notifications.show({ color: 'red', message: errorMessage(failure) });
      })
      .finally(() => {
        void queryClient.invalidateQueries({ queryKey: getListTagsQueryKey() });
        // P-23: a deleted Tag is cleared from the Cycle mapping (phase D).
        void queryClient.invalidateQueries({ queryKey: getGetCycleQueryKey() });
      });
  }

  function confirmRemove() {
    // P-23: a Tag that nothing uses is deleted at once, with no dialog.
    if (tagUseParts(tag).length === 0) {
      remove();

      return;
    }

    // brief 9.20: no title, the P-23 question is the text.
    modals.openConfirmModal({
      size: 'sm',
      children: (
        <Text fz="md" lh="md">
          {tagUseText(tag)}
        </Text>
      ),
      labels: { confirm: t('common.delete'), cancel: t('common.cancel') },
      confirmProps: { color: 'red' },
      onConfirm: remove,
    });
  }

  return (
    <Box
      ref={ref}
      data-tag-row={tag.name}
      style={{
        display: 'flex',
        alignItems: 'center',
        gap: 12,
        height: 40,
        padding: '0 4px 0 10px',
        borderBottom: '1px solid var(--mj-border)',
        background: hovered ? 'var(--mj-row-hover)' : undefined,
      }}
    >
      <UnstyledButton
        aria-label={tag.name}
        onClick={onEdit}
        style={{
          flex: 1,
          minWidth: 0,
          height: '100%',
          display: 'flex',
          alignItems: 'center',
          gap: 12,
          textAlign: 'left',
        }}
      >
        <Box w={TAG_NAME_WIDTH} style={{ flexShrink: 0 }}>
          <Text fz={13} lh="20px" fw={500} truncate>
            {tag.name}
          </Text>
        </Box>
        <Box style={{ flex: 1, minWidth: 0 }}>
          <Text fz={12} lh="18px" c="dimmed" truncate>
            {details}
          </Text>
        </Box>
      </UnstyledButton>
      <ActionIcon
        aria-label={t('common.delete')}
        style={{ opacity: visible || touch ? 1 : 0, transition: 'opacity 100ms', flexShrink: 0 }}
        onClick={confirmRemove}
      >
        <Trash size={16} />
      </ActionIcon>
    </Box>
  );
}

interface TagFormValues {
  name: string;
  defaultImportance: Importance | typeof NO_IMPORTANCE;
  incompatible: string[];
}

/**
 * TagForm is the body of the Tag edit dialog (brief 9.19): the name, the
 * default Importance and the incompatible Tags (the other Tags in name order).
 * The save sends only the fields that changed (A-7).
 */
function TagForm({ tag, tags, onClose }: { tag: Tag; tags: Tag[]; onClose: () => void }) {
  const queryClient = useQueryClient();
  const [pending, setPending] = useState(false);

  const form = useForm<TagFormValues>({
    initialValues: {
      name: tag.name,
      defaultImportance: tag.defaultImportance ?? NO_IMPORTANCE,
      incompatible: tag.incompatibleTagIds.map(String),
    },
    validate: {
      name: (value) =>
        [...value.trim()].length > TAG_NAME_MAX_LENGTH ? fieldErrorMessage('too_long') : null,
    },
  });

  async function submit(values: TagFormValues) {
    const name = values.name.trim();
    const defaultImportance =
      values.defaultImportance === NO_IMPORTANCE ? null : values.defaultImportance;
    const incompatibleTagIds = values.incompatible.map(Number);
    const patch: TagPatch = {};

    if (name !== tag.name) {
      patch.name = name;
    }

    if (defaultImportance !== tag.defaultImportance) {
      patch.defaultImportance = defaultImportance;
    }

    if (incompatibleTagIds.join() !== tag.incompatibleTagIds.join()) {
      patch.incompatibleTagIds = incompatibleTagIds;
    }

    setPending(true);

    try {
      await updateTag(tag.id, patch);
      await queryClient.invalidateQueries({ queryKey: getListTagsQueryKey() });
      onClose();
    } catch (failure) {
      if (failure instanceof ApiError && failure.code === 'name_taken') {
        form.setFieldError('name', t('settings.tags.nameTaken'));
      } else {
        notifications.show({ color: 'red', message: errorMessage(failure) });
      }
    } finally {
      setPending(false);
    }
  }

  return (
    <form onSubmit={form.onSubmit((values) => void submit(values))}>
      <Stack gap={12}>
        <TextInput label={t('task.titleLabel')} data-autofocus {...form.getInputProps('name')} />
        <Box>
          <Text fz="sm" lh="sm" fw={500} mb={4}>
            {t('settings.tags.defaultImportance')}
          </Text>
          <SegmentedControl
            size="xs"
            fullWidth
            aria-label={t('settings.tags.defaultImportance')}
            data={(Object.keys(IMPORTANCE_LABELS) as (keyof typeof IMPORTANCE_LABELS)[]).map(
              (value) => ({ value, label: t(IMPORTANCE_LABELS[value]) }),
            )}
            {...form.getInputProps('defaultImportance')}
          />
        </Box>
        <MultiSelect
          label={t('settings.tags.incompatible')}
          searchable
          data={tags
            .filter((other) => other.id !== tag.id)
            .map((other) => ({ value: String(other.id), label: other.name }))}
          {...form.getInputProps('incompatible')}
        />
        <Group justify="flex-end" gap={8} mt={4}>
          <Button variant="default" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button type="submit" loading={pending} disabled={form.values.name.trim() === ''}>
            {t('common.save')}
          </Button>
        </Group>
      </Stack>
    </form>
  );
}
