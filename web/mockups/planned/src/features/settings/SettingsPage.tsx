import {
  ActionIcon,
  Box,
  Button,
  Group,
  Modal,
  MultiSelect,
  SegmentedControl,
  Select,
  Stack,
  Text,
  TextInput,
  Title,
  UnstyledButton,
  useMantineTheme,
} from '@mantine/core';
import { useForm } from '@mantine/form';
import { useHover, useMediaQuery, useMergedRef } from '@mantine/hooks';
import { modals } from '@mantine/modals';
import { notifications } from '@mantine/notifications';
import { errorMessage, fieldErrorMessage } from '@product/api/errors';
import { ApiError } from '@product/api/fetcher';
import { useLogoutAll } from '@product/api/gen/endpoints/auth/auth';
import { useGetMeta } from '@product/api/gen/endpoints/meta/meta';
import { useGetSettings } from '@product/api/gen/endpoints/settings/settings';
import type { Settings, SettingsPatch } from '@product/api/gen/model';
import { afterLogout } from '@product/features/auth/session';
import { BackupSection } from '@product/features/settings/BackupSection';
import { GeneralSection } from '@product/features/settings/GeneralSection';
import { NotificationsSection } from '@product/features/settings/NotificationsSection';
import { useSaveSettings } from '@product/features/settings/useSaveSettings';
import { useRowActionsVisible } from '@product/features/time/TimeEntryRow';
import { plural } from '@product/i18n/plural';
import { useIsTouchLayout } from '@product/lib/useIsMobile';
import type { AppFrameSizes } from '@product/theme/theme';
import { useQueryClient } from '@tanstack/react-query';
import { LogOut, Trash } from 'lucide-react';
import { type ReactNode, useEffect, useState } from 'react';
import { useNavigate } from 'react-router';
import {
  deleteTag,
  getListTagsQueryKey,
  type Importance,
  type Tag,
  type TagPatch,
  updateTag,
  useListTags,
} from '../../../api/tags';
import { CycleSection } from '../../../features/settings/CycleSection';
import { ru } from '../../i18n/ru';
import { format, type MessageKey, t } from '../../i18n/t';
import { TelegramSection } from './TelegramSection';

/** The `theme.other` numbers of brief §3.3 this page reads. The app frame keys belong to
 * the theme's own type, so the intersection keeps the assertion below honest. */
type SettingsSizes = AppFrameSizes & {
  settingsMaxWidth: number;
  pagePadding: number;
  pagePaddingMobile: number;
};

/** Below this width the page padding of brief §10.5 shrinks to 16. */
const narrowQuery = '(max-width: 47.99em)';

/*
 * The planned Settings page (ADR 0008): the product page of `web/src` plus the
 * planned sections in the P-18 order. Phase A (task 045) adds «Архив» after the
 * notifications; phase B (task 046) adds «Теги» before it; phase T (task 048)
 * extends the Telegram section in its own override; phase D (task 050) adds
 * «Цикл» after «Архив».
 * The siblings come from `@product/`: once one of them has an override, this
 * page imports it by its relative path instead.
 */

/** api-planned.md block A/1: `AutoArchiveDays`, the days without a change; 0 = never. */
const AutoArchiveDays = { Never: 0, Days3: 3, Days7: 7, Days14: 14, Days30: 30 } as const;
type AutoArchiveDays = (typeof AutoArchiveDays)[keyof typeof AutoArchiveDays];

/** api-planned.md blocks A/2 and A/3: `autoArchiveDays` of `Settings` and `SettingsPatch`. */
type PlannedSettings = Settings & { autoArchiveDays?: AutoArchiveDays };
type PlannedSettingsPatch = SettingsPatch & { autoArchiveDays?: AutoArchiveDays };

/** The auto-archive Select of brief 10.5; its description keeps the 400 px of the inputs. */
const autoArchiveWidth = 200;
const controlMaxWidth = 400;

