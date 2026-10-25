import { type CSSProperties, type ReactNode, useEffect, useRef } from 'react';
import { useGetBoard } from '../../../src/api/gen/endpoints/board/board';
import type { Board, Card as CardModel } from '../../../src/api/gen/model';
import { Card } from '../../../src/features/board/Card';
import { OwnerTimeZoneProvider } from '../../../src/features/settings/ownerTimeZone';
import { tagId } from '../../planned/data/tags.ts';
import { instanceIds } from '../fixtures/api.ts';

/**
 * The state of one Card on the sheet. `hover` is reached by the play step of
 * the frame; `focus` and `drag` are set here once the Card is on screen.
 */
type SheetState = 'plain' | 'hover' | 'focus' | 'drag';

interface SheetCard {
  title: string;
  state: SheetState;
  /** Phase B: design-only Tags that replace the seed Tags of the Card. */
  tags?: string[];
}

/**
 * Brief §13 row 39: the Cards in the listed order, four per panel; the fourth
 * panel holds the focus and the drag. The sheet has no captions. (phases B, P)
 * The Cards carry their planned additions; the no-meta Card is «Заказать
 * доставку мебели», and «Разобрать балкон» has two design-only Tags more.
 */
const panels: SheetCard[][] = [
  [
    { title: 'Заказать доставку мебели', state: 'plain' },
    { title: 'Оплатить коммунальные услуги', state: 'plain' },
    { title: 'Починить кран на кухне', state: 'plain' },
    { title: 'Купить продукты на неделю', state: 'plain' },
  ],
  [
    {
      title: 'Разобрать балкон',
      state: 'plain',
      // brief §13 row 39: «выходной», «дача», «дом», «+2» («спорт», «тяжёлое»).
      tags: ['выходной', 'дача', 'дом', 'спорт', 'тяжёлое'],
    },
    { title: 'Купить краску', state: 'plain' },
    { title: 'Обновить презентацию для клиента', state: 'plain' },
    { title: 'Заменить лампочку в коридоре', state: 'plain' },
  ],
  [
    { title: 'Демонтаж старой плитки', state: 'plain' },
    { title: 'Перейти на новую CRM', state: 'plain' },
    {
      title:
        'Разобрать входящую почту за сентябрь и ответить на письма от бухгалтерии, юристов и отдела закупок',
      state: 'plain',
    },
    { title: 'Написать ТЗ на лендинг', state: 'hover' },
  ],
  [
    { title: 'Написать ТЗ на лендинг', state: 'focus' },
    { title: 'Созвон с подрядчиком', state: 'drag' },
  ],
];

/** The seed Projects whose Cards the sheet shows. */
const projectNames = ['Дом', 'Работа', 'Ремонт'] as const;

/** brief §13 row 39: 16 px page padding, 300 px panels 12 px apart. */
const styles = {
  page: { display: 'flex', gap: 12, alignItems: 'flex-start', padding: 16 },
  panel: {
    width: 300,
    padding: 6,
    borderRadius: 8,
    background: 'var(--mj-column-bg)',
    display: 'flex',
    flexDirection: 'column',
    gap: 6,
  },
  cardBox: { position: 'relative' },
  // brief 7.3: the moving copy sits 16 px right of and below its placeholder.
  copy: {
    position: 'absolute',
    left: 16,
    top: 16,
    width: '100%',
    zIndex: 1,
    pointerEvents: 'none',
  },
} satisfies Record<string, CSSProperties>;

interface Located {
  card: CardModel;
  board: Board;
}

function locate(boards: Board[], title: string): Located {
  for (const board of boards) {
    const card = board.cards.find((item) => item.title === title);
    if (card !== undefined) {
      return { card, board };
    }
  }
  throw new Error(`frame 39: no seed Card «${title}»`);
}

/** One Card of the sheet with the Column context its menu needs. */
function SheetCardView({ item, boards }: { item: SheetCard; boards: Board[] }) {
  const box = useRef<HTMLDivElement>(null);
  const located = locate(boards, item.title);
  const { board } = located;
  const card =
    item.tags === undefined ? located.card : { ...located.card, tagIds: item.tags.map(tagId) };
  const columnCardIds = board.cards
    .filter((other) => other.columnId === card.columnId)
    .map((other) => other.id);

  useEffect(() => {
    const root = box.current?.querySelector<HTMLElement>(':scope > [role="button"]');
    if (root == null) {
      return;
    }
    if (item.state === 'focus') {
      // Focus without a pointer press shows the keyboard ring (`:focus-visible`).
      root.focus();
    }
    if (item.state === 'drag') {
      // The placeholder of brief 7.3 is the Card that dnd-kit marks as dragging;
      // React never writes the attribute while the Card is not in the air.
      root.dataset.dragging = 'true';
    }
  }, [item.state]);

  const props = { card, columns: board.columns, columnCardIds, dragDisabled: false };

  return (
    <div ref={box} style={styles.cardBox} data-sheet-state={item.state}>
      <Card {...props} />
      {item.state === 'drag' ? (
        <div style={styles.copy}>
          <Card {...props} overlay />
        </div>
      ) : null}
    </div>
  );
}

function Panels({ boards }: { boards: Board[] }) {
  return (
    <div style={styles.page}>
      {panels.map((panel) => (
        <div
          key={panel.map((item) => `${item.title}/${item.state}`).join('|')}
          style={styles.panel}
        >
          {panel.map((item) => (
            <SheetCardView key={`${item.title}/${item.state}`} item={item} boards={boards} />
          ))}
        </div>
      ))}
    </div>
  );
}

function Loaded({ children }: { children: (boards: Board[]) => ReactNode }) {
  const ids = instanceIds('seed').projects;
  const home = useGetBoard(ids[projectNames[0]] ?? 0);
  const work = useGetBoard(ids[projectNames[1]] ?? 0);
  const renovation = useGetBoard(ids[projectNames[2]] ?? 0);
  const boards = [home.data, work.data, renovation.data];

  if (boards.some((board) => board === undefined)) {
    return null;
  }
  return children(boards as Board[]);
}

/**
 * CardStatesSheet is the design-only sheet 39 (brief §13, 7.3): the Card
 * component of `web/src/features/board/` in every state, on four Column-colored
 * panels, with the seed Cards of «Дом», «Работа» and «Ремонт».
 */
export default function CardStatesSheet() {
  return (
    <OwnerTimeZoneProvider>
      <Loaded>{(boards) => <Panels boards={boards} />}</Loaded>
    </OwnerTimeZoneProvider>
  );
}
