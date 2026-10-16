import { Navigate, Outlet, useLocation } from 'react-router';
import { ApiError } from '../../api/fetcher';
import { useGetSession } from '../../api/gen/endpoints/auth/auth';
import { OwnerTimeZoneProvider } from '../settings/ownerTimeZone';
import { loginPath } from './next';

/**
 * The layout route of A-14.2: every page but `/login` needs a session. Nothing
 * renders until the answer arrives; the 401 answer redirects to the login page
 * with the requested location. Any other error lets the page show its own error
 * (031 adds the offline banner).
 *
 * The session also publishes the Owner time zone, which every screen below
 * reads and which the first login stores (P-7, P-18).
 */
export function RequireSession() {
  const location = useLocation();
  const { data, error } = useGetSession();

  if (error instanceof ApiError && error.status === 401) {
    return <Navigate to={loginPath(location)} replace />;
  }

  // A failed background refetch keeps its old `data`, so the 401 check is first.
  if (data === undefined && error === null) {
    return null;
  }

  return (
    <OwnerTimeZoneProvider>
      <Outlet />
    </OwnerTimeZoneProvider>
  );
}
