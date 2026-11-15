import {
  ActionIcon,
  Box,
  Button,
  Group,
  Modal,
  Stack,
  Text,
  TextInput,
  Title,
  useMantineTheme,
} from '@mantine/core';
import { useHover, useMediaQuery, useMergedRef } from '@mantine/hooks';
import { modals } from '@mantine/modals';
import { notifications } from '@mantine/notifications';
import { errorMessage } from '@product/api/errors';
import { ApiError } from '@product/api/fetcher';
import { useLogoutAll } from '@product/api/gen/endpoints/auth/auth';
import { useGetMeta } from '@product/api/gen/endpoints/meta/meta';
import { useGetSettings } from '@product/api/gen/endpoints/settings/settings';
import type { Settings } from '@product/api/gen/model';
import { afterLogout } from '@product/features/auth/session';
import { ArchiveSection } from '@product/features/settings/ArchiveSection';
import { BackupSection } from '@product/features/settings/BackupSection';
import { CycleSection } from '@product/features/settings/CycleSection';
import { GeneralSection } from '@product/features/settings/GeneralSection';
import { NotificationsSection } from '@product/features/settings/NotificationsSection';
import { TagsSection } from '@product/features/settings/TagsSection';
import { TelegramSection } from '@product/features/settings/TelegramSection';
import { useRowActionsVisible } from '@product/features/time/TimeEntryRow';
import { formatMoment, formatMomentDate } from '@product/lib/dates';
import { useIsMobile, useIsTouchLayout } from '@product/lib/useIsMobile';
import type { AppFrameSizes } from '@product/theme/theme';
import { useQueryClient } from '@tanstack/react-query';
import { Check, Copy, LogOut, Plus, Trash } from 'lucide-react';
import { type ReactNode, useEffect, useRef, useState } from 'react';
import { useNavigate } from 'react-router';
import {
  type AgentToken,
  type AgentTokenCreated,
  designAgentTokens,
  designAgentTokenValue,
} from '../../../data/agentTokens';
import { t } from '../../i18n/t';

/** The `theme.other` numbers of brief §3.3 this page reads. */
type SettingsSizes = AppFrameSizes & {
  settingsMaxWidth: number;
  pagePadding: number;
  pagePaddingMobile: number;
};

/** Below this width the page padding of brief §10.5 shrinks to 16. */
const narrowQuery = '(max-width: 47.99em)';

/** P-30: an Instance holds at most 20 Agent tokens. */
const AGENT_TOKEN_LIMIT = 20;
/** P-30: an Agent token name has 1 to 100 characters. */
const AGENT_TOKEN_NAME_MAX_LENGTH = 100;
/** The name column of brief 10.5. */
const AGENT_TOKEN_NAME_WIDTH = 160;

