/** The editor root of Tiptap (016): `Mod-Enter` is its hard break (P-19). */
const EDITOR_SELECTOR = '[contenteditable="true"], [contenteditable=""]';

/** A button that cannot act (Mantine + the DOM disabled states of brief §9.1). */
function isDisabled(button: HTMLButtonElement): boolean {
  return (
    button.disabled ||
    button.getAttribute('aria-disabled') === 'true' ||
    button.hasAttribute('data-disabled') ||
    button.hasAttribute('data-loading')
  );
}

/**
 * handleSubmitShortcut is the one `Ctrl+Enter` / `Meta+Enter` rule of P-19 and
 * brief §9.1, in the order of the Contracts:
 *
 * 1. only `Ctrl`/`Meta` + `Enter`, never with `Alt`, an IME composition or an
 *    already handled event;
 * 2. nothing in the Description editor, which keeps Tiptap's `Mod-Enter`;
 * 3. inside a `form`, submit it through its first submit button, unless that
 *    button is disabled;
 * 4. otherwise, in any dialog that is not the Task modal, click its last button
 *    (the action of the footer, `modals.openConfirmModal` included);
 * 5. otherwise nothing: the Task modal, a Drawer, a Popover confirm and pages
 *    have no `Ctrl+Enter` of their own.
 *
 * It returns true when it acted.
 */
export function handleSubmitShortcut(event: KeyboardEvent): boolean {
  if (!(event.ctrlKey || event.metaKey) || event.altKey) {
    return false;
  }

  if (event.key !== 'Enter' || event.isComposing || event.defaultPrevented) {
    return false;
  }

  const target = event.target;

  if (!(target instanceof Element) || target.closest(EDITOR_SELECTOR) !== null) {
    return false;
  }

  const form = target.closest('form');

  if (form !== null) {
    const submitter = form.querySelector<HTMLButtonElement>('button[type="submit"]');

    if (submitter !== null && isDisabled(submitter)) {
      return false;
    }

    event.preventDefault();
    form.requestSubmit(submitter ?? undefined);

    return true;
  }

  const content = target.closest('.mantine-Modal-content');

  if (content !== null && content.closest('[data-mj-task-modal]') === null) {
    const buttons = content.querySelectorAll('button');
    const action = buttons.item(buttons.length - 1);

    if (
      action !== null &&
      !isDisabled(action) &&
      !action.classList.contains('mantine-Modal-close')
    ) {
      event.preventDefault();
      action.click();

      return true;
    }
  }

  return false;
}

/**
 * installSubmitShortcut adds the one bubble-phase `keydown` listener of the SPA
 * and returns the remover; `main.tsx` installs it on `window` once.
 */
export function installSubmitShortcut(win: Window): () => void {
  const listener = (event: KeyboardEvent) => {
    handleSubmitShortcut(event);
  };

  win.addEventListener('keydown', listener);

  return () => win.removeEventListener('keydown', listener);
}
