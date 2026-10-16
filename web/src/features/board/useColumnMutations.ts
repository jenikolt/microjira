import { notifications } from '@mantine/notifications';
import { useQueryClient } from '@tanstack/react-query';
import { errorMessage } from '../../api/errors';
import { ApiError } from '../../api/fetcher';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import { useCreateColumn } from '../../api/gen/endpoints/columns/columns';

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
}

/**
 * useColumnMutations is the one place the Board writes Columns (A-14.3): every
 * mutation invalidates `getBoard`, a `name_taken` failure goes back to the
 * input as its error (D4, brief 7.2), and every other failure shows the one red
 * notification of brief 12.2. 012 adds the functions in the Part that uses them.
 */
export function useColumnMutations(projectId: number): ColumnMutations {
  const queryClient = useQueryClient();
  const boardKey = getGetBoardQueryKey(projectId);

  const create = useCreateColumn({
    mutation: {
      onSuccess: () => {
        void queryClient.invalidateQueries({ queryKey: boardKey });
      },
    },
  });

  return {
    createColumn: (name, callbacks = {}) => {
      create.mutate(
        { projectId, data: { name } },
        {
          onSuccess: callbacks.onSuccess,
          onError: (error) => {
            if (isNameTaken(error)) {
              callbacks.onNameTaken?.();
              return;
            }

            notifications.show({ color: 'red', message: errorMessage(error) });
            callbacks.onError?.();
          },
        },
      );
    },
  };
}

/** isNameTaken answers the 409 `name_taken` of `createColumn` and `updateColumn`. */
export function isNameTaken(error: unknown): boolean {
  return error instanceof ApiError && error.code === 'name_taken';
}
