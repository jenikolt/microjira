import { Alert, Button, Group } from '@mantine/core';
import { Archive, ArchiveRestore } from 'lucide-react';
import { t } from '../../i18n/t';

export interface ArchivedBannerProps {
  onRestore: () => void;
  onDelete: () => void;
}

/**
 * ArchivedBanner is the banner of the Archived Task modal (P-13, brief 8.1,
 * frame 55): a light gray `Alert` with the archive icon and
 * `archive.banner`, and under it the two actions on their own row, indented
 * 24 px. `archive.restore` restores the Task — the modal becomes editable from
 * the Task the server answers — and `common.delete` is the same P-4 confirm as
 * the ⋯ menu item: it is compact-sm, subtle and red, without an icon (frame 55
 * switches the icon of that one button off; the Archive row keeps its trash).
 */
export function ArchivedBanner({ onRestore, onDelete }: ArchivedBannerProps) {
  return (
    <Alert variant="light" color="gray" icon={<Archive size={16} />} title={t('archive.banner')}>
      <Group gap={8} pl={24}>
        <Button
          size="compact-sm"
          variant="default"
          leftSection={<ArchiveRestore size={16} />}
          onClick={onRestore}
        >
          {t('archive.restore')}
        </Button>
        <Button size="compact-sm" variant="subtle" color="red" onClick={onDelete}>
          {t('common.delete')}
        </Button>
      </Group>
    </Alert>
  );
}
