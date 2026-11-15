# RFP: AI-assisted Tagging for microjira

**A request for architecture proposals.** This document is the complete briefing. It is
self-contained: it carries the product rules, the domain graphs, the current algorithm and
the code fragments an architect needs. Give this file to several AI agents. Each one
returns an architecture proposal. The Owner then compares the proposals.

| Field | Value |
|---|---|
| Repository | `microjira`, commit `f7bce4a`, branch `docs/agent-access` |
| Document date | 2026-11-12 |
| Version | **v2**, 2026-11-12. v1 was issued the same day; v2 records the Owner's answers to section 12 |
| Prepared by | Team Lead (AI), on the Owner's request |
| Audience | AI architects. Not the Owner, not the task autopilot. |
| Status | Proposal requested. No design approved. No code written. |
| Named candidate model | TypeSafe AI **Jev** (System One model). See section 8. |

The repository docs are the sources of truth: `docs/spec/product.md` (rules `P-n`),
`docs/spec/architecture.md` (rules `A-n`), `docs/spec/data-model.md` (schema),
`api/openapi.yaml` (API contract), `docs/adr/` (decisions). This RFP quotes them. When this
file and a spec disagree, the spec wins, and the proposal must say so.

---

## Contents

| Section | What it gives you |
|---|---|
| 0 | how to answer, the rules, the deliverable |
| 1 | the ask in one page: Stage A, Stage B, Stage C |
| 2 | the current application: stack, layer graph, data graph, built vs planned |
| 3 | the domain graphs: Tag, date, suitability, vocabulary |
| 4 | the current planning algorithm and why Tags matter |
| 5 | Tag schema, queries, contract, handlers and web surfaces |
| 6 | the integration seam: contract-first, HTTP chain, background work, outbound HTTP, secrets |
| 7 | requirements: Stage A, Stage B, UX states, data-model decisions, triggers, NFRs, acceptance |
| 8 | TypeSafe Jev facts, the verified/unverified split, alternatives, comparison criteria |
| 9 | hard constraints and the must-not list |
| 10 | the answer template and the mandatory variant matrix |
| 11 | how the Owner will compare the proposals |
| 12 | the Owner's decisions (2026-11-12) and what they force |
| A–D | the seed evaluation set and metrics, the file index, the verification commands, what stays open |

---

## 0. How to use this document

### 0.1 Your role

You are an AI architect. The Owner will hand your answer to several other AI architects.
The Owner compares the answers and then chooses one architecture. You do not write code.
You do not edit this repository. You return one document.

### 0.2 The deliverable

Return an architecture proposal with the sections of section 10. The proposal must be
concrete enough to become a task list:

- name the packages, tables, columns, endpoints, settings keys and UI states;
- show the request and response of every new operation;
- show the prompt or question schema for each model call;
- state the confidence thresholds and the fallback rules;
- state what the Owner sees for each state (loading, empty, low confidence, error, offline);
- give a rollout in phases, each with a proof of correctness;
- give a risk register, and say what you could not verify.

### 0.3 Rules for your answer

1. **Cite.** Cite a rule (`P-n`, `A-n`), an ADR or a code path for every design claim.
2. **Do not invent facts about this repository.** Read the fragments here. If a fact is
   missing, write "not verified" and name the check you would run.
3. **Do not invent facts about the external model.** Section 8 gives verified facts and a
   list of unknowns. Anything else about pricing, limits, data retention or latency is
   "not verified".
4. **State assumptions.** One line each. Assumptions are cheaper than wrong facts.
5. **No code listings.** Pseudocode, JSON examples and diagrams are welcome. Production
   code is written later by the task executor.
6. **Respect the hard constraints of section 9.** A proposal that breaks one is rejected.
7. **Compare, do not just choose.** Return at least two viable variants, then recommend
   one. Section 10.2 gives the matrix.
8. **The Owner's decisions in section 12 are fixed input.** Do not re-open them. If a
   decision creates a risk you cannot mitigate, say so and stop designing around it.

### 0.4 What the Owner will judge

- Does the proposal fit the existing architecture, or does it fight it?
- Is the Owner in control? The product rule is "the Instance proposes, the Owner decides".
- Is the failure mode safe? No cloud call may block planning, saving or startup.
- Is the data flow private? The Instance is self-hosted and LAN-first.
- Is the cost and latency understandable? Cost per task and per day, in numbers.
- Is it testable without a network and without the real model?

---

## 1. The ask, in one page

### 1.1 The problem

microjira Tags are global marks on Tasks. They already drive planning: a Task with a
binding Tag fits only dates that carry that Tag, an incompatible Tag removes a date, and a
Tag's default Importance changes the order of the Day plan (section 4). Today the Owner
types Tags by hand. Many Tasks get no Tag. A Task without Tags fits every date, so the
Plan draft cannot tell "this is a garden task, and Saturday is the garden day" from "this
is a work task, and Saturday is not".

The Owner wants three things:

- **Stage A — snap to existing Tags.** A fast cloud decision/classification model reads a
  Task and picks the existing Tags that fit. The set is closed: it is the Owner's current
  Tag list. No new Tag can come from Stage A.
- **Stage B — propose new Tags.** An ordinary LLM runs only when Stage A says "no existing
  Tag fits well". It proposes new Tag names (1–40 characters, unique ignoring case),
  with a reason. The Owner accepts or drops each one.
- **Stage C — better plans.** The resulting Tags make the Day plan and the Plan draft
  more accurate, because suitability, capacity and importance already use Tags.

### 1.2 The shape of the answer

```
 Task (title + description + current Tags)
        │
        ▼
 ┌──────────────────────────────────────────────────────────────────┐
 │ Stage A: closed-set classification (cloud decision model, e.g.    │
 │ TypeSafe Jev). Input = Task text + the Tag catalog.               │
 │ Output = per-Tag fit + confidence (and "nothing fits").           │
 └──────────────────────────────────────────────────────────────────┘
        │  high confidence          │  low confidence, or "nothing fits"
        ▼                           ▼
 Owner accepts Tags          ┌───────────────────────────────────────┐
 (existing behavior:         │ Stage B: LLM proposes new Tag names.   │
  PATCH /tasks/{id})         │ Output = name + one-line reason.      │
                             └───────────────────────────────────────┘
                                        │ Owner accepts
                                        ▼
                             createTag -> PATCH /tasks/{id}
                                        │
                                        ▼
                       Tags feed Suit / EffectiveImportance / DraftReason
                       (already built; see section 4)
```

### 1.3 What is already there, and what is missing

| Piece | State | Where |
|---|---|---|
| Tags, Tag CRUD, Task Tags (≤ 10), Importance | **built** | `internal/httpapi/tags.go`, `tasks.go` |
| Tags change the plan (Suit, Importance, DraftReason) | **built** | `internal/planning/` |
| Day plan, Plan draft, Day rules, Cycle | **built** | `internal/planstore/`, `/plan` |
| Web UI for Tags (Card row, modal row, filter, Settings) | **built** | `web/src/features/` |
| Any AI/LLM code | **absent** | no `internal/ai`, no SDK, no HTTP client except Telegram |
| Storage for a model key | **absent** | env vars only (`NAME` / `NAME_FILE`). Owner decision Q1 puts the key in Settings and the database instead |
| Storage for a tag proposal | **absent** | no table, no field, no endpoint |
| MCP / Agent access (phase M) | **designed, not built** | `docs/spec/mcp.md`, tasks 080–082 `todo` |
| E2E seam for an external model | **absent** | Telegram is the only outbound call |

Read section 6 before you design the seam. The repository is contract-first, and the seam
has a fixed price (section 6.6).

---

## 2. Current state of the application

### 2.1 Product in five lines

microjira is a self-hosted personal task tracker for exactly one Owner (ADR 0001). It
sits between a todo list and Jira. An Owner keeps Projects; a Project is a kanban Board
with Owner-defined Columns; a Task sits in one Column and carries a Title, a Markdown
Description, image Attachments, a Deadline, an Estimate, Time entries, Tags, an
Importance and a Plan date. One Go binary serves the SPA and the API, and stores data in
SQLite in a data directory. A Telegram Bot sends Reminders and a daily Digest. Deployment
is a home server or NAS over the LAN (ADR 0005).

### 2.2 Runtime and stack

| Area | Fact |
|---|---|
| Server | Go 1.27 (`go 1.27.0`, toolchain `go1.27.2`), `net/http` ServeMux, one binary, `CGO_ENABLED=0` |
| Database | SQLite via `modernc.org/sqlite` (pure Go), WAL, sqlc + goose migrations, one `*sql.DB` |
| API | `api/openapi.yaml` (OpenAPI 3.0.3) is the source of truth; oapi-codegen makes the strict server, orval makes the TS client |
| Web | React 19, Mantine 9, TanStack Query 5, React Router 8, Tiptap 3, Vite 8, Vitest 5, Playwright 1.64 |
| UI text | only in `web/src/i18n/ru.ts`; the server returns machine codes, never UI text (A-7) |
| Deploy | Docker (distroless, no shell) or the binary under systemd; plain HTTP behind an optional proxy |
| Background work | per-service loops started by `internal/app`: reminders every 30 s, auto-archive every 30 s, daily backup, session cleanup |
| Outbound network | Telegram long polling only. Client: 70 s timeout, `Proxy: http.ProxyFromEnvironment`, no client retries |
| Tests | Go tests on a real SQLite in `t.TempDir()` through the real router; web tests with MSW; no network in tests |
| Gate | `go tool task verify` = `gen:check` + `lint` + `test` + `build` |

### 2.3 Layer graph

```
┌─────────────────────────────────────────────────────────────────────────────┐
│ Browser: React SPA (Mantine). CSP connect-src 'self' → the browser cannot   │
│ call any cloud API. Every call goes to /api/v1 on the same origin.          │
└──────────────────────────────┬──────────────────────────────────────────────┘
                               │ HTTP + cookie session (mj_session_*), CSRF
┌──────────────────────────────▼──────────────────────────────────────────────┐
│ one Go process                                                              │
│                                                                             │
│  net/http mux                                                               │
│   ├── /healthz                                                              │
│   ├── /api/v1/* → validator → strict server (generated) → internal/httpapi  │
│   │                ├── internal/auth (session)                              │
│   │                ├── internal/security (CSRF, headers, trusted proxies)    │
│   │                └── handlers → internal/planstore / db store             │
│   ├── /mcp        (phase M, NOT built: Agent token + 19 MCP tools)          │
│   └── /           embedded SPA (index.html fallback)                        │
│                                                                             │
│  background loops (started and joined by internal/app)                      │
│   ├── reminders.Engine      every 30 s: Reminders, Digest, morning draft    │
│   ├── autoarchive           every 30 s, first tick of a local date          │
│   ├── backup                daily 03:00 local                               │
│   └── auth session cleanup  daily                                           │
│                                                                             │
│  data: SQLite (WAL) + attachments/ + backups/ + tmp/ under one os.Root      │
└──────────────────────────────┬──────────────────────────────────────────────┘
                               │
                ┌──────────────┴───────────────┐
                ▼                              ▼
        SQLite file                    Telegram Bot API (outbound HTTPS)
```

