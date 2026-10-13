# 004 — Date and duration helpers for the web client

## Context

P-7 (Deadline display, Owner time zone, DST), P-9 (duration grammar and display), A-9 and A-14.5/6 put every date and duration rule of the client into `web/src/lib/dates.ts` and `web/src/lib/duration.ts`: pure functions that never read the browser's time zone. 003 provides `web/` with dayjs 1.11.23 installed, the dictionary `web/src/i18n/ru.ts` with `t()` and `format()` (`web/src/i18n/t.ts`), Vitest with the runtime zone pinned to UTC (`web/vitest.config.ts`) and the A-14.9 Cyrillic check. Later tasks consume this API: 014 (Deadline chip: `deadlineState`, `formatDeadline`), 015 (the «Срок» button), 018 (`parseDuration`, `formatDuration`, `formatDeadline` for Time entry dates, `todayLocal`), 019 (`isoWeek`, `weekRange`, `todayLocal`; it adds `isValidIsoWeek`, `shiftWeek`, `formatWeekLabel`, `formatWeekdayDate` to `dates.ts`), 020 (`deadlineState`, `todayLocal`, `addDays`), 023 (Agenda day labels). The server twin is `internal/tz` (009); the Owner time zone value reaches components through 009's `useOwnerTimeZone`.

## Goal

`web/src/lib/dates.ts` and `web/src/lib/duration.ts` implement the P-7, P-9 and A-9 rules as pure, fully tested functions whose results do not depend on the browser's time zone.

## Dependencies

- 003 is `done`. Assumed facts:
  - `dayjs` 1.11.23 is in `web/package.json` dependencies.
  - `web/src/i18n/ru.ts` exports `ru` (`as const`, nested); `t(key, params)` and `format(template, params)` in `web/src/i18n/t.ts` replace `{name}` placeholders; `MessageKey` covers string leaves only.
  - `web/vitest.config.ts` sets `test.env.TZ = 'UTC'`; test files that contain Cyrillic end in `.test.tsx` (A-14.9).
- If 003 used other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity: internal names).

## In scope

- `web/src/lib/dates.ts`: types `LocalDate`, `LocalTime`, `IsoWeek`, `DeadlineState`, `DeadlineFields`; functions `addDays`, `todayLocal`, `deadlineMoment`, `deadlineState`, `formatDeadline`, `isoWeek`, `weekRange`; registration of the dayjs plugins and locale (A-14.5).
- `web/src/lib/duration.ts`: `parseDuration`, `formatDuration` (A-14.6, P-9).
- Dictionary keys `dates.*` and `duration.*`.
- Exhaustive unit tests, including DST cases and a run under a different runtime zone.

## Out of scope

- Components that show dates or durations: Deadline chip — 014; «Срок» — 015; «Время» block — 018; Timesheet — 019; Board filters — 020; Agenda — 023.
- The Owner time-zone source (settings, `OwnerTimeZoneProvider`) and the server-side `internal/tz` — 009.
- Week label, weekday-date format, `isValidIsoWeek`, `shiftWeek` — 019; Agenda day sub-headers — 023; Attachment size format — 017.
- The range checks of Estimate (1–59 940 min) and Time entry (1–1 440 min) and their field error — the callers (018).

## Files

| Path | Action | Purpose |
|---|---|---|
| `web/src/lib/dates.ts` | create | date helpers |
| `web/src/lib/dates.test.tsx` | create | date tests (Russian strings, so `.test.tsx`) |
| `web/src/lib/duration.ts` | create | duration parser and formatter |
| `web/src/lib/duration.test.tsx` | create | duration tests |
| `web/src/i18n/ru.ts` | modify | keys below |

## Contracts

### API

No HTTP operation. TypeScript API of `web/src/lib/dates.ts` (014–023 call these names):

