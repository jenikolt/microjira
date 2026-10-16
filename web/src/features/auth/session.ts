import { notifications } from '@mantine/notifications';
import { type QueryClient, useQueryClient } from '@tanstack/react-query';
import { type NavigateFunction, useNavigate } from 'react-router';
import { errorMessage } from '../../api/errors';
import { ApiError } from '../../api/fetcher';
import { useLogout } from '../../api/gen/endpoints/auth/auth';
import type { router as appRouter } from '../../router';
import { loginPath, type NextLocation } from './next';

/** The router surface the P-17 redirect needs; a browser and a memory router fit it. */
export type SessionRouter = Pick<typeof appRouter, 'state' | 'navigate'>;

/**
 * redirectToLogin sends the Owner to the login page with the current location
 * as `next` (P-17). The login page itself is left alone, so a 401 loop cannot
 * start.
 */
export function redirectToLogin(router: SessionRouter): void {
  const location: NextLocation = router.state.location;

  if (location.pathname !== '/login') {
    void router.navigate(loginPath(location), { replace: true });
  }
}

/**
 * afterLogout drops the cached data of the ended session and lands on the login
 * page (P-17). 009 reuses it for the logout-all button of Settings.
 */
export function afterLogout(queryClient: QueryClient, navigate: NavigateFunction): void {
  queryClient.clear();
  navigate('/login', { replace: true });
}

/** The sidebar logout item of brief §6.1: an ended session logs out, too (P-17). */
export function useLogoutAction(): { logout: () => void; pending: boolean } {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const mutation = useLogout({
    mutation: {
      onSuccess: () => afterLogout(queryClient, navigate),
      onError: (error: unknown) => {
        if (error instanceof ApiError && error.status === 401) {
          afterLogout(queryClient, navigate);
          return;
        }

        notifications.show({ color: 'red', message: errorMessage(error) });
      },
    },
  });

  return { logout: () => mutation.mutate(), pending: mutation.isPending };
}
