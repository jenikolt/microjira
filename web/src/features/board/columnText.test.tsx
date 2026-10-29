import { describe, expect, it } from 'vitest';
import type { Column } from '../../api/gen/model';
import { finalChangeText, moveTasksText } from './columnText';

/** One Column of the «Дом» Board with the counts the dialogs read. */
function column(taskCount: number, archivedCount: number, isFinal: boolean): Column {
  return {
    id: 1,
    projectId: 1,
    name: 'Колонка',
    isFinal,
    position: 0,
    taskCount,
    archivedCount,
    isPool: false,
    finalKind: isFinal ? 'completion' : null,
  };
}

describe('columnText', () => {
  it('final change texts', () => {
    // Setting the flag: every Task becomes Completed (P-6).
    expect(finalChangeText(column(1, 0, false))).toBe('1 задача станет выполненной');
    expect(finalChangeText(column(2, 0, false))).toBe('2 задачи станут выполненными');
    expect(finalChangeText(column(5, 0, false))).toBe('5 задач станут выполненными');
    expect(finalChangeText(column(21, 0, false))).toBe('21 задача станет выполненной');

    // Removing it: the Archived Tasks return to the Board (P-6).
    expect(finalChangeText(column(1, 1, true))).toBe(
      '2 задачи перестанут быть выполненными, из них 1 вернётся из архива',
    );
    expect(finalChangeText(column(5, 0, true))).toBe('5 задач перестанут быть выполненными');
    expect(finalChangeText(column(0, 0, true))).toBe('0 задач перестанут быть выполненными');
  });

  it('move tasks texts', () => {
    expect(moveTasksText(1)).toBe('Перенести 1 задачу в:');
    expect(moveTasksText(4)).toBe('Перенести 4 задачи в:');
    expect(moveTasksText(11)).toBe('Перенести 11 задач в:');
    expect(moveTasksText(22)).toBe('Перенести 22 задачи в:');
  });
});