```ts
export type LocalDate = string; // YYYY-MM-DD
export type LocalTime = string; // HH:mm
export type IsoWeek = string; // YYYY-Www
export type DeadlineState = 'overdue' | 'today' | 'none' | 'completed';
export interface DeadlineFields {
  deadlineDate: LocalDate | null;
  deadlineTime: LocalTime | null;
  completedAt: number | null;
}
export function addDays(date: LocalDate, days: number): LocalDate;
export function todayLocal(tz: string, now: number): LocalDate;
export function deadlineMoment(date: LocalDate, time: LocalTime | null, tz: string): number;
export function deadlineState(card: DeadlineFields, tz: string, now: number): DeadlineState;
export function formatDeadline(date: LocalDate, time: LocalTime | null, tz: string, now: number): string;
export function isoWeek(date: LocalDate): IsoWeek;
export function weekRange(week: IsoWeek, _tz: string): { from: LocalDate; to: LocalDate };
```

`tz` is the IANA name of the Owner time zone (callers pass `'UTC'` while `settings.timeZone` is null, A-9); `now` is Unix ms (`Date.now()`); the generated `Card` and `Task` types (006) satisfy `DeadlineFields`. Rules:

- Zone conversion: one private helper returns the wall clock of an instant in `tz` as UTC-based ms: `Date.UTC(year, month − 1, day, hour, minute, second)` from the parts of a per-zone cached `new Intl.DateTimeFormat('en-US', { timeZone: tz, hourCycle: 'h23', year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit' }).formatToParts(instant)`. The zone offset of an instant = (wall clock of the instant floored to the second − that floored instant) / 60 000, rounded. Calendar math on local dates uses `dayjs.utc(date)` only.
- `addDays(date, days)` = `dayjs.utc(date).add(days, 'day').format('YYYY-MM-DD')`.
- `todayLocal(tz, now)` = the `YYYY-MM-DD` of the wall clock of `now` in `tz`.
- `deadlineMoment(date, time, tz)` (P-7, A-9): `local` = `Date.UTC(y, m − 1, d, hh, mm)` for a timed Deadline and `Date.UTC(y, m − 1, d + 1, 0, 0)` (00:00 of the next day) for a date-only one. `before` = offset at `local − 24 h`, `after` = offset at `local + 24 h`. Candidates `local − before` and `local − after` (minutes × 60 000); keep those whose wall clock equals `local`. One or two kept → the smaller (DST overlap → the earlier moment). None kept (DST gap) → `local − before` (the time moves forward by the gap).
- `deadlineState(card, tz, now)`, first matching rule: `completedAt !== null` → `'completed'`; `deadlineDate === null` → `'none'`; `deadlineMoment(...) <= now` → `'overdue'` (P-7: a date-only Deadline is Overdue from 00:00 of the next day); `deadlineDate === todayLocal(tz, now)` → `'today'` (**Due today**); else `'none'`.
- `formatDeadline(date, time, tz, now)` (P-7): `today = todayLocal(tz, now)`; `date === today` → `t('dates.today')`; `addDays(today, 1)` → `t('dates.tomorrow')`; `addDays(today, -1)` → `t('dates.yesterday')`; otherwise `dayjs.utc(date).locale('ru').format('D MMM')`, or `'D MMM YYYY'` when the year of `date` differs from the year of `today`. With a time: `` `${label}, ${time}` `` («Сегодня, 14:30», «20 окт., 14:30»).
- `isoWeek(date)`: `d = dayjs.utc(date)` → `` `${d.isoWeekYear()}-W${String(d.isoWeek()).padStart(2, '0')}` ``.
- `weekRange(week, _tz)`: `week` must match `^(\d{4})-W(\d{2})$` with a week number from 1 to the number of ISO weeks of that year (= `dayjs.utc('<year>-12-28').isoWeek()`), else `throw new RangeError('invalid ISO week: ' + week)`. `from` = the Monday on or before `<year>-01-04`, plus `(n − 1)` weeks; `to` = `from` + 6 days. `_tz` stays in the planned signature (task plan; 019 calls `weekRange(week, tz)`) and is unused: an ISO week's local dates do not depend on a zone.
- Module top: `import 'dayjs/locale/ru'` and `dayjs.extend` of `utc`, `timezone`, `isoWeek`, `customParseFormat` (A-14.5; 019 relies on them).
- Never read the runtime zone: no local-mode `dayjs()` / `dayjs(x)`, no `dayjs.tz(...)` or `.tz()`, no `new Date(y, m, d)`, `getHours()`, `getDate()`, no `toLocaleString` without `timeZone`.

