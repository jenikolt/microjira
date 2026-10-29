# 079 — Captured thumbnails in the mockup gallery

## Context

The mockup gallery (task 044, ADR 0008) shows every registered frame variant (64 frames, 84 variants on 2026-10-30) as a scaled live iframe of `frame.html`. Each iframe runs the whole product (React, Mantine, Tiptap, router, fixture API, Testing Library for the play steps) in its own document. `FrameCell` (`web/mockups/src/gallery/Gallery.tsx`) loads an iframe when it scrolls into view and never unloads it, so after a scroll to the end all 84 apps stay alive. The Owner reported on 2026-10-30 that the gallery loads slowly and that the browser takes several GB of RAM for this page alone.

`go tool task mockups:shots` (`web/mockups/scripts/shots.ts`) already brings a variant to its captured state in Chromium: viewport, color scheme, time zone and locale of the variant, the wait for `data-frame-ready`, the play steps with real input (a hover holds CSS `:hover`, which the in-page play of a gallery cell does not), the settle delays after the play steps, the full-page height, the `[mockups]` warnings and page errors. This logic is inline in the CLI, so the gallery cannot use it and renders each variant a second time, live.

The Owner chose on 2026-10-30 (architecture review, candidate 1):

- one Frame capture module, used by `mockups:shots` and by a thumbnail cache in the dev server;
- gallery cells are JPEG thumbnails; a live frame runs only in the viewer;
- no automatic staleness check: a thumbnail is captured when it is missing, when the viewer opens its variant, and on the button «Refresh thumbnails»;
- the capture time shows in the cell tooltip; no "stale" badge;
- a capture problem shows as a badge on the cell and in the dev server terminal;
- no paging of the gallery: the filter stays the way to narrow it;
- `mockups:shots` keeps its behavior and its PNGs;
- **thumbnails never go into git**;
- no new ADR: ADR 0008 ("scaled down, a click opens the live frame") still holds.

## Goal

`go tool task mockups` serves a gallery of `<img>` thumbnails captured by headless Chromium from the dev server itself. A gallery with all 84 variants open costs the browser tens of MB, not GB. A thumbnail shows the same state as the `mockups:shots` PNG of that variant (same capture code, same delays, real hover). A click still opens the live frame in the viewer.

## Dependencies

- 044 is `done`: the mockup app, the gallery and `mockups:shots`.
- No other task. It touches no product code under `web/src`, no API, no schema.

## In scope

- Part A — the Frame capture module:
  - move the per-variant capture of `shots.ts` (context options, page listeners, `goto` with `play=0`, the ready wait, the play steps, the settle delays, the full-page resize, the screenshot) into one module `web/mockups/scripts/capture.ts`;
  - `shots.ts` keeps its loop, its preview server and its output, and calls the module; its PNGs and its console output stay the same.
- Part B — the thumbnail cache and the gallery:
  - a Vite plugin `web/mockups/scripts/thumbnails.ts`, registered in `vite.mockups.config.ts` for the dev server only (`apply: 'serve'`); it captures thumbnails through the capture module against the dev server's own URL and keeps them in `web/mockups/__thumbs__/` (git-ignored);
  - the gallery cell shows the thumbnail; the toolbar gets «Refresh thumbnails» with progress;
  - the viewer asks for a new capture of its variant when it opens;
  - documents: brief §14 rule 2, README «Макеты», `.gitignore`.

## Out of scope

- `mockups:shots`: its output folder, its PNG format, its build step and its frame order do not change.
- The frame page (`frame.html`, `FrameApp.tsx`, `play.ts`), the registry and its types: no change. `play.ts` stays for the viewer.
- Automatic staleness detection (file watcher, fingerprint, module graph): declined by the Owner.
- Paging or sections of the gallery: declined by the Owner.
- A live-iframe mode in gallery cells.
- A per-frame settle delay: add one only if a frame shows an unsettled state; then ask the Owner first.
- Image libraries (`sharp` and others): Playwright writes JPEG itself. No new dependency.
- Product code under `web/src`, the API, the schema, `ru.ts`.

## Parts

| Part | Scope | Commit |
|---|---|---|
| A | Frame capture module; `shots.ts` uses it | `refactor(mockups): one Frame capture module for mockups:shots [task-079 part A]` |
| B | Thumbnail cache plugin, gallery cells, «Refresh thumbnails», viewer recapture, docs | `feat(mockups): captured thumbnails in the gallery [task-079 part B]` |

## Files

