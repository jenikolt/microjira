import { Textarea } from '@mantine/core';
import { useDebouncedCallback } from '@mantine/hooks';
import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useRef, useState } from 'react';
import { getGetTaskQueryKey } from '../../api/gen/endpoints/tasks/tasks';
import type { Task } from '../../api/gen/model';
import { t } from '../../i18n/t';
import type { TaskAutosave } from './useTaskAutosave';

export interface DescriptionFieldProps {
  task: Task;
  autosave: TaskAutosave;
  /** Tells `TaskModal` that the field has focus, so `Esc` leaves the text alone (P-19). */
  onEditingChange: (editing: boolean) => void;
}

/** The autosave delay of the Description (P-15, brief 8.1). */
const DELAY = 1000;

/**
 * DescriptionField is the temporary Description of the Task modal (P-15): a
 * `Textarea` that saves 1 s after the last keystroke and on blur, and flushes
 * once when the modal closes. 016 replaces it with the WYSIWYG editor and keeps
 * these props, so `TaskModal` does not change.
 */
export function DescriptionField({ task, autosave, onEditingChange }: DescriptionFieldProps) {
  const queryClient = useQueryClient();
  const [draft, setDraft] = useState(task.description);
  const focused = useRef(false);
  const lastReload = useRef(autosave.reloadCount);

  const send = useDebouncedCallback(
    (value: string) => {
      void autosave.save({ description: value });
    },
    { delay: DELAY, flushOnUnmount: true },
  );

  // The draft rule of P-15, as in `TitleField`; the value comes from the Task
  // cache, so the answer of a save is visible one render before the prop is.
  useEffect(() => {
    const server =
      queryClient.getQueryData<Task>(getGetTaskQueryKey(task.id))?.description ?? task.description;

    if (autosave.reloadCount !== lastReload.current) {
      lastReload.current = autosave.reloadCount;
      setDraft(server);
      return;
    }

    if (!focused.current && !autosave.isFieldPending('description') && !autosave.conflict) {
      setDraft(server);
    }
  });

  return (
    <Textarea
      value={draft}
      autosize
      minRows={6}
      maxLength={100000}
      placeholder={t('task.descriptionPlaceholder')}
      data-mantine-stop-propagation="true"
      onChange={(event) => {
        setDraft(event.currentTarget.value);
        send(event.currentTarget.value);
      }}
      onFocus={() => {
        focused.current = true;
        onEditingChange(true);
      }}
      onBlur={() => {
        focused.current = false;
        onEditingChange(false);
        send.flush();
      }}
    />
  );
}
