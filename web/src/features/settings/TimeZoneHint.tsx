import { Group, Text } from '@mantine/core';
import { Info } from 'lucide-react';
import { useGetSettings } from '../../api/gen/endpoints/settings/settings';
import { t } from '../../i18n/t';
import { browserTimeZone, useOwnerTimeZone } from './ownerTimeZone';

/**
 * TimeZoneHint is the line of brief §6.1 above the Settings item (P-7): shown
 * only when the Owner time zone is set and differs from the zone of this
 * browser, so the Owner knows why the dates look wrong.
 */
export function TimeZoneHint() {
  const ownerTimeZone = useOwnerTimeZone();
  const { data } = useGetSettings();

  if (data?.timeZone == null || data.timeZone === browserTimeZone()) {
    return null;
  }

  return (
    <Group gap={6} wrap="nowrap" align="flex-start" px={8} py={4}>
      <Info size={14} />
      <Text fz={11} lh="16px" c="dimmed">
        {t('settings.timeZoneHint', { tz: ownerTimeZone })}
      </Text>
    </Group>
  );
}