`web/src/lib/duration.ts` (A-14.6, P-9):

```ts
export function parseDuration(input: string): number | null;
export function formatDuration(minutes: number): string;
```

- `parseDuration`: `text = input.trim().toLowerCase()`; `''` → `null`. Then the first match wins: (1) `^\d+$` → that number of minutes; (2) `^(\d+):([0-5]\d)$` → h × 60 + mm; (3) `^(\d+)[.,](\d+)\s*H$` → `Math.round(Number(a + '.' + b) * 60)`; (4) `^(?:(\d+)\s*H)?\s*(?:(\d+)\s*M)?$` with at least one group present → h × 60 + m; anything else → `null`. `H` = `(?:` + `ru.duration.hourUnits.join('|')` + `)`, `M` likewise from `ru.duration.minuteUnits`; build (3) and (4) with ``new RegExp(String.raw`…`)``. The result is ≥ 0 (`'0'` → 0); callers reject values below 1 and above their maximum.
- `formatDuration(minutes)` for a non-negative integer: `h = Math.floor(minutes / 60)`, `r = minutes % 60`; `h === 0` → `t('duration.minutes', { n: r })`; `r === 0` → `t('duration.hours', { n: h })`; else both, joined by one space. No days (P-9).

### UI

No component. Strings (add to `web/src/i18n/ru.ts`; month and weekday names come from the dayjs `ru` locale, not from the dictionary):

| Key | Value | Source |
|---|---|---|
| `dates.today` | «Сегодня» | P-7 |
| `dates.tomorrow` | «Завтра» | P-7 |
| `dates.yesterday` | «Вчера» | P-7 |
| `duration.hours` | «{n} ч» | P-9 («2 ч») |
| `duration.minutes` | «{n} мин» | P-9 («45 мин») |
| `duration.hourUnits` | `['ч', 'h']` | P-9 grammar |
| `duration.minuteUnits` | `['мин', 'м', 'm']` | P-9 grammar |

## Steps

1. Add the keys of Contracts → UI to `web/src/i18n/ru.ts`.
2. Create `web/src/lib/dates.ts` as in Contracts → API.
3. Create `web/src/lib/dates.test.tsx` with the describe blocks and cases of AC-1 to AC-7 (`MSK = 'Europe/Moscow'`, `BER = 'Europe/Berlin'`, `REF = Date.parse('2026-10-14T08:00:00Z')`, the seed reference Wed 11:00 Moscow; write instants as `Date.parse('…Z')`).
4. Create `web/src/lib/duration.ts` as in Contracts → API.
5. Create `web/src/lib/duration.test.tsx` with the cases of AC-8 to AC-11.
6. In `web/`, run `npx biome check --write .`.
7. Run Verify; write the Report.

## Acceptance criteria

