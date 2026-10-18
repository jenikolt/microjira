import { ActionIcon, TextInput } from '@mantine/core';
import { Search, X } from 'lucide-react';
import { useCallback, useEffect, useRef, useState } from 'react';
import { useSearchParams } from 'react-router';
import { t } from '../../i18n/t';
import { useHotkey } from '../../lib/hotkeys';
import classes from './board.module.css';
import { QUERY_MAX_LENGTH } from './useBoardFilter';

interface MobileBoardSearchProps {
  /** The text of the field: 020's `inputValue`. */
  value: string;
  /** Writes the field; the debounce of 020 puts it into `?q=`. */
  onChange: (value: string) => void;
  /** Drops the search at once: 020's `clearSearch`. */
  onClear: () => void;
}

/**
 * MobileBoardSearch is the Board search below 48em (P-12, brief 6.2): a search
 * ActionIcon in the header that opens a full-width field over the header, with
 * the x of `common.close` at its end. It replaces 020's `BoardSearchInput`,
 * which is CSS-only hidden there and would leave a second `/` handler behind.
 *
 * `common.close` and `Esc` in the field both clear the search and close the
 * overlay: a hidden search would go on filtering the Board with no sign of it.
 * A `?q=` that is already in the URL on load shows the open field.
 */
export function MobileBoardSearch({ value, onChange, onClear }: MobileBoardSearchProps) {
  const [searchParams] = useSearchParams();
  const field = useRef<HTMLInputElement>(null);
  const [open, setOpen] = useState(value !== '');
  // The text the field showed while it was open. The field follows `?q=` while
  // it is open — the URL is the one source of the search (P-12) — but the ref
  // stops following it at the moment the Owner closes the overlay, so the text
  // that 020 writes back from its debounced `?q=` is not a new query: the close
  // is the Owner's decision and no write reopens the field.
  const shownText = useRef(value);

  if (open) {
    shownText.current = value;
  } else if (value !== '' && value !== shownText.current) {
    // A query the closed field never showed still opens it: a `?q=` of another
    // link would otherwise filter the Board with no sign of it (P-12).
    shownText.current = value;
    setOpen(true);
  }

  const focusField = useCallback(() => {
    setOpen(true);
    field.current?.focus();
  }, []);

  // The field mounts on the next render after `setOpen`, so the focus follows
  // it there; the autofocus of the field covers the first open.
  useEffect(() => {
    if (open) {
      field.current?.focus();
    }
  }, [open]);

  // `/` opens the field, under the same conditions as 020's search (P-12).
  useHotkey('Slash', focusField, { enabled: !searchParams.has('task') });

  if (!open) {
    return (
      <ActionIcon aria-label={t('board.filter.searchPlaceholder')} onClick={() => setOpen(true)}>
        <Search size={16} />
      </ActionIcon>
    );
  }

  function close() {
    onClear();
    setOpen(false);
  }

  return (
    <div className={classes.mobileSearch}>
      <TextInput
        ref={field}
        style={{ flex: 1 }}
        size="sm"
        value={value}
        onChange={(event) => onChange(event.currentTarget.value)}
        onKeyDown={(event) => {
          if (event.key === 'Escape') {
            close();
          }
        }}
        placeholder={t('board.filter.searchPlaceholder')}
        aria-label={t('board.filter.searchPlaceholder')}
        leftSection={<Search size={16} color="var(--mantine-color-dimmed)" />}
        maxLength={QUERY_MAX_LENGTH}
        autoFocus
      />
      <ActionIcon aria-label={t('common.close')} onClick={close}>
        <X size={16} />
      </ActionIcon>
    </div>
  );
}
