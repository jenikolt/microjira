import {
  ActionIcon,
  Box,
  Button,
  Group,
  Menu,
  Table,
  Text,
  Tooltip,
  UnstyledButton,
} from '@mantine/core';
import { useHover } from '@mantine/hooks';
import { ArchiveRestore, Ellipsis, Trash } from 'lucide-react';
import type { ArchivedTask } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { formatMomentDate } from '../../lib/dates';
import { formatDuration } from '../../lib/duration';

export interface ArchiveRowProps {
  item: ArchivedTask;
  /** True from 48em up: the desktop Table row, false: the two-line mobile row. */
  desktop: boolean;
  /** The Owner time zone the completion date is shown in (P-7, A-9). */
  tz: string;
  onOpen: (item: ArchivedTask) => void;
  onRestore: (item: ArchivedTask) => void;
  onDelete: (item: ArchivedTask) => void;
}

/** The widths of the date, Spent time and actions cells of frame 60 (padding included). */
export const ARCHIVE_COLUMN_WIDTHS = { completed: 132, spent: 132, actions: 250 } as const;

/** The restore action of a row: compact-sm, default, archive-restore 16 (10.3). */
function RestoreButton({ onClick }: { onClick: () => void }) {
  return (
    <Button
      size="compact-sm"
      variant="default"
      leftSection={<ArchiveRestore size={16} />}
      onClick={onClick}
    >
      {t('archive.restore')}
    </Button>
  );
}

/** The delete action of a row: compact-sm, subtle red, trash 16 (brief 10.3). */
function DeleteButton({ onClick }: { onClick: () => void }) {
  return (
    <Button
      size="compact-sm"
      variant="subtle"
      color="red"
      leftSection={<Trash size={16} />}
      onClick={onClick}
    >
      {t('common.delete')}
    </Button>
  );
}

/**
 * ArchiveRow is one row of the Archive (P-13, brief 10.3, frame 60): a 40 px
 * Table row on a desktop — Title, completion date, Spent time, `archive.restore`
 * and `common.delete` — and a two-line row below 48em whose ⋯ menu holds the
 * same two actions. Only the Title is a real button, so the keyboard opens the
 * Task modal (brief §11); a click on the rest of the row does the same, and both
 * action buttons stop there.
 */
export function ArchiveRow({ item, desktop, tz, onOpen, onRestore, onDelete }: ArchiveRowProps) {
  const { hovered, ref } = useHover<HTMLElement>();
  const now = Date.now();
  const spent = item.spentMinutes === 0 ? t('archive.noSpent') : formatDuration(item.spentMinutes);
  const completed = formatMomentDate(item.completedAt, tz, now);

  const stop = (event: { stopPropagation: () => void }) => {
    event.stopPropagation();
  };

  const title = (
    <UnstyledButton
      onClick={(event) => {
        event.stopPropagation();
        onOpen(item);
      }}
      // A block box: an inline-block in the Table cell sits on the baseline,
      // 2 px above the date of the same row (frame 60).
      style={{ display: 'block', maxWidth: '100%', minWidth: 0, textAlign: 'left' }}
    >
      <Text fz={13} lh="20px" fw={500} truncate>
        {item.title}
      </Text>
    </UnstyledButton>
  );

  const hoverStyle = { background: hovered ? 'var(--mj-row-hover)' : undefined };

  if (desktop) {
    return (
      // Mantine drops the line under the last row; frame 60 keeps it.
      <Table.Tr
        ref={ref}
        h={40}
        style={{ ...hoverStyle, borderBottom: '1px solid var(--mj-border)' }}
        onClick={() => onOpen(item)}
      >
        <Table.Td>{title}</Table.Td>
        <Table.Td w={ARCHIVE_COLUMN_WIDTHS.completed}>
          <Text fz={13} lh="20px">
            {completed}
          </Text>
        </Table.Td>
        <Table.Td w={ARCHIVE_COLUMN_WIDTHS.spent}>
          <Text fz={13} lh="20px">
            {spent}
          </Text>
        </Table.Td>
        <Table.Td w={ARCHIVE_COLUMN_WIDTHS.actions}>
          <Group gap={8} justify="flex-end" wrap="nowrap" onClick={stop}>
            <RestoreButton onClick={() => onRestore(item)} />
            <DeleteButton onClick={() => onDelete(item)} />
          </Group>
        </Table.Td>
      </Table.Tr>
    );
  }

  return (
    <Box
      ref={ref}
      h={56}
      pl={10}
      data-testid="archive-row"
      onClick={() => onOpen(item)}
      style={{
        ...hoverStyle,
        display: 'flex',
        alignItems: 'center',
        gap: 8,
        borderBottom: '1px solid var(--mj-border)',
      }}
    >
      <Box style={{ flex: 1, minWidth: 0 }}>
        {title}
        <Text fz={11} lh="16px" c="dimmed" truncate>
          {`${completed} · ${spent}`}
        </Text>
      </Box>
      {/* The wrapper stops the click on the way to the row (CardMenu does the
          same): the portaled dropdown bubbles through the same React tree, so
          one wrapper covers the ⋯ and every item of its menu. */}{' '}
      <Box onClick={stop} style={{ flexShrink: 0 }}>
        <Menu width={220} position="bottom-end">
          <Menu.Target>
            <Tooltip label={t('common.actions')}>
              <ActionIcon aria-label={t('common.actions')}>
                <Ellipsis size={16} />
              </ActionIcon>
            </Tooltip>
          </Menu.Target>
          <Menu.Dropdown>
            <Menu.Item leftSection={<ArchiveRestore size={16} />} onClick={() => onRestore(item)}>
              {t('archive.restore')}
            </Menu.Item>
            <Menu.Item color="red" leftSection={<Trash size={16} />} onClick={() => onDelete(item)}>
              {t('common.delete')}
            </Menu.Item>
          </Menu.Dropdown>
        </Menu>
      </Box>
    </Box>
  );
}
