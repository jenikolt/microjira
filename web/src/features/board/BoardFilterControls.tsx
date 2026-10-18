import { Chip, CloseButton, Group, TextInput } from '@mantine/core';
import { Info, Search } from 'lucide-react';
import { useCallback, useRef } from 'react';
import { useSearchParams } from 'react-router';
import { type MessageKey, t } from '../../i18n/t';
import { useHotkey } from '../../lib/hotkeys';
import { useIsDesktop } from '../../lib/useIsDesktop';
import classes from './board.module.css';
import { type DueFilter, parseDue } from './boardFilter';
import { QUERY_MAX_LENGTH } from './useBoardFilter';

/** The four chips of the toolbar in the order of brief 7.1. */
const CHIPS: { value: DueFilter; label: MessageKey }[] = [
  { value: 'overdue', label: 'board.filter.overdue' },
  { value: 'today', label: 'board.filter.today' },
  { value: 'week', label: 'board.filter.week' },
  { value: 'none', label: 'board.filter.none' },
];

interface BoardSearchInputProps {
  value: string;
  onChange: (value: string) => void;
  onClear: () => void;
}

/**
 * BoardSearchInput is the header search field of brief 6.1: 240 px wide, a
 * search icon on the left and a close button while it has text. The `/` key
 * focuses it (P-12) — the physical key, so the Russian layout works; 014's
 * `useHotkey` already skips modifier keys, editable targets and open dialogs,
 * and the field is off while the Task modal is open (`?task=`). It renders from
 * 48em up only; 030 adds the mobile icon and its full-width field (brief 6.2).
 */
export function BoardSearchInput({ value, onChange, onClear }: BoardSearchInputProps) {
  const field = useRef<HTMLInputElement>(null);
  const [searchParams] = useSearchParams();
  const focusSearch = useCallback(() => field.current?.focus(), []);

  useHotkey('Slash', focusSearch, { enabled: !searchParams.has('task') });

  return (
    <TextInput
      ref={field}
      visibleFrom="sm"
      w={240}
      size="sm"
      value={value}
      onChange={(event) => onChange(event.currentTarget.value)}
      placeholder={t('board.filter.searchPlaceholder')}
      aria-label={t('board.filter.searchPlaceholder')}
      leftSection={<Search size={16} color="var(--mantine-color-dimmed)" />}
      rightSection={
        value === '' ? null : (
          <CloseButton aria-label={t('common.close')} onClick={onClear} size="sm" />
        )
      }
      rightSectionPointerEvents="all"
      maxLength={QUERY_MAX_LENGTH}
    />
  );
}

interface BoardToolbarProps {
  due: DueFilter | null;
  onDueChange: (value: DueFilter | null) => void;
  filterActive: boolean;
}

/**
 * BoardToolbar is the 44 px Board toolbar of brief 7.1: the four due chips of
 * P-12 and, while the Board is narrowed, the drag & drop hint of P-5. One chip
 * at a time — `Chip.Group` never clears itself, so a click on the checked chip
 * is caught per Chip and removes `?due=` (brief §15). The hint is desktop only:
 * below 48em drag & drop is off anyway (brief 7.6).
 */
export function BoardToolbar({ due, onDueChange, filterActive }: BoardToolbarProps) {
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
      {filterActive && isDesktop ? (
        <span className={classes.hint}>
          <Info size={14} />
          {t('board.filter.dndHint')}
        </span>
      ) : null}
    </div>
  );
}