/**
 * The planned Settings page of phase M: the product page, with «Агенты»
 * between «Резервные копии» and «Безопасность» (P-18, brief 10.5).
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
        <AgentsSection settings={data} />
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

/** The «Агенты» section of P-30 and brief 10.5, backed by planned data only. */
function AgentsSection({ settings }: { settings: Settings }) {
  const [tokens, setTokens] = useState(designAgentTokens);
  const [creating, setCreating] = useState(false);
  const [created, setCreated] = useState<AgentTokenCreated | null>(null);
  const address = (settings.publicUrl ?? window.location.origin).replace(/\/$/, '');
  const timeZone = settings.timeZone ?? 'UTC';

  function create(name: string) {
    const token: AgentToken = {
      id: Math.max(0, ...tokens.map((item) => item.id)) + 1,
      name,
      createdAt: Date.now(),
      lastUsedAt: null,
    };
    setTokens((current) => [...current, token]);
    setCreating(false);
    // No server exists in phase M yet: the mockup uses the design-only value.
    setCreated({ token, value: designAgentTokenValue });
  }

  function confirmRevoke(token: AgentToken) {
    modals.openConfirmModal({
      size: 'sm',
      title: t('settings.agents.revokeTitle', { name: token.name }),
      children: (
        <Text fz={13} lh="20px">
          {t('settings.agents.revokeText')}
        </Text>
      ),
      labels: { confirm: t('settings.agents.revoke'), cancel: t('common.cancel') },
      confirmProps: { color: 'red' },
      onConfirm: () => setTokens((current) => current.filter((item) => item.id !== token.id)),
    });
  }

  return (
    <Section title={t('settings.agents.title')}>
      <Text fz={12} lh="18px" c="dimmed">
        {t('settings.agents.description', { address: `${address}/mcp` })}
      </Text>
      {tokens.length === 0 ? (
        <Text fz={13} lh="20px" c="dimmed">
          {t('settings.agents.empty')}
        </Text>
      ) : (
        <Box>
          {tokens.map((token) => (
            <AgentTokenRow
              key={token.id}
              token={token}
              timeZone={timeZone}
              onRevoke={() => confirmRevoke(token)}
            />
          ))}
        </Box>
      )}
      {tokens.length >= AGENT_TOKEN_LIMIT ? (
        <Text fz={12} lh="18px" c="dimmed">
          {t('settings.agents.limitHint')}
        </Text>
      ) : (
        <Button
          variant="default"
          w="fit-content"
          leftSection={<Plus size={16} />}
          onClick={() => setCreating(true)}
        >
          {t('settings.agents.create')}
        </Button>
      )}
      <Modal
        opened={creating}
        onClose={() => setCreating(false)}
        size="md"
        title={t('settings.agents.createTitle')}
      >
        {creating ? (
          <AgentTokenNewForm
            names={tokens.map((token) => token.name)}
            onCancel={() => setCreating(false)}
            onCreate={create}
          />
        ) : null}
      </Modal>
      <AgentTokenCreatedDialog
        opened={created !== null}
        onClose={() => setCreated(null)}
        address={address}
        value={created?.value ?? ''}
      />
    </Section>
  );
}

/** One Agent token row of brief 10.5. The row itself has no click action. */
function AgentTokenRow({
  token,
  timeZone,
  onRevoke,
}: {
  token: AgentToken;
  timeZone: string;
  onRevoke: () => void;
}) {
  const narrow = useIsMobile();
  const touch = useIsTouchLayout();
  const { hovered, ref: hoverRef } = useHover<HTMLDivElement>();
  const { ref: actionsRef, visible } = useRowActionsVisible<HTMLDivElement>();
  const ref = useMergedRef(hoverRef, actionsRef);
  const created = t('settings.agents.created', {
    value: formatMomentDate(token.createdAt, timeZone, Date.now()),
  });
  const usedMoment =
    token.lastUsedAt === null ? null : formatMoment(token.lastUsedAt, timeZone, Date.now());
  const used =
    usedMoment === null
      ? t('settings.agents.unused')
      : t('settings.agents.used', {
          value: usedMoment.charAt(0).toLocaleLowerCase('ru') + usedMoment.slice(1),
        });

  return (
    <Box
      ref={ref}
      data-agent-row={token.name}
      style={{
        display: 'flex',
        alignItems: 'center',
        gap: 12,
        minHeight: 40,
        height: narrow ? undefined : 40,
        padding: narrow ? '4px 4px 4px 10px' : '0 4px 0 10px',
        borderBottom: '1px solid var(--mj-border)',
        background: hovered ? 'var(--mj-row-hover)' : undefined,
      }}
    >
      <Box
        style={{
          flex: 1,
          minWidth: 0,
          display: 'flex',
          flexDirection: narrow ? 'column' : 'row',
          alignItems: narrow ? 'flex-start' : 'center',
          gap: narrow ? 0 : 12,
        }}
      >
        <Box w={narrow ? undefined : AGENT_TOKEN_NAME_WIDTH} style={{ flexShrink: 0 }}>
          <Text fz={13} lh="20px" fw={500} truncate>
            {token.name}
          </Text>
        </Box>
        <Box style={{ flex: 1, minWidth: 0 }}>
          <Text fz={12} lh="18px" c="dimmed" truncate={!narrow}>
            {created}
            {t('settings.tags.detailSeparator')}
            {used}
          </Text>
        </Box>
      </Box>
      <ActionIcon
        aria-label={t('settings.agents.revoke')}
        style={{ opacity: visible || touch ? 1 : 0, transition: 'opacity 100ms', flexShrink: 0 }}
        onClick={onRevoke}
      >
        <Trash size={16} />
      </ActionIcon>
    </Box>
  );
}

