import { useSortable } from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import { Text, TextInput, Tooltip } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { CircleCheck } from 'lucide-react';
import { useState } from 'react';
import type { Card as CardModel, Column as ColumnModel } from '../../api/gen/model';
import { t } from '../../i18n/t';
import classes from './board.module.css';
import { Card } from './Card';
import { ColumnMenu } from './ColumnMenu';
import { COLUMN_NAME_MAX_LENGTH, useColumnMutations } from './useColumnMutations';

/** Desktop only: below 48em a Column is a tab, not a drag surface (A-14.8, D10). */
const DESKTOP_QUERY = '(min-width: 48em)';

interface ColumnProps {
  column: ColumnModel;
  columns: ColumnModel[];
  cards: CardModel[];
}

/**
 * Column is one Column of the Board (P-3, brief 7.2): the header with the name,
 * the Task count, the Final icon and the ⋯ menu, then its Cards with 6 px
 * between them. An empty Column is its header alone. The header is the drag
 * surface of the Column, so Space on the ⋯ button or in the rename input never
 * starts a drag; the Column does not drag while the rename input is open. 030
 * wraps this in the mobile Column tabs.
 */
export function Column({ column, columns, cards }: ColumnProps) {
  const isDesktop = useMediaQuery(DESKTOP_QUERY);
  const { renameColumn } = useColumnMutations(column.projectId);
  const [renaming, setRenaming] = useState(false);
  const [name, setName] = useState(column.name);
  const [error, setError] = useState<string | null>(null);

  const {
    attributes,
    listeners,
    setNodeRef,
    setActivatorNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({
    id: `column-${column.id}`,
    disabled: !isDesktop || renaming,
  });
  const cardIds = cards.map((card) => card.id);

  function startRename() {
    setName(column.name);
    setError(null);
    setRenaming(true);
  }

  function cancelRename() {
    setRenaming(false);
    setName(column.name);
    setError(null);
  }

  function save(trimmed: string) {
    if (trimmed === column.name) {
      cancelRename();
      return;
    }

    renameColumn(column.id, trimmed, {
      onSuccess: () => setRenaming(false),
      onNameTaken: () => setError(t('board.column.nameTaken')),
    });
  }

  /** Enter: an empty name does nothing, an unchanged one only leaves the input. */
  function submit() {
    const trimmed = name.trim();

    if (trimmed === '') {
      return;
    }

    save(trimmed);
  }

  /** A blur with an empty value restores the name; otherwise it saves (brief 7.2). */
  function blur() {
    const trimmed = name.trim();

    if (trimmed === '') {
      cancelRename();
      return;
    }

    save(trimmed);
  }

  return (
    <section
      ref={setNodeRef}
      className={classes.column}
      aria-label={column.name}
      style={{
        transform: CSS.Transform.toString(transform),
        transition,
        opacity: isDragging ? 0.5 : undefined,
      }}
    >
      <div
        ref={setActivatorNodeRef}
        className={classes.columnHeader}
        {...attributes}
        {...listeners}
      >
        {renaming ? (
          <TextInput
            className={classes.columnNameInput}
            size="xs"
            value={name}
            onChange={(event) => {
              setName(event.currentTarget.value);
              setError(null);
            }}
            onKeyDown={(event) => {
              if (event.key === 'Enter') {
                submit();
              }

              if (event.key === 'Escape') {
                cancelRename();
              }
            }}
            onBlur={blur}
            error={error}
            maxLength={COLUMN_NAME_MAX_LENGTH}
            aria-label={t('board.column.rename')}
            autoFocus
            onFocus={(event) => event.currentTarget.select()}
          />
        ) : (
          <Text className={classes.columnName}>{column.name}</Text>
        )}
        <Text className={classes.columnCount}>{column.taskCount}</Text>
        {column.isFinal ? (
          <Tooltip label={t('board.column.finalTooltip')}>
            <span className={classes.finalIcon}>
              <CircleCheck size={14} />
            </span>
          </Tooltip>
        ) : null}
        <span className={classes.headerSpacer} />
        <ColumnMenu column={column} columns={columns} onRename={startRename} />
      </div>
      <div className={classes.cardList}>
        {cards.map((card) => (
          <Card key={card.id} card={card} columns={columns} columnCardIds={cardIds} />
        ))}
      </div>
    </section>
  );
}
