import {
  ActionIcon,
  Box,
  ColorSwatch,
  Group,
  Menu,
  Text,
  Tooltip,
  UnstyledButton,
} from '@mantine/core';
import { useHover, useMergedRef } from '@mantine/hooks';
import type { AgendaItem } from '@product/api/gen/model';
import { DeadlineChip } from '@product/features/board/DeadlineChip';
import { spentEstimateView } from '@product/features/time/spentEstimate';
import { useRowActionsVisible } from '@product/features/time/TimeEntryRow';
import { useIsDesktop } from '@product/lib/useIsDesktop';
import { useIsTouchLayout } from '@product/lib/useIsMobile';
import { projectColorVar } from '@product/theme/projectColor';
import { CircleCheck, Clock, Ellipsis } from 'lucide-react';
import { type CSSProperties, useState } from 'react';
import { t } from '../../i18n/t';
import { PostponeItems } from '../board/CardMenu';

/*
 * The planned Agenda row (ADR 0008): the product row of `web/src` with the
 * phase R menu of brief 9.4 (task 045): «Перенести срок» after «Готово», so the
 * ⋯ shows on every row; only «Готово» needs a Final column.
 */

/** The width of the fixed cells of a desktop row (brief 10.2). */
const PROJECT_WIDTH = 120;
const COLUMN_WIDTH = 120;
const CHIP_WIDTH = 128;
const TIME_WIDTH = 120;
/** The side of the ⋯ ActionIcon; the spacer of a Project without a Final column. */
const MENU_SIZE = 28;

export interface AgendaRowProps {
  item: AgendaItem;
  /** Opens the Task modal through `?task=<id>` (P-15). */
  onOpen: (taskId: number) => void;
  /** Completes the Task (P-6, P-8). */
  onDone: (item: AgendaItem) => void;
}

/**
 * AgendaRow is one row of the Agenda (P-8, brief 10.2): 40 px on a desktop and
 * two 56 px lines below 48em. On a desktop one `UnstyledButton` holds every left
 * cell and opens the Task modal; the ⋯ sits next to it, outside the button,
 * because a button may not wrap a button (brief §11). (phase R) Every row has
 * the ⋯: «Перенести срок» applies to every Agenda Task (brief 9.4, 12.1 #16).
 */
export function AgendaRow({ item, onOpen, onDone }: AgendaRowProps) {
  const isDesktop = useIsDesktop();
  const { hovered, ref: hoverRef } = useHover<HTMLDivElement>();
  const { ref: actionsRef, visible } = useRowActionsVisible<HTMLDivElement>();
  const ref = useMergedRef(hoverRef, actionsRef);
  const [menuOpened, setMenuOpened] = useState(false);

  const menu = (
    <AgendaRowMenu
      item={item}
      opened={menuOpened}
      onOpenedChange={setMenuOpened}
      onDone={onDone}
      // Desktop hides the ⋯ until the row is hovered or holds the focus; a
      // touch layout and the mobile row always show it (brief 10.2).
      shown={visible || menuOpened || !isDesktop}
    />
  );

  if (isDesktop) {
    return (
      <Box
        ref={ref}
        data-testid="agenda-row"
        style={{
          display: 'flex',
          alignItems: 'center',
          gap: 12,
          height: 40,
          padding: '0 4px 0 10px',
          borderBottom: '1px solid var(--mj-border)',
          background: hovered ? 'var(--mj-row-hover)' : undefined,
        }}
      >
        <UnstyledButton
          aria-label={item.title}
          onClick={() => onOpen(item.taskId)}
          style={{
            flex: 1,
            minWidth: 0,
            height: '100%',
            display: 'flex',
            alignItems: 'center',
            gap: 12,
            textAlign: 'left',
          }}
        >
          <ProjectCell item={item} width={PROJECT_WIDTH} />
          <Box style={{ flex: 1, minWidth: 0 }}>
            <Text fz={13} lh="20px" fw={500} truncate>
              {item.title}
            </Text>
          </Box>
          <Box w={COLUMN_WIDTH} style={{ flexShrink: 0 }}>
            <Text fz={12} lh="18px" c="dimmed" truncate>
              {item.columnName}
            </Text>
          </Box>
          <Box w={CHIP_WIDTH} style={{ flexShrink: 0 }}>
            <DeadlineChip
              deadlineDate={item.deadlineDate}
              deadlineTime={item.deadlineTime}
              completedAt={null}
            />
          </Box>
          <TimeCell item={item} width={TIME_WIDTH} />
        </UnstyledButton>
        {menu}
      </Box>
    );
  }

  return (
    <Box
      ref={ref}
      data-testid="agenda-row"
      style={{
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'center',
        gap: 2,
        height: 56,
        padding: '0 4px 0 10px',
        borderBottom: '1px solid var(--mj-border)',
        background: hovered ? 'var(--mj-row-hover)' : undefined,
      }}
    >
      <Group gap={8} wrap="nowrap" align="center" style={{ minWidth: 0 }}>
        <UnstyledButton
          aria-label={item.title}
          onClick={() => onOpen(item.taskId)}
          style={{ flex: 1, minWidth: 0, textAlign: 'left' }}
        >
          <Text fz={13} lh="20px" fw={500} truncate>
            {item.title}
          </Text>
        </UnstyledButton>
        {menu}
      </Group>
      <Group gap={6} wrap="nowrap" align="center" style={{ minWidth: 0 }}>
        <Group gap={8} wrap="nowrap" align="center" style={{ flexShrink: 0 }}>
          <ColorSwatch size={8} color={projectColorVar(item.projectColor)} withShadow={false} />
          <Text fz={11} lh="16px" c="dimmed" truncate>
            {item.projectName}
          </Text>
        </Group>
        <Text fz={11} lh="16px" c="dimmed" truncate style={{ flexShrink: 0 }}>
          {`· ${item.columnName} ·`}
        </Text>
        <Box style={{ flexShrink: 0 }}>
          <DeadlineChip
            deadlineDate={item.deadlineDate}
            deadlineTime={item.deadlineTime}
            completedAt={null}
          />
        </Box>
        <TimeCell item={item} />
      </Group>
    </Box>
  );
}

