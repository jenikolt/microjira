import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { TriangleAlert } from 'lucide-react';
import { createElement } from 'react';
import { errorMessage } from '../../api/errors';
import { ApiError } from '../../api/fetcher';
import { getGetAgendaQueryKey } from '../../api/gen/endpoints/agenda/agenda';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import {
  useCreateColumn,
  useDeleteColumn,
  useMoveColumn,
  useUpdateColumn,
} from '../../api/gen/endpoints/columns/columns';
import { getListProjectsQueryKey } from '../../api/gen/endpoints/projects/projects';
import type { Board, DeleteColumnParams, FinalKind, MoveColumnRequest } from '../../api/gen/model';
import { t } from '../../i18n/t';

/** How many Columns one Project holds (P-3). */
export const COLUMN_LIMIT = 20;

/** How many characters a Column name holds (P-3). */
export const COLUMN_NAME_MAX_LENGTH = 40;

/** What the component that starts a Column mutation passes in. */
export interface ColumnCallbacks {
  /** The request succeeded; the Board cache already holds the answer. */
  onSuccess?: () => void;
  /** The name is used by another Column of the Project (D4, brief 7.2). */
  onNameTaken?: () => void;
  /** Any other failure; the notification is already shown. */
  onError?: () => void;
}

export interface ColumnMutations {
  /** Adds a Column at the end of the Board (P-3). */
  createColumn: (name: string, callbacks?: ColumnCallbacks) => void;
  /** Renames one Column (P-3). */
  renameColumn: (columnId: number, name: string, callbacks?: ColumnCallbacks) => void;
  /** Moves one Column through the ⋯ menu; a failure refetches the Board. */
  moveColumn: (columnId: number, request: MoveColumnRequest) => void;
  /** Moves one Column after a drop: the cache follows first, then rolls back. */
  moveColumnOptimistic: (columnId: number, request: MoveColumnRequest) => void;
  /** Turns the Final flag of one Column on or off (P-6). */
  setFinal: (columnId: number, isFinal: boolean) => void;
  /** Sets the kind of one Final column (P-6): no Task changes state. */
  setFinalKind: (columnId: number, finalKind: FinalKind) => void;
  /** Deletes one Column; `params` names the target of its Tasks (P-3). */
  deleteColumn: (
    columnId: number,
    params?: DeleteColumnParams,
    callbacks?: ColumnCallbacks,
  ) => void;
  /** True while a delete runs, for the loading button of the dialog. */
  deleting: boolean;
}

/**
 * useColumnMutations is the one place the Board writes Columns (A-14.3): every
 * mutation invalidates `getBoard`, a `name_taken` failure goes back to the
 * input as its error (D4, brief 7.2), and every other failure shows the one red
 * notification of brief 12.2 — a failed move with the P-5 message (D4). 012
 * adds the functions in the Part that uses them.
 */