/**
 * SettingsPage is the `/settings` page of P-18 and brief §10.5: the sections in
 * the P-18 order — general, Telegram, notifications, (phase B) Tags, (phase A)
 * archive, (phase D) Cycle, backups, security, about.
 */
export function SettingsPage() {
  const { settingsMaxWidth, pagePadding, pagePaddingMobile } = useMantineTheme()
    .other as SettingsSizes;
  const narrow = useMediaQuery(narrowQuery);
  const { data } = useGetSettings();

  if (data === undefined) {
    return null;
  }

  return (
    <Box maw={settingsMaxWidth} p={narrow ? pagePaddingMobile : pagePadding}>
      <Stack gap={32}>
        <Section title={t('settings.general')}>
          <GeneralSection settings={data} />
        </Section>
        <TelegramSection />
        <NotificationsSection settings={data} />
        <TagsSection />
        <ArchiveSection settings={data} />
        <CycleSection />
        <BackupSection lastBackupAt={data.lastBackupAt} timeZone={data.timeZone ?? 'UTC'} />
        <SecuritySection />
        <AboutSection />
      </Stack>
    </Box>
  );
}

/** A section of brief §10.5: an h2 title, 12 px, then its controls. */
function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <Box>
      <Title order={2}>{title}</Title>
      <Stack gap={12} mt={12}>
        {children}
      </Stack>
    </Box>
  );
}

/** The auto-archive options of P-13, in the order the frame shows them. */
function autoArchiveOptions(): { value: string; label: string }[] {
  return [
    { value: String(AutoArchiveDays.Never), label: t('settings.archive.never') },
    { value: String(AutoArchiveDays.Days3), label: t('settings.archive.days3') },
    { value: String(AutoArchiveDays.Days7), label: t('settings.archive.days7') },
    { value: String(AutoArchiveDays.Days14), label: t('settings.archive.days14') },
    { value: String(AutoArchiveDays.Days30), label: t('settings.archive.days30') },
  ];
}

/**
 * ArchiveSection is the auto-archive section of P-13 and brief 10.5 (phase A):
 * one Select that saves at once, as the fields of the notifications section,
 * and restores the stored value when the API rejects it.
 */
function ArchiveSection({ settings }: { settings: PlannedSettings }) {
  const { save } = useSaveSettings();
  const stored = settings.autoArchiveDays === undefined ? null : String(settings.autoArchiveDays);
  const [days, setDays] = useState(stored);

  useEffect(() => setDays(stored), [stored]);

  return (
    <Section title={t('settings.archive.title')}>
      <Select
        label={t('settings.archive.autoArchive')}
        description={t('settings.archive.autoArchiveHelp')}
        // Mantine 9 puts the description above the input; brief §10.5 draws it below.
        inputWrapperOrder={['label', 'input', 'description', 'error']}
        data={autoArchiveOptions()}
        value={days}
        maw={controlMaxWidth}
        styles={{ wrapper: { width: autoArchiveWidth } }}
        allowDeselect={false}
        clearable={false}
        searchable={false}
        onChange={(value) => {
          if (value === null || value === days) {
            return;
          }

          const patch: PlannedSettingsPatch = { autoArchiveDays: Number(value) as AutoArchiveDays };
          setDays(value);
          save(patch).catch((failure: unknown) => {
            setDays(stored);
            notifications.show({ color: 'red', message: errorMessage(failure) });
          });
        }}
      />
    </Section>
  );
}

/** The name column of a Tag row (brief 10.5). */
const TAG_NAME_WIDTH = 160;
/** P-23: a Tag name has 1 to 40 characters. */
const TAG_NAME_MAX_LENGTH = 40;
/** The «Важность по умолчанию» value `null` («Нет») in the SegmentedControl. */
const NO_IMPORTANCE = 'none';

/** The Importance labels of P-23, with «Нет» for no default (brief 9.19). */
const IMPORTANCE_LABELS: Record<Importance | typeof NO_IMPORTANCE, MessageKey> = {
  none: 'settings.notifications.leadOff',
  low: 'task.importanceLow',
  normal: 'task.importanceNormal',
  high: 'task.importanceHigh',
};

