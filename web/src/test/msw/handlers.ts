import type { HttpHandler } from 'msw';
import { HttpResponse, http } from 'msw';
import type {
  Agenda,
  Cycle,
  Meta,
  SessionStatus,
  Settings,
  TelegramStatus,
  Timesheet,
} from '../../api/gen/model';
import { addDays, isValidIsoWeek, weekRange } from '../../lib/dates';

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
  autoArchiveDays: 7,
  dayCapacityMinutes: 240,
  telegramCaptureProjectId: null,
  telegramCaptureColumnId: null,
  reminderButtonsBefore: [],
  reminderButtonsDue: [],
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
 * The Agenda of an Instance without a Deadline: three empty groups and a total
 * of 0 (P-8), which is what the sidebar badge and `/` read on every route.
 */
const emptyAgenda: Agenda = { overdue: [], today: [], upcoming: [], overdueTotal: 0 };

/**
 * The Cycle of a fresh or seeded Instance (P-29, F-2): off, the usual 28 and 5
 * days, no mapping, no periods and no prediction. The Settings page renders the
 * section `settings.cycle.title` on every render (077).
 */
const freshCycle: Cycle = {
  enabled: false,
  usualLengthDays: 28,
  usualPeriodDays: 5,
  periodTagId: null,
  preTagId: null,
  preDays: null,
  periods: [],
  prediction: null,
};

/** The week a Timesheet request falls back to when it sends none (P-9). */
const defaultWeek = '2026-W42';

/**
 * emptyTimesheet is the answer of a week without Time entries: 7 days Monday
 * first, `entries: []` and a total of 0 (P-9). The page requests a concrete
 * `week`, so the answer follows the request.
 */
function emptyTimesheet(week: string): Timesheet {
  const asked = isValidIsoWeek(week) ? week : defaultWeek;
  const { from } = weekRange(asked, 'UTC');

  return {
    week: asked,
    from,
    to: addDays(from, 6),
    totalMinutes: 0,
    days: Array.from({ length: 7 }, (_, index) => ({
      date: addDays(from, index),
      entries: [],
      totalMinutes: 0,
    })),
  };
}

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
  // The sidebar and `/` read the Agenda of P-8 on every route, so a fresh
  // Instance answers the three empty groups until a test adds its own handler.
  http.get('/api/v1/agenda', () => HttpResponse.json(emptyAgenda)),
  // The sidebar lists the Projects on every route, so a fresh Instance answers
  // the empty list until a test adds its own handler (010).
  http.get('/api/v1/projects', () => HttpResponse.json([])),
  // The Task modal renders the Attachments panel of 017, so its Task answers an
  // empty list until a test adds its own handler.
  http.get('/api/v1/tasks/:taskId/attachments', () => HttpResponse.json([])),
  // The Task modal renders its Time block on every open, so a Task without a
  // Time entry answers the empty list until a test adds its own handler (018).
  http.get('/api/v1/tasks/:taskId/time-entries', () => HttpResponse.json([])),
  // `/time` is a P-19 route of the shell (003 navigates to it), so every render
  // of the app answers a week without entries until a test adds its own handler
  // (019).
  http.get('/api/v1/timesheet', ({ request }) =>
    HttpResponse.json(emptyTimesheet(new URL(request.url).searchParams.get('week') ?? defaultWeek)),
  ),
  // `/projects/:projectId/archive` is a P-19 route of the shell too: 010's
  // ProjectNavList test renders it, so an empty Archive answers every render
  // until a test adds its own handler (021).
  http.get('/api/v1/projects/:projectId/archive', () =>
    HttpResponse.json({ items: [], nextCursor: null }),
  ),
  // Every Board renders the Tag filter and every Task modal its Tags row
  // (P-23), so an Instance without Tags answers the empty list until a test
  // adds its own handler (071).
  http.get('/api/v1/tags', () => HttpResponse.json([])),
  // Every `/settings` render shows the Cycle section (P-29), so an Instance
  // without Cycle data answers the fresh Cycle until a test adds its own handler
  // (077).
  http.get('/api/v1/cycle', () => HttpResponse.json(freshCycle)),
  // `/plan` lists the Conflicts of P-29 on every date, so an Instance without
  // Cycle data answers none until a test adds its own handler (077).
  http.get('/api/v1/plan/conflicts', () => HttpResponse.json([])),
];
