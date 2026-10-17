import { useQueryClient } from '@tanstack/react-query';
import { useCallback, useState } from 'react';
import {
  getListAttachmentsQueryKey,
  uploadAttachment,
} from '../../api/gen/endpoints/attachments/attachments';
import { getGetBoardQueryKey } from '../../api/gen/endpoints/board/board';
import { getGetTaskQueryKey } from '../../api/gen/endpoints/tasks/tasks';
import type { Attachment, Task } from '../../api/gen/model';
import { checkImageFile, createLimiter, UploadError } from './uploadRules';

/**
 * The three-at-a-time limiter of P-11, shared by the editor and the panel: both
 * add Attachments of the same Task, and the limit is per Owner action, not per
 * component.
 */
const limiter = createLimiter(3);

/** What the two upload places of the Task modal receive (brief 8.1, A-14.7). */
export interface AttachmentUpload {
  /** Checks the file, waits for a free slot, posts it and answers the row. */
  uploadFile: (file: File) => Promise<Attachment>;
  /** The uploads of this component that are running or waiting. */
  pending: number;
}

/**
 * useAttachmentUpload is the one client path that creates an Attachment through
 * `uploadAttachment` (P-10, P-11): the client check first, then the shared
 * limiter, then the three cache invalidations of A-14.3. No `data:` URL is ever
 * created, so the stored Description never carries one.
 */
export function useAttachmentUpload(task: Task): AttachmentUpload {
  const queryClient = useQueryClient();
  const [pending, setPending] = useState(0);
  const taskId = task.id;
  const projectId = task.projectId;

  const uploadFile = useCallback(
    async (file: File): Promise<Attachment> => {
      const refusal = checkImageFile(file);
      if (refusal !== null) {
        throw new UploadError(refusal);
      }

      setPending((count) => count + 1);

      try {
        const attachment = await limiter.run(() => uploadAttachment(taskId, { file }));

        for (const queryKey of [
          getListAttachmentsQueryKey(taskId),
          getGetTaskQueryKey(taskId),
          getGetBoardQueryKey(projectId),
        ]) {
          void queryClient.invalidateQueries({ queryKey }, { cancelRefetch: false });
        }

        return attachment;
      } finally {
        setPending((count) => count - 1);
      }
    },
    [queryClient, taskId, projectId],
  );

  return { uploadFile, pending };
}