/**
 * tagDetails is the details text of a Tag row (brief 10.5): «<label>: <value>»
 * for the default Importance and the incompatible Tags, joined with « · ».
 */
function tagDetails(tag: Tag, names: Map<number, string>): string {
  const parts: string[] = [];

  if (tag.defaultImportance !== null) {
    parts.push(
      t('settings.tags.detail', {
        label: t('settings.tags.defaultImportance'),
        value: t(IMPORTANCE_LABELS[tag.defaultImportance]),
      }),
    );
  }

  if (tag.incompatibleTagIds.length > 0) {
    parts.push(
      t('settings.tags.detail', {
        label: t('settings.tags.incompatible'),
        value: tag.incompatibleTagIds.map((id) => names.get(id) ?? '').join(', '),
      }),
    );
  }

  return parts.join(t('settings.tags.detailSeparator'));
}

/**
 * tagUseText is the delete question of P-23: the parts with a count above 0,
 * the last one joined with « и », the others with a comma.
 */
function tagUseText(tag: Tag): string {
  const parts: string[] = [];

  if (tag.taskCount > 0) {
    parts.push(format(plural(tag.taskCount, ru.settings.tags.deleteTasks), { n: tag.taskCount }));
  }

  // Phase C1: the Day rules that give the Tag.
  const dayRules = tag.dayRuleCount ?? 0;

  if (dayRules > 0) {
    parts.push(format(plural(dayRules, ru.settings.tags.deleteDayRules), { n: dayRules }));
  }

  const last = parts.pop() ?? '';
  const joined =
    parts.length === 0
      ? last
      : `${parts.join(t('settings.tags.partsComma'))}${t('settings.tags.partsAnd')}${last}`;

  return t('settings.tags.deleteText', { parts: joined });
}

/**
 * TagsSection is the Settings section «Теги» of P-23 and brief 10.5 (phase B):
 * one row per Tag in name order; a row opens the Tag edit dialog (9.19), its
 * trash deletes an unused Tag at once and asks first for a used one (9.20).
 * There is no create button: a Tag is created where it is used.
 */
function TagsSection() {
  const tags = useListTags();
  const [editing, setEditing] = useState<Tag | null>(null);

  if (tags.data === undefined) {
    return null;
  }

  const names = new Map(tags.data.map((tag) => [tag.id, tag.name]));

  return (
    <Section title={t('settings.tags.title')}>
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
    </Section>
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
      });
  }

  function confirmRemove() {
    // P-23: a Tag that nothing uses is deleted at once, with no dialog.
    if (tag.taskCount === 0 && (tag.dayRuleCount ?? 0) === 0) {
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
 * TagForm is the body of the Tag edit dialog (brief 9.19): «Название»,
 * «Важность по умолчанию» and «Несовместим с тегами» (the other Tags in name
 * order). «Сохранить» sends only the fields that changed (A-7).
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

/** The security section: the one button of P-17, end every session. */
function SecuritySection() {
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  const logout = useLogoutAll({
    mutation: {
      onSuccess: () => afterLogout(queryClient, navigate),
      onError: (error: unknown) => {
        if (error instanceof ApiError && error.status === 401) {
          afterLogout(queryClient, navigate);

          return;
        }

        notifications.show({ color: 'red', message: errorMessage(error) });
      },
    },
  });

  return (
    <Section title={t('settings.security')}>
      <Button
        variant="default"
        w="fit-content"
        leftSection={<LogOut size={16} />}
        loading={logout.isPending}
        onClick={() => logout.mutate()}
      >
        {t('settings.logoutAll')}
      </Button>
    </Section>
  );
}

/** The about section: the version of getMeta, and nothing while it loads. */
function AboutSection() {
  const { data } = useGetMeta();

  return (
    <Section title={t('settings.about')}>
      {data === undefined ? null : (
        <Text fz={13} lh="20px" c="dimmed">
          {t('settings.version', { version: data.version })}
        </Text>
      )}
    </Section>
  );
}