| Path | Part | Action | Purpose |
|---|---|---|---|
| `web/mockups/scripts/capture.ts` | A | create | the Frame capture module |
| `web/mockups/scripts/shots.ts` | A | modify | calls the capture module; loop, server and output unchanged |
| `web/mockups/scripts/capture.test.ts` | A | create (optional) | pure parts only (option mapping), if any; see Notes |
| `web/mockups/scripts/thumbnails.ts` | B | create | the Vite plugin: cache folder, index, queue, Chromium lifecycle, endpoints, HMR events |
| `web/mockups/scripts/thumbnails.test.ts` | B | create | the queue and index logic without Chromium |
| `web/vite.mockups.config.ts` | B | modify | registers the plugin for `serve` only |
| `web/vitest.config.ts` | B | modify | includes `mockups/scripts/**/*.test.ts` |
| `web/mockups/src/gallery/Gallery.tsx` | B | modify | `ThumbnailCell` replaces the live `FrameCell`; toolbar button and progress |
| `web/mockups/src/gallery/thumbs.ts` | B | create | the client of the plugin: index fetch, refresh request, HMR subscription |
| `web/mockups/src/gallery/Viewer.tsx` | B | modify | asks for a recapture of its variant on open |
| `.gitignore` | B | modify | `web/mockups/__thumbs__/` |
| `docs/design/brief.md` | B | modify | §14 rule 2, the start check |
| `README.md` | B | modify | «Макеты»: thumbnails, the button, the cache folder, the static build |

Generated (do not edit): none. No dependency is added: `@playwright/test` 1.64.0 and `vite` 8.3.4 are already pinned (A-2).

## Contracts

### Frame capture module (Part A)

- Input: an open Chromium `Browser`, the base URL of a server of the mockup app, a `FrameDef`, a `VariantKey`, and the image options: `png` or `jpeg` (with a quality), and whether a `fullPage` frame takes its full height.
- It opens its own browser context with the variant viewport, `deviceScaleFactor: 1`, the color scheme, the frame time zone (default `Europe/Moscow`) and the locale `ru-RU`, and always closes it.
- It opens `frameUrl(id, key, { play: false })`, waits for `html[data-frame-ready]` (30 s), runs `variantPlay` with real Playwright input, waits 600 ms after the steps, applies the full-page resize when asked, and takes the screenshot.
- Output: the image bytes and the list of problems (`[mockups]` console warnings, page errors) with the frame name `<ID> <D|M> <light|dark>` as prefix. A timeout or a failed step is a thrown error with the frame name in the message.
- The module does not write files and does not know the output folders. The caller writes.

### Thumbnail cache (Part B)

- Folder `web/mockups/__thumbs__/`: one `<ID> <D|M> <light|dark>.jpg` per captured variant (viewport only, `fullPage` not applied: the gallery shows the variant viewport), JPEG quality 80, and `index.json`: per frame name the capture time (ISO) and the problems of the last capture. The folder survives a dev server restart.
- `GET /__thumbs/index.json`: the index plus the queue state `{ pending, done, total }`.
- `GET /__thumbs/<file>.jpg`: the file, `Cache-Control: no-cache`; 404 when missing.
- `POST /__thumbs/refresh` with `{ names: string[], force: boolean }`: queues each name; `force: false` queues only names without a file. A name already queued or running is not queued twice. Unknown names: 400.
- Queue: 3 captures at a time in one Chromium, launched on the first job (`chromium.launch()`), closed after 60 s without jobs and when the dev server closes. A failed capture keeps the old file, records the problem in the index and continues the queue.
- After each capture the plugin sends the HMR custom event `mockups:thumb` `{ name, capturedAt, problems }`; on each queue change `mockups:thumbs-queue` `{ pending, done, total }`. Each problem is also printed to the dev server terminal.

### Gallery and viewer (Part B)

- On load the gallery reads the index and posts `refresh` with `force: false` for every registered variant without a file.
- A cell is an `<img loading="lazy" decoding="async">` at the variant viewport scaled by the zoom, `object-fit: cover`, `object-position: top`, its `src` with `?t=<capturedAt>`. Without a file: a placeholder with the frame name and «capturing…» while queued. With problems: a badge; its `title` lists them. The cell `title`: `<frame name> · captured HH:MM` (date too when not today). A click opens the viewer, as now.
- «Refresh thumbnails» posts `refresh` with `force: true` for the variants that the filter shows (all when the filter is empty), shows `done / total` while the queue runs, and is disabled while it runs.
- The viewer posts `refresh` with `force: true` for its variant when it opens.
- Static build (`mockups:build`, `vite preview`): the plugin is absent, `/__thumbs/index.json` answers 404; each cell shows its placeholder with the frame name, and the toolbar shows «Thumbnails need `go tool task mockups`» instead of the button. The viewer works as now.
- Gallery strings are English and inline, as now (the gallery is not product UI; `ru.ts` is not touched).