- AC-1: `deadlineMoment` returns: Moscow `2026-10-14 18:00` → `2026-10-14T15:00Z`; Moscow `2026-10-14` date-only → `2026-10-14T21:00Z`; Moscow `2026-12-31` date-only → `2026-12-31T21:00Z`; UTC `2026-10-14 18:00` → `2026-10-14T18:00Z`; Berlin `2026-07-01 12:00` → `10:00Z`; Berlin `2026-01-15 12:00` → `11:00Z`; DST gap: Berlin `2026-03-29 02:30` → `2026-03-29T01:30Z` (03:30 CEST), `02:00` → `01:00Z`, `03:00` → `01:00Z`, `2026-03-28` date-only → `2026-03-28T23:00Z`; DST overlap: Berlin `2026-10-25 02:30` → `2026-10-25T00:30Z` (the earlier one), `02:00` → `00:00Z`, `03:00` → `02:00Z`, `2026-10-24` date-only → `2026-10-24T22:00Z`, `2026-10-25` date-only → `2026-10-25T23:00Z`. Proof: `web/src/lib/dates.test.tsx` "deadlineMoment".
- AC-2: at `REF` in Moscow, `deadlineState` gives `overdue` for (`2026-10-13`, null), (`2026-10-13`, `15:00`), (`2026-10-11`, null), (`2026-10-14`, `10:00`), (`2026-10-14`, `11:00`); `today` for (`2026-10-14`, `18:00`), (`2026-10-14`, null); `none` for (`2026-10-15`, `10:00`), (`2026-10-15`, null), (null, null); `completed` for (`2026-10-12`, null, completedAt 1) and (null, null, completedAt 1). Date-only `2026-10-14` is `today` at `2026-10-14T20:59Z` and `overdue` at `2026-10-14T21:00Z`. Proof: `dates.test.tsx` "deadlineState".
- AC-3: at `REF` in Moscow, `formatDeadline` gives «Сегодня» (`2026-10-14`), «Сегодня, 18:00», «Завтра, 10:00» (`2026-10-15`), «Завтра», «Вчера» (`2026-10-13`), «Вчера, 15:00», «16 окт.», «17 окт., 12:00», «28 сент.» (`2026-09-28`), «20 окт. 2025» (`2025-10-20`), «5 янв. 2027, 09:30» (`2027-01-05`). Proof: `dates.test.tsx` "formatDeadline".
- AC-4: with now `2026-10-01T09:00Z` in Moscow, the 15th of each month of 2026 formats as «15 янв.», «15 февр.», «15 мар.», «15 апр.», «15 мая», «15 июня», «15 июля», «15 авг.», «15 сент.», «15 окт.», «15 нояб.», «15 дек.». Proof: `dates.test.tsx` "formatDeadline month abbreviations".
- AC-5: the Owner time zone decides "today": `todayLocal(MSK, 2026-10-14T21:30Z)` is `2026-10-15`; `formatDeadline('2026-10-15', null, MSK, now)` is «Завтра» at `2026-10-14T20:30Z` and «Сегодня» at `2026-10-14T21:30Z`; at `2026-12-31T09:00Z`, `2027-01-01` is «Завтра» and `2027-01-02` is «2 янв. 2027». Proof: `dates.test.tsx` "uses the Owner time zone".
- AC-6: `isoWeek`: `2026-10-14`, `2026-10-12`, `2026-10-18` → `2026-W42`; `2026-10-19` → `2026-W43`; `2026-01-01` and `2025-12-29` → `2026-W01`; `2027-01-01` → `2026-W53`; `2027-01-04` → `2027-W01`; `2021-01-03` → `2020-W53`; `2024-12-30` → `2025-W01`. `weekRange`: `2026-W42` → `2026-10-12`…`2026-10-18`; `2026-W43` → `2026-10-19`…`2026-10-25`; `2026-W01` → `2025-12-29`…`2026-01-04`; `2026-W53` → `2026-12-28`…`2027-01-03`; `2027-W53`, `2026-W00`, `2026-W54`, `2026-42` and `''` throw `RangeError`; for every Monday `d` from `2025-12-29` to `2027-12-27`, `weekRange(isoWeek(d), MSK).from === d`. Proof: `dates.test.tsx` "ISO weeks".
- AC-7: with `vi.stubEnv('TZ', 'America/New_York')` in `beforeAll` (and `vi.unstubAllEnvs()` in `afterAll`), `new Date(2026, 0, 1).getTimezoneOffset()` is 300 (guard), and the Berlin gap and overlap cases of AC-1, `todayLocal(MSK, 2026-10-14T21:30Z)`, `formatDeadline('2026-10-13', '15:00', MSK, REF)` («Вчера, 15:00»), `isoWeek('2027-01-01')` and `weekRange('2026-W42', MSK)` give the same results as under UTC. Proof: `dates.test.tsx` "does not depend on the runtime time zone".
- AC-8: `parseDuration` returns 90 for `90`, `1:30`, `1ч 30м`, `1h30m`, `1,5ч`, `1.5h`, `1Ч 30М`, `1H30M`, `  90  `, `1ч` + tab + `30м`; 150 for `2 ч 30 мин`, `1ч 90м`, `2 h 30 m`; 45 for `45м`; 120 for `2ч`, `2h`; 30 for `30m`, `30 мин`; 0 for `0`, `0ч`; 1575 for `26:15`; 15 for `0,25ч`; 66 for `1.1h`; 69 for `1.15h`; 80 for `1,333ч`; 7 for `007`. Proof: `web/src/lib/duration.test.tsx` "parses the P-9 grammar".
- AC-9: `parseDuration` returns `null` for `''`, `'   '`, `abc`, `-30`, `+30`, `1:5`, `1:60`, `:30`, `1.5`, `1,5`, `,5ч`, `1.ч`, `1,5м`, `1.5ч 30м`, `30м 1ч`, `1ч30`, `1 h 30`, `ч`, `1ч1ч`, `1:30ч`, `30min`, `1d`, `2 часа`. Proof: `duration.test.tsx` "rejects other input".
- AC-10: `formatDuration`: 0 → «0 мин», 1 → «1 мин», 45 → «45 мин», 59 → «59 мин», 60 → «1 ч», 90 → «1 ч 30 мин», 120 → «2 ч», 150 → «2 ч 30 мин», 1440 → «24 ч», 1575 → «26 ч 15 мин», 59940 → «999 ч». Proof: `duration.test.tsx` "formats durations".
- AC-11: `parseDuration(formatDuration(m)) === m` for every integer m from 0 to 1500. Proof: `duration.test.tsx` "round trip".