### 2.4 Data graph

`*` = many. Only the entities that matter for tagging are drawn.

```
┌──────────┐ 1   * ┌─────────┐ 1   * ┌────────────────────────────────────────────┐
│ projects │───────│ columns │───────│ tasks                                      │
└──────────┘       └─────────┘       │  id, project_id, column_id, position       │
                        │            │  title, description, search_text            │
                   is_pool,is_final  │  deadline_date/time/at, estimate_minutes    │
                        │            │  plan_date (NULL = not planned)             │
                        │            │  importance (NULL = inherit from Tags)      │
                        │            │  completed_at, archived_at, version         │
                        │            └───┬───────────────┬───────────────┬────────┘
                        │                │ *             │ *             │ 1
                        │        ┌───────▼──────┐  ┌─────▼──────┐  ┌────▼────────────┐
                        │        │ task_tags    │  │ time_      │  │ plan_draft_items│
                        │        │ (task,tag)   │  │ entries    │  │ (draft_date,    │
                        │        └───────┬──────┘  └────────────┘  │  task, placed)  │
                        │                │ *                      └─────────────────┘
                        │        ┌───────▼──────────────────────────────────────────┐
                        │        │ tags                                            │
                        │        │  id, name, name_key (UNIQUE, case-folded)        │
                        │        │  default_importance (NULL | low | normal | high) │
                        │        └───┬──────────────────┬──────────────────┬────────┘
                        │            │ *                │ *                │ 1
                        │   ┌────────▼────────┐ ┌───────▼──────┐ ┌────────▼─────────┐
                        │   │tag_incompatible │ │ day_rules    │ │ settings.cycle_* │
                        │   │(tag → tag)      │ │ tag_id,      │ │ period_tag_id,   │
                        │   │directed         │ │ weekdays,    │ │ pre_tag_id,      │
                        │   └─────────────────┘ │ start/end,   │ │ pre_days         │
                        │                       │ capacity     │ └──────────────────┘
                        │                       └──────────────┘
                        │
                   plan_conflicts (task_id → plan_date)     settings (one row id=1)
```

### 2.5 Built vs planned

| Phase | Topic | State |
|---|---|---|
| v1 | Boards, Tasks, Time entries, Agenda, Archive, Telegram, backups, Docker | built |
| A | auto-archive | built |
| R | Postpone from the web | built |
| B | **Tags and Importance** | built |
| C1 | **Day plan**, Pool columns, Day rules, Day capacity, Slack | built |
| T | Telegram quick capture, `/today`, Reminder buttons | built |
| P | Recurrence | built |
| C2 | **Plan draft** (suggestions with reasons) | built |
| E | Statistics, Final column kind | built |
| D | **Cycle** and Conflicts (Cycle gives Tags to dates too) | built |
| M | Agent access: MCP `/mcp`, Agent tokens, Settings «Агенты» | designed, **not built** (tasks 080–082) |
| — | **AI Tag suggestions (this RFP)** | **not designed, not planned** |

### 2.6 The Tag domain today (facts)

From `docs/spec/product.md` P-23 and the schema:

- Tags are **global**: one set for all Projects. A Tag has **no color**.
- A Tag has: `name` (1–40 characters, trimmed, unique ignoring case), `defaultImportance`
  (none, low, normal or high), and `incompatibleTagIds` (a directed list).
- A Task has **at most 10 Tags**. The Task's Tag set is written only by
  `PATCH /api/v1/tasks/{id}` with `tagIds`; it **replaces** the set.
- **Effective Importance** = the Task's own value when set, else the highest default
  Importance of its Tags, else `normal`. It is derived, never stored.
- A Tag used by a Day rule (or by the Cycle mapping) is **binding**: a Task with that Tag
  fits only dates that carry at least one of its binding Tags.
- **Incompatible** is directed: a date Tag X does not suit a Task that has a Tag in X's
  incompatible list.
- The **vocabulary** is on purpose small and human: the seed has 8 Tags for 15 Tasks, and
  2 of the 8 are used by no Task at all.

**The design consequence.** Stage A is *closed-set classification over a short, global,
Owner-curated label set*. That is the easiest useful shape of the problem: the label set
is small (the seed has 8; a real Owner may have 20–60), the labels have names only, and
the cost of a wrong label is visible and reversible (the Owner can remove a Tag).

### 2.7 There is no AI code today (facts)

- No package, file or string mentions an LLM, a model, a provider or a key, except the
  planned MCP phase. `internal/` has no `ai` or `llm` package.
- `go.mod` has no model SDK. The only outbound HTTP client is Telegram's.
- `settings` has no AI field. The contract's `Settings` schema has no secret and no AI
  field. Owner decisions Q1, Q6, Q8 and Q10 add them.
- The Tag schema has no `description`: a model sees a Tag **name only**.
- `task_tags` has no confidence, no source and no order: there is nowhere to store
  "suggested, not accepted".
- The web app has no AI strings, no loading state for a suggestion and no mockup frame
  for it. `web/mockups/planned/` does not exist at this commit.

## 3. Domain graphs

### 3.1 Tag ↔ Task ↔ Date, the graph the feature must respect

```
                         ┌─────────────────────────────┐
     Task text ─────────►│  STAGE A  closed set         │
     (title + desc)      │  labels = the Tag catalog    │
                         └──────────┬──────────────────┘
                                    │  tagId, probability, confidence
                                    ▼
     ┌──────────────────────────────────────────────────────────────┐
     │ Task                                                          │
     │   own_importance ──────────────┐                              │
     │   tag_ids ──────────────┐      │                              │
     └─────────────────────────┼──────┼──────────────────────────────┘
                               │ *    │
                               ▼      ▼
     ┌──────────────────────────────────────────────┐
     │ Tag                                          │
     │   name (1–40, unique ci)                     │
     │   default_importance ──► effective importance│
     │   incompatible_tag_ids ──┐                   │
     └──────────────────────────┼───────────────────┘
                    is binding? │
              ┌─────────────────┴──────────────┐
              ▼                                ▼
     ┌──────────────────┐            ┌──────────────────────┐
     │ Day rule         │            │ Cycle mapping        │
     │ one Tag + days   │            │ period / pre-period  │
     │ and/or a range   │            │ Tags (PRIVATE data)  │
     │ + own capacity   │            └──────────┬───────────┘
     └────────┬─────────┘                       │
              │                                 │
              └──────────► date Tags ◄──────────┘
                              │
                              ▼
                    Suit(task, date) ──► filters the Plan draft
                    DraftReason      ──► explains the choice
                    Slack / capacity ──► orders and fills the day
```

### 3.2 Task state graph, and where Tags enter

```
        createTask
            │
            ▼
      ┌──────────┐   updateTask(tagIds, importance)   ┌──────────────┐
      │  Active  │◄───────────────────────────────────┤ Tag editing  │
      │ in a     │                                    └──────────────┘
      │ Column   │
      └────┬─────┘
           │ move to a Final column (or Bot «Готово»)
           ▼
      ┌──────────┐  auto-archive / «В архив»   ┌──────────┐
      │ Completed│────────────────────────────►│ Archived │
      └──────────┘  (Tags are kept)            └──────────┘
           ▲                                          │ restore
           └──────────────────────────────────────────┘

  Plan date is independent of this graph: it survives moves, completion and archive
  (archived Tasks are in no Day plan). Tags survive every edge. Deleting a Tag removes
  it from every Task, from incompatible lists, deletes its Day rules and clears the
  Cycle mapping (P-23).
```

### 3.3 Suitability graph (the rule Stage A must not break)

```
 binding(Tag)  ⇔  some Day rule uses Tag  OR  the active Cycle mapping uses Tag
 Task.Tag      ⇔  one of the Task's Tags

 date D suits Task T  ⇔  ( the Task has no binding Tags
                         OR  D carries at least one of the Task's binding Tags )
                     AND ( no date Tag X on D has a Tag of T in X.incompatible )

 Examples from the seed:
   T = «Разобрать балкон»  Tags: выходной            (binding)
   D+1 = workday           Tags: работа, дача        (no выходной)
   → Suit = FALSE, Missing = [выходной]  → the Plan draft leaves T out.

   T = «Сходить в спортзал» Tags: спорт              (not binding: no Day rule)
   D+2 = Saturday           Tags: выходной, дача
   → Suit = TRUE, unless a Tag of D is incompatible with a Tag of T.
```

### 3.4 Where a better Tag set changes the outcome

```
                    ┌─────────────────────────────────────────────┐
 Task + Tags ──────►│ 1. Suit: keep or drop from the Plan draft    │  Tags decide
                    ├─────────────────────────────────────────────┤
                    │ 2. EffectiveImportance: rank the day list    │  Tags decide
                    ├─────────────────────────────────────────────┤
                    │ 3. DraftReason: explain the pick            │  Tags decide
                    ├─────────────────────────────────────────────┤
                    │ 4. Slack: days left before the Deadline      │  no Tag input
                    │ 5. Capacity fill: work fits the day          │  no Tag input
                    │ 6. Order keys 1, 2, 5 (not-done, behind,     │  no Tag input
                    │    Slack, created)                           │
                    └─────────────────────────────────────────────┘

 A Task with no Tags passes step 1 for every date, so it appears on any day. That is the
 accuracy gap the Owner wants to close: an untagged garden Task does not prefer Saturday.
```

### 3.5 Vocabulary (use these words in your proposal)

From `CONTEXT.md`. Never use the *Avoid* word.

| Term | Meaning | Avoid |
|---|---|---|
| Tag | an Owner-named mark on Tasks and, through Day rules, on dates | label, category |
| Importance | the Owner's rating: low, normal, high; set or inherited | priority |
| Effective Importance | Task value, else highest Tag default, else normal | computed priority |
| Plan date | the local date on which the Owner intends to work on a Task | start date, due date |
| Day plan | Tasks from all Projects whose Plan date is one date | schedule, calendar |
| Day rule | a rule that gives one Tag to dates | day mark |
| Day capacity | time for Tasks on one date | workload |
| Slack | dates left before the Deadline after the remaining work is spread | buffer |
| Plan draft | the Tasks the Instance proposes for one date; the Owner accepts | suggestion |
| Conflict | a Task whose Plan date no longer suits its Tags | clash |
| Owner | the single person who uses an Instance | user, account |

New terms this RFP needs. Propose your own if you prefer, but define each one:

