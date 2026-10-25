import { Button, Center, EmptyState, Group, Skeleton } from '@mantine/core';
import { notifications } from '@mantine/notifications';
import { errorMessage } from '@product/api/errors';
import { ApiError } from '@product/api/fetcher';
import { useGetBoard } from '@product/api/gen/endpoints/board/board';
import { HeaderActions, HeaderTitle, PageTitle } from '@product/components/AppShell/HeaderTitle';
import { NotFoundPage } from '@product/components/NotFoundPage';
import { BoardCanvas } from '@product/features/board/BoardCanvas';
import classes from '@product/features/board/board.module.css';
import { MobileBoardSearch } from '@product/features/board/MobileBoardSearch';
import { ProjectMenu } from '@product/features/projects/ProjectMenu';
import { useOwnerTimeZone } from '@product/features/settings/ownerTimeZone';
import { useIsMobile } from '@product/lib/useIsMobile';
import { RotateCw, SearchX, TriangleAlert } from 'lucide-react';
import { useEffect, useRef } from 'react';
import { useParams } from 'react-router';
import { type PlannedCard, useListTags } from '../../../api/tags';
import { t } from '../../i18n/t';
import { BoardSearchInput, BoardToolbar } from './BoardFilterControls';
import { filterBoard } from './boardFilter';
import { useBoardFilter } from './useBoardFilter';

/*
 * The planned Board page (ADR 0008): the product page of `web/src` plus the
 * phase B Tag filter of P-12 and brief 7.1 (task 046) in the toolbar. A Board
 * without the planned Card fields shows no Tag filter (brief §14 rule 5).
 */

/** The Column shells of the loading state with their Card skeletons (brief 7.5). */
const SKELETON_COLUMNS = [
  { key: 'make', cards: [1, 2, 3] },
  { key: 'doing', cards: [1, 2] },
  { key: 'done', cards: [1] },
];

/**
 * BoardPage is the `/projects/:projectId` page of P-19 (P-3, brief 7.1): the
 * header with the Project name, its ⋯ menu and the search field of P-12, the
 * toolbar with the due chips, and the canvas with the Columns and the ghost
 * column. A 404 shows the not-found content; a failing `getBoard` shows
 * `board.loadError` with `common.retry` (P-19) and no search field (brief 6.1);
 * a search or a filter that hides every Card shows the nothing-found EmptyState
 * with the toolbar still there (brief 7.5). The mobile tabs come in 030.
 * (phase B) The Tag filter of `?tag=` narrows the Board like a due chip.
 */
export function BoardPage() {
  const { projectId } = useParams();
  const id = Number(projectId);
  const board = useGetBoard(id);
  const {
    inputValue,
    setInputValue,
    clearSearch,
    due,
    setDue,
    tagId,
    setTag,
    filterActive,
    searchIds,
    searchError,
    refetchSearch,
  } = useBoardFilter(id);
  // Phase B: the Tag filter needs the planned `Card.tagIds` (rule 5 of brief §14).
  const planned = (board.data?.cards ?? []).some((card: PlannedCard) => card.tagIds !== undefined);
  const tags = useListTags({ enabled: planned });
  const timeZone = useOwnerTimeZone();
  const isMobile = useIsMobile();
  const boardUpdatedAt = board.dataUpdatedAt;
  const lastBoardUpdate = useRef(boardUpdatedAt);

  // One red notification per failed search; every Card stays visible (AC-14).
  useEffect(() => {
    if (searchError === null) {
      return;
    }

    notifications.show({ color: 'red', message: errorMessage(searchError) });
  }, [searchError]);

  // A later Board answer means the answer of the search may be stale: a Task was
  // renamed, created or completed. The first answer is not a change — the search
  // starts (or continues) on its own — and `refetchSearch` does nothing without
  // `?q=`.
  useEffect(() => {
    const previous = lastBoardUpdate.current;

    if (boardUpdatedAt === previous || previous === 0) {
      lastBoardUpdate.current = boardUpdatedAt;

      return;
    }

    lastBoardUpdate.current = boardUpdatedAt;
    refetchSearch();
  }, [boardUpdatedAt, refetchSearch]);

  // brief 6.2: below 48em the search is an icon with a full-width field over
  // the header. Only one of the two is mounted, so the Board has one `/`
  // handler: 020's field is hidden by CSS alone and would keep its own.
  const search = (
    <HeaderActions>
      {isMobile ? (
        <MobileBoardSearch
          key={id}
          value={inputValue}
          onChange={setInputValue}
          onClear={clearSearch}
        />
      ) : (
        <BoardSearchInput value={inputValue} onChange={setInputValue} onClear={clearSearch} />
      )}
    </HeaderActions>
  );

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
        {/* The search field stays while the Board loads; the toolbar does not. */}
        {search}
        <div className={classes.page}>
          <div className={`${classes.canvas} ${classes.canvasLoading}`}>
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
    ? filterBoard(board.data.cards, { searchIds, due, tagId, tz: timeZone, now: Date.now() })
    : null;

  return (
    <>
      <HeaderTitle>
        <Group gap={4} wrap="nowrap">
          <PageTitle>{board.data.project.name}</PageTitle>
          <ProjectMenu project={board.data.project} />
        </Group>
      </HeaderTitle>
      {search}
      <div className={classes.page}>
        {/* The toolbar needs the Board: it reads the Cards the canvas draws. */}
        <BoardToolbar
          due={due}
          onDueChange={setDue}
          filterActive={filterActive}
          tags={planned ? (tags.data ?? null) : null}
          tagId={tagId}
          onTagChange={setTag}
        />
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