## Steps

1. Part A: move the capture into `capture.ts`; run `go tool task mockups:shots` on `main` and on the branch and compare the PNG lists and a sample of files (byte-identical is not required; the same picture is).
2. Commit Part A.
3. Part B: the plugin with its queue and index (tests first for the queue/index logic), then `thumbs.ts`, the gallery cell, the toolbar, the viewer, then the documents.
4. Run the Verify commands; open the gallery, measure memory (AC-B3), take the screenshots.
5. Commit Part B, append the Report, set the status to `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-A1 | `go tool task mockups:shots` writes the same file list as on `main` (84 PNGs on 2026-10-30) and the same pictures; no new problem lines. | `mockups:shots` on `main` and on the branch; Owner |
| AC-A2 | `shots.ts` holds no capture logic: context options, ready wait, play steps, delays and screenshot live only in `capture.ts`. | reviewer on a different model |
| AC-B1 | With an empty `__thumbs__/`, opening the gallery captures every registered variant; each cell then shows its JPEG; `index.json` lists every frame name. | the Contracts above; `index.json`; reviewer |
| AC-B2 | A thumbnail shows the same state as the `mockups:shots` PNG of the variant, cropped to the viewport: at least 20-board-work D light, a frame with a hover step and a frame with an open menu. Screenshots in `docs/tasks/079-screens/`. | `mockups:shots` PNGs; Owner |
| AC-B3 | With all 84 thumbnails loaded and the page scrolled to the end, the gallery tab uses less than 300 MB (Chrome Task Manager, memory footprint); the value on `main` for the same scroll is recorded in the Report. | measurement in the Report; Owner |
| AC-B4 | «Refresh thumbnails» with the filter `2` recaptures only the `2…` variants and shows `done / total`; opening a viewer recaptures its variant and the gallery cell updates its capture time without a reload. | the Contracts above; Owner |
| AC-B5 | A capture problem (e.g. a frame request without a recording) shows a badge on its cell and a line in the dev server terminal; the other variants still capture. | the Contracts above; reviewer |
| AC-B6 | `git status` after a capture run shows no file under `web/mockups/__thumbs__/`; `git check-ignore web/mockups/__thumbs__/x.jpg` succeeds. | git |
| AC-B7 | `go tool task mockups:build` builds, and its gallery shows placeholders and the hint, without errors in the console. | static build; reviewer |
| AC-B8 | `go tool task verify` is green; no dependency changes; no file under `web/src` changes. | `go tool task verify`; `git diff --stat` |

## Verify

```
go tool task verify
go tool task mockups:shots
go tool task mockups:build
go tool task mockups
```

## Definition of Done

The global Definition of Done in AGENTS.md: `go tool task verify` green, every criterion above proven and its oracle named in the Report, no dependency added, the screenshots and the memory figures of AC-B2 and AC-B3 named in the Report (git-ignored), the Report written and the status set to `review`. The Owner merges; the worker leaves merging, rebasing and pushing alone.

## Notes for the worker

- Measured facts on 2026-10-30: 64 frames, 84 variants, 33 with play steps, 7 `fullPage`; `__screens__` from `mockups:shots` is 34 MB of PNG.
- Delays already in place and to be kept exactly (the Owner asked that animations settle before a capture): `markReady` in `FrameApp.tsx` (idle 300 ms, `fonts.ready`, 400 ms); 600 ms after the play steps (brief §16 springs); 300 ms after the full-page resize.
- The plugin imports Playwright lazily (`await import('@playwright/test')` on the first job), so `vite build` and the preview never load it.
- The dev server URL: take it after `listening` from `server.resolvedUrls`. The first capture of a cold dev server compiles the modules; the 30 s ready timeout covers it.
- HTTP/1.1 allows about 6 connections per host. Do not hold a `GET /__thumbs/*.jpg` open until a capture ends: answer 404 at once and let the HMR event refresh the cell, or the viewer's own iframe waits behind the images.
- `capture.ts` needs a real Chromium, so its tests belong to `mockups:shots` runs, not to `verify`. Test the queue, the dedupe, the `force` rule and the index read/write of `thumbnails.ts` with a fake capture function.
- Do not open any `docs/design/*.pen` (R14).
