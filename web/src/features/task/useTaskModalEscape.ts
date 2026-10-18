import { useEffect } from 'react';

/** The editor root of Tiptap (016): a text entry that keeps `Esc` (P-19). */
const CONTENT_EDITABLE_SELECTOR = '[contenteditable="true"], [contenteditable=""]';

/** Input types that are not a text entry (Contracts, rule 6). */
const NON_TEXT_INPUT_TYPES = new Set([
  'checkbox',
  'radio',
  'button',
  'submit',
  'reset',
  'range',
  'color',
  'file',
  'image',
  'hidden',
]);

/** The one Task modal root; the Modal of 015 carries it (Contracts). */
const TASK_MODAL_SELECTOR = '[data-mj-task-modal]';

/** One layer that owns `Escape` while it is open (Contracts, rule 4). */
const LAYER_SELECTOR = '[role="dialog"], [role="menu"], [role="listbox"]';

/**
 * isTextEntry is rule 6 of the `Esc` rule: the Owner types in the Description
 * editor, in a `textarea` that is not read-only, or in an `input` that is not
 * read-only and not one of the non-text types. jsdom does not implement
 * `isContentEditable`, so the attribute is the test (Notes for the worker).
 */
export function isTextEntry(el: Element): boolean {
  if (el.closest(CONTENT_EDITABLE_SELECTOR) !== null) {
    return true;
  }

  const tag = el.tagName.toLowerCase();

  if (tag === 'textarea') {
    return !(el as HTMLTextAreaElement).readOnly;
  }

  if (tag !== 'input') {
    return false;
  }

  const input = el as HTMLInputElement;

  return !input.readOnly && !NON_TEXT_INPUT_TYPES.has((input.type || 'text').toLowerCase());
}

/**
 * useTaskModalEscape is the one `Esc` rule of the Task modal (P-15, P-19,
 * Contracts): the innermost layer wins. The Modal sets `closeOnEscape={false}`,
 * so this capture-phase listener is the only one that closes the modal:
 *
 * 2. no focus (the body) — close;
 * 3. a target outside the modal is a portaled layer that closes itself;
 * 4. another dialog, menu or listbox inside the modal owns the key;
 * 5. an open Select, Menu or dropdown trigger owns the key;
 * 6. a text entry never closes the modal, and gives the focus up after its own
 *    `Esc` handler has run (018's fields, the 015 Title, the 016 editor);
 * 7. anything else closes the modal.
 */
export function useTaskModalEscape(opened: boolean, onClose: () => void): void {
  useEffect(() => {
    if (!opened) {
      return;
    }

    const listener = (event: KeyboardEvent) => {
      if (event.key !== 'Escape' || event.isComposing) {
        return;
      }

      const target = event.target;

      // Rule 2: nothing has the focus.
      if (target === document.body || target === document.documentElement) {
        onClose();

        return;
      }

      if (!(target instanceof Element)) {
        return;
      }

      const root = document.querySelector(TASK_MODAL_SELECTOR);

      // Rule 3: a portaled layer outside the modal closes itself.
      if (root === null || !root.contains(target)) {
        return;
      }

      const content = root.querySelector('[role="dialog"][aria-modal="true"]');

      // Rule 4: a dialog, menu or listbox inside the modal owns the key.
      const layer = target.closest(LAYER_SELECTOR);

      if (layer !== null && layer !== content) {
        return;
      }

      const textEntry = isTextEntry(target);

      if (!textEntry) {
        // Rule 5: an open Select, Menu or dropdown trigger owns the key.
        if (target.closest('[aria-expanded="true"]') !== null) {
          return;
        }

        if (target.closest('[data-mantine-stop-propagation="true"]') !== null) {
          return;
        }
      }

      // Rule 6: the field's own React handler has run; the next `Esc` closes.
      if (textEntry) {
        window.setTimeout(() => {
          if (document.activeElement === target && target instanceof HTMLElement) {
            target.blur();
          }
        }, 0);

        return;
      }

      onClose();
    };

    window.addEventListener('keydown', listener, true);

    return () => window.removeEventListener('keydown', listener, true);
  }, [opened, onClose]);
}
