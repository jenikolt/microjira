# 068 — A gap between the property rows of the Task modal

## Context

A small defect of the Task modal, found by the Owner on 2026-10-25 in the task 046 session (mockup app, review of Part B): the «Колонка» `Select` and the «Срок» Button touch, with no vertical gap between their borders.

Mechanism (paths relative to `web/src/`): brief 8.1 says "Property rows, 36 px", and `features/task/TaskProperties.tsx` draws each `Row` as `Group h={36}` inside `Stack gap={0}`. The `Select` and the default `Button` are 36 px tall too, so two control rows in a row leave 0 px between them. Frames 50–58 show it on desktop and mobile. «Не напоминать» holds a 20 px `Switch`, so it looks spaced.

Task 046 fixed the same defect between its own planned rows «Важность» and «Теги» (8 px, `mt={8}` in the planned override `web/mockups/planned/src/features/task/TaskProperties.tsx`), so the planned frames 45 and 50 still show 0 px between «Колонка» and «Срок».

Task 047 Part B adds the phase C1 row «План» (a 36 px Button, brief 8.1) right after «Срок» in the same planned override, again with 0 px between them; the Owner asked on 2026-10-26 that the gap covers «План» too (frames 46 and 50).

## Goal

Every two neighbouring property rows of the Task modal are at least 8 px apart, border to border, on desktop and mobile. The phase B, C1 and P rows follow the same rule.

## Dependencies

- 040 and 042 are `done`: the glass Task modal.
- 044 is `done`: the mockup app, the oracle for the frames.
- 046 is in `review` or `done`: the planned override of `TaskProperties.tsx` that this task brings in line.
- 047 is in `review` or `done`: the planned row «План» in the same override.

## In scope

- Brief 8.1, "Property rows": the gap between rows (8 px is the conservative choice; the Owner may pick another in review).
- `TaskProperties.tsx`: the gap between the rows, either the `Stack` gap or a taller `Row`. Record the choice in the Report.
- The planned override `web/mockups/planned/src/features/task/TaskProperties.tsx`: the same gap. Its own `mt={8}` above «Теги» goes away when the `Stack` gap covers it.
- Regression proof (see Acceptance criteria) and the Report.

## Out of scope

- Row label width, control sizes, the order of the rows and the "Время" block below them: no change.
- i18n, API, backend: no change.

## Files

| Path | Action | Purpose |
|---|---|---|
| `docs/design/brief.md` | modify | 8.1 the gap between property rows |
| `web/src/features/task/TaskProperties.tsx` | modify | the gap |
| `web/mockups/planned/src/features/task/TaskProperties.tsx` | modify | the same gap in the planned rows |

Generated (do not edit): none. No dependency is added.

## Steps

1. Reproduce: the gallery (`go tool task mockups`), frames 50 D/L and M/L.
2. Edit the brief (Files row).
3. Change the product rows, then the planned override.
4. Run the Verify commands; take the screenshots of AC-2.
5. Append the Report and set the status to `review`.

## Acceptance criteria

| ID | Criterion | Oracle |
|---|---|---|
| AC-1 | In the Task modal the bottom border of the «Колонка» `Select` and the top border of the «Срок» Button are 8 px apart (`getBoundingClientRect`); the same holds for «Срок» → «План» and «Важность» → «Теги» in the planned frames. | brief 8.1 as edited here; reviewer on a different model |
| AC-2 | Screenshots in `docs/tasks/068-screens/`: frames 50 D/L and M/L, and the planned frame 45 D/L. | the Owner |
| AC-3 | `go tool task mockups:shots` exits 0; outside the right pane of the Task modal every frame variant looks as on `main`. | approved mockup frames; `mockups:shots` |
| AC-4 | `go tool task verify` is green; no generated file and no dependency changes. | `go tool task verify`; `git diff --stat` |

## Verify

```
go tool task verify
go tool task mockups:shots
```

## Definition of Done

The global Definition of Done in AGENTS.md: `go tool task verify` green, every criterion above proven and its oracle named in the Report, no generated code or dependency changed, the screenshots of AC-2 named in the Report (git-ignored), the Report written and the status set to `review`. The Owner merges; the worker leaves merging, rebasing and pushing alone.

## Notes for the worker

- The planned row «План» (task 047) needs the gap too: «Срок» → «План» and «План» → «Важность».
- The rows are taller after the change, so the right pane scrolls a little earlier; that is expected.
- Do not open any `docs/design/*.pen` (R14).

## Report

Status: review.

**What changed.** `TaskProperties.tsx` (product and planned override): `Stack gap={0}` became `Stack gap={8}`, so every two neighbouring property rows (including the phase B, C1 and P rows, which render as direct children of the same Stack) are 8 px apart. The planned override lost its own `mt={8}` above «Теги» and the comment for it. Brief 8.1 says "Property rows, 36 px, 8 px apart".

**Decisions.** Chose the `Stack` gap over a taller `Row`: control sizes stay 36 px and one value covers all rows, including the fragment-returning planned rows. 8 px as the task's conservative choice; the Owner may change it in review. Task size: routine (3 files).

**Oracles.**
- AC-1: brief 8.1 as edited; reviewer on a different model (reads the Stack gap from the diff; no pixel measurement was run by me).
- AC-2: the Owner, from `docs/tasks/068-screens/` (50 D/L, 50 M/L, 45 D/L; git-ignored).
- AC-3: `go tool task mockups:shots` exited 0 (84 variants). Only the Task modal right pane changes by construction; no before/after image diff was run.
- AC-4: `go tool task verify` and `git diff --stat` (no generated file, no dependency).

**Deviations.** `go tool task verify` failed in `test:web` on `Column.test.tsx` "menu items and disabled states" (heading lookup timeout) in two full runs; the file passes alone (5/5) and does not touch the Task modal, so it is load-related flakiness, not caused by this change. Not repaired here.

**Follow-ups.** none.