## Verify

```
go tool task test:web:one FILE=src/lib/dates.test.tsx
go tool task test:web:one FILE=src/lib/duration.test.tsx
go tool task lint
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- `dates.ts` and `duration.ts` contain no Cyrillic and no Unicode escapes; the unit words come from `ru.ts` (A-14.9 check passes).
- The tests pass with the runtime zone UTC (Vitest config) and America/New_York (AC-7).

## Notes for the worker

- dayjs `timezone` plugin traps (read in the 1.11.23 source): `dayjs.tz(string, zone)` seeds its offset guess with the zone's offset at the current moment, so a DST-overlap result changes with the season; `.tz()` on an instance re-parses a `toLocaleString` string in the runtime zone, which is wrong near the runtime zone's own transitions. Hence the `Intl.DateTimeFormat#formatToParts` helper. The plugin is still registered (A-14.5).
- A-9 asks for the earlier moment in a DST overlap. Go's `time.Date` returns the later one for Berlin 2026-10-25 02:30 (checked: `01:30Z`, CET), so 009 has to handle the overlap explicitly; never copy Go's result here.
- The algorithm and every expected value of AC-1 to AC-11 were run on Node 24.20 with the pinned packages, under UTC and America/New_York.
- `vi.stubEnv('TZ', …)` changes the runtime zone at once in Node 24, on Windows too; `vi.unstubAllEnvs()` restores UTC. `process` is untyped in `src/` (no `@types/node`).
- Tool inputs of coding agents are JSON: a backslash-u escape typed into a tool call reaches the file as the letter itself, and the Cyrillic check then fails. That is one reason the unit words live in `ru.ts`.
- `new RegExp` from a plain template literal drops the backslashes of `\d` and `\s` (Biome: `noUselessEscapeInString`); `String.raw` keeps them.
- The dayjs `ru` locale writes a month after a day number as «янв.», «февр.», «мар.», «апр.», «мая», «июня», «июля», «авг.», «сент.», «окт.», «нояб.», «дек.»; never hard-code month names.
- P-7 says "plus the year" without a sample; this task uses «20 окт. 2025» and «20 окт. 2025, 14:30». Record it under Decisions.
- `Date.UTC` normalizes overflow (day 32, month 13), so `d + 1` covers month and year ends.
- `Intl.DateTimeFormat` throws `RangeError` for an unknown zone; callers pass the Owner time zone the server validated (009).
- Decimal hours round to the nearest minute (`1.15h` → 69, not 68.99…). The P-9 rule "0, negative or out of range" is enforced by the callers with their own maximum.
- Do not build chips, pickers or week labels here.

