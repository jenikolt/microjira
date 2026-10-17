import { notifications } from '@mantine/notifications';
import { TriangleAlert } from 'lucide-react';
import { useEffect, useRef } from 'react';
import { useLocation, useNavigate, useSearchParams } from 'react-router';
import { errorMessage } from '../../api/errors';
import { ApiError } from '../../api/fetcher';
import { useGetTask } from '../../api/gen/endpoints/tasks/tasks';
import { t } from '../../i18n/t';
import { TaskModal } from './TaskModal';

/** The red notification of P-15: the Task of the parameter does not exist. */
export function notifyTaskNotFound(): void {
  notifications.show({
    color: 'red',
    icon: <TriangleAlert size={16} />,
    message: t('task.notFound'),
  });
}

/**
 * parseTaskId reads `?task=` (or the `/tasks/:taskId` segment): a positive safe
 * integer, else `null` for «invalid» (P-15).
 */
export function parseTaskId(raw: string | null): number | null {
  if (raw === null || !/^\d+$/.test(raw)) {
    return null;
  }

  const id = Number(raw);

  return Number.isSafeInteger(id) && id > 0 ? id : null;
}

/**
 * TaskModalHost renders the Task modal of `?task=<id>` (P-15) over any page: it
 * reads the parameter, fetches the Task, and either opens the modal or shows
 * the `task.notFound` notification and takes the parameter out of the URL again. It lives
 * next to the `<Outlet />` of the signed-in layout, so the modal opens on every
 * page of P-19.
 */
export function TaskModalHost() {
  const [searchParams, setSearchParams] = useSearchParams();
  const location = useLocation();
  const navigate = useNavigate();
  const raw = searchParams.get('task');
  const taskId = parseTaskId(raw);
  const task = useGetTask(taskId ?? 0, { query: { enabled: taskId !== null } });
  // One notification per parameter value, not one per render.
  const handled = useRef<string | null>(null);

  function dropTaskParam(): void {
    setSearchParams(
      (previous) => {
        const next = new URLSearchParams(previous);
        next.delete('task');
        return next;
      },
      { replace: true },
    );
  }

  /** `closeTask`: Back after a Card click, otherwise take the parameter out (P-15). */
  function closeTask(): void {
    const state = location.state as { taskModal?: boolean } | null;

    if (state?.taskModal === true) {
      navigate(-1);
      return;
    }

    dropTaskParam();
  }

  useEffect(() => {
    if (taskId !== null || raw === null || handled.current === raw) {
      return;
    }

    handled.current = raw;
    notifyTaskNotFound();
    dropTaskParam();
  });

  useEffect(() => {
    if (taskId === null || task.error === null || handled.current === raw) {
      return;
    }

    handled.current = raw;
    notifications.show({
      color: 'red',
      icon: <TriangleAlert size={16} />,
      message:
        task.error instanceof ApiError && task.error.status === 404
          ? t('task.notFound')
          : errorMessage(task.error),
    });
    dropTaskParam();
  });

  if (task.data === undefined) {
    return null;
  }

  return <TaskModal task={task.data} onClose={closeTask} />;
}
