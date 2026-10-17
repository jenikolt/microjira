import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { TriangleAlert } from 'lucide-react';
import { createElement } from 'react';
import { getGetAgendaQueryKey } from '../../api/gen/endpoints/agenda/agenda';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import { getListProjectsQueryKey } from '../../api/gen/endpoints/projects/projects';
import { getGetTaskQueryKey, useMoveTask } from '../../api/gen/endpoints/tasks/tasks';
import type { Board, Card } from '../../api/gen/model';
import { t } from '../../i18n/t';
import { applyMove, type MoveTarget } from './moveCard';

/** What a Card move of the Board does: the ⋯ menu and a drop both call it. */
export interface CardMover {
  move: (card: Card, target: MoveTarget) => void;
}

/**
 * useMoveCard is the one Task move of the Board (P-5, A-14.3, A-14.8): the Card
 * ⋯ menu and drag & drop share it. The Board cache takes the new order first
 * (`applyMove`), a failure puts the snapshot back with the P-5 notification
 * `board.moveFailed` (D4), and the settled request runs the cache rule of the
 * task — which refetches the Board.
 */
export function useMoveCard(projectId: number): CardMover {
  const queryClient = useQueryClient();
  const boardKey = getGetBoardQueryKey(projectId);

  const mutation = useMoveTask({
    mutation: {
      onMutate: async ({ taskId, data }) => {
        await queryClient.cancelQueries({ queryKey: boardKey });

        const previous = queryClient.getQueryData<Board>(boardKey);

        if (previous !== undefined) {
          queryClient.setQueryData(boardKey, applyMove(previous, taskId, data, Date.now()));
        }

        return { previous };
      },
      onError: (_error, _variables, context) => {
        if (context?.previous !== undefined) {
          queryClient.setQueryData(boardKey, context.previous);
        }

        notifications.show({
          color: 'red',
          icon: createElement(TriangleAlert, { size: 16 }),
          message: t('board.moveFailed'),
        });
      },
      onSettled: (_data, _error, variables) => {
        void queryClient.invalidateQueries({ queryKey: getGetTaskQueryKey(variables.taskId) });
        void queryClient.invalidateQueries({ queryKey: boardKey });
        void queryClient.invalidateQueries({ queryKey: getGetAgendaQueryKey() });
        void queryClient.invalidateQueries({ queryKey: getListProjectsQueryKey() });
      },
    },
  });

  return {
    move: (card, target) => {
      mutation.mutate({ taskId: card.id, data: target });
    },
  };
}
