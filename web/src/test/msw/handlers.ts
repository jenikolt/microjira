import type { HttpHandler } from 'msw';
import { HttpResponse, http } from 'msw';
import type { SessionStatus } from '../../api/gen/model';

const session: SessionStatus = { authenticated: true };

/**
 * The handlers every web test starts with (A-15). The session of the layout
 * guard (008) answers 200, so every route test renders a logged-in app; 009
 * adds the settings and meta handlers. A single test adds its own with
 * `server.use`; `server.resetHandlers()` drops them again.
 */
export const defaultHandlers: HttpHandler[] = [
  http.get('/api/v1/auth/session', () => HttpResponse.json(session)),
];