| Working term | Meaning |
|---|---|
| Tag suggestion | one Tag considered for one Task, with a confidence and a source (A or B) |
| Suggested set | the ≤ 10 Tag suggestions shown for one Task, accepted or not |
| Accept | the Owner's action that writes one or more Tag suggestions to the Task |
| Nothing-fits signal | the Stage A answer that sends the Task to Stage B |
| Tag description | a short Owner- or model-written text that explains when a Tag applies (does not exist today) |

---

## 4. How Tags influence planning today (the algorithm)

This section is the reason the feature has value. Read it before you design the output
format of Stage A. A suggestion that cannot change one of these rules is not useful.

Pure code: `internal/planning/` (no database, no clock, no I/O). Orchestration:
`internal/planstore/`. Rules `P-23`, `P-24`, `P-25`; decision ADR 0006.

### 4.1 Effective Importance

```go
// internal/planning/importance.go:47-64
func EffectiveImportance(own Importance, taskTags []int64, tags Tags) Importance {
	if own != "" {
		return own // 1. the Task's own value
	}
	var best Importance
	for _, id := range taskTags { // 2. the highest default among its Tags
		if value := tags[id].Default; rank(value) > rank(best) {
			best = value
		}
	}
	if best == "" {
		return ImportanceNormal // 3. else normal
	}
	return best
}
```

Consequence: adding a Tag with `defaultImportance = high` **raises** the order of the Task
in the Day plan and in the Plan draft. A Tag suggestion therefore has a planning side
effect, not only a labeling one.

### 4.2 Date Tags and Day capacity

```go
// internal/planning/calendar.go:49-53, 58, 74, 102
type Calendar struct {
	Rules           []Rule
	DefaultCapacity int        // settings.day_capacity_minutes (default 240)
	Cycle           *CycleDays // nil while «Учитывать цикл» is off
}
func (c Calendar) TagsOn(date string) []int64      // Day rules ∪ Cycle Tags (recorded and predicted)
func (c Calendar) PredictedOn(date string) []int64 // only predicted Cycle Tags
func (c Calendar) CapacityOn(date string) int      // smallest own value of the rules, else default
```

A date's Tags come from two sources: Day rules (Owner-defined, e.g. «работа» Mon–Fri,
«выходной» Sat/Sun with 2 h capacity, «дача» for a date range) and the Cycle (private,
ADR 0007). Stage A and Stage B may see a date's **Day-rule** Tags; they must never see
Cycle data.

### 4.3 Suitability (`Suit`) — the one hard filter

```go
// internal/planning/suit.go:36-71 (trimmed)
func Suit(taskTags, dateTags []int64, binding map[int64]bool, tags Tags) Fit {
	fit := Fit{Missing: []int64{}, Incompatible: []int64{}}
	carried := false
	for _, id := range taskTags {
		if !binding[id] { continue }
		fit.Missing = append(fit.Missing, id)
		if slices.Contains(dateTags, id) { carried = true }
	}
	if carried { fit.Missing = fit.Missing[:0] }
	for _, dateTag := range dateTags {
		for _, id := range taskTags {
			if slices.Contains(tags[dateTag].Incompatible, id) {
				fit.Incompatible = append(fit.Incompatible, dateTag)
				break
			}
		}
	}
	return fit // Missing and Incompatible in Tag name order
}
```

`Suit` is the validator of any Tag proposal. A model can return a Tag set that makes the
Task unsuitable for every date; the server must check it and either reject the set or
show the warning «Не подходит по тегам: <tag>» (P-24).

### 4.4 Slack

```go
// internal/planning/slack.go:17
func Slack(today, deadlineDate string, overdue bool, remaining int, cal Calendar) int
```

Slack = the number of dates with capacity > 0 from today to the Deadline date that remain
after the remaining work (Estimate − Spent time) is spread over the capacities. Below 0 =
the Task cannot meet its Deadline. A Task without a Deadline has no Slack. Slack is
derived on every read, never stored (ADR 0006).

### 4.5 The Plan draft: order, fill, one reason chip

```go
// internal/planning/draft.go:83-93 — the order (P-25)
func compareCandidates(a, b Candidate, today string) int {
	return cmp.Or(
		compareFirst(notDone(a, today), notDone(b, today)),       // 1. Plan date < today
		compareFirst(behind(a), behind(b)),                       // 2. Slack ≤ 0
		compareBehindSlack(a, b),
		cmp.Compare(rank(b.Effective), rank(a.Effective)),        // 3. Importance high first
		compareSlack(a.Slack, b.Slack),                           // 4. Slack lowest first
		cmp.Compare(a.CreatedAt, b.CreatedAt), cmp.Compare(a.ID, b.ID))
}

// internal/planning/draft.go:34-40 — the one reason chip per Task
const (ReasonNotDone = "not_done"; ReasonSlack = "slack";
       ReasonHighImportance = "high_importance"; ReasonDayTag = "day_tag"; ReasonNone = "none")
```

Fill: Tasks already planned for the date use their part of capacity first; then each
candidate is placed while its work fits the capacity left; a Task larger than the whole
Day capacity is listed with `placed = false` and never accepted. The reason chip is the
first that applies: `not_done` → `slack` (≤ 0) → `high_importance` → `day_tag`
(a binding Tag the date carries) → Slack → none.

### 4.6 The seed, as a worked example (the current oracle)

From `docs/spec/seed.md`. The seed is the dataset that tests and mockups rely on: it is
stable and it has expected derived values.

| Tag | default Importance | binding? | Tasks / Day rules |
|---|---|---|---|
| работа | — | yes | 6 / 1 (Mon–Fri) |
| выходной | — | yes | 1 / 1 (Sat, Sun; capacity 2 h) |
| дача | — | yes | 1 / 1 (date range D+2…D+4) |
| дом | — | no | 5 / 0 |
| здоровье | high | no | 1 / 0 |
| тяжёлое | — | no | 3 / 0 |
| спорт | — | no | 0 / 0 |
| нет сил | — | no (incompatible: спорт, тяжёлое) | 0 / 0 |

Expected values (the oracle, `docs/spec/seed.md`):

- Date tags: D+0, D+1, D+5, D+6, D+7 = работа; D+2 = дача + работа; D+3, D+4 = выходной +
  дача with capacity 2 h.
- Draft for D+1: «Разобрать балкон» (выходной) is excluded because its binding Tag is not
  on D+1; 5 candidates, 4 h.
- Two Tags have no Task at all: «спорт» and «нет сил». A closed-set classifier must be
  able to return "none of these" instead of forcing an unused Tag.

### 4.7 The gap this RFP must close

1. **No Tag at all** — the Task fits every date. Nothing in the current algorithm prefers
   Saturday for garden work.
2. **Only names** — the semantic content of a Tag lives in the Owner's head. A model gets
   «дача» with no description. Owner decision Q2 adds an optional description.
3. **Owner typing cost** — 10 Tags max per Task, and typing is manual.
4. **No feedback** — the Instance never learns which Tags the Owner accepts, because
   accepting a Tag is a plain `PATCH` with no source mark (P-1 keeps no history).

---

## 5. Tag data, API and UI (the places a proposal must touch)

Paths and line numbers are from commit f7bce4a. Do not propose a second way to write Tags:
`updateTask` is the only one.

### 5.1 Schema: Tags, incompatibilities, Task Tags, Importance

```sql
-- internal/db/migrations/00010_tags.sql:2-27
CREATE TABLE tags (
  id                 INTEGER PRIMARY KEY AUTOINCREMENT,
  name               TEXT    NOT NULL,
  name_key           TEXT    NOT NULL UNIQUE,           -- case-folded name
  default_importance TEXT    CHECK (default_importance IS NULL OR default_importance IN ('low', 'normal', 'high')),
  created_at         INTEGER NOT NULL,
  updated_at         INTEGER NOT NULL
);

CREATE TABLE tag_incompatibilities (
  tag_id              INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE, -- the Tag of a date
  incompatible_tag_id INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE, -- a Task with this Tag does not suit such a date
  PRIMARY KEY (tag_id, incompatible_tag_id),
  CHECK (incompatible_tag_id <> tag_id)
);

CREATE TABLE task_tags (
  task_id INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
  tag_id  INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
  PRIMARY KEY (task_id, tag_id)
);

-- The Task's own Importance (P-23); NULL = «По тегам», inherited from its Tags.
ALTER TABLE tasks ADD COLUMN importance TEXT CHECK (importance IS NULL OR importance IN ('low', 'normal', 'high'));
```

Facts a proposal must use:

- `tags` has no description, no color, no owner and no counters. A model sees the name only.
- `task_tags` has no confidence, no source and no order. There is no place for a suggestion.
- Incompatibilities are directed: the pair (tag_id, incompatible_tag_id) means "the date Tag
  tag_id does not suit a Task with the Tag incompatible_tag_id".
- Migrations are goose files, forward-only, embedded. The newest is 00016_cycle.sql. A new
  table or column needs 00017_* and DDL copied from docs/spec/data-model.md.

### 5.2 Queries: the closed set and the Task's Tags

```sql
-- internal/db/queries/tags.sql:1-7 — the catalog with usage counters (a prior for Stage A)
-- name: ListTags :many
SELECT tg.id, tg.name, tg.name_key, tg.default_importance, tg.created_at, tg.updated_at,
       CAST((SELECT COUNT(*) FROM task_tags WHERE tag_id = tg.id) AS INTEGER) AS task_count,
       CAST((SELECT COUNT(*) FROM day_rules WHERE tag_id = tg.id) AS INTEGER) AS day_rule_count,
       CAST(EXISTS (SELECT 1 FROM settings AS s WHERE s.id = 1
                    AND (s.cycle_period_tag_id = tg.id OR s.cycle_pre_tag_id = tg.id)) AS INTEGER) AS used_by_cycle
FROM tags AS tg
ORDER BY tg.name_key, tg.id;
```

```sql
-- internal/db/queries/tasks.sql:34-44 — read and write Task Tags (the write replaces the set)
-- name: ListTaskTagIDs :many
SELECT tt.tag_id, tg.default_importance
FROM task_tags AS tt JOIN tags AS tg ON tg.id = tt.tag_id
WHERE tt.task_id = ? ORDER BY tg.name_key, tg.id;
-- name: DeleteTaskTags :exec
DELETE FROM task_tags WHERE task_id = ?;
-- name: InsertTaskTag :exec
INSERT INTO task_tags (task_id, tag_id) VALUES (?, ?);
```

