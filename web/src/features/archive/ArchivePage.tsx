import {
  Anchor,
  Box,
  Button,
  EmptyState,
  Group,
  Skeleton,
  Stack,
  Table,
  Text,
  TextInput,
} from '@mantine/core';
import { useDebouncedValue } from '@mantine/hooks';
import { notifications } from '@mantine/notifications';
import { keepPreviousData, useQueryClient } from '@tanstack/react-query';
import { Archive, Search, SearchX } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { Link, useParams } from 'react-router';
import { errorMessage } from '../../api/errors';
import { ApiError } from '../../api/fetcher';
import { useListArchiveInfinite } from '../../api/gen/endpoints/archive/archive';
import { useGetProject } from '../../api/gen/endpoints/projects/projects';
import { useDeleteTask } from '../../api/gen/endpoints/tasks/tasks';
import type { ArchivedTask } from '../../api/gen/model';
import { HeaderTitle, PageTitle } from '../../components/AppShell/HeaderTitle';
import { NotFoundPage } from '../../components/NotFoundPage';
import { t } from '../../i18n/t';
import { useIsDesktop } from '../../lib/useIsDesktop';
import { useOwnerTimeZone } from '../settings/ownerTimeZone';
import { openDeleteTaskConfirm } from '../task/openDeleteTaskConfirm';
import { useOpenTask } from '../task/useOpenTask';
import { ARCHIVE_COLUMN_WIDTHS, ArchiveRow } from './ArchiveRow';
import { invalidateArchiveViews, useRestoreTaskAction } from './useArchiveActions';

/**
 * The list column is 960 px wide inside the 24 px page padding of brief §10
 * and design frame 60 (240 + 24 … 240 + 24 + 960 = 1224), as on the Agenda.
 */
const CONTENT_WIDTH = 1008;

/** P-13: 50 rows per page. */
const PAGE_SIZE = 50;

/** The three Skeleton blocks of the first page (decision, brief §15 for the Board). */
const SKELETON_ROWS = ['first', 'second', 'third'];

/**
 * ArchivePage is `/projects/:projectId/archive` (P-13, brief 10.3): the
 * `archive.titleSeparator` title with the Project name as a link to its Board,
 * the server-side search of the Archive, the Table of the Archived Tasks with
 * `archive.showMore`, and the two states of an empty list. A 404 of the Project
 * shows the not-found content of 003 (010's BoardPage does the same); a failed
 * read shows the A-7 notification and no table.
 */
