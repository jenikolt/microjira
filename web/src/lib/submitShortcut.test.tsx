import { Button, Drawer, Modal, Popover, Text } from '@mantine/core';
import { modals } from '@mantine/modals';
import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { renderWithProviders } from '../test/render';
import { installSubmitShortcut } from './submitShortcut';

/** The production install of `main.tsx`; the file removes it again. */
let remove: () => void;

beforeEach(() => {
  remove = installSubmitShortcut(window);
});

afterEach(() => {
  remove();
});

/** The form of the tests: a textarea, the editor root and one submit button. */
function TestForm({ disabled = false, onSubmit }: { disabled?: boolean; onSubmit: () => void }) {
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        onSubmit();
      }}
    >
      <textarea aria-label="Заметка" />
      {/* biome-ignore lint/a11y/useSemanticElements: the editor root of Tiptap (016) is a contenteditable div, not an input. */}
      <div contentEditable role="textbox" tabIndex={0} aria-label="Описание" />
      <button type="submit" disabled={disabled}>
        Сохранить
      </button>
    </form>
  );
}

describe('submitShortcut', () => {
  it('submits the form that holds the focus', async () => {
    const user = userEvent.setup();
    const onSubmit = vi.fn();

    renderWithProviders(<TestForm onSubmit={onSubmit} />);

    const note = screen.getByLabelText('Заметка');
    await user.click(note);

    // AC-10: one submit per `Ctrl+Enter`, then per `Meta+Enter`.
    await user.keyboard('{Control>}{Enter}{/Control}');
    expect(onSubmit).toHaveBeenCalledTimes(1);

    await user.keyboard('{Meta>}{Enter}{/Meta}');
    expect(onSubmit).toHaveBeenCalledTimes(2);
  });

  it('ignores the editor, IME and a disabled submit', async () => {
    const user = userEvent.setup();
    const onSubmit = vi.fn();

    const { rerender } = renderWithProviders(<TestForm disabled onSubmit={onSubmit} />);

    // AC-10: a disabled submit button means the form does not act.
    await user.click(screen.getByLabelText('Заметка'));
    await user.keyboard('{Control>}{Enter}{/Control}');
    expect(onSubmit).not.toHaveBeenCalled();

    // AC-10: the editor keeps Tiptap's `Mod-Enter`, even inside a form.
    rerender(<TestForm onSubmit={onSubmit} />);
    const editor = screen.getByLabelText('Описание');
    editor.focus();
    await user.keyboard('{Control>}{Enter}{/Control}');
    expect(onSubmit).not.toHaveBeenCalled();

    // AC-10: an IME composition never submits.
    const note = screen.getByLabelText('Заметка');
    note.focus();
    note.dispatchEvent(
      new KeyboardEvent('keydown', {
        key: 'Enter',
        ctrlKey: true,
        isComposing: true,
        bubbles: true,
        cancelable: true,
      }),
    );
    expect(onSubmit).not.toHaveBeenCalled();

    // The same form without a composition submits, so the guards are the cause.
    await user.click(note);
    await user.keyboard('{Control>}{Enter}{/Control}');
    expect(onSubmit).toHaveBeenCalledTimes(1);
  });

  it('confirms a dialog without a form', async () => {
    const user = userEvent.setup();
    const onConfirm = vi.fn();

    function Harness() {
      return (
        <Button
          onClick={() =>
            modals.openConfirmModal({
              title: 'Удалить задачу?',
              children: <Text>Записи времени тоже будут удалены.</Text>,
              labels: { confirm: 'Удалить', cancel: 'Отмена' },
              onConfirm,
            })
          }
        >
          Открыть
        </Button>
      );
    }

    renderWithProviders(<Harness />);

    await user.click(screen.getByRole('button', { name: 'Открыть' }));

    // AC-11: the focus is on «Отмена», and `Ctrl+Enter` clicks the last button
    // of the dialog, which is the action.
    const cancel = await screen.findByRole('button', { name: 'Отмена' });
    cancel.focus();
    await user.keyboard('{Control>}{Enter}{/Control}');

    expect(onConfirm).toHaveBeenCalledTimes(1);
  });

  it('never clicks in the Task modal, a Drawer or a Popover', async () => {
    const user = userEvent.setup();
    const onTaskModal = vi.fn();
    const onDrawer = vi.fn();
    const onPopover = vi.fn();

    renderWithProviders(
      <>
        <Modal opened onClose={() => {}} withCloseButton={false} data-mj-task-modal="true">
          <button type="button" onClick={onTaskModal}>
            Задача
          </button>
        </Modal>
        <Drawer opened onClose={() => {}} title="Панель">
          <button type="button" onClick={onDrawer}>
            Панель
          </button>
        </Drawer>
        <Popover opened onChange={() => {}}>
          <Popover.Target>
            <button type="button">Открыть</button>
          </Popover.Target>
          <Popover.Dropdown>
            <button type="button" onClick={onPopover}>
              Поповер
            </button>
          </Popover.Dropdown>
        </Popover>
      </>,
    );

    // AC-11: the Task modal is the one modal the shortcut never acts in.
    const task = await screen.findByRole('button', { name: 'Задача' });
    task.focus();
    await user.keyboard('{Control>}{Enter}{/Control}');
    expect(onTaskModal).not.toHaveBeenCalled();

    // AC-11: a Drawer is not a Modal.
    const drawer = await screen.findByRole('button', { name: 'Панель' });
    drawer.focus();
    await user.keyboard('{Control>}{Enter}{/Control}');
    expect(onDrawer).not.toHaveBeenCalled();

    // AC-11: a Popover holds no dialog action either.
    const popover = await screen.findByRole('button', { name: 'Поповер' });
    popover.focus();
    await user.keyboard('{Control>}{Enter}{/Control}');
    expect(onPopover).not.toHaveBeenCalled();
  });
});