## Report

### What changed

| Path | Action | Content |
|---|---|---|
| `web/src/lib/dates.ts` | create | dayjs `utc`/`timezone`/`isoWeek`/`customParseFormat` + `dayjs/locale/ru` registration (A-14.5); types `LocalDate`, `LocalTime`, `IsoWeek`, `DeadlineState`, `DeadlineFields`; `addDays`, `todayLocal`, `deadlineMoment`, `deadlineState`, `formatDeadline`, `isoWeek`, `weekRange`. |
| `web/src/lib/dates.test.tsx` | create | 20 tests: AC-1 (`deadlineMoment`, Moscow/UTC/Berlin, the shared `BERLIN_DST` table of DST gap and overlap cases), AC-2 (`deadlineState`, incl. the date-only boundary 20:59Z/21:00Z), AC-3 + AC-4 (`formatDeadline` labels and the twelve `ru` month abbreviations), AC-5 (Owner time zone decides "today"), AC-6 (`isoWeek`, `weekRange`, the five `RangeError` inputs, 105 Mondays of 2025-12-29…2027-12-27), AC-7 (selected AC-1/AC-5/AC-6 assertions re-run under `TZ=America/New_York`, looping the same `BERLIN_DST` table). |
| `web/src/lib/duration.ts` | create | `parseDuration` (P-9 grammar, four patterns, units built from `ru.duration.*Units`) and `formatDuration` (A-14.6). |
| `web/src/lib/duration.test.tsx` | create | AC-8 (26 accepted inputs), AC-9 (23 rejected inputs), AC-10 (11 formatted values), AC-11 (round trip 0…1500). |
| `web/src/i18n/ru.ts` | modify | `dates.today`/`tomorrow`/`yesterday`, `duration.hours`/`minutes`/`hourUnits`/`minuteUnits`. |
| `web/src/i18n/i18n.test.tsx` | modify | the leaf-key guard of 003 also asserts the five new string leaves (`dates.today`/`tomorrow`/`yesterday`, `duration.hours`/`minutes`). |
| `docs/tasks/README.md` | modify | status cell of task 004 → `review`. |

Both helper modules are pure: the zone is an explicit argument, the only zone-aware call is one
per-zone cached `Intl.DateTimeFormat('en-US', { timeZone: tz, … }).formatToParts(instant)`, and all
calendar math goes through `dayjs.utc(...)`. A grep for non-ASCII bytes in `dates.ts` and
`duration.ts` finds none.

### Decisions

- **003 names kept.** `t`, `format`, `MessageKey` (`web/src/i18n/t.ts`) and `ru` (`web/src/i18n/ru.ts`)
  are the names the task file assumed, so no rename was needed. `t('duration.hours')` and
  `t('duration.minutes')` type-check. **`MessageKey` does not exclude the unit arrays on this
  branch:** as `MessagePaths` (`web/src/i18n/t.ts`) stands here, only a 3-element tuple matches
  `PluralForms`, so the 2-element `duration.hourUnits` array is not filtered out and
  `duration.hourUnits.0` is a valid `MessageKey`. Excluding non-string leaves other than the plural
  tuples is owned by task 003 (`web/src/i18n/t.ts` on `task/003-web-scaffold`, in that branch's
  review-fix commit); this branch does not verify it.
- **P-7 "plus the year".** The year is appended to the `D MMM` label with one space, so the task-file
  samples hold: «20 окт. 2025», «20 окт. 2025, 14:30». The rule fires when the year of the date
  differs from the year of `todayLocal(tz, now)`; «Завтра»/«Вчера» win over it (AC-5, 2027-01-01).