/** The create form of brief 9.22. Empty names keep «Создать» disabled. */
function AgentTokenNewForm({
  names,
  onCancel,
  onCreate,
}: {
  names: string[];
  onCancel: () => void;
  onCreate: (name: string) => void;
}) {
  const [name, setName] = useState('');
  const [nameError, setNameError] = useState<string | null>(null);

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        const trimmed = name.trim();
        if (
          names.some((item) => item.localeCompare(trimmed, 'ru', { sensitivity: 'accent' }) === 0)
        ) {
          setNameError(t('errors.name_taken'));
          return;
        }
        onCreate(trimmed);
      }}
    >
      <Stack gap={12}>
        <TextInput
          label={t('task.titleLabel')}
          placeholder={t('settings.agents.namePlaceholder')}
          data-autofocus
          maxLength={AGENT_TOKEN_NAME_MAX_LENGTH}
          value={name}
          error={nameError}
          onChange={(event) => {
            setName(event.currentTarget.value);
            setNameError(null);
          }}
        />
        <Group justify="flex-end" gap={8} mt={4}>
          <Button variant="default" onClick={onCancel}>
            {t('common.cancel')}
          </Button>
          <Button type="submit" disabled={name.trim() === ''}>
            {t('common.create')}
          </Button>
        </Group>
      </Stack>
    </form>
  );
}

/** The created dialog of brief 9.23, exported for design-only frame 87. */
export function AgentTokenCreatedDialog({
  opened,
  onClose,
  address,
  value,
}: {
  opened: boolean;
  onClose: () => void;
  address: string;
  value: string;
}) {
  const command = `claude mcp add --transport http microjira ${address}/mcp --header "Authorization: Bearer ${value}"`;

  return (
    <Modal opened={opened} onClose={onClose} size="md" title={t('settings.agents.createdTitle')}>
      <Stack gap={12}>
        <Text fz={13} lh="20px">
          {t('settings.agents.createdHelp')}
        </Text>
        <CopyField label={t('settings.agents.token')} value={value} />
        <CopyField label={t('settings.agents.command')} value={command} />
        <Group justify="flex-end" gap={8} mt={4}>
          <Button onClick={onClose}>{t('settings.agents.done')}</Button>
        </Group>
      </Stack>
    </Modal>
  );
}

/** A read-only value with the A-8 copy ActionIcon of brief 9.23. */
function CopyField({ label, value }: { label: string; value: string }) {
  const inputRef = useRef<HTMLInputElement>(null);
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    if (!copied) {
      return;
    }
    const timeout = window.setTimeout(() => setCopied(false), 2000);
    return () => window.clearTimeout(timeout);
  }, [copied]);

  function copy() {
    const input = inputRef.current;
    if (input === null) {
      return;
    }
    input.focus();
    input.select();
    // A-8: the async Clipboard API needs a secure context. False keeps the selection.
    if (document.execCommand('copy')) {
      setCopied(true);
    }
  }

  return (
    <TextInput
      ref={inputRef}
      label={label}
      value={value}
      readOnly
      rightSectionWidth={36}
      onFocus={(event) => event.currentTarget.select()}
      styles={{
        input: {
          fontFamily: 'var(--mantine-font-family-monospace)',
          fontSize: 12,
          lineHeight: '18px',
          textOverflow: 'ellipsis',
        },
      }}
      rightSection={
        <ActionIcon
          type="button"
          variant="subtle"
          color="gray"
          aria-label={t('settings.agents.copy')}
          onClick={copy}
        >
          {copied ? <Check size={16} color="var(--mj-final)" /> : <Copy size={16} />}
        </ActionIcon>
      }
    />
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
