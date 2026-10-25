import { Chip, Group, Select } from '@mantine/core';
import classes from '@product/features/board/board.module.css';
import { useIsDesktop } from '@product/lib/useIsDesktop';
import { Info, TagIcon } from 'lucide-react';
import type { Tag } from '../../../api/tags';
import { type MessageKey, t } from '../../i18n/t';
import { type DueFilter, parseDue } from './boardFilter';

/*
 * The planned Board toolbar (ADR 0008): the product toolbar of `web/src` plus
 * the phase B Tag filter of P-12 and brief 7.1 (task 046), 16 px after the due
 * chips; on mobile it follows the chips in the same scrolling row (brief 7.6).
 */

export { BoardSearchInput } from '@product/features/board/BoardFilterControls';

/** The four chips of the toolbar in the order of brief 7.1. */
const CHIPS: { value: DueFilter; label: MessageKey }[] = [
  { value: 'overdue', label: 'board.filter.overdue' },
  { value: 'today', label: 'board.filter.today' },
  { value: 'week', label: 'board.filter.week' },
  { value: 'none', label: 'board.filter.none' },
];

/** brief 7.1: the Tag filter is 160 px wide. */
const TAG_FILTER_WIDTH = 160;

interface BoardToolbarProps {
  due: DueFilter | null;
  onDueChange: (value: DueFilter | null) => void;
  filterActive: boolean;
  /** Phase B: every Tag in name order; `null` hides the Tag filter. */
  tags?: Tag[] | null;
  /** Phase B: the Tag of `?tag=`. */
  tagId?: number | null;
  onTagChange?: (value: number | null) => void;
}

/**
 * BoardToolbar is the 44 px Board toolbar of brief 7.1: the four due chips of
 * P-12, (phase B) the Tag filter and, while the Board is narrowed, the drag &
 * drop hint of P-5. One chip at a time — `Chip.Group` never clears itself, so a
 * click on the checked chip is caught per Chip and removes `?due=` (brief §15).
 * The hint is desktop only: below 48em drag & drop is off anyway (brief 7.6).
 */
export function BoardToolbar({
  due,
  onDueChange,
  filterActive,
  tags = null,
  tagId = null,
  onTagChange,
}: BoardToolbarProps) {
  const isDesktop = useIsDesktop();

  return (
    <div className={classes.toolbar}>
      <Chip.Group
        multiple={false}
        value={due}
        onChange={(value) => onDueChange(parseDue(typeof value === 'string' ? value : null))}
      >
        <Group gap={8} wrap="nowrap">
          {CHIPS.map((chip) => (
            <Chip
              key={chip.value}
              value={chip.value}
              size="sm"
              variant="outline"
              onClick={() => {
                if (due === chip.value) {
                  onDueChange(null);
                }
              }}
            >
              {t(chip.label)}
            </Chip>
          ))}
        </Group>
      </Chip.Group>
      {tags === null ? null : (
        // brief 7.1: 16 px after the chips = 8 px of the toolbar gap + 8 here.
        <Select
          ml={8}
          size="xs"
          radius="xl"
          w={TAG_FILTER_WIDTH}
          style={{ flex: 'none' }}
          leftSection={<TagIcon size={14} color="var(--mantine-color-dimmed)" />}
          placeholder={t('board.filter.allTags')}
          aria-label={t('board.filter.tagFilter')}
          data={tags.map((tag) => ({ value: String(tag.id), label: tag.name }))}
          value={tagId === null ? null : String(tagId)}
          onChange={(value) => onTagChange?.(value === null ? null : Number(value))}
          searchable
          clearable
        />
      )}
      {filterActive && isDesktop ? (
        <span className={classes.hint}>
          <Info size={14} />
          {t('board.filter.dndHint')}
        </span>
      ) : null}
    </div>
  );
}
