import type { HttpHandler } from 'msw';

/**
 * The handlers every web test starts with (A-15). They are empty until a task
 * needs one: 008 adds the session, 009 the settings and meta handlers. A single
 * test adds its own with `server.use`; `server.resetHandlers()` drops them
 * again.
 */
export const defaultHandlers: HttpHandler[] = [];
