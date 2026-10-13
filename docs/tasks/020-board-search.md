# 020 — Board search and due filters

## Context

P-12 gives the **Board** a server-side search «Поиск» (shortcut `/`) and four client-side due filter chips, both kept in the URL (`?q=…&due=…`); P-5 turns drag & drop off while either is active. Earlier tasks provide everything around it: 013 keeps `tasks.search_text` = `markdown.SearchText(title, description)` (A-13) on every write and has the unexported `normalize` in `internal/markdown/markdown.go`; 010 provides the sqlc query `GetProject`; 003 provides the header portals `HeaderTitle` and `HeaderActions` (`web/src/components/AppShell/HeaderTitle.tsx`) and `AppHeader.tsx`; 012 provides `web/src/features/board/BoardPage.tsx` (`useGetBoard`, loading and error states), `BoardCanvas.tsx` (Columns, Column drag & drop with `useSortable({ disabled })`) and `Column.tsx` (props `column`, `columns`, `cards`, `dragDisabled`; header count = `taskCount`); 014 renders full Cards with drag & drop in the same `DndContext`, the header button «Новая задача» with the physical-key shortcut `N` (`useHotkey` in `web/src/lib/hotkeys.ts`) and `useIsDesktop()` (`web/src/lib/useIsDesktop.ts`), which turns drag & drop off below 48em; 004 provides `deadlineState`, `todayLocal` and `addDays` (`web/src/lib/dates.ts`); 006 left `searchTasks` as a 501 stub in `internal/httpapi/stubs.go`. This task adds `searchTasks`, the header search field, the filter toolbar, hidden Cards, «3 из 12» counts, the drag & drop hint and the «Ничего не найдено» state. Later: 030 adds the mobile search icon and filtered counts on the mobile Column tabs (reusing `filterBoard`); 021 builds the Archive search with `NormalizeQuery` and `EscapeLike` from here.

## Goal

The Owner narrows a Board by text (server search) and by one due filter chip (client filter), with both kept in the URL.

## Dependencies

- 014 is `done` (with it 013, 012, 011, 010, 009, 006, 004). Facts this task assumes:
  - 013: `search_text` is written by `createTask` and `updateTask`; `createTask` into a Final column makes the Task Completed (contract); `func normalize(s string) string` (lower-case, then «ё» → «е») in `internal/markdown/markdown.go`.
  - 010: harness `newTestAPI(t)` (`do`, `clock *clock.Fake`, `db *sql.DB`), sqlc `GetProject` (`sql.ErrNoRows` → 404); 006: `internal/httpapi/stubs.go` with the `SearchTasks` stub, `NotFound()` in `internal/httpapi/problem.go`, the request validator (D5 field codes), `web/src/api/errors.ts`.
  - 003: `HeaderActions({ children })` portal and `HeaderActionsSlot` (`web/src/components/AppShell/HeaderTitle.tsx`); `AppHeader.tsx` renders the right area; `mockMatchMedia` re-exported by `web/src/test/render.tsx`, which also exports `renderRoute` and `renderWithProviders` (D9).
  - 012/014: the files above; every Card and Column `useSortable` gets its `disabled` flag from `BoardCanvas` (Column prop `dragDisabled`; Card prop `dragDisabled` = `!useIsDesktop()`); 014's `useHotkey(code, onKey, { enabled?, allowInDialog? })` matches `event.code`, skips modifier keys, editable targets (`isEditableTarget`) and targets inside `[role="dialog"]`; 014 puts the «Новая задача» Button in `AppHeader.tsx`; 014's fixture `web/src/test/fixtures/board-home.json` (seed «Дом» Board, Cards 101–106).
  - 004: `deadlineState(card, tz, now)` → `'overdue' | 'today' | 'none' | 'completed'`, `todayLocal(tz, now)` → `YYYY-MM-DD`, `addDays(date, days)`; 009: `OwnerTimeZoneProvider` and `useOwnerTimeZone()` (`web/src/features/settings/ownerTimeZone.tsx`).
  - Orval (006): `useSearchTasks(projectId, { q }, options)` and `getSearchTasksQueryKey` in `web/src/api/gen/endpoints/board/board.ts`.