```sql
-- internal/db/queries/board.sql:9-15 — one query per list, never one per Task (the style rule)
-- name: ListProjectTaskTags :many
SELECT tt.task_id, tt.tag_id, tg.default_importance
FROM task_tags AS tt JOIN tasks AS t ON t.id = tt.task_id JOIN tags AS tg ON tg.id = tt.tag_id
WHERE t.project_id = ? AND t.archived_at IS NULL
ORDER BY tt.task_id, tg.name_key, tg.id;

-- internal/db/queries/statistics.sql:13-14 — the cheapest training/evaluation pairs
-- name: ListAllTaskTags :many
SELECT task_id, tag_id FROM task_tags;
```

Writing Tags is one Go function: `writeTaskTags` deletes every row of the Task and inserts
the new set. The limit is 10, enforced in Go and in the contract (internal/httpapi/tasks.go:30-31,
364-377; the field is maxItems: 10 with the field codes too_long and duplicate).

### 5.3 Contract: the schemas a new operation must fit

```yaml
# api/openapi.yaml:3536-3564 (trimmed) — Tag
Tag:
  type: object
  required: [id, name, defaultImportance, incompatibleTagIds, taskCount,
             createdAt, updatedAt, dayRuleCount, usedByCycle]
  properties:
    id: {type: integer, format: int64}
    name: {type: string, description: 1 to 40 characters, unique among Tags ignoring case.}
    defaultImportance: {$ref: '#/components/schemas/Importance', nullable: true}
    incompatibleTagIds: {type: array, items: {type: integer, format: int64}}
    taskCount: {description: Number of Tasks that have the Tag, Archived Tasks included.}
    dayRuleCount: {description: Number of Day rules that give the Tag. Always sent.}
    usedByCycle: {description: The Cycle mapping uses the Tag. Always sent.}

Importance: {type: string, enum: [low, normal, high]}
```

```yaml
# api/openapi.yaml:3001-3033 (trimmed) — the Task fields that matter here
tagIds:
  type: array
  description: Ids of the Task's Tags (at most 10), in name order. Always sent.
  x-go-type-skip-optional-pointer: true
  x-omitempty: false
importance:
  allOf: [{$ref: '#/components/schemas/Importance'}]
  nullable: true
  description: The Task's own Importance; null = inherited from its Tags. Always sent.
effectiveImportance:
  allOf: [{$ref: '#/components/schemas/Importance'}]
  description: The Task value when set, else the highest default Importance of its Tags, else normal.
planDate: {type: string, pattern: '^\d{4}-\d{2}-\d{2}$', nullable: true}
```

```yaml
# api/openapi.yaml:3115-3134 (trimmed) — the only write path for Tags
TaskPatch:
  properties:
    tagIds:
      type: array
      maxItems: 10
      description: Replaces the Tag set; an unknown Tag gives 404.
    importance:
      type: string
      enum: [low, normal, high]
      nullable: true
      x-go-type: nullable.Nullable[string]
```

Facts: the contract has no field for a Tag suggestion, a confidence, a Tag description or
an AI switch. «Settings» has no secret and no AI field (api/openapi.yaml:2400-2417). The error
enum has exactly one "external service" code, telegram_error (502). A new code means a new
string in web/src/i18n/ru.ts (contract rule 5; A-7).

### 5.4 Handler, error format, and what a new operation inherits

```go
// internal/httpapi/problem.go:16-25 — the one error shape of the API
type Error struct {
	Status int; Code apigen.ErrorCode
	Fields map[string]apigen.FieldCode // validation_failed
	CurrentVersion *int64              // version_conflict
	RetryAfterSeconds int32            // too_many_attempts
}
// → application/problem+json {type:"about:blank", title, status, code, errors?, currentVersion?}
```

A new operation inherits: strict request validation against the embedded spec, the session
cookie on every /api/v1 path, CSRF origin checks, RFC 9457 errors with a stable machine code,
«Cache-Control: no-store», and the access log. The server never sends UI text; the client maps
the code to a Russian message (web/src/api/errors.ts).

### 5.5 Web: the four existing Tag surfaces

```tsx
// web/src/features/task/TaskProperties.tsx:354-402 (trimmed) — the row «Теги»
export function TagRows({ task, archived, autosave }: TagRowsProps) {
  const tags = useListTags();
  const all = tags.data ?? [];
  async function changeTags(names: string[]): Promise<void> {
    const ids: number[] = [];
    for (const name of names) {
      const known = all.find((tag) => tag.name.toLowerCase() === name.trim().toLowerCase());
      if (known !== undefined) { ids.push(known.id); continue; }
      ids.push((await createTag({ name: name.trim() })).id); // a new name creates a Tag
    }
    save({ tagIds: ids }); // autosave PATCH /tasks/{id}
  }
  return <TagsInput maxTags={MAX_TAGS} value={attached} data={...} onChange={...} />;
}
```

The other three surfaces:

- web/src/features/board/Card.tsx:44-73, 227 — up to 3 Tag chips, then «+N», neutral color.
- web/src/features/board/BoardFilterControls.tsx:123-137 — one-Tag filter, «?tag=<id>».
- web/src/features/settings/TagsSection.tsx:50-98 — Settings «Теги»: list, edit dialog, delete.

All Tag data arrives through generated orval hooks (useListTags, createTag, updateTag,
deleteTag) that call web/src/api/fetcher.ts (credentials: same-origin, ApiError on non-2xx).
There is no AI string in ru.ts and no AI frame in web/mockups: a proposal must name the
strings and the UI states (loading, empty, no-fit, low confidence, error, offline) that a
design task will draw.

### 5.6 The UI precedent to copy: the Plan draft

The Plan draft is the closest existing "the Instance proposes, the Owner accepts" flow: a
button («Предложить план») → a server-built draft → rows with one reason chip → «Принять» /
«Убрать» / «Принять всё» → cache invalidation. A failed call shows a notification and the
page still works.

```tsx
// web/src/features/plan/PlanDraftRow.tsx:180-226 (trimmed) — one reason chip per row (day_tag at 214)
case 'high_importance': return { text: t('card.highImportance'), missed: false };
case 'day_tag': return { text: t('plan.reasonDayTag', { tag: tagNames.get(item.reasonTagId) ?? '' }), missed: false };
```

A proposal may reuse this shape for Tags (suggestion rows with «Принять» / «Убрать»), or may
write Tags only after one «Принять всё» click. State which one, and why.

---

## 6. The integration seam: how a capability is added in this repository

### 6.1 Contract-first pipeline

```
        api/openapi.yaml  (single source of truth, ADR 0004)
                 │
     ┌───────────┴────────────┐
     ▼                        ▼
 oapi-codegen              orval
     │                        │
 internal/apigen/           web/src/api/gen/
 (strict server +           (models + TanStack Query hooks)
  validator + spec)
     │                        │
 internal/httpapi/*.go      web/src/features/*
```

The generated trees are committed. «go tool task gen:check» fails when a generated file is
stale, and the strict server does not compile until every operation has a handler. There is
no "just add a route": one operation costs YAML + regeneration of three directories + a
handler + tests (section 6.6).

### 6.2 The HTTP chain, and the three places a model call can live

```
request → access log → security headers → client IP → CSRF → mux
  /api/v1/* → media type check → session cookie → body limit → generated handler
  /mcp      → Agent bearer (phase M, NOT built) → MCP tools → in-process REST calls
```

| Option | Shape | Cost | Risk |
|---|---|---|---|
| 1. REST operation | api/openapi.yaml + gen + a handler in internal/httpapi | contract + regeneration; session, CSRF and validation come free | a slow model call holds the HTTP request; the server write timeout is 120 s |
| 2. Background work | a service like reminders or autoarchive, a marker in settings, the result read by an operation | a marker or a table + a read operation; no HTTP wait | eventual consistency; the UI must poll or refetch |
| 3. MCP tool | /mcp + an Agent token | phase M must be built first (tasks 080–082 are todo) | wrong audience: MCP serves external Agents, not the Owner's own UI |

MCP does not exist today: no internal/mcp, no agent_tokens table, no /mcp route, no
too_many_agent_tokens code. Do not build the feature on it. It is, however, the best worked
example of how an external caller reaches the domain: each MCP tool calls REST operations
in-process through the real handler chain, so validation and error codes stay identical
(docs/spec/mcp.md). A proposal that lets a model write SQL directly breaks that rule.

### 6.3 The background-work precedent, for an async model call

«internal/planstore/morning.go:20-26» — «EnsureMorningDraft» runs from the reminders tick
once per local date at the digest time, checks a marker in settings, builds the draft in one
transaction and is idempotent. Errors are logged, never fatal. Loops are started and joined
by internal/app/app.go:81-143; the app waits for every loop before it closes the database.
There is no queue and no outbox: a proposal that needs retries must build them. The only
retry logic in the project is the reminders sender: 5 attempts, backoff 2/4/8/16 s, and it
honours Telegram's retry_after.

### 6.4 The outbound HTTP precedent (Telegram), and what it teaches

```go
// internal/telegram/api.go:34-51
const (
	botCallTimeout = 60 * time.Second
	botHTTPTimeout = 70 * time.Second // one call may last longer than the call timeout
)
client := &http.Client{
	Timeout:   botHTTPTimeout,
	Transport: &http.Transport{Proxy: http.ProxyFromEnvironment},
}
```

- One explicit timeout per call; the proxy comes from the environment (HTTPS_PROXY, NO_PROXY).
- An interface at the boundary («telegram.API») lets tests replace the client with a fake
  («telegramtest.FakeAPI»). A model client needs the same seam: show the interface and the
  fake in the test plan.
- The contract has exactly one "external service failed" code: telegram_error (502). A model
  failure needs the same decision: reuse a code or add one, and add its ru.ts string.
- Nothing secret is logged. Telegram URLs contain the token, so URLs are never logged.

### 6.5 Configuration and secrets

```go
// internal/config/config.go — env only, NAME or NAME_FILE, exactly one of them
// MICROJIRA_DATA_DIR, _LISTEN_ADDR, _PASSWORD(_FILE), _TELEGRAM_TOKEN(_FILE),
// _TELEGRAM_API_URL, _TRUSTED_PROXIES, _LOG_LEVEL, _LOG_FORMAT
func secret(getenv func(string) string, name string, required bool) (string, error)
```

Rules as they stand (A-5, P-18): the environment holds infrastructure and secrets only;
everything else is in settings; the password and the bot token are env only and never shown.

**Owner decision (Q1): the model key lives in the database and is entered in Settings.**
That is a deliberate departure from P-18 and needs an ADR. The closest existing precedent is
the Agent token (phase M): the database stores only its SHA-256 and the value is shown once.
A model key cannot be hashed, because the app must send it, so the design must add:

- a write-only field: `PATCH /settings` accepts the key, `GET /settings` answers only
  "configured / not configured" (at most the last four characters);
- a test action («Проверить ключ») so the Owner sees a clear answer before enabling;
- a clear action that removes the key and turns the feature off;
- encryption at rest, or a documented risk, because every database backup contains the key
  (P-21 backups are unencrypted, 7 daily copies);