export function ArchivePage() {
  const { projectId } = useParams();
  const id = Number(projectId);
  const tz = useOwnerTimeZone();
  const desktop = useIsDesktop();
  const openTask = useOpenTask();
  const queryClient = useQueryClient();
  const project = useGetProject(id);
  const [value, setValue] = useState('');
  const [debounced] = useDebouncedValue(value, 300);
  // The client trims; the server never trims `q` (P-13).
  const q = debounced.trim();
  const archive = useListArchiveInfinite(
    id,
    { q: q === '' ? undefined : q, limit: PAGE_SIZE },
    {
      query: {
        getNextPageParam: (page) => page.nextCursor ?? undefined,
        placeholderData: keepPreviousData,
      },
    },
  );
  const restore = useRestoreTaskAction();
  const reported = useRef(false);

  const failed = archive.isError;

  // One notification per failure, not one per render (P-19).
  useEffect(() => {
    if (failed && !reported.current) {
      reported.current = true;
      notifications.show({ color: 'red', message: errorMessage(archive.error) });
    }

    if (!failed) {
      reported.current = false;
    }
  }, [failed, archive.error]);

  const remove = useDeleteTask({
    mutation: {
      onSuccess: () => invalidateArchiveViews(queryClient, id),
      onError: (error) => {
        notifications.show({ color: 'red', message: errorMessage(error) });
      },
    },
  });

  function confirmDelete(item: ArchivedTask): void {
    openDeleteTaskConfirm(
      { timeEntryCount: item.timeEntryCount, attachmentCount: item.attachmentCount },
      () => remove.mutate({ taskId: item.id }),
    );
  }

  if (project.error instanceof ApiError && project.error.status === 404) {
    return <NotFoundPage />;
  }

  const items = archive.data?.pages.flatMap((page) => page.items) ?? [];
  const search = (
    <TextInput
      w={{ base: '100%', sm: 320 }}
      value={value}
      onChange={(event) => setValue(event.currentTarget.value)}
      placeholder={t('board.filter.searchPlaceholder')}
      aria-label={t('board.filter.searchPlaceholder')}
      leftSection={<Search size={16} color="var(--mantine-color-dimmed)" />}
      maxLength={200}
    />
  );

  return (
    <>
      <HeaderTitle>
        <PageTitle>
          <Anchor component={Link} to={`/projects/${id}`} c="dimmed" inherit>
            {project.data?.name ?? ''}
          </Anchor>
          {t('archive.titleSeparator')}
          {t('projects.archive')}
        </PageTitle>
      </HeaderTitle>
      <Box maw={CONTENT_WIDTH} p={{ base: 16, sm: 24 }}>
        {search}
        {archive.isPending ? (
          <Stack gap={0} mt={16}>
            {SKELETON_ROWS.map((row) => (
              <Skeleton key={row} height={40} />
            ))}
          </Stack>
        ) : failed ? null : items.length === 0 ? (
          <EmptyState
            mt={64}
            icon={q === '' ? <Archive size={24} /> : <SearchX size={24} />}
            title={q === '' ? t('archive.empty') : t('board.filter.nothingFound')}
          />
        ) : (
          <>
            {desktop ? (
              // Frame 60: 40 px header and rows, `--mj-border` lines, and the
              // Title, date, Spent time and actions columns at 446 / 132 / 132 / 250.
              <Table
                mt={16}
                verticalSpacing={0}
                horizontalSpacing={10}
                borderColor="var(--mj-border)"
              >
                <Table.Thead>
                  <Table.Tr h={40}>
                    <Table.Th>
                      <Text fz={12} lh="18px" fw={500} c="dimmed">
                        {t('task.titleLabel')}
                      </Text>
                    </Table.Th>
                    <Table.Th w={ARCHIVE_COLUMN_WIDTHS.completed}>
                      <Text fz={12} lh="18px" fw={500} c="dimmed">
                        {t('task.completedAt')}
                      </Text>
                    </Table.Th>
                    <Table.Th w={ARCHIVE_COLUMN_WIDTHS.spent}>
                      <Text fz={12} lh="18px" fw={500} c="dimmed">
                        {t('time.spent')}
                      </Text>
                    </Table.Th>
                    <Table.Th w={ARCHIVE_COLUMN_WIDTHS.actions} />
                  </Table.Tr>
                </Table.Thead>
                <Table.Tbody>
                  {items.map((item) => (
                    <ArchiveRow
                      key={item.id}
                      item={item}
                      desktop
                      tz={tz}
                      onOpen={(row) => openTask(row.id)}
                      onRestore={(row) => restore(row.id)}
                      onDelete={confirmDelete}
                    />
                  ))}
                </Table.Tbody>
              </Table>
            ) : (
              <Box mt={16}>
                {items.map((item) => (
                  <ArchiveRow
                    key={item.id}
                    item={item}
                    desktop={false}
                    tz={tz}
                    onOpen={(row) => openTask(row.id)}
                    onRestore={(row) => restore(row.id)}
                    onDelete={confirmDelete}
                  />
                ))}
              </Box>
            )}
            {archive.hasNextPage ? (
              <Group justify="center" mt={16}>
                <Button
                  variant="default"
                  loading={archive.isFetchingNextPage}
                  onClick={() => void archive.fetchNextPage()}
                >
                  {t('archive.showMore')}
                </Button>
              </Group>
            ) : null}
          </>
        )}
      </Box>
    </>
  );
}
