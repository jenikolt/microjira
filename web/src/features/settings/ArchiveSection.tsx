import { Box, Select, Stack, Title } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { useEffect, useState } from 'react';
import { errorMessage } from '../../api/errors';
import type { Settings, SettingsPatch } from '../../api/gen/model';
import { AutoArchiveDays } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { useSaveSettings } from './useSaveSettings';

/** The auto-archive Select of brief 10.5; its description keeps the 400 px of the inputs. */
const autoArchiveWidth = 200;
const controlMaxWidth = 400;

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
 * ArchiveSection is the auto-archive section of P-13 and brief 10.5:
 * one Select that saves at once, as the fields of the notifications section,
 * and restores the stored value when the API rejects it. `autoArchiveDays` is
 * optional in the generated type until the contract close (api-planned.md,
 * contract rule 3), so a missing value shows an empty Select.
 */
export function ArchiveSection({ settings }: { settings: Settings }) {
  const { save } = useSaveSettings();
  const storedDays = settings.autoArchiveDays ?? null;
  const stored = storedDays === null ? null : String(storedDays);
  const [days, setDays] = useState(stored);

  useEffect(() => setDays(stored), [stored]);

  return (
    <Box>
      <Title order={2}>{t('settings.archive.title')}</Title>
      <Stack gap={12} mt={12}>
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

            const patch: SettingsPatch = { autoArchiveDays: Number(value) as AutoArchiveDays };
            setDays(value);
            save(patch).catch((failure: unknown) => {
              setDays(stored);
              notifications.show({ color: 'red', message: errorMessage(failure) });
            });
          }}
        />
      </Stack>
    </Box>
  );
}
