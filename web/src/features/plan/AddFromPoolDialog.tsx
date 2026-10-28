import {
  Box,
  Button,
  Checkbox,
  ColorSwatch,
  Group,
  Modal,
  Text,
  TextInput,
  UnstyledButton,
} from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { Search } from 'lucide-react';
import { useState } from 'react';
import { errorMessage } from '../../api/errors';
import { getGetAgendaQueryKey } from '../../api/gen/endpoints/agenda/agenda';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import { planTasks, useListPoolTasks } from '../../api/gen/endpoints/plan/plan';
import { getGetTaskQueryKey } from '../../api/gen/endpoints/tasks/tasks';
import type { PoolTask } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { useIsDesktop } from '../../lib/useIsDesktop';
import { projectColorVar } from '../../theme/projectColor';
import { DeadlineChip } from '../board/DeadlineChip';
import { invalidatePlanQueries } from './planCache';

export interface AddFromPoolDialogProps {
  opened: boolean;
  onClose: () => void;
  /** The shown date: `plan.add` makes it the Plan date of every checked Task. */
  date: string;
}

/** The letters yo and ye: the P-12 search reads the first as the second. */
const YO = String.fromCodePoint(0x0451);
const YE = String.fromCodePoint(0x0435);

/** P-12 search: ignoring case, yo = ye. */
function normalize(value: string): string {
  return value.toLowerCase().replaceAll(YO, YE);
}

/**
 * AddFromPoolDialog is `plan.addFromPool` of brief 9.16 (P-24): the search, the
 * list of the Pool Tasks without a Plan date in sidebar order and Position, a
 * Checkbox per row that a click anywhere on the row toggles, and `plan.add`,
 * disabled until a row is checked. `plan.add` plans the checked Tasks on the
 * shown date in one `planTasks`, closes the dialog and clears the search and
 * the checks; an error shows the red notification of the Card menu, and either
 * way the cache rule of a Plan date write refetches every Day plan, the pool,
 * the Tasks and their Boards.
 */
export function AddFromPoolDialog({ opened, onClose, date }: AddFromPoolDialogProps) {
  const queryClient = useQueryClient();
  const pool = useListPoolTasks({ query: { enabled: opened } });
  const [query, setQuery] = useState('');
  const [checked, setChecked] = useState<number[]>([]);
  const tasks = pool.data ?? [];
  const shown = tasks.filter((task) => normalize(task.title).includes(normalize(query.trim())));

  const toggle = (taskId: number) =>
    setChecked((ids) =>
      ids.includes(taskId) ? ids.filter((id) => id !== taskId) : [...ids, taskId],
    );

  const close = () => {
    setQuery('');
    setChecked([]);
    onClose();
  };

  const add = () => {
    const planned = tasks.filter((task) => checked.includes(task.taskId));

    planTasks({ date, taskIds: checked })
      .catch((error: unknown) => {
        notifications.show({ color: 'red', message: errorMessage(error) });
      })
      .finally(() => {
        invalidatePlanQueries(queryClient);
        void queryClient.invalidateQueries({ queryKey: getGetAgendaQueryKey() });
        for (const task of planned) {
          void queryClient.invalidateQueries({ queryKey: getGetTaskQueryKey(task.taskId) });
        }
        for (const projectId of new Set(planned.map((task) => task.projectId))) {
          void queryClient.invalidateQueries({ queryKey: getGetBoardQueryKey(projectId) });
        }
      });
    close();
  };

  return (
    <Modal opened={opened} onClose={close} size="md" title={t('plan.addFromPool')}>
      <TextInput
        leftSection={<Search size={16} />}
        placeholder={t('board.filter.searchPlaceholder')}
        aria-label={t('board.filter.searchPlaceholder')}
        value={query}
        onChange={(event) => setQuery(event.currentTarget.value)}
      />
      <Box mah={360} mt={12} style={{ overflowY: 'auto' }}>
        {tasks.length === 0 && pool.data !== undefined ? (
          <EmptyLine text={t('plan.poolEmpty')} />
        ) : shown.length === 0 && pool.data !== undefined ? (
          <EmptyLine text={t('board.filter.nothingFound')} />
        ) : (
          shown.map((task) => (
            <PoolRow
              key={task.taskId}
              task={task}
              checked={checked.includes(task.taskId)}
              onToggle={() => toggle(task.taskId)}
            />
          ))
        )}
      </Box>
      <Group justify="flex-end" gap={8} mt={16}>
        <Button variant="default" onClick={close}>
          {t('common.cancel')}
        </Button>
        <Button disabled={checked.length === 0} onClick={add}>
          {t('plan.add')}
        </Button>
      </Group>
    </Modal>
  );
}

function EmptyLine({ text }: { text: string }) {
  return (
    <Box h={40} style={{ display: 'flex', alignItems: 'center' }}>
      <Text fz={12} lh="18px" c="dimmed">
        {text}
      </Text>
    </Box>
  );
}

interface PoolRowProps {
  task: PoolTask;
  checked: boolean;
  onToggle: () => void;
}

/**
 * One Pool Task: Checkbox · Title · dot + Project · Column · Deadline chip in
 * one 40 px line; below 48em the Title line and the meta line (56 px), as the
 * Agenda rows (brief 9.16).
 */
function PoolRow({ task, checked, onToggle }: PoolRowProps) {
  const isDesktop = useIsDesktop();

  const meta = (
    <Group gap={6} wrap="nowrap" style={{ flexShrink: 0, minWidth: 0 }}>
      <ColorSwatch size={8} color={projectColorVar(task.projectColor)} withShadow={false} />
      <Text fz={isDesktop ? 12 : 11} lh={isDesktop ? '18px' : '16px'} c="dimmed" truncate>
        {t('plan.poolColumn', { project: task.projectName, column: task.columnName })}
      </Text>
      {task.deadlineDate === null ? null : (
        <DeadlineChip
          deadlineDate={task.deadlineDate}
          deadlineTime={task.deadlineTime}
          completedAt={null}
        />
      )}
    </Group>
  );

  return (
    <Group
      gap={12}
      wrap="nowrap"
      align="center"
      h={isDesktop ? 40 : 56}
      // Room for the focus ring of the Checkbox (2 px outline, 2 px offset): the
      // scrolling list clips anything outside it.
      px={4}
      style={{ borderBottom: '1px solid var(--mj-border)' }}
    >
      <Checkbox
        aria-label={task.title}
        checked={checked}
        onChange={onToggle}
        style={{ flexShrink: 0 }}
      />
      <UnstyledButton
        onClick={onToggle}
        tabIndex={-1}
        style={{
          flex: 1,
          minWidth: 0,
          height: '100%',
          display: 'flex',
          flexDirection: isDesktop ? 'row' : 'column',
          alignItems: isDesktop ? 'center' : 'flex-start',
          justifyContent: isDesktop ? undefined : 'center',
          gap: isDesktop ? 12 : 2,
          textAlign: 'left',
        }}
      >
        <Text
          fz={13}
          lh="20px"
          fw={500}
          truncate
          style={{ flex: isDesktop ? 1 : undefined, minWidth: 0, maxWidth: '100%' }}
        >
          {task.title}
        </Text>
        {meta}
      </UnstyledButton>
    </Group>
  );
}