/** The Project cell: the 010 color dot and the one-line name (brief 10.2). */
function ProjectCell({ item, width }: { item: AgendaItem; width: number }) {
  return (
    <Group gap={8} wrap="nowrap" w={width} style={{ flexShrink: 0 }}>
      <ColorSwatch size={8} color={projectColorVar(item.projectColor)} withShadow={false} />
      <Text fz={12} lh="18px" c="dimmed" truncate>
        {item.projectName}
      </Text>
    </Group>
  );
}

/**
 * TimeCell is the Spent time / Estimate item of a row (P-9, brief 7.4): the
 * `Clock` icon 12 and the text, both red on an overrun. With neither an Estimate
 * nor Spent time the desktop cell stays empty and the mobile line drops it.
 */
function TimeCell({ item, width }: { item: AgendaItem; width?: number }) {
  const view = spentEstimateView(item.spentMinutes, item.estimateMinutes);
  const color = view?.overrun === true ? 'var(--mj-overdue)' : 'var(--mantine-color-dimmed)';

  return (
    <Box w={width} style={{ flexShrink: 0 }}>
      {view === null ? null : (
        <span
          style={{
            display: 'inline-flex',
            alignItems: 'center',
            gap: 4,
            color,
            fontSize: width === undefined ? 11 : 12,
            lineHeight: width === undefined ? '16px' : '18px',
          }}
        >
          <Clock size={12} />
          {view.text}
        </span>
      )}
    </Box>
  );
}

interface AgendaRowMenuProps {
  item: AgendaItem;
  opened: boolean;
  onOpenedChange: (opened: boolean) => void;
  onDone: (item: AgendaItem) => void;
  /** The ⋯ is visible: hovered, focus inside, an open menu, or the mobile row. */
  shown: boolean;
}

/**
 * The ⋯ of an Agenda row: the done item when the Project has a Final column
 * (P-8, brief 9.1, 9.4, D2), then (phase R) «Перенести срок» (9.15).
 */
function AgendaRowMenu({ item, opened, onOpenedChange, onDone, shown }: AgendaRowMenuProps) {
  const touch = useIsTouchLayout();

  // Mantine sets the hover of a subtle ActionIcon through `--ai-hover`; a row
  // has no CSS module, so the variable arrives inline (brief 10.2).
  const vars = { '--ai-hover': 'var(--mj-card-hover)' } as CSSProperties;

  return (
    <Menu width={220} position="bottom-end" opened={opened} onChange={onOpenedChange}>
      <Menu.Target>
        <Tooltip label={t('common.actions')}>
          <ActionIcon
            size={MENU_SIZE}
            aria-label={t('common.actions')}
            style={{
              ...vars,
              flexShrink: 0,
              opacity: shown ? 1 : 0,
              transition: 'opacity 100ms',
            }}
          >
            <Ellipsis size={16} />
          </ActionIcon>
        </Tooltip>
      </Menu.Target>
      <Menu.Dropdown>
        {item.hasFinalColumn ? (
          <Menu.Item
            leftSection={<CircleCheck size={16} color="var(--mantine-color-dimmed)" />}
            onClick={() => onDone(item)}
          >
            {t('agenda.done')}
          </Menu.Item>
        ) : null}
        <PostponeItems
          task={{
            id: item.taskId,
            projectId: item.projectId,
            version: item.version,
            deadlineTime: item.deadlineTime,
          }}
          touch={touch}
        />
      </Menu.Dropdown>
    </Menu>
  );
}
