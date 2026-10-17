import { renderHook } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { isEditableTarget, useHotkey } from './hotkeys';

/** keydown builds the physical-key event jsdom needs; `code` stays layout-free. */
function keydown(code = 'KeyN', init: KeyboardEventInit = {}): KeyboardEvent {
  return new KeyboardEvent('keydown', { code, bubbles: true, cancelable: true, ...init });
}

/** fire dispatches the event on the target and answers whether it was swallowed. */
function fire(target: EventTarget, event: KeyboardEvent): boolean {
  target.dispatchEvent(event);

  return event.defaultPrevented;
}

/** The elements the app renders into; `open` makes the last of them a dialog. */
function editable(tag: string, contentEditable = false): HTMLElement {
  const element = document.createElement(tag);

  element.contentEditable = String(contentEditable);
  document.body.append(element);

  return element;
}

afterEach(() => {
  document.body.innerHTML = '';
});

describe('useHotkey', () => {
  it('fires on the physical key and swallows it', () => {
    const onKey = vi.fn();

    renderHook(() => useHotkey('KeyN', onKey));

    // KeyN is the N key in the Russian layout too (`key` is not read, P-19):
    // U+0442 is the letter on that key there.
    expect(fire(document.body, keydown('KeyN', { key: '\u0442' }))).toBe(true);
    expect(onKey).toHaveBeenCalledTimes(1);

    expect(fire(document.body, keydown('KeyM'))).toBe(false);
    expect(onKey).toHaveBeenCalledTimes(1);
  });

  it('ignores editable targets and modifiers', () => {
    const onKey = vi.fn();

    renderHook(() => useHotkey('KeyN', onKey));

    for (const tag of ['input', 'textarea', 'select']) {
      fire(editable(tag), keydown());
    }
    fire(editable('div', true), keydown());

    expect(onKey).not.toHaveBeenCalled();

    for (const modifier of ['ctrlKey', 'altKey', 'metaKey', 'shiftKey'] as const) {
      fire(document.body, keydown('KeyN', { [modifier]: true }));
    }

    expect(onKey).not.toHaveBeenCalled();

    // A repeated key (held down) and an input-method composition do nothing.
    fire(document.body, keydown('KeyN', { repeat: true }));
    fire(document.body, keydown('KeyN', { isComposing: true }));

    expect(onKey).not.toHaveBeenCalled();

    fire(document.body, keydown());

    expect(onKey).toHaveBeenCalledTimes(1);
  });

  it('ignores dialogs unless they are allowed', () => {
    const onKey = vi.fn();
    const dialog = document.createElement('div');

    dialog.setAttribute('role', 'dialog');
    const field = document.createElement('span');

    dialog.append(field);
    document.body.append(dialog);

    const { rerender } = renderHook(
      ({ allowInDialog }: { allowInDialog: boolean }) =>
        useHotkey('KeyN', onKey, { allowInDialog }),
      { initialProps: { allowInDialog: false } },
    );

    fire(field, keydown());

    expect(onKey).not.toHaveBeenCalled();

    rerender({ allowInDialog: true });
    fire(field, keydown());

    expect(onKey).toHaveBeenCalledTimes(1);
  });

  it('does nothing while it is off', () => {
    const onKey = vi.fn();

    const { rerender } = renderHook(
      ({ enabled }: { enabled: boolean }) => useHotkey('KeyN', onKey, { enabled }),
      { initialProps: { enabled: false } },
    );

    fire(document.body, keydown());

    expect(onKey).not.toHaveBeenCalled();

    rerender({ enabled: true });
    fire(document.body, keydown());

    expect(onKey).toHaveBeenCalledTimes(1);
  });
});

describe('isEditableTarget', () => {
  it('knows the elements the Owner types into', () => {
    expect(isEditableTarget(editable('input'))).toBe(true);
    expect(isEditableTarget(editable('textarea'))).toBe(true);
    expect(isEditableTarget(editable('select'))).toBe(true);
    expect(isEditableTarget(editable('div', true))).toBe(true);
    expect(isEditableTarget(editable('div'))).toBe(false);
    expect(isEditableTarget(document.body)).toBe(false);
    expect(isEditableTarget(null)).toBe(false);
    expect(isEditableTarget(new EventTarget())).toBe(false);
  });
});