- a log and error test: the key string never appears in either.

The Stage B provider (Q4) may be a subscription credential rather than a metered key (Q8):
say which one it is and what the budget field means in each case.

### 6.6 Cost of one new operation, measured at this commit

| Step | Work | Size at f7bce4a |
|---|---|---|
| 1 | YAML block: path, request and response schemas, errors, rules | api/openapi.yaml is about 4 500 lines |
| 2 | «go tool task gen» | regenerates internal/apigen/apigen.gen.go (about 9 600 lines) and web/src/api/gen (124 files) |
| 3 | Handler on the strict server | the package does not compile without it |
| 4 | gen:check | a stale generated file fails the gate |
| 5 | A new ErrorCode | a new ru.ts string, or tsc fails |
| 6 | Cyrillic in the spec | forbidden; the spec reaches generated web code |

### 6.7 What a model call may and may not touch

| Object | Read by Stage A/B | Written | Note |
|---|---|---|---|
| tasks.title, tasks.description, tasks.search_text | yes (the model input) | no | the Owner's private text |
| tags (id, name, defaultImportance, incompatibleTagIds) | yes (the closed set) | via createTag after an accept | no description exists |
| task_tags | yes (the current set) | only updateTask | at most 10; no confidence column |
| day_rules, settings.day_capacity_minutes | yes (date Tags, capacity) | no | Owner-set |
| settings.cycle_*, cycle_periods, predictedTagIds | NO | no | ADR 0007: no Cycle data leaves the Instance |
| plan_draft_items, plan_conflicts | only as outcomes | no | built from the same rules |
| time_entries | optional prior (a heavy Task takes longer) | no | not needed for v1 |

### 6.8 Where Tag suggestions can appear (and what that implies)

| Surface | Today | Proposal must say |
|---|---|---|
| Task modal, row «Теги» | a TagsInput with suggestions and Enter-creates | does the suggestion appear above the input, as chips, or as a separate block? What is the accept gesture? |
| New Task dialog | Title only, then create | run Stage A on create? that adds latency to a fast path |
| Card | up to 3 chips | show a suggestion mark before accept? (P-23 has no color for Tags) |
| Board filter | one Tag filter | link "Tasks with this Tag" from a suggestion? |
| Settings «Теги» | list, edit, delete | a Tag description field (Q2); an AI section: enable, provider, model, key (write-only, with a test), threshold, budget (Q1, Q8, Q10) |
| Plan page | «Предложить план» | a second button «Предложить теги» for today's plan? |
| Telegram Digest | text only, never shows Tags (A-11) | Tags stay out of Telegram; do not propose Tag lines there |

---

## 7. Target capability: requirements

### 7.1 Goals

| ID | Goal |
|---|---|
| G1 | The Owner gets Tag suggestions for a Task with one action, and accepts them without leaving the Task modal. |
| G2 | A suggestion is a set of existing Tags with a confidence, plus an explicit "no existing Tag fits" answer. |
| G3 | When nothing fits, a second model proposes new Tag names; the Owner creates the Tag by accepting. |
| G4 | Accepted Tags improve the next Plan draft: fewer untagged Tasks, fewer unsuitable dates, better day order. |
| G5 | The feature never blocks the app: no startup, save, plan or login depends on a cloud call. |

### 7.2 Non-goals (do not design these)

- No auto-write of Tags without the Owner's action. The product rule is: the Instance
  proposes, the Owner decides (ADR 0006, P-24, P-25).
- No change to the Tag model except the Owner-approved description (Q2). Any other schema
  delta must be optional and justified.
- No Tag color, no per-Project Tag sets, no tag hierarchy, no synonyms table.
- No model training on the Owner's data (see 7.10 about the dataset).
- No Telegram surface for Tags (A-11: Bot messages never show Tags).
- No change to the Deadline, the Estimate, the Plan date or the Column of a Task.
- No live model call from the browser (CSP connect-src 'self').

### 7.3 Stage A: functional requirements for the classifier

| ID | Requirement |
|---|---|
| F1 | Stage A reads a Task and the current Tag catalog, and answers for **every** Tag in the catalog: fits or not, with a probability and a confidence. The answer also says whether *any* Tag fits. |
| F2 | Stage A returns at most 10 Tags for one Task (P-23 limit), ordered by confidence, and never invents a Tag id or name. |
| F3 | Stage A never returns a Tag set that violates suitability (section 4.3): the server checks the set against Suit before it shows it, or the API rejects the request. State which one. |
| F4 | A Tag already on the Task is not suggested again (it is not a change), but it is part of the input. |
| F5 | The Owner can run Stage A from the Task modal, and the answer arrives fast enough to stay on the same screen. State the target (for example: p95 under 2 s with 60 Tags). |
| F6 | A low-confidence answer is shown as suggestions, not as a decision. State the confidence thresholds and the three bands (act, ask, do not act). |
| F7 | When the model says "nothing fits", the UI offers Stage B or stops. State which. |

### 7.4 Stage B: functional requirements for the LLM

| ID | Requirement |
|---|---|
| F8 | Stage B runs only after a Stage A "nothing fits" or a low-confidence answer, or when the Owner asks for it explicitly. |
| F9 | Stage B returns 1 to 5 new Tag names, each 1–40 characters, plus one short reason. The names must not equal an existing Tag ignoring case (the server checks name_key). |
| F10 | Stage B must not propose a Tag that contradicts the current Tags: no name that is a synonym of an incompatible pair, no name that would break Suit for the current Plan date. State how the server enforces this and how it explains it. |
| F11 | Accepting a new Tag creates it with createTag and attaches it with updateTask in the same Owner action. What happens when createTag succeeds and updateTask fails (version conflict, archived Task)? State the recovery. |
| F12 | Stage B output is a proposal, never a Tag. A rejected proposal leaves no row in any table, or leaves an auditable row — state which, and why (P-1 keeps no history; backups hold everything). |
| F13 | (Q7) The model input is the Title only. The Description joins it only when the Owner enables that for the Task, and the UI shows what will be sent before the call. |
| F14 | (Q1, Q10) The key is entered in Settings, stored write-only and never returned; a test action proves it works; one toggle turns the whole feature on and off. |
| F15 | (Q8) A metered provider has a monthly budget setting. The app counts spend from the Token usage of each answer, warns near the limit and refuses calls at the limit. |
| F16 | (Q2) A Tag description is optional, 0–200 characters (propose the limit), edited in Settings «Теги», and sent as the Stage A criteria text. |

### 7.5 UX states a proposal must describe

| State | What the Owner sees | What must not happen |
|---|---|---|
| idle | the row «Теги» as today, plus one affordance («Предложить теги») | the affordance appears when the feature is off |
| loading | a spinner in the row or the button; the rest of the modal works | the modal blocks other edits |
| result | ≤ 10 suggestion rows: Tag name, confidence band, «Принять» / «Убрать» | a suggestion looks like an applied Tag |
| no-fit | a plain sentence plus the Stage B offer | an empty list with no explanation |
| new Tag | the proposed name marked as new, its reason, «Создать и принять» | a Tag is created before the click |
| low confidence | the band is visible (text, not only color) | the app hides the uncertainty |
| error | one sentence, a retry action, no stack trace | an error blocks the Task save |
| offline / no key | the feature says it is unavailable; the manual Tag input works | any other feature degrades |
| stale | the Task changed while the answer was in flight | a stale answer overwrites newer Tags |
| archived Task | no affordance (the Task is read-only) | a suggestion is applied to an archived Task |

### 7.6 Data-model decisions: fixed by the Owner, and left to you

The Status column is the Owner's answer of 2026-11-12 (section 12). "Fixed" is input: design
inside it. "Open" is yours: choose, and give the cost.

| # | Decision | Status | What you must produce |
|---|---|---|---|
| D1 | Where the model key lives | **fixed: database + Settings (Q1)** | the storage, a write-only operation, the backup mitigation (C4b), a new ADR |
| D2 | Which settings exist | **partly fixed** (Q1, Q6, Q8, Q10) | the key list: enabled, provider, model, threshold, budget, price table, on-create flag; defaults for each |
| D3 | Whether a suggestion is stored | **fixed: nothing stored (Q3)** | proof that the answer is self-contained and no row is written; the accept path alone writes |
| D4 | Whether a Tag gains a description | **fixed: optional column (Q2)** | DDL, length limit, contract delta, Settings field, seed update |
| D5 | How the model sees the Tag catalog | **derived from Q2 and Q7** | names + descriptions + default Importance; state the Token cost per request |
| D6 | Whether an accept is recorded | **open** | choose; state the backup, retention and privacy cost |
| D7 | When Stage A runs | **fixed: on demand, plus on create behind a flag (Q6)** | two entry points; proof that create never waits for the model |
| D8 | Sync versus async | **open inside the 2 s budget (Q9)** | choose; a timeout above 2 s is a product failure by Q9 |
| D9 | Batch or single Task | **open** | choose; give the cost per day for a batch |
| D10 | Which model serves Stage B | **fixed: a general LLM over HTTP (Q4)** | the interface, provider and model settings, the prompt and its JSON schema |

### 7.7 Triggers and freshness

State exactly when a suggestion is computed and when it is thrown away.

- On demand from the Task modal (the safe default).
- After the Title or the Description changes (a dirty flag, not a call per keystroke).
- After the Tag catalog changes (a new Tag can fit an old Task).
- After a Day rule changes (binding Tags change, so Suit changes).
- Never on its own for all Tasks: a full re-run of the catalog is a batch operation with a
  cost and a privacy surface; if you propose it, say when it runs and how it is limited.

Staleness rule: the answer carries the Task version it was computed from; a save with an
older version is a version conflict (A-7). Tags are written without the version check today
(only Title and Description check it), so state what the UI does when the Task changed.

### 7.8 Feedback: how quality improves without training

The Instance keeps no history and has no user table (ADR 0001, P-1). Quality can still
improve with cheap signals: the accepted set, the rejected set, the Tag usage counters
(taskCount, dayRuleCount), and the Day rules the Owner writes. A proposal may add a small
event table, but must state the cost: backups, retention, privacy, and the fact that the
Owner can delete a Tag at any time.

Do **not** propose fine-tuning on the Owner's Tasks in v1. The dataset is one person's
private text, the seed is 15 Tasks, and the app must run offline.

### 7.9 Non-functional requirements

