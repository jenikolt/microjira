import { notifications } from '@mantine/notifications';
import { TriangleAlert } from 'lucide-react';
import { useEffect, useRef } from 'react';
import { useNavigate, useParams } from 'react-router';
import { errorMessage } from '../../api/errors';
import { ApiError } from '../../api/fetcher';
import { useGetTask } from '../../api/gen/endpoints/tasks/tasks';
import { notifyTaskNotFound, parseTaskId } from './TaskModalHost';

/**
 * TaskRedirectPage is the `/tasks/:taskId` resolver of P-15 and P-19: a Task
 * link lands either on `?task=<id>` over its Board or on `/` with the
 * `task.notFound` notification. The first write is a replace, so Back returns to
 * the page before the link, not to the resolver.
 */
export function TaskRedirectPage() {
  const { taskId } = useParams();
  const navigate = useNavigate();
  const id = parseTaskId(taskId ?? null);
  const task = useGetTask(id ?? 0, { query: { enabled: id !== null } });
  const redirected = useRef(false);

  useEffect(() => {
    if (redirected.current) {
      return;
    }

    if (id === null) {
      redirected.current = true;
      notifyTaskNotFound();
      navigate('/', { replace: true });
      return;
    }

    if (task.data !== undefined) {
      redirected.current = true;
      navigate(`/projects/${task.data.projectId}?task=${id}`, { replace: true });
      return;
    }

    if (task.error === null) {
      return;
    }

    redirected.current = true;

    if (task.error instanceof ApiError && task.error.status === 404) {
      notifyTaskNotFound();
    } else {
      notifications.show({
        color: 'red',
        icon: <TriangleAlert size={16} />,
        message: errorMessage(task.error),
      });
    }

    navigate('/', { replace: true });
  }, [id, task.data, task.error, navigate]);

  return null;
}
