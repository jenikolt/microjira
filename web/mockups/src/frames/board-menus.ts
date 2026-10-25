import type { FrameDef, PlayTarget } from './types.ts';

/** The ⋯ in the header of a Column: the header is the sortable `role="button"` of the section. */
function columnActions(column: string): PlayTarget {
  return { css: `section[aria-label="${column}"] > [role="button"] button[aria-label="Действия"]` };
}

/**
 * The ⋯ of «Написать ТЗ на лендинг», the second Card of «Работа» / «Сделать»
 * (seed.md); a Card has no attribute with its Title.
 */
const specCardActions: PlayTarget = {
  css: 'section[aria-label="Сделать"] [role="button"]:nth-child(2) button[aria-label="Действия"]',
};

/**
 * The ⋯ of «Оплатить коммунальные услуги», the first Card of «Дом» / «Сделать»
 * (seed.md); the Column header, also a first `role="button"`, is a direct child
 * of the section.
 */
const utilitiesCardActions: PlayTarget = {
  css: 'section[aria-label="Сделать"] [role="button"]:nth-child(1):not(section > *) button[aria-label="Действия"]',
};

/** The Project ⋯ next to the Board title in the header. */
const projectActions: PlayTarget = { css: 'header button[aria-label="Действия"]' };

/**
 * The Board menu and dialog frames of brief §13 (task 063): rows 28 to 33;
 * (phase R, task 045) «Перенести срок» in 29 and the new row 35; (phase C1,
 * task 047) «Пул для плана» in 28, «В план…» in 29 and the new row 36; (phase
 * E, task 049) the Final column kinds in 28.
 */
export const boardMenuFrames: FrameDef[] = [
  {
    id: '28-board-column-menu',
    variants: ['D/L'],
    url: '/projects/<Дом>',
    instance: 'seed',
    phases: ['C1', 'E'],
    play: [{ action: 'click', target: columnActions('Готово') }],
  },
  {
    id: '29-board-card-menu',
    variants: ['D/L', 'M/L'],
    url: '/projects/<Работа>',
    instance: 'seed',
    phases: ['R', 'C1'],
    play: [
      { action: 'click', target: { role: 'tab', name: 'Сделать 2' }, device: 'M' },
      // A mobile Card is `aria-disabled` (Follow-ups); the tap still opens the menu.
      { action: 'click', target: specCardActions, force: true },
      { action: 'hover', target: { role: 'menuitem', name: 'Переместить' }, device: 'D' },
    ],
  },
  {
    id: '30-board-column-delete',
    variants: ['D/L'],
    url: '/projects/<Дом>',
    instance: 'seed',
    play: [
      { action: 'click', target: columnActions('Сделать') },
      { action: 'click', target: { role: 'menuitem', name: 'Удалить' } },
    ],
  },
  {
    id: '31-board-final-confirm',
    variants: ['D/L'],
    url: '/projects/<Дом>',
    instance: 'seed',
    play: [
      { action: 'click', target: columnActions('Готово') },
      { action: 'click', target: { role: 'menuitemcheckbox', name: 'Финальная колонка' } },
    ],
  },
  {
    id: '32-board-archive-all',
    variants: ['D/L'],
    url: '/projects/<Дом>',
    instance: 'seed',
    play: [
      { action: 'click', target: columnActions('Готово') },
      { action: 'click', target: { role: 'menuitem', name: 'Архивировать все' } },
    ],
  },
  {
    id: '33-board-project-menu',
    variants: ['D/L'],
    url: '/projects/<Дом>',
    instance: 'seed',
    play: [{ action: 'click', target: projectActions }],
  },
  {
    id: '35-card-postpone',
    variants: ['D/L'],
    url: '/projects/<Дом>',
    instance: 'seed',
    phases: ['R'],
    play: [
      { action: 'click', target: utilitiesCardActions },
      { action: 'hover', target: { role: 'menuitem', name: 'Перенести срок' } },
    ],
  },
  {
    // Phase C1 (P-3, brief 9.2): «Сделать» is the Pool column of «Дом».
    id: '36-column-menu-pool',
    variants: ['D/L'],
    url: '/projects/<Дом>',
    instance: 'seed',
    phases: ['C1'],
    play: [{ action: 'click', target: columnActions('Сделать') }],
  },
];