- **Private helper names.** `wallClock(instant, tz)` (contract: wall clock as UTC-based ms),
  `zoneOffset(instant, tz)` (minutes east of UTC, computed from the instant floored to the second)
  and `partsFormatter(tz)` (module-level `Map` cache of the `Intl.DateTimeFormat` per zone name).
- **`weekRange` Monday.** `weekRange` uses `dayjs.utc('<year>-01-04').startOf('isoWeek')`, which is
  the isoWeek plugin's "Monday on or before that date", plus `(n − 1)` weeks; the validation limit is
  `dayjs.utc('<year>-12-28').isoWeek()` exactly as the contract says.
- **Unit fragments.** `duration.ts` builds `HOUR_UNITS`/`MINUTE_UNITS` once at module top from
  `ru.duration.hourUnits.join('|')` and `ru.duration.minuteUnits.join('|')`; the declared order keeps
  «мин» ahead of «м». Patterns (3) and (4) are built with `String.raw` so that `\d` and `\s` survive.
- **Dictionary order.** `dates.*` and `duration.*` sit between `common` and `notFound` in `ru.ts`;
  month and weekday names stay in the dayjs `ru` locale.

### Deviations

- **Line budget.** Two commits. `4ebb13e` holds 597 hand-written web lines (160 + 286 + 48 + 92 +
  11) against AGENTS.md's "at most about 500 hand-written lines"; the first review-fix commit
  `6ced667` adds 39 more (5 + 24 + 6 + 4, including the 5 lines of `web/src/i18n/i18n.test.tsx`),
  and the second review-fix commit adds 4 (1 + 3). The task file has no `## Parts`, and the four new
  modules plus the dictionary keys are one indivisible unit of work.
- `web/src/i18n/i18n.test.tsx` is one file beyond the Files table (inside the 3-file allowance):
  the leaf-key guard of 003 lists string leaves explicitly, so the five keys added here had to be
  added to it.
- Every Acceptance criterion AC-1…AC-11 is asserted by the named describe block. The review-fix
  pass merged the two Berlin DST `it` blocks of the `deadlineMoment` describe into one loop over the
  shared `BERLIN_DST` table, so that file now has 20 tests instead of 21; the merged block pins the
  table with `expect(BERLIN_DST).toHaveLength(9)`, so deleting a row fails the test, and the
  assertions are the same nine Berlin cases.

### Verification

The four Verify commands of this task, re-run at tip `b503ae2` on a clean tree; the build stamp
carries that commit and no `-dirty`.

```
$ go tool task test:web:one FILE=src/lib/dates.test.tsx
task: [test:web:one] npx vitest run src/lib/dates.test.tsx

 RUN  v5.0.4 D:/repos/worktrees/microjira/pi-worktree-53e7dee6-c442-4340-99fa-3fa42b84d161-s0-0/web

 Test Files  1 passed (1)
      Tests  20 passed (20)
   Start at  03:36:19
   Duration  1.13s (environment 71%, setup 17%, transform 5%, import 3%, tests 3%)
```

```
$ go tool task test:web:one FILE=src/lib/duration.test.tsx
task: [test:web:one] npx vitest run src/lib/duration.test.tsx

 RUN  v5.0.4 D:/repos/worktrees/microjira/pi-worktree-53e7dee6-c442-4340-99fa-3fa42b84d161-s0-0/web

 Test Files  1 passed (1)
      Tests  4 passed (4)
   Start at  03:36:24
   Duration  733ms (environment 79%, setup 16%, transform 3%, tests 1%, import 1%, worker 1%)
```

```
$ go tool task lint
task: [lint] go tool -modfile=tools/golangci-lint.mod golangci-lint run
0 issues.
task: [lint:web] npm run lint

> microjira-web@0.0.0 lint
> biome ci .

Checked 36 files in 17ms. No fixes applied.
task: [lint:web] npm run typecheck

> microjira-web@0.0.0 typecheck
> tsc -b

task: [lint:web] npm run check:cyrillic

> microjira-web@0.0.0 check:cyrillic
> node scripts/check-cyrillic.mjs
```

