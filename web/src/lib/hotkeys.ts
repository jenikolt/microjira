import { useEffect } from 'react';

/** The dialog role Mantine puts on every Modal; 9.8 and 9.12 are Modals. */
const DIALOG_SELECTOR = '[role="dialog"]';

/** The tags that own the keyboard while they hold the focus (P-19). */
const EDITABLE_TAGS = ['input', 'textarea', 'select'];

export interface HotkeyOptions {
  /** Turns the shortcut off without unmounting the component; default true. */
  enabled?: boolean;
  /** Lets the shortcut work inside a dialog; default false (9.1). */
  allowInDialog?: boolean;
}

/**
 * isEditableTarget is true for the element the Owner types into: an input, a
 * textarea, a select, or anything that is editable content — the Description
 * editor (P-10). Shortcuts never fire there (P-19). `isContentEditable` is read
 * first and the attribute is the fallback, because jsdom does not implement it.
 */
export function isEditableTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) {
    return false;
  }

  if (EDITABLE_TAGS.includes(target.tagName.toLowerCase())) {
    return true;
  }

  const editable = target.getAttribute('contenteditable');

  return (
    target.isContentEditable === true ||
    target.contentEditable === 'true' ||
    (editable !== null && editable !== 'false')
  );
}

/**
 * useHotkey binds one keyboard shortcut (P-19). It matches the physical key
 * through `event.code`, so `KeyN` is the N key in any keyboard layout; it never
 * fires with Ctrl, Alt, Meta or Shift, never on a repeated or composing key,
 * and never while the focus is in an input or inside a dialog. The shortcut
 * swallows the key with `preventDefault`, so a browser or Mantine control does
 * not act twice. 020 reuses this hook for `/`.
 */
export function useHotkey(
  code: string,
  onKey: (event: KeyboardEvent) => void,
  options: HotkeyOptions = {},
): void {
  const { enabled = true, allowInDialog = false } = options;

  useEffect(() => {
    if (!enabled) {
      return;
    }

    const listener = (event: KeyboardEvent) => {
      if (
        event.code !== code ||
        event.ctrlKey ||
        event.altKey ||
        event.metaKey ||
        event.shiftKey ||
        event.repeat ||
        event.isComposing ||
        isEditableTarget(event.target)
      ) {
        return;
      }

      if (
        !allowInDialog &&
        event.target instanceof Element &&
        event.target.closest(DIALOG_SELECTOR)
      ) {
        return;
      }

      event.preventDefault();
      onKey(event);
    };

    document.addEventListener('keydown', listener);

    return () => document.removeEventListener('keydown', listener);
  }, [code, enabled, allowInDialog, onKey]);
}
