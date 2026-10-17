import { TextInput } from '@mantine/core';
import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef, useState } from 'react';
import { getGetTaskQueryKey } from '../../api/gen/endpoints/tasks/tasks';
import type { Task } from '../../api/gen/model';
import { t } from '../../i18n/t';
import type { TaskAutosave } from './useTaskAutosave';

export interface TitleFieldProps {
  task: Task;
  autosave: TaskAutosave;
  /** Tells `TaskModal` that the input is open, so `Esc` leaves the input alone (P-19). */
  onEditingChange: (editing: boolean) => void;
}

/** The `20/28 600` of the Title (brief 8.1, section 4). */
const TITLE_TEXT = { fontSize: 20, lineHeight: '28px', fontWeight: 600 } as const;

/**
 * TitleField is the inline Title of the Task modal (P-15, brief 8.1): the Title
 * as plain text, a click or Enter that turns it into a borderless input, and
 * Enter or blur that saves the trimmed value. Spaces only send nothing, `Esc`
 * restores the Title. The draft rule of P-15 keeps the text of the Owner while a
 * refetch or a save brings another version.
 */
export function TitleField({ task, autosave, onEditingChange }: TitleFieldProps) {
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState(task.title);
  const open = useRef(false);
  /** The Title the edit began with: a refetch must not turn it into a save. */
  const started = useRef(task.title);
  const lastReload = useRef(autosave.reloadCount);

  // The draft rule of P-15: the server value lands in the draft while the field
  // keeps no text of the Owner, and always in a fresh `reloadLatest` (016, 019).
  // The value comes from the Task cache and not from the prop: the answer of a
  // save is in the cache one render before the prop of this field follows it.
  useEffect(() => {
    const server = queryClient.getQueryData<Task>(getGetTaskQueryKey(task.id))?.title ?? task.title;

    if (autosave.reloadCount !== lastReload.current) {
      lastReload.current = autosave.reloadCount;
      setDraft(server);
      return;
    }

    if (!open.current && !autosave.isFieldPending('title') && !autosave.conflict) {
      setDraft(server);
    }
  });

  function startEditing(): void {
    started.current = task.title;
    setDraft(task.title);
    open.current = true;
    setEditing(true);
    onEditingChange(true);
  }

  function stopEditing(): void {
    open.current = false;
    setEditing(false);
    onEditingChange(false);
  }

  /** Enter and blur: an empty or unchanged Title leaves the field without a save. */
  function commit(): void {
    const value = draft.trim();
    stopEditing();

    if (value === '' || value === task.title || value === started.current.trim()) {
      return;
    }

    void autosave.save({ title: value });
  }

  /** `Esc` restores the Title and closes the input; the modal stays open (P-19). */
  function cancel(): void {
    setDraft(task.title);
    stopEditing();
  }

  if (editing) {
    return (
      <TextInput
        variant="unstyled"
        value={draft}
        autoFocus
        maxLength={200}
        aria-label={t('task.titleLabel')}
        data-mantine-stop-propagation="true"
        styles={{ input: TITLE_TEXT }}
        onChange={(event) => setDraft(event.currentTarget.value)}
        onBlur={commit}
        onKeyDown={(event) => {
          // The attribute above is a second guard: Mantine reads `Esc` on the
          // window in the capture phase (Notes for the worker), so only
          // `closeOnEscape={false}` of `TaskModal` keeps the modal open.
          event.stopPropagation();

          if (event.key === 'Enter') {
            event.preventDefault();
            commit();
          }

          if (event.key === 'Escape') {
            event.preventDefault();
            cancel();
          }
        }}
      />
    );
  }

  return (
    // biome-ignore lint/a11y/useSemanticElements: the Title is a text block of the modal that the Owner clicks or focuses; a `<button>` would bring its own font and padding, and the modal itself carries the enter and leave keys.
    <div
      role="button"
      tabIndex={0}
      data-field="title"
      style={{ ...TITLE_TEXT, overflowWrap: 'anywhere', whiteSpace: 'pre-wrap', cursor: 'text' }}
      onClick={startEditing}
      onKeyDown={(event) => {
        if (event.key === 'Enter') {
          event.preventDefault();
          startEditing();
        }
      }}
    >
      {draft}
    </div>
  );
}
