import { Box, Button, Stack, Text, Title, useMantineTheme } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { notifications } from '@mantine/notifications';
import { errorMessage } from '@product/api/errors';
import { ApiError } from '@product/api/fetcher';
import { useLogoutAll } from '@product/api/gen/endpoints/auth/auth';
import { useGetMeta } from '@product/api/gen/endpoints/meta/meta';
import { useGetSettings } from '@product/api/gen/endpoints/settings/settings';
import { afterLogout } from '@product/features/auth/session';
import { ArchiveSection } from '@product/features/settings/ArchiveSection';
import { BackupSection } from '@product/features/settings/BackupSection';
import { GeneralSection } from '@product/features/settings/GeneralSection';
import { NotificationsSection } from '@product/features/settings/NotificationsSection';
import { TagsSection } from '@product/features/settings/TagsSection';
import type { AppFrameSizes } from '@product/theme/theme';
import { useQueryClient } from '@tanstack/react-query';
import { LogOut } from 'lucide-react';
import type { ReactNode } from 'react';
import { useNavigate } from 'react-router';
import { CycleSection } from '../../../features/settings/CycleSection';
import { t } from '../../i18n/t';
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
 * planned sections in the P-18 order. The product sections «Теги» (task 071)
 * and «Архив» (task 070) come after the notifications; phase T (task 048)
 * extends the Telegram section in its own override; phase D (task 050) adds
 * «Цикл» after «Архив».
 * The siblings come from `@product/`: once one of them has an override, this
 * page imports it by its relative path instead.
 */

/**
 * SettingsPage is the `/settings` page of P-18 and brief §10.5: the sections in
 * the P-18 order — general, Telegram, notifications, Tags, archive, (phase D)
 * Cycle, backups, security, about.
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
