import { Box, Button, Stack, Text, Title, useMantineTheme } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { LogOut } from 'lucide-react';
import type { ReactNode } from 'react';
import { useNavigate } from 'react-router';
import { errorMessage } from '../../api/errors';
import { ApiError } from '../../api/fetcher';
import { useLogoutAll } from '../../api/gen/endpoints/auth/auth';
import { useGetMeta } from '../../api/gen/endpoints/meta/meta';
import { useGetSettings } from '../../api/gen/endpoints/settings/settings';
import { t } from '../../i18n/t';
import type { AppFrameSizes } from '../../theme/theme';
import { afterLogout } from '../auth/session';
import { ArchiveSection } from './ArchiveSection';
import { BackupSection } from './BackupSection';
import { CycleSection } from './CycleSection';
import { GeneralSection } from './GeneralSection';
import { NotificationsSection } from './NotificationsSection';
import { TagsSection } from './TagsSection';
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

/**
 * SettingsPage is the `/settings` page of P-18 and brief §10.5: the sections in
 * the P-18 order — general, Telegram, notifications, Tags, archive, Cycle,
 * backups, security, about. 025 adds the notifications section before backups;
 * 070 adds the archive section after it; 071 the Tags section before the
 * archive; 077 the Cycle section after the archive.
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