| ID | Requirement |
|---|---|
| N1 | The call goes out from the Go process, never from the browser (CSP connect-src 'self'; ADR 0005). |
| N2 | No Cycle data, no Cycle Tag and no predictedTagIds leave the Instance (ADR 0007). Filter the input. State the filter. |
| N3 | The key never appears in a log, an error, a response or a screenshot. A test greps the log for the key. |
| N4 | No cloud call on startup, on login, on Task save, on plan read. The app starts and works with no network. |
| N5 | A model failure is a degraded feature, not a 5xx storm: one stable machine code, one ru.ts message, a retry action. |
| N6 | An explicit timeout, a bounded retry count and respect for 429 and Retry-After (the Telegram and reminders patterns). |
| N7 | The model client is an interface with a fake, so every test runs with no network. A missing key is a tested state. |
| N8 | The feature is testable against a fixed input/output fixture, and the acceptance oracle is independent of the implementation session (A-15). |
| N9 | CGO stays off; a new dependency must be pure Go and pinned exactly (A-2, A-16). |
| N10 | One binary, distroless, no shell, no extra process. A local model that needs a separate runtime is a deployment change — say so. |
| N11 | Every new UI string lives in ru.ts; every new ErrorCode gets its string (contract rule 5). |
| N12 | The cost is bounded and visible: state cost per Task, cost per day for an active Owner, and the per-request token budget. |
| N13 | (Q1) The key is in the database, so it is in every backup. Encrypt it at rest with an environment-supplied key, or state the accepted risk in the README and the ADR (R-1, C4b). |
| N14 | (Q10) With the toggle off, no call is made, no key is read and no new UI string is visible. |

### 7.10 Acceptance criteria for the feature (the Owner's view)

1. On 20 seed Tasks with known Tags, Stage A proposes each Task's existing Tag among its top
   3 suggestions, or a better Tag, and never a Tag that breaks Suit.
2. On a Task whose real work fits no Tag, Stage A says "nothing fits" above the confidence
   floor, and Stage B proposes at least one usable name in 4 of 5 tries.
3. Accepting suggestions writes Tags through updateTask; the Task version rises; the Board,
   Agenda and Plan refetch show the new Tags.
4. With the key removed, the app starts, every page works, and the Tag row says the feature
   is unavailable.
5. With the network blocked, an open Task modal shows an error in under the timeout, and
   manual Tag editing still works.
6. A test run contains no network call and no real key.
7. No log line contains the key, the full prompt or the full Description.
8. With the Description opt-in off (Q7), a test asserts the request payload holds the Title
   only; with it on, the payload holds both fields.
9. With the feature off (Q10), a request to the suggestion operation answers a stable code and
   no outbound call happens (a fake client counts zero calls).
10. With the budget reached (Q8), a metered provider refuses the call with one message, and a
    subscription provider is not blocked by the budget.

---

## 8. The named candidate: TypeSafe Jev, and the alternatives to compare

### 8.1 What Jev is (verified facts)

Source: docs.typesafe.ai, fetched 2026-11-12. Treat every claim below as data from the vendor.