export function useColumnMutations(projectId: number): ColumnMutations {
  const queryClient = useQueryClient();
  const boardKey = getGetBoardQueryKey(projectId);

  /**
   * writeBoard puts the answer of `moveColumn` into the cached Board. The
   * operation returns all Columns of the Project by Position (API contract), so
   * only the `columns` of the Board are replaced — writing the array itself
   * over the Board would drop its Project and its Cards.
   */
  const writeBoard = (answer: Board['columns']) => {
    queryClient.setQueryData<Board>(boardKey, (board) =>
      board === undefined ? board : { ...board, columns: answer },
    );
  };

  const invalidateBoard = () => {
    void queryClient.invalidateQueries({ queryKey: boardKey });
  };

  // A Completed Task leaves the Overdue count of its Project and the Agenda
  // (P-6): a Final flag change and a delete touch both lists too (decision).
  const invalidateLists = () => {
    void queryClient.invalidateQueries({ queryKey: getListProjectsQueryKey() });
    void queryClient.invalidateQueries({ queryKey: getGetAgendaQueryKey() });
  };

  const reportFailure = (error: unknown) => {
    notifications.show({ color: 'red', message: errorMessage(error) });
  };

  const create = useCreateColumn({ mutation: { onSuccess: invalidateBoard } });

  const rename = useUpdateColumn({ mutation: { onSuccess: invalidateBoard } });

  const move = useMoveColumn({
    mutation: {
      onSuccess: writeBoard,
      onError: () => {
        notifications.show({
          color: 'red',
          icon: createElement(TriangleAlert, { size: 16 }),
          message: t('board.moveFailed'),
        });
      },
      onSettled: invalidateBoard,
    },
  });

  const final = useUpdateColumn({
    mutation: {
      onSuccess: () => {
        invalidateBoard();
        invalidateLists();
      },
      onError: reportFailure,
    },
  });

  // P-6, 12.1 #18: a kind change leaves every Task Completed, so only the
  // Board follows it.
  const kind = useUpdateColumn({
    mutation: { onSuccess: invalidateBoard, onError: reportFailure },
  });

  const remove = useDeleteColumn({
    mutation: {
      onSuccess: () => {
        invalidateBoard();
        invalidateLists();
      },
      onError: reportFailure,
    },
  });

  const optimistic = useMoveColumn({
    mutation: {
      onMutate: async ({ columnId, data }) => {
        await queryClient.cancelQueries({ queryKey: boardKey });

        const previous = queryClient.getQueryData<Board>(boardKey);

        if (previous !== undefined) {
          queryClient.setQueryData(boardKey, applyColumnMove(previous, columnId, data));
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
      onSuccess: writeBoard,
      onSettled: invalidateBoard,
    },
  });

  return {
    createColumn: (name, callbacks = {}) => {
      create.mutate(
        { projectId, data: { name } },
        {
          onSuccess: callbacks.onSuccess,
          onError: (error) => {
            report(callbacks, error);
          },
        },
      );
    },
    renameColumn: (columnId, name, callbacks = {}) => {
      rename.mutate(
        { columnId, data: { name } },
        {
          onSuccess: callbacks.onSuccess,
          onError: (error) => {
            report(callbacks, error);
          },
        },
      );
    },
    moveColumn: (columnId, request) => {
      move.mutate({ columnId, data: request });
    },
    moveColumnOptimistic: (columnId, request) => {
      optimistic.mutate({ columnId, data: request });
    },
    setFinal: (columnId, isFinal) => {
      final.mutate({ columnId, data: { isFinal } });
    },
    setFinalKind: (columnId, finalKind) => {
      kind.mutate({ columnId, data: { finalKind } });
    },
    deleteColumn: (columnId, params, callbacks = {}) => {
      remove.mutate(
        { columnId, params },
        { onSuccess: callbacks.onSuccess, onError: callbacks.onError },
      );
    },
    deleting: remove.isPending,
  };
}

/** isNameTaken answers the 409 `name_taken` of `createColumn` and `updateColumn`. */
export function isNameTaken(error: unknown): boolean {
  return error instanceof ApiError && error.code === 'name_taken';
}

/**
 * report hands a failed name request to the caller: a used name goes back to
 * the input, every other failure becomes the A-7 notification (brief 7.2).
 */
function report(callbacks: ColumnCallbacks, error: unknown): void {
  if (isNameTaken(error)) {
    callbacks.onNameTaken?.();
    return;
  }

  notifications.show({ color: 'red', message: errorMessage(error) });
  callbacks.onError?.();
}

/**
 * applyColumnMove writes the order a placement asks for into the cached Board
 * the way the server writes it: the Column goes first, last, or right after its
 * anchor. An unknown anchor keeps the Board as it is; the server's 409
 * `anchor_not_found` then restores it anyway.
 */
function applyColumnMove(board: Board, columnId: number, request: MoveColumnRequest): Board {
  const moved = board.columns.find((column) => column.id === columnId);

  if (moved === undefined) {
    return board;
  }

  const rest = board.columns.filter((column) => column.id !== columnId);
  const order = [...rest];

  if (request.placement === 'after') {
    const anchor = rest.findIndex((column) => column.id === request.afterColumnId);

    if (anchor === -1) {
      return board;
    }

    order.splice(anchor + 1, 0, moved);
  } else if (request.placement === 'start') {
    order.unshift(moved);
  } else {
    order.push(moved);
  }

  return { ...board, columns: order.map((column, index) => ({ ...column, position: index })) };
}