- Where an earlier task uses other internal names, use the names in the code and record them under Decisions (AGENTS.md, Ambiguity).

## In scope

- `searchTasks` with A-13 normalization and LIKE escaping; `internal/markdown` helpers `NormalizeQuery`, `EscapeLike`; the hand-written query `SearchTaskIDs` (A-6 fallback, see Database).
- Desktop header search field (brief 6.1) with shortcut `/`.
- Board toolbar (brief 7.1): four chips, one at a time, a click on the checked chip clears it; the drag & drop hint.
- URL state `?q=` and `?due=`; hidden Cards; Column counts «3 из 12»; «Ничего не найдено»; Card and Column header drag & drop off while a search or filter is active.

## Out of scope

- Mobile header search icon and full-width search field (brief 6.2), filtered counts on mobile Column tabs (brief 7.6) — 030.
- Archive search — 021. `Ctrl+Enter` and global `Esc` handling — 031.
- Any server-side due filter: P-12 runs filters on the client.
- Sidebar Project drag & drop: unchanged (see Notes on A-14.8).

## Files

| Path | Action | Purpose |
|---|---|---|
| `internal/markdown/query.go` | create | `NormalizeQuery`, `EscapeLike` |
| `internal/markdown/query_test.go` | create | table tests |
| `internal/db/store/store.go` | create | hand-written `SearchTaskIDs` (002 leaves this file to 020) |
| `internal/httpapi/search.go` | create | `(*Server).SearchTasks` |
| `internal/httpapi/search_test.go` | create | `TestSearchTasks` |
| `internal/httpapi/stubs.go` | modify | delete the `SearchTasks` stub |
| `web/src/features/board/boardFilter.ts` | create | pure filter logic |
| `web/src/features/board/boardFilter.test.tsx` | create | unit tests (Russian Titles, so `.test.tsx`) |
| `web/src/features/board/useBoardFilter.ts` | create | URL state + search query |
| `web/src/features/board/BoardFilterControls.tsx` | create | `BoardSearchInput`, `BoardToolbar` |
| `web/src/features/board/BoardPage.tsx` | modify | wire filter, toolbar, empty state |
| `web/src/features/board/BoardCanvas.tsx` | modify | visible Cards, counts, drag & drop off |
| `web/src/features/board/Column.tsx` | modify | «3 из 12» count |
| `web/src/i18n/ru.ts` | modify | strings below |
| `web/src/features/board/BoardSearch.test.tsx` | create | integration tests (MSW) |

Generated (do not edit): none. No contract change, no sqlc query (the search query is hand-written).

## Contracts

### API

`searchTasks` — `GET /api/v1/projects/{projectId}/search?q=<text>` (P-12, P-13, A-13). Response `api/openapi.yaml#/components/schemas/SearchResult`. 401 `unauthorized`, 500 `internal`.

- `q` is required, 1–200 characters; the 006 validator answers an absent or empty `q` with 400 `errors.q = required` and more than 200 characters with `too_long` (D5). The server does not trim `q` (the client sends it trimmed and never empty).
- Unknown `projectId` → `NotFound()` (404 `not_found`; `GetProject` first).
- Matching: `needle = markdown.NormalizeQuery(q)`, `pattern = markdown.EscapeLike(needle)`; `SearchTaskIDs` with `search_text LIKE '%' || pattern || '%' ESCAPE '\'`; only Tasks of this Project with `archived_at IS NULL`.
- 200: `{"taskIds": [...]}` in ascending id order; `{"taskIds":[]}` when nothing matches (build the slice with `make([]int64, 0, n)`; never `null`, A-7).

`internal/markdown/query.go`:

- `func NormalizeQuery(q string) string` — `return normalize(q)` (013, `internal/markdown/markdown.go`): `strings.ToLower`, then every `"ё"` (U+0451) → `"е"` (U+0435). The query side does only these two steps (D7: escapes and entities are dropped on the `SearchText` side only).
- `func EscapeLike(s string) string` — prefix every `\`, `%` and `_` with `\`, escaping `\` first.

### Database

No migration. sqlc v1.31.1 cannot parse `LIKE … ESCAPE` (checked: "no viable alternative at input '||'", "extraneous input 'ESCAPE'"), so per A-6 write the query by hand in `internal/db/store/store.go` (package `store`, next to the sqlc output; `sqlc generate` leaves the file alone):

```go
// hand-written: sqlc cannot parse LIKE ... ESCAPE (sqlc v1.31.1, SQLite engine)
const searchTaskIDs = `SELECT id FROM tasks
WHERE project_id = ? AND archived_at IS NULL
  AND search_text LIKE '%' || ? || '%' ESCAPE '\'
ORDER BY id`

