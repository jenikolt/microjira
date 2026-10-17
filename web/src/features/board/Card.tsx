import { Text } from '@mantine/core';
import type { Card as CardModel } from '../../api/gen/model';
import classes from './board.module.css';

/**
 * Card is the compact view of a Task on the Board (P-4, brief 7.3). 012 shows
 * the Title only; 014 adds the meta row, the Completed style, the click and the
 * ⋯ menu.
 */
export function Card({ card }: { card: CardModel }) {
  return (
    <div className={classes.card}>
      <Text className={classes.cardTitle}>{card.title}</Text>
    </div>
  );
}
