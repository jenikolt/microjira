import { Chip, Group } from '@mantine/core';
import { Info } from 'lucide-react';
import { type MessageKey, t } from '../../i18n/t';
import { useIsDesktop } from '../../lib/useIsDesktop';
import classes from './board.module.css';
import { type DueFilter, parseDue } from './boardFilter';

/** The four chips of the toolbar in the order of brief 7.1. */
const CHIPS: { value: DueFilter; label: MessageKey }[] = [
  { value: 'overdue', label: 'board.filter.overdue' },
  { value: 'today', label: 'board.filter.today' },
  { value: 'week', label: 'board.filter.week' },
  { value: 'none', label: 'board.filter.none' },
];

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
