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
 * data), `task-conflict` (seed, then the Title of «Написать ТЗ на лендинг»
 * saved from a second tab; frame 54).
 */
export type Instance = 'seed' | 'fresh' | 'task-conflict';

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
 * One step that reaches the state of a frame after the first render. `press`
 * sends one key to the focused target by its `KeyboardEvent.key` name, such as
 * `Enter` (frame 54 saves the Title with it).
 */
export type PlayStep =
  | { action: 'click'; target: PlayTarget }
  | { action: 'hover'; target: PlayTarget }
  | { action: 'type'; target: PlayTarget; text: string }
  | { action: 'press'; target: PlayTarget; key: string };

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
  /** The browser time zone of the frame; default `Europe/Moscow`. */
  timeZone?: string;
  overrides?: RequestOverride[];
  play?: PlayStep[];
  /** The brief §13 phase letters of a planned frame (`B`, `C1`, …), for the gallery filter. */
  phases?: string[];
}
