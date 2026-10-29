import type { ComponentType } from 'react';
import type { InstanceIds } from '../fixtures/api.ts';

/**
 * The frame registry types of the mockup app (task 044, ADR 0008). One entry is
 * one brief §13 frame ID with its variants; the frame page renders it and the
 * gallery and `mockups:shots` iterate it. This file is plain data types, so the
 * Node screenshot script imports the registry too.
 */

/** A brief §13 variant: desktop 1440×900 or mobile 390×844, light or dark. */
export type VariantKey = 'D/L' | 'D/D' | 'M/L' | 'M/D';

/**
 * A recorded fixture instance (`web/mockups/fixtures/recorded/<instance>/`), as
 * `instances` of `requests.json` declares it: `seed` (seed.md), `fresh` (no
 * data), `agenda-completed` (seed, then «Готово» on every Agenda Task; frame 12),
 * `task-conflict` (seed, then the Title of «Написать ТЗ на лендинг»
 * saved from a second tab; frame 54), `task-archived` (seed, then «Заменить
 * лампочку в коридоре» archived; frame 48), `settings-linked` (seed with a Linked
 * Telegram chat, «Адрес приложения» and a daily copy; frame 80), `plan-draft`
 * (seed, then the Plan draft of D+1 built; frame 16), and one
 * `telegram-<state>` per Bot state of sheet 81 (no seed).
 */
export type Instance =
  | 'seed'
  | 'fresh'
  | 'agenda-completed'
  | 'task-conflict'
  | 'task-archived'
  | 'settings-linked'
  | 'plan-draft'
  | 'telegram-token-invalid'
  | 'telegram-none'
  | 'telegram-pending'
  | 'telegram-blocked';

/**
 * One recorded answer. `path` is an API path; `{kind:name}` placeholders
 * (`{project:Работа}`, `{task:…}`, `{column:Дом/Сделать}`, `{attachment:…}`)
 * resolve through the `ids.json` of the instance, as in `requests.json`.
 */
export interface RecordingRef {
  /** Default: the instance of the frame. */
  instance?: Instance;
  /** Default: `GET`. */
  method?: string;
  path: string;
  /** Default: no query. */
  query?: string;
}

/**
 * A per-request override of one frame. It matches by method (default: any),
 * path (placeholders as in RecordingRef) and query (default: any query).
 */
export interface RequestOverride {
  method?: string;
  path: string;
  query?: string;
  /** Answer status. From 400 on, without `recording`, the body is a Problem. */
  status?: number;
  /** The Problem `code` of an error status; default by status. */
  code?: string;
  /** Milliseconds before the answer, or `infinite` for a request that never ends. */
  delay?: number | 'infinite';
  /** Answer with another recording. */
  recording?: RecordingRef;
  /**
   * Answer with this JSON body instead of the recorded one (status 200 unless
   * `status` says otherwise); for a value no Instance can record, such as
   * another server version (frame 92).
   */
  body?: unknown;
  /**
   * Answer with the recorded JSON body rebuilt by this function from the ids
   * of the Instance (`ids.json`); for design-only data that names recorded
   * Tasks, Projects or Columns (frame 19), whose ids the recorder assigns.
   */
  transform?: (recorded: unknown, ids: InstanceIds) => unknown;
  /**
   * The wait of a 429: the Problem field `retryAfterSeconds` and the
   * `Retry-After` header, as the login throttle answers (A-8; frame 03).
   */
  retryAfterSeconds?: number;
  /**
   * The override applies only once the frame page has sent a request of this
   * method (default: any) and path: frame 48 reads its Task as Archived only
   * after the save that the server refused with `task_archived`.
   */
  after?: { method?: string; path: string };
}

/**
 * The element a play step acts on: by ARIA role and accessible name, by its
 * exact text, by its label, or by a CSS selector. The frame page finds it with
 * Testing Library, `mockups:shots` with the Playwright locator of the same kind.
 */
export type PlayTarget =
  | { role: string; name: string }
  | { text: string }
  | { label: string }
  | { css: string };

/**
 * One step that reaches the state of a frame after the first render. `device`
 * limits it to the desktop or the mobile variants (frame 29 taps a Column tab
 * first on mobile only); default: every variant. `force` on a click skips the
 * Playwright actionability checks of `mockups:shots`: a mobile Card carries
 * `aria-disabled` while drag & drop is off, so Playwright takes its ⋯ for a
 * disabled control (task 063, Follow-ups). `press` sends one key to the
 * focused target by its `KeyboardEvent.key` name, such as `Enter` (frame 54
 * saves the Title with it).
 */
export type PlayStep = (
  | { action: 'click'; target: PlayTarget; force?: boolean }
  | { action: 'hover'; target: PlayTarget }
  | { action: 'type'; target: PlayTarget; text: string }
  | { action: 'press'; target: PlayTarget; key: string }
) & { device?: 'D' | 'M' };

/** One brief §13 frame. */
export interface FrameDef {
  /** The frozen brief §13 ID, for example `20-board-work`. */
  id: string;
  /** The variants of the `docs/design/README.md` Files column, in column order. */
  variants: VariantKey[];
  /**
   * The route and query of brief §13. `<name>` stands for the id of the
   * Project, Task, Attachment or Column (`<Дом/Сделать>`) of that name.
   */
  url: string;
  instance: Instance;
  /**
   * A design-only sheet (brief §13 «design-only»): its own element, loaded on
   * demand, which the frame page renders inside the providers of the product
   * and a memory router at `url`, instead of the product routes. The import
   * stays lazy, so the Node screenshot script reads the registry without it.
   */
  element?: () => Promise<{ default: ComponentType }>;
  /**
   * A full-page frame (brief §13 rows 80, 81): `mockups:shots` captures it at
   * the height of its content, not at the variant height.
   */
  fullPage?: boolean;
  /** The browser time zone of the frame; default `Europe/Moscow`. */
  timeZone?: string;
  overrides?: RequestOverride[];
  /**
   * `offline`: once the first render has settled, the network goes off as with
   * Playwright `setOffline` (frame 91): `navigator.onLine` turns false, the
   * window gets the `offline` event, and every later request fails with a
   * network error.
   */
  network?: 'offline';
  play?: PlayStep[];
  /**
   * The brief §13 phase letters of a frame a phase changed (`C2`, `D`, …), for
   * the gallery filter.
   */
  phases?: string[];
}