- TypeSafe AI describes **Jev** as a "System One model": it makes "fast, structured decisions
  that software can use directly". You send a **state** (text, JSON or images) and a set of
  **typed questions**; you get **typed answers**, probabilities and confidence. The vendor
  positions it as the opposite of text generation: "No text generation, no parsing"
  (https://docs.typesafe.ai/introduction.md).
- API: POST https://api.typesafe.ai/v1/systemone, header «Authorization: Bearer <API_KEY>»,
  body {model, state, questions}. Answers come back under the same question ids. The
  response also carries the concrete model (for example «jev-1.13.0») and «usage» with
  «input_tokens» and «output_tokens» (https://docs.typesafe.ai/api.md).
- Four question types: **choice** (pick one option from a list), **score** (rate on ordered
  levels), **noul** (a yes/no probability), **box** (locate in an image; needs a special
  header and is irrelevant here).
- **choice** takes «instructions» and «criteria»: a map of option name to a description of the
  option. It accepts up to **255 options** and returns «choice», «probabilities» (a full
  distribution, sum 1) and «confidence» (one number derived from the distribution).
  The option names and descriptions are both sent to the model
  (https://docs.typesafe.ai/primitives/choice.md).
- **noul** returns one probability from 0 to 1 and no confidence value. The vendor's own
  guidance: act above 0.7, do not act below 0.3, and give the 0.3–0.7 band its own outcome.
- **confidence** is not the probability that the answer is right; it is a summary of how
  concentrated the distribution is. The vendor recommends thresholding the probability of the
  option you will act on when the risk matters, and offers a "companion Noul" pattern for
  "none of the above" (https://docs.typesafe.ai/confidence.md,
  https://docs.typesafe.ai/patterns/companion-noul.md).
- **Every question in one request is evaluated in parallel against the same state.** Adding
  questions "barely changes the response time", but extra questions cost tokens.
- Auth facts: an API key is created in the TypeSafe console; the quickstart suggests storing it
  in an environment variable (for example TYPESAFE_API_KEY). Official Python, JavaScript and
  TypeScript SDKs exist, so the HTTP API is not the only option.

### 8.2 Verified versus not verified

| Claim | Status |
|---|---|
| Request and response shape, question types, probabilities, confidence | **verified** in the vendor docs |
| API base URL and bearer auth | **verified** |
| Token usage is returned per response | **verified** |
| Pricing, free tier, quotas, rate limits | **not verified** |
| Data retention, data region, training-on-customer-data policy | **not verified** |
| SLA, latency guarantees, availability in the Owner's region | **not verified** |
| Maximum state size, per-request limits, long-context header behaviour | **partly verified** (the API reference shows a long-context header, no numbers) |
| Whether the service is generally available or early access | the site says "Try ... in early access" — treat as early access |

The proposal must not build a budget or an SLA on the unverified rows. Name the check you
would run, and design so that a provider switch costs one interface plus one adapter.

### 8.3 Why Jev is a plausible fit for Stage A

1. **Closed set is the native shape.** The Tag catalog is a Choice criteria map: option name
   = Tag name, description = what the Tag means. Owner decision Q2 adds such a description to
   every Tag, so the criteria text can be real. Jev returns a distribution over the Owner's
   real Tags.
2. **Calibrated uncertainty.** The Owner needs "I am not sure" as a first-class answer. Jev
   returns probabilities and confidence, so the UI can show three bands instead of a guess.
3. **Multi-label is expressible.** A Choice picks one option, but Tags are a set. Two honest
   ways exist:
   - **N noul questions, one per Tag**, each "This Task should carry the Tag X". The code
     thresholds each probability. Cheap per question, direct multi-label, and "nothing fits"
     is «max probability < floor».
   - **A Choice over the catalog plus a companion Noul** ("does the Task belong to any of these
     Tags?"), then, if the answer is yes, a second pass for the remaining Tags (beam-style,
     see the vendor's hierarchical-classification cookbook). Fewer tokens, but two round trips.
   The proposal must choose one and show the request.
4. **No training lifecycle.** The catalog is sent with each call, so a new Tag needs no
   retraining — an important property for a Tag list that the Owner edits at any time.
5. **Fast by design.** The vendor's pitch is a System One decision, not a generated answer.

### 8.4 A worked request shape (illustrative, not a final design)

```json
POST https://api.typesafe.ai/v1/systemone
Authorization: Bearer <key>
{
  "model": "jev-latest",
  "state": { "title": "Починить кран на даче" },
  "questions": {
    "tag_4": { "type": "noul", "instructions": "This Task should carry the Tag «дача» — work at the country house: garden, repairs, trips there." },
    "tag_1": { "type": "noul", "instructions": "This Task should carry the Tag «дом» — work in the Owner's flat in town." },
    "tag_2": { "type": "noul", "instructions": "This Task should carry the Tag «работа» — paid work for clients or the employer." },
    "fits_any": { "type": "noul", "instructions": "At least one Tag in the catalog describes this Task." }
  }
}
```

```json
{
  "model": "jev-1.13.0",
  "answers": {
    "tag_4":    { "type": "noul", "noul": 0.93 },
    "tag_1":    { "type": "noul", "noul": 0.21 },
    "tag_2":    { "type": "noul", "noul": 0.02 },
    "fits_any": { "type": "noul", "noul": 0.96 }
  },
  "usage": { "input_tokens": 412, "output_tokens": 8 }
}
```

Two Owner decisions show in this request. Q2: each instruction carries the Tag description,
so the model knows what «дача» means; without it the model sees a name only. Q7: the state
carries the Title only; the Description joins it only after the Owner enables that for the
Task, and the request then grows a "description" field. The Tag description is the largest
quality lever in the design; the Description opt-in is the largest privacy lever.

### 8.5 Alternatives the proposal must compare

| # | Variant | Strength | Weakness in this repo |
|---|---|---|---|
| A1 | Jev Noul-per-Tag (one request) | calibrated multi-label, no training, fast | a new external dependency and a new key; vendor limits not verified |
| A2 | Jev Choice plus companion Noul, second pass | fewer tokens, natural "none" | several round trips; beam logic in code |
| B1 | Managed AutoML text classification (a cloud custom-classification service) | cheap, fast inference at scale | needs labelled training data and a training lifecycle; a new Tag needs a retrain |
| B2 | General LLM with JSON-schema output for both stages | one provider for A and B; handles new Tags natively | slower, costlier, weaker calibration; "confidence" is self-reported |
| B3 | Embedding model plus nearest labelled Tasks (kNN over task_tags) | explains by example; good for a growing history | cold start with no Tags; a similarity score is not a calibrated probability |
| B4 | Local model (ONNX, llama.cpp or a bundled classifier) | perfect privacy, offline | deployment and binary change (N10); model quality and size |
| B5 | Baseline with no model: Tag-name and Title-token matching, plus the Task's own current Tags | zero cost, offline, deterministic, easy to test | weak on synonyms and on Tags whose name is not in the Title |

Recommendation-shaped requirement: the proposal must say which variant is the **v0** that
ships first, which is the **fallback** when the model is unavailable, and why the Owner
should pay for the model at all (compare with B5 on the seed).

### 8.6 Comparison criteria (use these in your matrix)

| Criterion | How to judge |
|---|---|
| Quality | precision@3 and recall@5 on a fixed set of Owner Tasks with known Tags; "nothing fits" precision on Tasks whose Tags are absent |
| Calibration | do the three confidence bands separate right from wrong answers? A band that is never wrong or never right is useless |
| Latency | p50 and p95 for one Task and for a batch of 20 |
| Cost | per Task, per active day, per month; tokens per request; what a re-run of the whole catalog costs |
| Privacy | what text leaves the Instance; whether a Tag description or a Task example can be replaced by a redaction |
| Offline behaviour | what works with no network and no key |
| Setup cost here | operations, migrations, generated code, UI states, tests |
| Maintenance | what changes when the Owner renames, adds or deletes a Tag; when a Day rule changes |
| Failure modes | 429, 5xx, timeout, a malformed answer, a model outage, a wrong key |
| Reversibility | how the Owner turns the feature off and what stays in the database |

---

## 9. Hard constraints (a proposal that breaks one is rejected)

Each row is a fact of this repository, a source, and the consequence for the design.

| # | Constraint | Source | Consequence |
|---|---|---|---|
| C1 | One Owner, no user table, no roles | ADR 0001 | no per-user permissions; an AI action is the Owner's action; no author mark (P-30) |
| C2 | CSP «connect-src 'self'» | A-8 | the browser cannot call a cloud API; the call must go out from the Go process |
| C3 | Plain HTTP on a LAN, optional proxy | ADR 0005 | no TLS-only flow, no OAuth redirect to the Instance, no secure-context browser API |
| C4 | Secrets were env only, never shown (A-5, P-18) | A-5, P-18 | **Owner decision Q1 departs from this:** the model key lives in the database and is entered in Settings. The design must add the ADR, a write-only field, a test and a clear action, and a backup mitigation (C4b) |
| C4b | Database backups are unencrypted and kept 7 days | P-21 | a database-stored key is in every backup: propose encryption at rest with an environment key, or state the accepted risk in the README and the ADR |
| C5 | CGO is off; one binary | A-16, AGENTS.md | a model SDK must be pure Go or plain HTTP; an embedded local model means a big binary |
| C6 | Versions are pinned | A-2 | any new dependency needs an exact version and the Owner's pin |
| C7 | Contract-first; generated code committed | ADR 0004, A-7 | every new operation changes the spec and three generated trees; gen:check is the gate |
| C8 | The server never sends UI text | A-7 | answers carry machine codes and data; every message is a ru.ts entry |
| C9 | New ErrorCode costs a ru.ts string | contract rule 5 | prefer an existing code; if you add one, add the string in the same commit |
| C10 | No Cyrillic in api/openapi.yaml | contract rule 6 | descriptions in English; UI copy stays in ru.ts |
| C11 | Time only via clock.Clock; Owner time zone | A-9 | a "today" in a prompt or a cache key comes from tz helpers, not from the server zone |
| C12 | Cycle data never leaves the Instance | ADR 0007 | filter Cycle Tags and predictedTagIds out of every model input; add a test |
| C13 | Backups contain the whole database, unencrypted | P-21, README | anything stored (suggestions, prompts, accepts) lands in every backup |
| C14 | Secrets, prompts and Task text are not logged | A-8, A-17 | log ids, counts, durations and codes only; no full Description |
| C15 | Outbound calls have explicit timeouts, bounded retries, 429 handling | A-10, A-11 | a model client must set a timeout and a retry policy; a retry must not double-charge or double-write |
| C16 | A failing external service degrades one feature | A-6, A-10 | no 5xx storm; the app starts and works offline |
| C17 | Every /api/v1 route needs a session and passes CSRF | A-8 | a browser-driven suggestion endpoint is cookie-authenticated like any other |
| C18 | Tags are written only by updateTask, at most 10 | P-23, A-7 | the model returns ids or names; the write is the existing TaskPatch, and a version conflict is possible |
| C19 | The Instance proposes; the Owner decides | ADR 0006, P-24 | no automatic Tag write, no automatic Plan date change |
| C20 | Tests use a real SQLite and no network | A-15 | the model client must be an interface with a fake; fixtures for answers are required |
| C21 | The seed has 15 Tasks and 8 Tags, two unused | seed.md | the seed proves behaviour, not quality; a real evaluation set is a separate deliverable |
| C22 | The autopilot works the task list unattended | AGENTS.md | a task that needs a live key or a vendor account blocks the loop; the design should keep the key optional in tests |

### 9.1 Must-not list (short form)

1. Do not call a cloud model from the browser.
2. Do not send Cycle data, Cycle Tags or predictedTagIds.
3. Do not log the key, the prompt or the full Task text.
4. Do not write Tags without an Owner action.
5. Do not make a Task save, a plan read, a login or a startup wait for a model.
6. Do not let the model touch SQL, the schema or a generated tree.
7. Do not add an error code without its ru.ts string in the same commit.
8. Do not propose fine-tuning on the Owner's data in v1.
9. Do not depend on MCP: phase M is not built.
10. Do not store a secret in a place that a backup of the database would leak, unless you
    name the ADR and the mitigation.

---

## 10. What to return (answer template)

Use these headings, in this order. Keep it under about 12 pages. Diagrams and JSON are free.

### 10.1 Sections

1. **Recommendation in five lines.** The chosen architecture, one diagram, the first three
   steps of the rollout.
2. **Assumptions.** One line each, with the check that would falsify it.
3. **Stage A design.** Where it runs, the request and response schemas, the exact question
   set (Nouls or Choice), the threshold bands, what happens to a Tag already on the Task,
   and how the answer passes Suit. Include the JSON of one real request for one seed Task.
4. **Stage B design.** The trigger, the prompt (verbatim), the output schema, the validation
   of a new Tag name (length, uniqueness, incompatibility, Suit), and the accept path
   createTag → updateTask, including the failure between the two writes.
5. **Data model delta.** Tables, columns, indexes, migrations (00017+), DDL, and what happens
   to an existing row. Say "no change" where nothing changes.
6. **API delta.** Every new or changed operation with its OpenAPI sketch, its error codes,
   and the generated types it creates. One operation per new capability, not more.
7. **Settings and secrets.** Every key with its default and its storage place: enabled,
   provider, model, threshold, budget, price table, on-create flag. The key is write-only with
   a test action (Q1, Q10); a metered provider has a budget guard (Q8); what the Owner sees
   when the key is wrong.
8. **UI delta.** Surface by surface (section 6.8), every state of section 7.5, the strings
   to add to ru.ts (Russian text proposed), and the mockup frame that the design task must
   draw.
9. **Failure and degradation.** Timeouts, retries, 429/5xx, no key, no network, provider
   outage, a malformed answer, a stale answer. One row per case: detection, message, action.
10. **Cost and latency.** Token budget per Task, calls per day, cost per month, p50/p95,
    the batch story. A table, not prose.
11. **Test plan and oracles.** Unit tests for the prompt builders and the validators, a fake
    client, the fixture set, the acceptance proof that is independent of the session, and
    the commands that must pass (go tool task verify).
12. **Rollout.** Three to five phases. For each: what ships, what the Owner can do, what
    proves it, and the flag that turns it off.
13. **Risks.** Ranked; each with a mitigation and a trigger that makes you abandon the
    variant.
14. **Open questions for the Owner.** At most seven, each with options and your
    recommendation.
15. **What you could not verify.** The facts you did not have, and the cheapest way to get
    them.

### 10.2 Variant matrix (mandatory)

Produce this table with 2–4 rows. The first row is your recommendation.

| Criterion | Variant 1 | Variant 2 | Variant 3 |
|---|---|---|---|
| Model shape (Jev Nouls / Jev Choice / LLM / local / baseline) | | | |
| Quality on the fixed test set | | | |
| Calibration / confidence story | | | |
| Latency p95 | | | |
| Cost per Task and per month | | | |
| Privacy surface | | | |
| Offline behaviour | | | |
| Setup cost here (files, migrations, ops) | | | |
| Maintenance when Tags change | | | |
| Failure modes | | | |
| Verdict | | | |

### 10.3 Diagrams every proposal must include

1. A sequence diagram for one suggestion: browser → server → model → server → browser →
   Owner accept → write.
2. The component diagram with the new package(s) and their dependencies, drawn only with
   existing layers (httpapi, a new service, store, planning).
3. The data-flow diagram for privacy: what leaves the Instance, in which field, redacted
   how.

---

## 11. How the Owner will compare the proposals

### 11.1 Pass/fail gates (checked first)

A proposal is rejected when any answer is "no".

| Gate | Question |
|---|---|
| G-1 | Does every new operation go through api/openapi.yaml and the generated trees? |
| G-2 | Does the browser stay out of the cloud call? |
| G-3 | Is Cycle data excluded from every model input, with a named filter and a test? |
| G-4 | Can the app start, save and plan with no key and no network? |
| G-5 | Is the key never logged, and is that proven by a test? |
| G-6 | Is every Tag write an Owner action through updateTask? |
| G-7 | Does the model client sit behind an interface with a fake, so tests need no network? |
| G-8 | Are the cost and the latency stated in numbers, not adjectives? |
| G-9 | Is the rollout phased, with a flag that turns the feature off? |
| G-10 | Does the proposal name what it could not verify? |
| G-11 | (Q1) Is the key write-only, never returned, covered by a test that it is not logged, with a named mitigation for the unencrypted database backups? |
| G-12 | (Q7) Is the Description a per-Task opt-in, with Title only as the default? |
| G-13 | (Q8) Does a metered provider have a budget guard, and is the spend counted from the Token usage of answers? |

### 11.2 Scoring (1–5 per row, the Owner weights them)

| Criterion | What a 5 looks like |
|---|---|
| Fit with the repository | reuses planning, planstore, the HTTP chain and the settings row; adds the fewest new concepts |
| Owner control | every write needs one clear click; the UI never guesses silently |
| Quality of Stage A | the Tag catalog is well represented to the model; the "no fit" answer is usable; thresholds are justified |
| Quality of Stage B | new Tag names are short, reusable and pass the existing validation; duplicates are impossible |
| Privacy | the smallest possible payload; Cycle excluded; redaction named; retention stated |
| Failure behaviour | one code, one message, a retry, no blocking; the offline path is explicit |
| Testability | fake client, fixtures, oracle independent of the session, the exact commands |
| Cost and latency | per Task, per day, per month; p50/p95; the batch option |
| Rollout | 3–5 phases, each shippable and reversible |
| Risks | honest, ranked, with abandon triggers |

### 11.3 The single design question the Owner cares about most

**Does the feature make the Plan better without making the app fragile?**

A proposal that adds a beautiful classifier but a new failure mode (a slow modal, a broken
offline path, a database key that a backup leaks without a mitigation) loses to a simpler
proposal that keeps the app intact. The Owner has accepted a database key (Q1); the proposal
must still close the backup risk. Bias the design toward the smaller payload, the smaller surface and an
explicit off switch.

---

## 12. Owner decisions (2026-11-12) — fixed input for every proposal

The Owner answered the questions of v1. These answers are no longer options: a proposal must
assume them. It may argue against one only by naming the ADR or the rule that the decision
breaks.

| # | Owner's decision | What the design must now do |
|---|---|---|
| Q1 | **(b) The model key lives in the database and is entered in Settings** | a write-only secret field, a "test key" action, a "clear key" action, never returned; a new ADR for the P-18 departure; a mitigation for the unencrypted backups (R-1) |
| Q2 | **(b) A Tag gains an optional Owner-written description** | migration 00017 for «tags.description» (nullable); contract «Tag», «TagCreate», «TagPatch»; Settings «Теги» field; the description becomes the Stage A criteria text; seed gains descriptions |
| Q3 | **(a) No suggestion is stored; it is computed per request** | no suggestion table. Today no suggestion entity exists at all: the only Tag state is «task_tags», i.e. accepted Tags. Accept is the existing «updateTask»; a rejected suggestion leaves no trace. State the answer is not stable across two calls |
| Q4 | **(b) Stage B is a general LLM over HTTP, behind an interface** | a second client interface and a fake; provider and model are Settings values; no vendor SDK needed; plain JSON request and response |
| Q5 | **(a) Per row «Принять» plus «Принять всё»** | the answer is a list of suggestions; one accept writes the final Tag set with one updateTask; a version conflict on the second accept needs a UI answer |
| Q6 | **(a) On demand, plus (b) on Task create behind a flag (as recommended)** | two entry points; the create path must not delay the create: create first, suggest after; the flag is a setting |
| Q7 | **(b) Title only by default, (a) also the Description when the Owner enables it for that Task** | the state carries the Title; the Description joins only with a per-Task opt-in that the Owner sees; the default stays safe |
| Q8 | **A subscription provider is acceptable; for a metered API the Owner needs a budget field** | two billing modes; a «monthlyBudget» setting; spend counted from the Token usage of answers; warn near the limit, refuse at it; reset monthly in the Owner time zone |
| Q9 | **2 s p95 for one Task (as recommended)** | a synchronous UI, a client timeout above 2 s, a visible error after the timeout; anything slower needs async |
| Q10 | **The Owner turns it on in Settings; the Owner enables it right after setting it up** | an «aiEnabled» toggle (default off) and a short setup path: key → test → toggle on. The toggle is the rollback |

### 12.1 Consequences the proposal must handle (do not skip)

| ID | Consequence | Why it matters |
|---|---|---|
| R-1 | **The key sits in the database, so every backup contains it.** | Backups are unencrypted and kept 7 days (P-21). Either encrypt the key at rest with an environment-supplied key, or state the risk in the README and the ADR. This is the main cost of Q1 = (b) |
| R-2 | A write-only secret field is new for this codebase. | There is no existing "set a secret, never return it" operation; the Agent token returns its value once on create (P-30). Copy that pattern or argue for another |
| R-3 | The Tag catalog grows with descriptions. | Every Stage A request carries more text: measure Tokens per Tag and cap the description length (F16) |
| R-4 | Q7 makes the payload a per-Task decision. | The Owner must see what is sent. A Task column or a transient choice: pick one and say what happens on the next suggestion |
| R-5 | Q8 needs spend accounting. | The answer's «usage» gives Tokens, not money. A price per million Tokens is a setting or a constant table; say how a price change is handled |
| R-6 | Q6's on-create path competes with quick add. | «createTask» is on a fast path (P-4). The suggestion must not block it: state the order and the failure mode |
| R-7 | Q1 plus Q10 mean the key is entered and the feature enabled in one sitting. | The first suggestion must work without a process restart |
| R-8 | Q3 = no storage means the answer is not stable. | Two calls may return different sets. The UI must not cache a suggestion as a Tag, and the accept path must re-check «version» |

### 12.2 What is still open (the architect decides, with a reason)

- D6: whether accepting a Tag is recorded (a source mark, a counter, nothing). P-1 keeps no
  history; the backups keep everything.
- D8: sync versus async inside the 2 s budget of Q9.
- D9: a batch operation for the Pool or the Plan.
- The exact thresholds, the exact prompts, the model name, and the key encryption scheme.
- Whether the Description opt-in is a Task column or a transient UI choice (R-4).

---

## Appendix A. The evaluation set and the metrics

### A.1 The seed Tasks and their Tags (the current oracle)

From docs/spec/seed.md. D±n are relative days at the seed now.

| Project | Title | Tags | Importance | Plan date |
|---|---|---|---|---|
| Дом | Оплатить коммунальные услуги | дом | — | — |
| Дом | Купить продукты на неделю | дом | — | — |
| Дом | Записаться к стоматологу | здоровье | — | D-1 |
| Дом | Разобрать балкон | выходной, дом, тяжёлое | — | — |
| Дом | Починить кран на кухне | дом | — | D+0 |
| Дом | Заменить лампочку в коридоре | дом | low | D+0 |
| Работа | Разобрать входящую почту за сентябрь ... (long Title) | работа | — | — |
| Работа | Созвон с подрядчиком | работа | — | — |
| Работа | Написать ТЗ на лендинг | работа | — | — |
| Работа | Подготовить отчёт за квартал | работа | high | D+0 |
| Работа | Обновить презентацию для клиента | работа | high | — |
| Работа | Перейти на новую CRM | работа | — | — |
| Ремонт | Выбрать плитку для ванной | (none) | — | D+0 |
| Ремонт | Покрасить стены в спальне | дача, тяжёлое | — | D+2 |
| Ремонт | Демонтаж старой плитки | тяжёлое | — | — |

Two Tasks have no Tags at all («Выбрать плитку для ванной» and the Archived one), and two
Tags have no Tasks («нет сил», «спорт»). The Day rules: работа Mon–Fri; выходной Sat/Sun
with 120 min; дача D+2…D+4.

### A.2 Why the seed is not a quality set

The seed has 15 labelled Tasks and 8 Tags, with two empty classes and one class holding 6 of
15. It proves **behaviour** (the request shape, the Suit check, the accept path) and never
proves **quality**. A quality number from the seed is noise.

The proposal must name a real evaluation set and how the Owner builds it cheaply. Options:

- the Owner labels 100–150 of their own Tasks (Tags they already have) — the honest option;
- the Owner labels only a stratified sample: 10 Tasks per Tag;
- a synthetic set of phrasing variants per Tag (cheap, tests synonyms, not distribution).

### A.3 Metrics

| Metric | Definition | Target to propose |
|---|---|---|
| precision@3 | share of the top 3 suggestions that the Owner keeps | state a number and why |
| recall@5 | share of the Owner's real Tags present in the top 5 suggestions | state a number |
| no-fit precision | share of "nothing fits" answers where the Owner indeed adds no existing Tag | state a number |
| false-bind rate | share of suggestions that would break Suit on the Task's Plan date or a Day rule date | must be 0 (the server filters) |
| band calibration | for each confidence band, the share of correct answers | bands must separate |
| new-Tag yield | share of Stage B proposals the Owner creates | state a number |
| latency and cost | per Task, per day | from section 8.6 |

### A.4 The test the feature must pass in CI

1. A fake client returns fixed answers for the seed Tasks; the operation returns the same Tag
   sets every run.
2. A fake answer that breaks Suit is rejected by the server (a test with a deliberately
   incompatible Tag).
3. A fake answer with a duplicate or 41-character new Tag name is rejected by the validation
   of Stage B.
4. No test opens a socket. A grep of the test log finds no key.
5. The Tag write path is the existing updateTask: the Task version rises, the Board refetches.

---

## Appendix B. Where to look in the repository

| Path | Why you need it |
|---|---|
| docs/spec/product.md, P-23, P-24, P-25 | the Tag, Day plan and Plan draft rules (the product truth) |
| docs/spec/architecture.md, A-1…A-17 | the technical conventions you must honour |
| docs/spec/data-model.md | the schema; a migration copies its DDL verbatim |
| docs/spec/api-planned.md | the contract rules (1–7) and the "always sent" convention |
| docs/spec/mcp.md, docs/adr/0009-agent-access-mcp.md | phase M, the planned external-agent seam (not built) |
| docs/adr/0005, 0006, 0007 | LAN-first, planning by Plan date, Cycle stays local |
| api/openapi.yaml | the contract: Tag, Task, TaskPatch, DayPlan, PlanDraft, Settings, ErrorCode |
| internal/db/migrations/00010, 00011 | Tags and Day plan DDL |
| internal/db/queries/tags.sql, tasks.sql, board.sql | the queries a feature reuses |
| internal/planning/*.go | the pure rules: importance, suit, calendar, slack, draft |
| internal/planstore/*.go | Load, DayPlan, Draft, EnsureMorningDraft, Conflicts |
| internal/httpapi/tags.go, tasks.go, plan_drafts.go | handler style, validation, Problem errors |
| internal/telegram/api.go, poller.go, internal/reminders/deliver.go | the outbound HTTP, timeout and retry precedent |
| internal/config/config.go | env and the NAME / NAME_FILE secret helper |
| web/src/features/task/TaskProperties.tsx | the «Теги» and «Важность» rows |
| web/src/features/plan/PlanDraftRow.tsx, DayPlanPage.tsx | the propose/accept precedent |
| web/src/features/settings/TagsSection.tsx, TelegramSection.tsx | the Settings section pattern and the polling pattern |
| web/src/i18n/ru.ts | every UI string; a new state needs a new string |
| docs/spec/seed.md | the demo dataset and its expected derived values |
| docs/tasks/052, 053, 054, 058, 062 | the Decisions of the Tags and planning tasks |

## Appendix C. How to check a fact before you rely on it

```text
go tool task verify          # gen:check, lint, test, build — the gate for any change
go tool task test:go:one PKG=./internal/planning RUN=TestSuit
go tool task mockups:shots   # one PNG per mockup frame (git-ignored output)
git log --oneline -5         # the commit this RFP describes
```

Read a rule in the spec before you cite it. Read a code fragment before you extend it. If a
number here disagrees with the code at HEAD, the code wins — say so in your answer.

---

## Appendix D. What this RFP deliberately leaves open

The Owner settled Q1–Q10 (section 12). These items remain open and belong to the proposal:

1. The exact model name and provider account for Stage A and Stage B (Q4 fixed the shape, not
   the vendor).
2. The exact prompt and question text — the answer template asks for it, this RFP does not
   prescribe it.
3. The confidence thresholds and bands — they depend on the evaluation, which does not exist
   yet.
4. D6 (record an accept or not), D8 (sync or async inside 2 s), D9 (batch or single Task).
5. The key encryption scheme at rest (R-1) and the exact backup story.
6. Whether the Description opt-in is a Task column or a transient choice (R-4).

**Change log.**

- **v2, 2026-11-12.** The Owner answered Q1–Q10. Section 12 is now the decisions and their
  consequences (R-1…R-8); §7.6 marks each data-model decision fixed or open; F13–F16 and
  N13–N14 were added; §6.5 and C4/C4b record the P-18 departure for the key; §8.4 shows the
  Tag description and the Title-only payload; §11.1 gained gates G-11…G-13; Appendix D keeps
  only the truly open items.
- **v1, 2026-11-12**, commit f7bce4a: first issue. Researched by three read-only agents
  (server and data; web client; contract, phase M and constraints), assembled by the Team
  Lead. Raw notes stay in `docs/rfp/parts/` (working material, not this briefing). External
  model facts fetched from docs.typesafe.ai on 2026-11-12 and marked verified / not verified
  in section 8.2.