```
$ go tool task verify
task: [lint] go tool -modfile=tools/golangci-lint.mod golangci-lint run
0 issues.
task: [lint:web] npm run lint

> microjira-web@0.0.0 lint
> biome ci .

Checked 36 files in 13ms. No fixes applied.
task: [lint:web] npm run typecheck

> microjira-web@0.0.0 typecheck
> tsc -b

task: [lint:web] npm run check:cyrillic

> microjira-web@0.0.0 check:cyrillic
> node scripts/check-cyrillic.mjs

task: [test] go test ./...
ok  	microjira/cmd/microjira	(cached)
ok  	microjira/internal/app	(cached)
ok  	microjira/internal/clock	(cached)
ok  	microjira/internal/config	(cached)
task: [test:web] npm run test

> microjira-web@0.0.0 test
> vitest run


 RUN  v5.0.4 D:/repos/worktrees/microjira/pi-worktree-53e7dee6-c442-4340-99fa-3fa42b84d161-s0-0/web


 Test Files  6 passed (6)
      Tests  38 passed (38)
   Start at  03:36:41
   Duration  2.59s (environment 53%, import 24%, setup 11%, tests 10%, transform 1%)

task: [build:web] npm run build

> microjira-web@0.0.0 build
> vite build

vite v8.3.4 building client environment for production...
transforming...
✓ 3032 modules transformed.
rendering chunks...
computing gzip size...
dist/index.html                                              0.47 kB │ gzip:   0.29 kB
dist/assets/inter-vietnamese-wght-normal-CBcvBZtf.woff2     10.25 kB
dist/assets/inter-greek-ext-wght-normal-DlzME5K_.woff2      11.23 kB
dist/assets/inter-cyrillic-wght-normal-DqGufNeO.woff2       18.74 kB
dist/assets/inter-greek-wght-normal-CkhJZR-_.woff2          18.99 kB
dist/assets/inter-cyrillic-ext-wght-normal-BOeWTOD4.woff2   25.96 kB
dist/assets/inter-latin-wght-normal-Dx4kXJAl.woff2          48.25 kB
dist/assets/inter-latin-ext-wght-normal-DO1Apj_S.woff2      85.06 kB
dist/assets/index-BjSeG9-6.css                             278.48 kB │ gzip:  40.20 kB
dist/assets/index-DxkBdacB.js                              640.86 kB │ gzip: 198.12 kB

(!) Some chunks are larger than 500 kB after minification. Consider:
- Using dynamic import() to code-split the application
- Use build.rolldownOptions.output.codeSplitting to improve chunking: https://rolldown.rs/reference/OutputOptions.codeSplitting
- Adjust chunk size limit for this warning via build.chunkSizeWarningLimit.
✓ built in 480ms
task: [build] go build -trimpath -ldflags "-X main.version=b503ae2" -o bin/microjira.exe ./cmd/microjira
```

`go tool task verify` exits 0. The chunk-size warning of `vite build` is pre-existing and comes from
the 003 shell, not from this task.

AC-7 is meaningful, not decorative: the same file asserts
`new Date(2026, 0, 1).getTimezoneOffset() === 300` inside the stubbed `TZ=America/New_York` block, so
the runtime zone really changed while the Berlin gap/overlap values stayed equal to the UTC run.

### Screenshots

None: no criterion of this task is visual (no component is in scope).

### Follow-ups

- 019 adds `isValidIsoWeek`, `shiftWeek`, `formatWeekLabel`, `formatWeekdayDate` here; `weekRange`
  already takes the unused `_tz` its call site passes.
- 009 owns the Owner time zone value and has to reproduce the A-9 overlap rule in Go (not by copying
  `time.Date`, per the Notes).
- The 003 i18n test lists leaf keys explicitly; the new keys are now also covered by that guard.
- `MessageKey` still admits `duration.hourUnits.0` on this branch; 003's review-fix commit on
  `task/003-web-scaffold` owns that exclusion (see Decisions).
