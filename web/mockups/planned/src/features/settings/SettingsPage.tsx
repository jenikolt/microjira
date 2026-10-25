import { Box, Button, Select, Stack, Text, Title, useMantineTheme } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { notifications } from '@mantine/notifications';
import { errorMessage } from '@product/api/errors';
import { ApiError } from '@product/api/fetcher';
import { useLogoutAll } from '@product/api/gen/endpoints/auth/auth';
import { useGetMeta } from '@product/api/gen/endpoints/meta/meta';
import { useGetSettings } from '@product/api/gen/endpoints/settings/settings';
import type { Settings, SettingsPatch } from '@product/api/gen/model';
import { afterLogout } from '@product/features/auth/session';
import { BackupSection } from '@product/features/settings/BackupSection';
import { GeneralSection } from '@product/features/settings/GeneralSection';
import { NotificationsSection } from '@product/features/settings/NotificationsSection';
import { TelegramSection } from '@product/features/settings/TelegramSection';
import { useSaveSettings } from '@product/features/settings/useSaveSettings';
import type { AppFrameSizes } from '@product/theme/theme';
import { useQueryClient } from '@tanstack/react-query';
import { LogOut } from 'lucide-react';
import { type ReactNode, useEffect, useState } from 'react';
import { useNavigate } from 'react-router';
import { t } from '../../i18n/t';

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
 * notifications; phases B, D and T (046, 048, 050) change the page here too.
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
 * the P-18 order — general, Telegram, notifications, (phase A) archive, backups,
 * security, about.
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
        <ArchiveSection settings={data} />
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
