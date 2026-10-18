import { Button, Center, EmptyState, Group, Skeleton } from '@mantine/core';
import { RotateCw, SearchX, TriangleAlert } from 'lucide-react';
import { useParams } from 'react-router';
import { ApiError } from '../../api/fetcher';
import { useGetBoard } from '../../api/gen/endpoints/board/board';
import { HeaderTitle, PageTitle } from '../../components/AppShell/HeaderTitle';
import { NotFoundPage } from '../../components/NotFoundPage';
import { t } from '../../i18n/t';
import { ProjectMenu } from '../projects/ProjectMenu';
import { useOwnerTimeZone } from '../settings/ownerTimeZone';
import { BoardCanvas } from './BoardCanvas';
import { BoardToolbar } from './BoardFilterControls';
import classes from './board.module.css';
import { filterBoard } from './boardFilter';
import { useBoardFilter } from './useBoardFilter';

/** The Column shells of the loading state with their Card skeletons (brief 7.5). */
const SKELETON_COLUMNS = [
  { key: 'make', cards: [1, 2, 3] },
  { key: 'doing', cards: [1, 2] },
  { key: 'done', cards: [1] },
];

/**
 * BoardPage is the `/projects/:projectId` page of P-19 (P-3, brief 7.1): the
 * header with the Project name and its ⋯ menu, the toolbar with the due chips
 * of P-12, and the canvas with the Columns and the ghost column. A 404 shows the
 * not-found content; a failing `getBoard` shows `board.loadError` with
 * `common.retry` (P-19); a filter that hides every Card shows the nothing-found
 * EmptyState with the toolbar still there (brief 7.5). The header search field
 * comes in 020 step 20, the mobile tabs in 030.
 */
export function BoardPage() {
  const { projectId } = useParams();
  const id = Number(projectId);
  const board = useGetBoard(id);
  const { due, setDue, filterActive, searchIds } = useBoardFilter(id);
  const timeZone = useOwnerTimeZone();

  if (board.error instanceof ApiError && board.error.status === 404) {
    return <NotFoundPage />;
  }

  if (board.data === undefined) {
    if (board.isError) {
      return (
        <div className={classes.page}>
          <Center h="100%">
            <EmptyState icon={<TriangleAlert size={24} />} title={t('board.loadError')}>
              <Button
                variant="default"
                size="sm"
                leftSection={<RotateCw size={16} />}
                onClick={() => void board.refetch()}
              >
                {t('common.retry')}
              </Button>
            </EmptyState>
          </Center>
        </div>
      );
    }

    return (
      <>
        <HeaderTitle>
          <Skeleton height={20} width={120} />
        </HeaderTitle>
        <div className={classes.page}>
          <div className={classes.canvas}>
            {SKELETON_COLUMNS.map((shell) => (
              <div key={shell.key} className={classes.skeletonColumn}>
                <div className={classes.skeletonHeader}>
                  <Skeleton height={12} width={96} />
                </div>
                {shell.cards.map((card) => (
                  <Skeleton key={card} height={56} width={288} radius={6} />
                ))}
              </div>
            ))}
          </div>
        </div>
      </>
    );
  }

  const filter = filterActive
    ? filterBoard(board.data.cards, { searchIds, due, tz: timeZone, now: Date.now() })
    : null;

  return (
    <>
      <HeaderTitle>
        <Group gap={4} wrap="nowrap">
          <PageTitle>{board.data.project.name}</PageTitle>
          <ProjectMenu project={board.data.project} />
        </Group>
      </HeaderTitle>
      <div className={classes.page}>
        {/* The toolbar needs the Board: it reads the Cards the canvas draws. */}
        <BoardToolbar due={due} onDueChange={setDue} filterActive={filterActive} />
        {filter !== null && filter.visibleIds.size === 0 ? (
          <div className={`${classes.canvas} ${classes.canvasEmpty}`}>
            <EmptyState icon={<SearchX size={24} />} title={t('board.filter.nothingFound')} />
          </div>
        ) : (
          <BoardCanvas board={board.data} filter={filter} />
        )}
      </div>
    </>
  );
}
