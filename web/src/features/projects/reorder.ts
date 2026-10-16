import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { errorMessage } from '../../api/errors';
import { getListProjectsQueryKey, useMoveProject } from '../../api/gen/endpoints/projects/projects';
import type { MoveProjectRequest, Project } from '../../api/gen/model';

/** The move a drop produces: the new order and the placement that writes it. */
export interface Move {
  order: number[];
  placement: 'start' | 'after';
  afterId?: number;
}

/**
 * computeMove is the one drop rule of the app (brief 6.1, A-14.8): the dragged
 * item takes the place of the item it was dropped on, like dnd-kit's
 * `arrayMove`. An answer of `null` means the drop changed nothing, so nothing is
 * sent. The new first place is `start`; every other place is `after` the id that
 * now stands in front of the item. 012 reuses it for Columns.
 */
export function computeMove(ids: number[], activeId: number, overId: number): Move | null {
  const from = ids.indexOf(activeId);
  const to = ids.indexOf(overId);

  if (from === -1 || to === -1 || from === to) {
    return null;
  }

  const order = [...ids];
  order.splice(from, 1);
  order.splice(to, 0, activeId);

  if (to === 0) {
    return { order, placement: 'start' };
  }

  return { order, placement: 'after', afterId: order[to - 1] };
}

/**
 * useMoveProjectOptimistic wraps `useMoveProject` with the one optimistic
 * pattern of A-14.3: the cache holds the new order while the request runs, a
 * failure restores the order it found and shows the A-7 message, and the answer
 * of the server or one refetch is the truth in the end.
 */
export function useMoveProjectOptimistic(): {
  move: (projectId: number, request: MoveProjectRequest) => void;
  pending: boolean;
} {
  const queryClient = useQueryClient();

  const mutation = useMoveProject({
    mutation: {
      onMutate: async ({ projectId, data }) => {
        const queryKey = getListProjectsQueryKey();

        await queryClient.cancelQueries({ queryKey });

        const previous = queryClient.getQueryData<Project[]>(queryKey);

        if (previous !== undefined) {
          queryClient.setQueryData(queryKey, applyMove(previous, projectId, data));
        }

        return { previous };
      },
      onError: (error, _variables, context) => {
        if (context?.previous !== undefined) {
          queryClient.setQueryData(getListProjectsQueryKey(), context.previous);
        }

        notifications.show({ color: 'red', message: errorMessage(error) });
      },
      onSuccess: (projects) => {
        queryClient.setQueryData(getListProjectsQueryKey(), projects);
      },
      onSettled: () => {
        void queryClient.invalidateQueries({ queryKey: getListProjectsQueryKey() });
      },
    },
  });

  return {
    move: (projectId, request) => mutation.mutate({ projectId, data: request }),
    pending: mutation.isPending,
  };
}

/**
 * applyMove writes the order a placement asks for into the cached list, the way
 * the server writes it: the item goes first, or right after its anchor. An
 * unknown anchor and a request that changes nothing keep the list as it is; the
 * server's 409 `anchor_not_found` then restores it anyway.
 */
function applyMove(projects: Project[], projectId: number, request: MoveProjectRequest): Project[] {
  const ids = projects.map((project) => project.id);
  const rest = ids.filter((id) => id !== projectId);
  const order = [...rest];

  if (request.placement === 'after') {
    const anchor = rest.indexOf(request.afterProjectId ?? -1);

    if (anchor === -1) {
      return projects;
    }

    order.splice(anchor + 1, 0, projectId);
  } else {
    order.unshift(projectId);
  }

  const byId = new Map(projects.map((project) => [project.id, project]));

  return order.flatMap((id, index) => {
    const project = byId.get(id);

    return project === undefined ? [] : [{ ...project, position: index }];
  });
}
