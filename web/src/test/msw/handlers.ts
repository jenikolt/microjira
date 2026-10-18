import type { HttpHandler } from 'msw';
import { HttpResponse, http } from 'msw';
import type { Meta, SessionStatus, Settings, TelegramStatus } from '../../api/gen/model';

const session: SessionStatus = { authenticated: true };

/** The version and server time GET /api/v1/meta answers (P-18, P-19). */
const meta: Meta = { version: 'test', serverTime: 1791964800000 };

/**
 * freshSettings is the settings row of a fresh Instance (Contracts → API), with
 * the two values the tests need: the Vitest jsdom origin, so the first-login
 * bootstrap of P-18 has nothing to send, and UTC, which is also the zone of the
 * test environment, so the sidebar hint stays hidden.
 */
const freshSettings: Settings = {
  timeZone: 'UTC',
  publicUrl: 'http://localhost:3000',
  notificationsEnabled: true,
  digestTime: '09:00',
  reminderLeadMinutes: 60,
  quietEnabled: true,
  quietFrom: '23:00',
  quietTo: '08:00',
  lastBackupAt: null,
};

/**
 * The Bot status of a fresh Instance without a token (P-16.1): the answer every
 * `/settings` render needs, because the page renders the Telegram section.
 */
const telegram: TelegramStatus = {
  state: 'not_configured',
  botUsername: null,
  displayName: null,
  linkedAt: null,
  pendingExpiresAt: null,
};

/**
 * The handlers every web test starts with (A-15). The session of the layout
 * guard (008) answers 200, so every route test renders a logged-in app; 009
 * adds the settings and meta handlers, 024 the Bot status of the Settings page.
 * A single test adds its own with `server.use`; `server.resetHandlers()` drops
 * them again.
 */
export const defaultHandlers: HttpHandler[] = [
  http.get('/api/v1/auth/session', () => HttpResponse.json(session)),
  http.get('/api/v1/settings', () => HttpResponse.json(freshSettings)),
  http.get('/api/v1/meta', () => HttpResponse.json(meta)),
  http.get('/api/v1/telegram', () => HttpResponse.json(telegram)),
  // The sidebar lists the Projects on every route, so a fresh Instance answers
  // the empty list until a test adds its own handler (010).
  http.get('/api/v1/projects', () => HttpResponse.json([])),
  // The Task modal renders the Attachments panel of 017, so its Task answers an
  // empty list until a test adds its own handler.
  http.get('/api/v1/tasks/:taskId/attachments', () => HttpResponse.json([])),
  // The Task modal renders its Time block on every open, so a Task without a
  // Time entry answers the empty list until a test adds its own handler (018).
  http.get('/api/v1/tasks/:taskId/time-entries', () => HttpResponse.json([])),
];
