import { Box, Button, Stack, Text, Title } from '@mantine/core';
import { Download } from 'lucide-react';
import { getDownloadBackupUrl } from '../../api/gen/endpoints/backup/backup';
import { t } from '../../i18n/t';
import { formatMoment } from '../../lib/dates';

/** The props of the section: the last automatic copy and the Owner time zone (P-7). */
interface BackupSectionProps {
  lastBackupAt: number | null;
  timeZone: string;
}

/**
 * BackupSection is the backups section of P-18 and brief §10.5: the moment of
 * the last automatic copy in the P-7 style and the download of the full
 * archive. The line is always shown; a fresh Instance shows the "never" string
 * of the dictionary.
 */
export function BackupSection({ lastBackupAt, timeZone }: BackupSectionProps) {
  const value =
    lastBackupAt === null
      ? t('settings.backup.never')
      : lowerFirst(formatMoment(lastBackupAt, timeZone, Date.now()));

  return (
    <Box>
      <Title order={2}>{t('settings.backup.title')}</Title>
      <Stack gap={12} mt={12}>
        <Text fz={13} lh="20px">
          {t('settings.backup.lastCopy', { value })}
        </Text>
        <Button
          component="a"
          href={getDownloadBackupUrl()}
          download
          variant="default"
          size="sm"
          w="fit-content"
          leftSection={<Download size={16} />}
        >
          {t('settings.backup.download')}
        </Button>
      </Stack>
    </Box>
  );
}

/** lowerFirst writes the P-7 value lower case after the colon (brief §10.5). */
function lowerFirst(value: string): string {
  return value.charAt(0).toLocaleLowerCase('ru') + value.slice(1);
}
