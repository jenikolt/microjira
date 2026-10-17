import { TextInput, UnstyledButton } from '@mantine/core';
import { Plus } from 'lucide-react';
import { useState } from 'react';
import { t } from '../../i18n/t';
import classes from './board.module.css';
import { COLUMN_LIMIT, COLUMN_NAME_MAX_LENGTH, useColumnMutations } from './useColumnMutations';

interface AddColumnProps {
  projectId: number;
  columnCount: number;
}

/**
 * AddColumn is the ghost column after the last Column (P-3, brief 7.2): the
 * plus and `board.column.add`. It hides at the 20-Column limit. A click opens
 * the name input, Enter adds the Column, Esc closes it, and a blur closes it
 * only when it is empty.
 */
export function AddColumn({ projectId, columnCount }: AddColumnProps) {
  const { createColumn } = useColumnMutations(projectId);
  const [opened, setOpened] = useState(false);
  const [name, setName] = useState('');
  const [error, setError] = useState<string | null>(null);

  if (columnCount >= COLUMN_LIMIT) {
    return null;
  }

  function close() {
    setOpened(false);
    setName('');
    setError(null);
  }

  function add() {
    const trimmed = name.trim();

    if (trimmed === '') {
      return;
    }

    createColumn(trimmed, {
      onSuccess: close,
      onNameTaken: () => setError(t('board.column.nameTaken')),
    });
  }

  if (!opened) {
    return (
      <UnstyledButton className={classes.ghostColumn} onClick={() => setOpened(true)}>
        <Plus size={14} />
        {t('board.column.add')}
      </UnstyledButton>
    );
  }

  return (
    <TextInput
      className={classes.ghostInput}
      value={name}
      onChange={(event) => {
        setName(event.currentTarget.value);
        setError(null);
      }}
      onKeyDown={(event) => {
        if (event.key === 'Enter') {
          add();
        }

        if (event.key === 'Escape') {
          close();
        }
      }}
      onBlur={() => {
        if (name.trim() === '') {
          close();
        }
      }}
      placeholder={t('board.column.namePlaceholder')}
      aria-label={t('board.column.namePlaceholder')}
      maxLength={COLUMN_NAME_MAX_LENGTH}
      error={error}
      autoFocus
    />
  );
}