type SearchTaskIDsParams struct {
	ProjectID int64
	Pattern   string
}
```

`func (q *Queries) SearchTaskIDs(ctx context.Context, arg SearchTaskIDsParams) ([]int64, error)` in the sqlc style: `q.db.QueryContext(ctx, searchTaskIDs, arg.ProjectID, arg.Pattern)`, `defer rows.Close()`, scan each id, then check `rows.Close()` and `rows.Err()`. Keep the SQL in a raw string literal so `'\'` stays one backslash (an SQLite string has no escapes).

### UI

Route `/projects/:projectId` with optional `?q=<text>` and `?due=overdue|today|week|none` (P-12). Frames (brief §13): `20-board-work` (search field in the header), `23-board-filter-overdue`, `24-board-search-empty`.

Strings (add to `ru.ts`; reuse an existing key with the same text and meaning):

| Key | String | Source |
|---|---|---|
| `board.filter.searchPlaceholder` | «Поиск» | P-12 |
| `board.filter.overdue` | «Просрочено» | P-12 |
| `board.filter.today` | «Сегодня» | P-12 |
| `board.filter.week` | «Неделя» | P-12 |
| `board.filter.none` | «Без срока» | P-12 |
| `board.filter.dndHint` | «Сбросьте фильтр, чтобы перетаскивать задачи» | P-5 |
| `board.filter.nothingFound` | «Ничего не найдено» | P-12 |
| `board.filter.countOf` | «{shown} из {total}» | P-3 («3 из 12») |
| `common.close` | «Закрыть» | brief §12.2 (015's key; reused as the clear-button label, decision) |

`boardFilter.ts` (pure; `Card` = the orval model):

- `type DueFilter = 'overdue' | 'today' | 'week' | 'none'`; `parseDue(value: string | null): DueFilter | null` (any other value → `null`).
- `matchesDue(card: Card, due: DueFilter, tz: string, now: number): boolean`:

| `due` | A Card matches when |
|---|---|
| `overdue` | `deadlineState(card, tz, now) === 'overdue'` |
| `today` | `deadlineState(card, tz, now) === 'today'` |
| `week` | `deadlineDate !== null`, state neither `'completed'` nor `'overdue'`, and `today ≤ deadlineDate ≤ weekEnd` (string compare), `today = todayLocal(tz, now)`, `weekEnd = addDays(today, 7)` (004): the Agenda «Сегодня» + «Скоро» window of P-8 (decision for "within the next 7 days") |
| `none` | `deadlineDate === null` (any Column, Completed included) |

- `filterBoard(cards: Card[], opts: { searchIds: Set<number> | null; due: DueFilter | null; tz: string; now: number }): BoardFilterResult` with `BoardFilterResult = { visibleIds: Set<number>; shownByColumn: Map<number, number>; totalByColumn: Map<number, number> }`. A Card is visible when (`searchIds === null` or it holds the Card id) and (`due === null` or `matchesDue`). `totalByColumn` counts all Cards of a Column, `shownByColumn` the visible ones.

`useBoardFilter(projectId: number)` returns `{ inputValue, setInputValue, clearSearch, q, due, setDue, filterActive, searchIds, searchError, refetchSearch }`:

- `q` = `?q=` cut to 200 characters; `due` = `parseDue(?due=)`; `filterActive` = `q !== '' || due !== null`.
- `inputValue` starts from `q` and is re-initialised from `?q=` when `projectId` changes. `useDebouncedValue(inputValue, 300)` (`@mantine/hooks`) writes the trimmed value to `q` (empty → delete the param). `clearSearch()` sets `inputValue` to `''` and deletes `q` at once. `setDue(value)` sets or deletes `due`. Every write: `setSearchParams((prev) => { …; return prev; }, { replace: true })`, keeping all other params (`task` included).
- `useSearchTasks(projectId, { q }, { query: { enabled: q !== '', placeholderData: keepPreviousData } })`; `searchIds` = `null` when `q === ''`, while no answer exists yet, or on error; else `new Set(data.taskIds)`.

`BoardFilterControls.tsx`:

- `BoardSearchInput` (props `value`, `onChange`, `onClear`; brief 6.1, header right area before «Новая задача», `visibleFrom="sm"`): Mantine `TextInput` w 240, `leftSection` Lucide `Search` 16 dimmed, placeholder and `aria-label` «Поиск», `maxLength={200}`; while it has text, `rightSection` = `CloseButton` (`aria-label` «Закрыть») → `onClear`, with `rightSectionPointerEvents="all"`. It registers `/` with 014's `useHotkey('Slash', focusSearch, { enabled: !searchParams.has('task') })` (`web/src/lib/hotkeys.ts`; physical key, so the Russian layout works; it already skips modifier keys, editable targets and `[role="dialog"]`, and calls `preventDefault()`); `focusSearch` focuses the field.
- `BoardToolbar` (props `due`, `onDueChange`, `filterActive`; brief 7.1): 44 px, padding 0 16, one row, `flex-wrap: nowrap`, `overflow-x: auto`. `Chip.Group` (single, `value={due}`, `onChange` → `onDueChange`) with four `Chip`s, size sm, `variant="outline"`, in this order «Просрочено», «Сегодня», «Неделя», «Без срока», values `overdue`, `today`, `week`, `none`; each `Chip` has `onClick` that calls `onDueChange(null)` when its value is the active one. When `filterActive` and `useIsDesktop()` (014) is true: 16 px after the chips, Lucide `Info` 14 + «Сбросьте фильтр, чтобы перетаскивать задачи», 12/18 dimmed.

Placement and states (`BoardPage`, `BoardCanvas`, `Column`):

- `BoardPage` renders `<HeaderActions><BoardSearchInput …/></HeaderActions>` (003). `AppHeader.tsx` already orders `HeaderActionsSlot` → «Новая задача» → `ThemeControl` (014, brief 6.1); do not change it.
- `BoardSearchInput` renders while the Board query is loading or has data, and not in the error state. `BoardToolbar` renders only while the Board has data (brief 7.5).
- `BoardPage` computes `filter = filterActive ? filterBoard(board.cards, { searchIds, due, tz, now: Date.now() }) : null` and passes it to `BoardCanvas` (new optional prop `filter: BoardFilterResult | null`).
- `BoardCanvas`: with a `filter`, each Column gets only its visible Cards and `filterCount = { shown, total }`; `dragDisabled` = `!useIsDesktop()` (014) OR `filter !== null` for every Column header and Card (A-14.8, P-5). Card ⋯ menus keep working.
- `Column`: new optional prop `filterCount?: { shown: number; total: number }`; when set, the header count reads `t('board.filter.countOf', { shown, total })` (brief 7.2), else the plain `taskCount`.
- No `q`, no `due`: the Board renders and drags exactly as before.
- `q` set, first answer pending: all Cards visible (no flash of an empty Board); later answers keep the previous result while the next one loads.
- `searchTasks` fails: one `notifications.show({ color: 'red', message })` per error with the 006 message; all Cards stay visible; the field keeps its text.
- Board data changes while `q !== ''` (`dataUpdatedAt` of the Board query changes after the first render): `refetchSearch()`, so renamed or new Tasks are matched.
- Filter active and no Card visible on the whole Board: instead of `BoardCanvas` a centered Mantine `EmptyState` (Lucide `SearchX` 24 dimmed, title «Ничего не найдено»); the toolbar stays (brief 7.5).

## Parts

| Part | Steps | Acceptance criteria | Hand-written files |
|---|---|---|---|
| A — backend | 1–7 | AC-1–AC-5 | 6 |
| B — due filter chips, counts, drag & drop off | 8–16 | AC-6–AC-9 | 9 |
| C — header search field | 17–22 | AC-10–AC-15 | 5 |

- After A: `searchTasks` works; `go tool task verify` is green.
- After B: the toolbar chips filter the Board through `?due=`, Columns show «1 из 4», drag & drop is off with the hint, «Ничего не найдено» shows when no Card matches; verify is green.
- After C: the header search field, `?q=`, the shortcut `/` and the search error handling work; verify is green; the Report is complete.

## Steps

1. Create `internal/markdown/query.go` with `NormalizeQuery` and `EscapeLike`.
2. Create `internal/markdown/query_test.go`: `TestNormalizeQuery` (`ЁЛКА` → `елка`, `Ёж` → `еж`, `ABC def` → `abc def`, `  Кран ` → `  кран `) and `TestEscapeLike` (raw-string cases: `50%` → `50\%`, `a_b` → `a\_b`, `c:\dir` → `c:\dir`, `\%` → `\\%`, `plain` → `plain`).
3. Create `internal/db/store/store.go` with `SearchTaskIDs` as in Database.
4. Delete the `SearchTasks` stub from `internal/httpapi/stubs.go`.
5. Create `internal/httpapi/search.go` with `func (s *Server) SearchTasks(ctx context.Context, req apigen.SearchTasksRequestObject) (apigen.SearchTasksResponseObject, error)` returning `apigen.SearchTasks200JSONResponse{TaskIds: ids}`.
6. Create `internal/httpapi/search_test.go` with `TestSearchTasks` and the subtests of AC-1–AC-5 (harness `newTestAPI`; Tasks through `createTask` and `updateTask`, so `search_text` is real; an Archived Task = `createTask` into «Готово», then `UPDATE tasks SET archived_at = completed_at WHERE id = ?`).
7. Run the Part A lines of Verify, then `go tool task verify`.
8. Add the `board.filter.*` strings except `board.filter.searchPlaceholder` to `web/src/i18n/ru.ts`.
9. Create `web/src/features/board/boardFilter.ts` and `web/src/features/board/boardFilter.test.tsx` (Cards from `web/src/test/fixtures/board-home.json`, 014).
10. Create `web/src/features/board/useBoardFilter.ts` with `due`, `setDue` and `filterActive = due !== null`; `searchIds` is `null` until Part C.
11. Create `web/src/features/board/BoardFilterControls.tsx` with `BoardToolbar`.
12. In `web/src/features/board/Column.tsx`, add the `filterCount` prop.
13. In `web/src/features/board/BoardCanvas.tsx`, add the `filter` prop, Card filtering, `filterCount` and the `dragDisabled` rule.
14. In `web/src/features/board/BoardPage.tsx`, call `useBoardFilter`, render `BoardToolbar` (only with Board data), compute `filter` and render the «Ничего не найдено» state.
15. Create `web/src/features/board/BoardSearch.test.tsx` with the tests of AC-7–AC-9: MSW handlers for `getBoard` (`web/src/test/fixtures/board-home.json`, 014), `listProjects` and `getSettings` (returns `timeZone: 'Europe/Moscow'`); `renderRoute(path, { routes })` (003, `web/src/test/render.tsx`) with 003's `AppLayout` as the parent route and `/projects/:projectId` → `<OwnerTimeZoneProvider><BoardPage /><LocationProbe /></OwnerTimeZoneProvider>` as its child, so `HeaderActions` has its slot; `LocationProbe` is a small component that prints `useLocation()`. Before rendering, call `mockMatchMedia((q) => q.includes('min-width: 48em'))` (003, re-exported by `render.tsx`) so `useIsDesktop()` is true and drag & drop and the hint are on (AC-9). `vi.setSystemTime(new Date('2026-10-14T08:00:00Z'))` (mocks only `Date`, timers stay real), `vi.useRealTimers()` in `afterEach`.
16. Run the Part B lines of Verify, then `go tool task verify`.
17. Add `board.filter.searchPlaceholder` to `web/src/i18n/ru.ts` (reuse `common.close`).
18. In `web/src/features/board/useBoardFilter.ts`, add `inputValue`, `setInputValue`, `clearSearch`, `q`, `searchIds`, `searchError`, `refetchSearch`, and extend `filterActive` with `q !== ''`.
19. In `web/src/features/board/BoardFilterControls.tsx`, add `BoardSearchInput` with the `/` shortcut.
20. In `web/src/features/board/BoardPage.tsx`, render `<HeaderActions><BoardSearchInput …/></HeaderActions>` (loading and data states), pass `searchIds` to `filterBoard`, show the search error notification and call `refetchSearch()` on Board changes.
21. Add the tests of AC-10–AC-14 to `web/src/features/board/BoardSearch.test.tsx` (MSW handler for `searchTasks`; wait for the 300 ms debounce with `findBy*` / `waitFor`).
22. Run the Part C lines of Verify, then `go tool task verify`; take the screenshots of AC-15; write the Report.

## Acceptance criteria

- AC-1: `searchTasks` matches Title and Description, ignoring case (`КРАН` finds Title «Починить кран на кухне»; `картридж` finds it by Description). Proof: `internal/httpapi/search_test.go` `TestSearchTasks/matches_title_and_description_ignoring_case`.
- AC-2: «ё» equals «е» both ways: Title «Ёлка» is found by `елка` and `ЁЛКА`, Title «елка» by `ёлка`. Proof: `TestSearchTasks/yo_equals_ie`, `internal/markdown/query_test.go` `TestNormalizeQuery`.
- AC-3: with Titles `a1b`, `a%b`, `a_b`, `c:\temp`, query `a%b` returns only `a%b`, `a_b` only `a_b`, `c:\t` only `c:\temp`. Proof: `TestSearchTasks/like_wildcards_are_literal`, `TestEscapeLike`.
- AC-4: Archived Tasks and Tasks of other Projects are never returned; no match gives `{"taskIds":[]}` (raw body). Proof: `TestSearchTasks/archived_and_other_projects_excluded`, `TestSearchTasks/no_match_returns_empty_array`.
- AC-5: unknown Project → 404 `not_found`; no `q` and an empty `q` → 400 `errors.q = required`; 201 characters → 400 `errors.q = too_long`. Proof: `TestSearchTasks/unknown_project_gives_404`, `TestSearchTasks/missing_or_empty_q_gives_required`, `TestSearchTasks/long_q_gives_too_long`.
- AC-6: `filterBoard` on the seed «Дом» Cards at the reference now: `overdue` → «Оплатить коммунальные услуги»; `today` → «Починить кран на кухне»; `week` → «Купить продукты на неделю», «Разобрать балкон», «Починить кран на кухне»; `none` → «Записаться к стоматологу»; with `overdue` the counts are Сделать 1/4, В работе 0/1, Готово 0/1; `parseDue('x')` → `null`. Proof: `web/src/features/board/boardFilter.test.tsx` "matches each due filter on the seed Board".
- AC-7: a click on «Просрочено» sets `?due=overdue`; a second click removes `due`; a click on «Сегодня» while «Просрочено» is checked leaves only «Сегодня» checked. Proof: `web/src/features/board/BoardSearch.test.tsx` "one chip at a time and a second click clears it".
- AC-8: with `?due=overdue` the Column headers read «1 из 4», «0 из 1», «0 из 1» (frame 23). Proof: `BoardSearch.test.tsx` "column headers show filtered counts".
- AC-9: on a desktop viewport, while `?due=overdue` is active the hint «Сбросьте фильтр, чтобы перетаскивать задачи» shows and every Card and Column header element carrying the dnd-kit `attributes` has `aria-disabled="true"`; with no filter the hint is absent and they have `aria-disabled="false"`. Proof: `BoardSearch.test.tsx` "filter disables drag and drop and shows the hint".
- AC-10: typing «кран» writes `?q=кран` after the debounce and only «Починить кран на кухне» stays visible; the clear button removes `q` and shows all Cards. Proof: `BoardSearch.test.tsx` "search hides non-matching Cards and writes q to the URL".
- AC-11: with `?q=пылесос` and the answer `{"taskIds":[]}`, the canvas shows «Ничего не найдено», no Column, and the chips stay. Proof: `BoardSearch.test.tsx` "nothing found state".
- AC-12: `/` focuses the search field from the page body, also with the Russian layout (`code: 'Slash'`, `key: '.'`), and does nothing while focus is in another input. Proof: `BoardSearch.test.tsx` "slash focuses search outside inputs".
- AC-13: opening `/projects/1?q=кран&due=today` shows the field with «кран», «Сегодня» checked and the filtered Board. Proof: `BoardSearch.test.tsx` "q and due from the URL are applied on load".
- AC-14: a 500 from `searchTasks` keeps all Cards visible and shows one notification. Proof: `BoardSearch.test.tsx` "search failure keeps all Cards visible".
- AC-15 (visual): the Report contains desktop light screenshots matching frames `23-board-filter-overdue` and `24-board-search-empty` (a «Дом» Board entered by hand as in brief 7.7; `seed` is task 028).

## Verify

After Part A:

```
go tool task test:go:one PKG=./internal/markdown RUN=TestNormalizeQuery
go tool task test:go:one PKG=./internal/markdown RUN=TestEscapeLike
go tool task test:go:one PKG=./internal/httpapi RUN=TestSearchTasks
go tool task verify
```

After Part B:

```
go tool task test:web:one FILE=src/features/board/boardFilter.test.tsx
go tool task test:web:one FILE=src/features/board/BoardSearch.test.tsx
go tool task verify
```

After Part C:

```
go tool task test:web:one FILE=src/features/board/BoardSearch.test.tsx
go tool task verify
```

## Definition of Done

Global DoD in AGENTS.md, plus:

- `searchTasks` no longer returns 501; `SearchTaskIDs` carries the `// hand-written:` comment of A-6.
- No Cyrillic in `web/src/**/*.{ts,tsx}` outside `web/src/i18n/**` and `*.test.tsx` (A-14.9).
- With no `q` and no `due`, the 012 and 014 Board tests pass unchanged.

## Notes for the worker

- Work the Parts in order (D1); each Part is one commit with its own green `go tool task verify`.
- Do not try other sqlc forms: `LIKE ? ESCAPE` fails to parse, `NOT LIKE ? ESCAPE` parses but sqlc binds the wrong parameters. golangci-lint runs `sqlclosecheck` and `rowserrcheck` on the hand-written method.
- Go: `strings.ToLower` folds «Ё» to «ё», so lower-case first, then replace «ё». SQLite `LIKE` is ASCII case-insensitive; both sides are normalized, so never rely on it for Cyrillic.
- Seed «Дом» Cards in 014's `web/src/test/fixtures/board-home.json` (Cards 101–106; zone Europe/Moscow, now `2026-10-14T08:00:00Z` = 1791964800000): «Оплатить коммунальные услуги» `2026-10-13`, no time, `deadlineAt` 1791925200000; «Купить продукты на неделю» `2026-10-15`, 1792098000000, checklist 2/5; «Записаться к стоматологу» no Deadline; «Разобрать балкон» `2026-10-19`, 1792443600000, Estimate 240 (all in «Сделать»); «Починить кран на кухне» `2026-10-14` `18:00`, 1791990000000 («В работе»); «Заменить лампочку в коридоре» `2026-10-12`, 1791838800000, `completedAt` 1791792000000 («Готово», Final).
- Mantine 9.7.2: `Chip.Group` in single mode never clears itself and a click on the checked chip fires no `onChange`; the per-`Chip` `onClick` is the only way to clear (brief §15). `TextInput` sections default to `pointer-events: none`, so the `CloseButton` needs `rightSectionPointerEvents="all"` (jsdom does not catch this). `useDebouncedValue` returns `[value, cancel, { cancel, flush }]`.
- dnd-kit 6.3.1 (checked in `useDraggable`): `disabled: true` returns `listeners: undefined` and `attributes['aria-disabled'] = true`; spread `attributes` as 012/014 do.
- TanStack Query 5.104.2: `keepPreviousData` is a function imported from `@tanstack/react-query`, passed as `placeholderData`. Orval's options spread after its own `enabled`, so your `enabled` wins.
- React Router 8.4.0: `setSearchParams(fn, { replace: true })` adds no history entry, so Back still closes the Task modal first (P-15).
- A-14.8 says drag & drop is "disabled … while a Board filter is active"; this task applies it to the Board (Cards and Column headers) and leaves the sidebar Project order alone. Record it under Decisions.
- Do not build the mobile search icon, mobile tab counts or the Archive search here (030, 021).
