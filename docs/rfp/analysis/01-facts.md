# Fact-check: do the proposals describe this repository?

Checkout `f7bce4a`, branch `docs/agent-access`. The tracked tree at `f7bce4a` has ADRs
0001–0008 only; the working tree also carries the uncommitted docs the RFP ships with
(ADR 0009, `docs/spec/mcp.md`, tasks 080–082, the 00017 `agent_tokens` row of
data-model.md). Checks were read-only; `go tool task verify` was not run (no code changed).
Verdicts: **TRUE** / **FALSE** / **PARTLY** / **UNVERIFIABLE — EXTERNAL** (vendor facts no
offline artifact can settle; the RFP §8.2 status is given for each).

## 1. Task version handling (the RFP §7.7 gap)

| Claim | Proposer:line | Verdict | Evidence | Why it matters |
|---|---|---|---|---|
| `TaskPatch` carries a `version` field today | qwen.md:68; kimi.md:34 | **TRUE** | `api/openapi.yaml:3061-3071` (`required: [version]`), `internal/apigen` TaskPatch | Both can send it; the question is what it guards. |
| The version is **optional** | qwen.md:68 | **FALSE** | `api/openapi.yaml:3066` `required: [version]`; `docs/spec/architecture.md:227` "Task PATCH requires `version`" | Qwen planned an accept that "just passes version"; the schema does not let a client omit it. |
| `version` guards Title and Description only | qwen.md:68 | **TRUE** | `internal/httpapi/tasks.go:499-502`; `docs/spec/data-model.md:231`; `docs/spec/architecture.md:227` ("Other fields apply regardless") | Confirms Kimi's premise: Tags are unguarded today. |
| Tags are written without a version check | kimi.md:396-399 (via C18) | **TRUE** | `tasks.go:261-286, 499-502`; `architecture.md:227` | A stale accept can overwrite newer Tags; the gap is real. |
| Sending `version` on the accept PATCH already prevents a stale write | qwen.md:170 (sequence `PATCH {tagIds, version}`) | **FALSE** | `tasks.go:500` checks version only when title/description changed; `internal/db/queries/tasks.sql:28-32` bumps version on any change | Qwen's sequence reads as if version protects the Tag set; it does not. Its §3.7 re-read/union is the real (unversioned) guard. |
| A new optional `TaskPatch.enforceVersion` (default false) is implementable without breaking clients | kimi.md:396-399 | **TRUE** | Rule 2 allows a new optional field (`api-planned.md:28`); clients already send the required `version` | This is the clean fix the RFP asked for; Kimi gets Q1 right. |
| A Tag write raises `version` | qwen.md:170 ("version++") | **TRUE** | `internal/db/queries/tasks.sql:31`; `tasks.go:539-543` | The accept can rely on the returned Task/version. |

## 2. ErrorCode enum: closed, complete, and the new codes

| Claim | Proposer:line | Verdict | Evidence | Why it matters |
|---|---|---|---|---|
| Enum today (24 codes): validation_failed, unauthorized, invalid_password, too_many_attempts, not_found, version_conflict, anchor_not_found, name_taken, too_many_columns, last_column, column_not_empty, column_not_final, task_archived, task_not_completed, no_final_column, too_many_attachments, unsupported_media_type, payload_too_large, image_too_large, telegram_not_configured, telegram_not_linked, telegram_error, not_implemented, internal | both use it | **TRUE** | `api/openapi.yaml:2314-2340`; `internal/apigen/apigen.gen.go:82-105`; planned `too_many_agent_tokens` in `architecture.md:230` only | "task_archived, name_taken, too_many_attempts, validation_failed, version_conflict" all exist. |
| The enum is closed/generated | qwen.md:70 | **TRUE** | `apigen.gen.go:953` `type ErrorCode string`, `:109` `Valid()` switch | Adding a value is a generated-contract change, not a string. |
| No new code collides by name with an existing one | kimi.md:453-462; qwen.md:379-384 | **TRUE** | no `ai_*` in `api/openapi.yaml` or `apigen.gen.go`; 24 names above | Name collision is not the issue; the rule is. |
| New codes are allowed if their ru.ts string lands in the same commit | kimi.md:453; qwen.md:319 | **FALSE** | `docs/spec/api-planned.md:48-56` "No new `ErrorCode` or `FieldCode` value"; the only exception is phase M's `too_many_agent_tokens`, Owner-approved by task 080 | Kimi adds 5 codes, Qwen 4; neither proposes the exception or the ADR. The RFP §5.3 misquotes rule 5 as a cost, not a ban. |
| 409 for "off / no key" follows an existing precedent | qwen.md:381 (ai_unavailable 409) | **PARTLY** | `internal/httpapi/telegram.go:95` uses 409 `telegram_not_configured`; `problem.go:44-47` `Conflict` | 409 is defensible for not-configured, weak for "feature switched off". |
| 502 `ai_error` mirrors `telegram_error` | qwen.md:382 | **TRUE** | `telegram.go:101` 502 `telegram_error`; `problem.go:35-37` | The closest precedent exists. |
| 429 for a monthly budget is semantically right | kimi.md:461; qwen.md:384 | **PARTLY** | 429 exists only for login throttle: `problem.go:64-71` (`Retry-After` seconds) | A budget resets at the month boundary; `Retry-After` must be seconds-to-month-start (Qwen says so) or the code should differ. |
| One code with two statuses is fine | kimi.md:460 ("502 or 429") | **PARTLY** | `Problem.status` is the HTTP status (`openapi.yaml:2354-2357`) | Legal, but the client maps code→one message (`errors.ts:18`), so the UI cannot tell timeout from rate limit. |
| ru.ts key shape `errors.<code>` | kimi.md:617-621 | **TRUE** | `web/src/i18n/ru.ts:428-461`; `web/src/api/errors.ts:18` builds the key as `errors.` + code | Kimi's keys are correct. Qwen's `error.aiUnavailable` (qwen.md:381-384, 440) is the wrong prefix/case and would fail the typed `t()` key. |

## 3. Migrations

| Claim | Proposer:line | Verdict | Evidence | Why it matters |
|---|---|---|---|---|
| Newest migration file is 00016 | both (kimi.md:327, qwen.md:265) | **TRUE** | `internal/db/migrations/`: `00016_cycle.sql` is last | A raw file listing makes 00017 look free. |
| 00017 is free for the AI feature | kimi.md:327; qwen.md:265 | **FALSE** in this checkout | `docs/spec/data-model.md:455,491`: 00017 is `00017_agent_tokens.sql`, phase M, task 081 Part A; `docs/tasks/081-agent-access-server.md:26,41`; `docs/tasks/README.md:96` (081 is `todo`). At raw `f7bce4a` the row is absent (`git show` empty), so the reservation lives in the RFP's own uncommitted docs. | Both proposals would collide with phase M. The RFP §5.1/Q2 ("needs 00017") is the trap; the correct next numbers are 00018+ (or a declared dependency on 081). |
| 00018 is free | kimi.md:338 | **TRUE**, conditionally | no 00018 file; after 081 takes 00017 it is the next free | Kimi's pair becomes 00018/00019 if phase M ships first; Qwen's single file becomes 00018. |
| A migration copies its DDL verbatim from data-model.md | kimi.md:322; qwen.md:265 | **TRUE** | `docs/spec/data-model.md:3`; rules at `:215` (byte-identical below `-- +goose Up`) | The spec file is the oracle, not the migration draft. |
| One migration per concern / phase | both split the feature into settings+table | **PARTLY** | `data-model.md:211` "Each phase that changes the schema adds one migration" | Not binding for a new phase, but Kimi's two-file split needs two free numbers for one capability; Qwen's one file matches the convention. |
| Kimi's `tags.description` DDL follows the conventions | kimi.md:329-331 | **TRUE** | `data-model.md:12` "SQL has no length checks"; `:218` nullable ALTER needs no DEFAULT | Nullable `TEXT`, Go validation — correct. |
| Qwen's DDL follows the conventions | qwen.md:269-306 | **FALSE** | `data-model.md:12` forbids SQL length checks, yet Qwen adds `CHECK (length(description) <= 200)`; `:10` requires `CHECK (x IN (0,1))`, missing on `ai_enabled`/`ai_on_create_enabled` | The block cannot be copied verbatim into data-model.md; a reviewer would send it back. |

## 4. settings table and the Settings schema

| Claim | Proposer:line | Verdict | Evidence | Why it matters |
|---|---|---|---|---|
| `settings` is one row `id = 1` | qwen.md:67 | **TRUE** | `internal/db/migrations/00001_settings.sql:3` `CHECK (id = 1)`; `internal/db/queries/settings.sql:2` | The plan slots for AI settings exist. |
| A partial `PATCH /settings` is implemented | kimi.md:391; qwen.md:12 | **TRUE** | `api/openapi.yaml:2499-2549` (`SettingsPatch`, absent = unchanged); `internal/httpapi/settings.go:56-255` | A new optional Settings field needs no new operation. |
| Settings are read per request, so a toggle needs no restart | qwen.md:67 | **TRUE** | `settings.go:27,38` calls `GetSettings` per request; `settings.sql:1-2`; no cached settings struct | Q10/R-7 is satisfiable. |
| The Settings schema has nullable precedent | both (implicit) | **TRUE** | `api/openapi.yaml:2419-2480` (`timeZone`, `publicUrl`, `lastBackupAt`, `telegramCapture*`) | Nullable fields are ordinary here. |
| A write-only secret field is new to the codebase | qwen.md:408; RFP R-2 | **TRUE** | Settings props `api/openapi.yaml:2400-2497`; the only secret material is `password_fingerprint`/`password_salt` (`00001_settings.sql:13-14`) — a hash, not a recoverable secret | Q1's departure is real; both proposals correctly add the pattern. Qwen returns `last4`, Kimi returns none; RFP permits "at most the last four". |
| Today's settings columns (28) | both propose additions | **TRUE** | `internal/db/store/settings.sql.go:14` lists all columns incl `cycle_*` | Kimi adds 17 columns, Qwen 14 — both sizeable but additive. |

## 5. planning / planstore API

| Claim | Proposer:line | Verdict | Evidence | Why it matters |
|---|---|---|---|---|
| `Suit` signature is callable and pure | kimi.md:186-198; qwen.md:151 | **TRUE** | `internal/planning/suit.go:36` `Suit(taskTags, dateTags []int64, binding map[int64]bool, tags Tags) Fit`; imports only `cmp`/`slices` | The F3 validator exists and is pure. |
| `Calendar` is a pure struct with `TagsOn`/`CapacityOn` | kimi.md:191; qwen.md:151 | **TRUE** | `internal/planning/calendar.go:49-53`; `TagsOn` `:58`, `CapacityOn` `:102` | Calendar includes Cycle Tags; Suit filtering can reuse it. |
| A new package can call planning "without a DB handle" | qwen.md:71 | **PARTLY** | `planning` has no DB imports, but a `Calendar`/`Tags`/`Binding` snapshot comes from `planstore.Load(ctx, q *store.Queries, loc, now)` — `internal/planstore/load.go:20-34` | The pure layer is free; the snapshot needs a `*store.Queries` (not a `*sql.DB`). Qwen's diagram omits this step. |
| A read-only snapshot assembled from store queries | kimi.md:76-78 (A6) | **TRUE** | `load.go:20-27` `Inputs` (Today, Calendar, Tags, Binding, LastPredictedDate) | Kimi names the right seam and hedges correctly. |
| A `catalogRevision` / `catalogFingerprint` concept exists | kimi.md:203,224; qwen.md:179,349 | **FALSE** | grep `internal`: only auth password "fingerprint"; no revision/hash of the catalog | Both invent it; it must be built and tested (Tag/Day-rule `updated_at` can feed it). |
| Only `*sql.DB` functions are the conflict count and the morning draft | — | **TRUE** | `planstore/conflicts.go:110`, `planstore/morning.go:26`; all other loaders take `*store.Queries` | A new package fits the existing seam. |

## 6. Tags and the seed

| Claim | Proposer:line | Verdict | Evidence | Why it matters |
|---|---|---|---|---|
| Tag name limit is 1–40 counted in runes | kimi.md:255-259; qwen.md:69 | **TRUE** | `internal/httpapi/tags.go:19-21`, `:331-339` `utf8.RuneCountInString`; `api/openapi.yaml:3545` | Qwen's A3 is right; Kimi's prompt wording matches the server. |
| At most 10 Tag ids on a Task | both (P-23) | **TRUE** | `internal/httpapi/tasks.go:30-31, 379-389`; `api/openapi.yaml:3115-3120` `maxItems: 10` | The accept cap is real. |
| `tags` columns: id, name, name_key, default_importance, created_at, updated_at (no description/color/counters) | kimi.md:327; qwen.md:188 | **TRUE** | `internal/db/migrations/00010_tags.sql:2-9` | `description` is genuinely new; nothing else needs clearing. |
| `task_tags` is (task_id, tag_id) only | both (Q3) | **TRUE** | `00010_tags.sql:19-24`; `internal/db/queries/tasks.sql:34-44` | No place for a suggestion/source today — Q3 holds. |
| `ListTags` returns task_count, day_rule_count, used_by_cycle | qwen.md:45; kimi.md:169 | **TRUE** | `internal/db/queries/tags.sql:1-7` | Reusable as a Stage-A prior. |
| `ListTags` "joins settings" | qwen.md:200 | **PARTLY** | `tags.sql:5` is an `EXISTS` subquery over `settings.cycle_*`, not a join | Its privacy point (a whitelist query is needed) stands; the SQL wording is wrong. |
| Kimi A1: fresh seed allocates Tag ids 1…8 in name order | kimi.md:66 | **TRUE** | `internal/seed/data.go:264-272` order = выходной, дача, дом, здоровье, нет сил, работа, спорт, тяжёлое; `internal/seed/seed.go:323` inserts in that order; `internal/seed/seed_test.go:411`; confirmed by `docs/design/README.md:165` "1 «выходной» … 8 «тяжёлое»" | Kimi's fixture (kimi.md:147-154) is correct. |
| The "real request" for the seed maps `t_1`=дом, `t_2`=работа, `t_4`=дача, `t_7`=тяжёлое | qwen.md:108-117 | **FALSE** | Actual ids per the seed order above: 1 выходной, 2 дача, 3 дом, 4 здоровье, 5 нет сил, 6 работа, 7 спорт, 8 тяжёлое | The example would send the wrong Tag meaning to Jev; it is not a valid golden fixture. |
| `TagsInput` already creates a Tag on Enter, leaving an orphan if the save fails | qwen.md:256 | **TRUE** | `web/src/features/task/TaskProperties.tsx:385-396` `createTag` then `save({tagIds})` | Qwen's orphan-Tag recovery has a real precedent. |

## 7. Contract rules (api-planned.md 1–7)

| Claim | Proposer:line | Verdict | Evidence | Why it matters |
|---|---|---|---|---|
| New operations/schemas are free | kimi.md:385; qwen.md:319 | **TRUE** | `api-planned.md:27` rule 1 | The three new operations are legitimate. |
| New request fields are optional; a clearable PATCH field carries `nullable.Nullable[T]` | kimi.md:396; qwen.md:373-376 | **PARTLY** | `api-planned.md:28-29` rule 2; Qwen's `aiKey: {type: string, nullable: true}` sketch has no `x-go-type: nullable.Nullable[string]` | Without it "absent" and "null = clear" cannot be distinguished in Go — exactly what Qwen's clear action needs. |
| New props on existing schemas are not `required`, carry `x-omitempty: false` and "Always sent" | kimi.md:394-395; qwen.md:367 | **PARTLY** | `api-planned.md:30-39` rule 3 | Both mention "always sent"; neither writes the flags. The contract delta is under-specified in both. |
| No new ErrorCode/FieldCode | kimi.md:453-462; qwen.md:379-384 | **FALSE** compliance | `api-planned.md:48-56` rule 5 | See table 2; needs an explicit exception like phase M's, plus the Owner-approved string in a design task. |
| No Cyrillic in api/openapi.yaml | kimi.md:387; qwen.md:208,319 | **TRUE** | `api-planned.md:57-58` rule 6; both keep the spec English | Qwen correctly allows Cyrillic only in the Go prompt. |
| Planned API is staged in `docs/spec/api-planned.md`, then moved into `api/openapi.yaml` in the same commit | kimi.md:385; qwen.md:319 | **PARTLY** | `api-planned.md:59-60` rule 7 | Both write straight to openapi.yaml and never mention the staging file or the block format; a task list built from either will miss a required step. |
| The error enum is closed (no new value) | qwen.md:70 | **TRUE** | see table 2 | Qwen's own A4 and its §6 are inconsistent with rule 5. |

## 8. Web surfaces and mockups

| Claim | Proposer:line | Verdict | Evidence | Why it matters |
|---|---|---|---|---|
| `TagRows` in TaskProperties.tsx is the row to extend | kimi.md:543; qwen.md:418 | **TRUE** | `web/src/features/task/TaskProperties.tsx:354-444` (export at `:354`), `MAX_TAGS = 10` at `:338` | Real seam; the RFP line range is accurate. |
| Settings «Теги» is `TagsSection.tsx` | both | **TRUE** | `web/src/features/settings/TagsSection.tsx:40-98`; dialog at `:80-94` | A description field fits the existing edit dialog. |
| ru.ts is a typed nested dictionary with flat `errors.<snake_code>` | kimi.md:581-621; qwen.md:440 | **TRUE** | `web/src/i18n/ru.ts:428-461`; `web/src/api/errors.ts:18` | Kimi's keys match; Qwen's `error.aiUnavailable` does not (table 2). |
| `web/mockups/planned/` exists at this commit | qwen.md:444 | **FALSE** | `Test-Path web/mockups/planned` = False, glob empty; RFP §2.7; removed by task 077 (`docs/tasks/077-cycle-web.md:103,118`) | Qwen's UI oracle paths point into a directory that does not exist and that the repo deliberately emptied. |
| New frames are registry entries in `web/mockups/src/frames/` | kimi.md:624 | **TRUE** location, **FALSE** identifiers | `web/mockups/src/frames/registry.ts:22-36`; `registry.test.ts:42` requires ids `^\d{2}-[a-z0-9-]+$` and a row in `docs/design/README.md` §1; existing id e.g. `45-task-tags` (`task-modal.ts:31`) | Kimi's `task-tag-suggestions` / `settings-ai` cannot be registered as written; they need numbers and README rows. |
| Mockup work lives in `web/mockups/planned/ai-tags/*.tsx` | qwen.md:444 | **FALSE** shape | `docs/design/brief.md:1438` (rule 3): a planned override is `web/mockups/planned/src/<product path>`, replacing one `web/src` module; frames stay in the registry | Per-state `.tsx` files under `planned/ai-tags/` are neither frames nor valid overrides. |
| `TelegramSection.tsx` is the Settings-section pattern to copy | qwen.md:422 | **TRUE** | `web/src/features/settings/TelegramSection.tsx` exists | The AI section has a real template. |
| No AI strings or AI frame exist today | both (Q3 baseline) | **TRUE** | no `ai` keys in `ru.ts`; no AI frame in the registry; RFP §2.7 | Every string and frame is new work, as both say. |

## 9. ADR numbering and other repo claims

| Claim | Proposer:line | Verdict | Evidence | Why it matters |
|---|---|---|---|---|
| 0010 is free; 0009 is Agent access | kimi.md:499; qwen.md:72 | **TRUE** | `docs/adr/`: 0001–0008 tracked, `0009-agent-access-mcp.md` present (untracked in this tree); no 0010 | Both may write ADR 0010. At raw `f7bce4a` 0009 is absent; 0010 is still free. |
| No AI code exists; no `internal/ai`/`internal/mcp` | both (implicit) | **TRUE** | glob `internal/{ai,llm,tagsuggest,mcp}` returns nothing | Greenfield seam claims are honest. |
| The only outbound HTTP client is Telegram | kimi.md:95-103; qwen.md:54 | **TRUE** | grep `http.Client` in `internal`: `internal/telegram/api.go:48` plus tests only | A new adapter is genuinely the second outbound path. |
| Phase M is designed, not built | both | **TRUE** | `docs/tasks/README.md:95-97` (080–082 `todo`); no `internal/mcp` | Neither depends on MCP, correctly. |
| `GET/POST/PATCH /tags` | kimi.md:394 | **PARTLY** | `api/openapi.yaml` has `/tags` and `/tags/{tagId}`; PATCH is on the id | Cosmetic, but exact paths matter in a task list. |
| A new ADR for the P-18 key departure is needed | kimi.md:499; qwen.md:410 | **TRUE** | RFP Q1; `docs/spec/architecture.md` A-5/P-18 (env-only secrets) | Both propose ADR 0010 with the same scope. |

ADR files: 0001-single-owner-instance, 0002-completion-via-final-column,
0003-markdown-storage-wysiwyg-editor, 0004-contract-first-openapi, 0005-lan-first-deployment,
0006-plan-date-and-pool-columns, 0007-cycle-data-stays-local, 0008-mockups-as-code, and
0009-agent-access-mcp (untracked in this tree). **0010 is free.**

## 10. Jev claims beyond the RFP (external vendor facts)

Nothing here can be checked offline; "RFP §8.2 status" is the status the Owner's briefing
already assigned on 2026-11-12. Qwen's §15 explicitly "upgrades" them (qwen.md:591).

| Claim | Proposer:line | Verdict | RFP §8.2 status (evidence) | Why it matters |
|---|---|---|---|---|
| Price $0.042/Mtok input, output free; the whole cost table and the 1M-token cap default | qwen.md:74,401,403,473,591 | **UNVERIFIABLE — EXTERNAL** | "Pricing, free tier, quotas, rate limits — **not verified**" (ai-tagging-rfp.md:1151) | Qwen seeds a price setting from it; Kimi keeps prices hypothetical (kimi.md:5,79-80) — Kimi follows RFP §0.3(3), Qwen does not. |
| 64k per request / 32k per question, 262k with long-context header | qwen.md:92,591 | **UNVERIFIABLE — EXTERNAL** | "Maximum state size, per-request limits… **partly verified** (long-context header, no numbers)" (rfp:1154) | The 120-question cap and 7k-token estimate rest on it. |
| No limit on the number of questions | qwen.md:92,591 | **UNVERIFIABLE — EXTERNAL** | per-request limits partly verified; §8.1 only says questions run in parallel (rfp:1138-1139) | Drives the 120-question / chunking / truncation policy. |
| Alias `jev-latest` → `jev-1.14.0` | qwen.md:129,396,591 | **UNVERIFIABLE — EXTERNAL** | §8.1's example response carries `jev-1.13.0` (rfp:1200) | Qwen defaults a settings value to it; Kimi labels `jev-latest` "unverified" (kimi.md:133). |
| "Jev is not trained on customer requests or responses" | qwen.md:586,591 | **UNVERIFIABLE — EXTERNAL** | "Data retention, data region, training-on-customer-data policy — **not verified**" (rfp:1152) | This is the privacy claim the Owner must not accept on trust (G-10). |
| A `noul` question takes `criteria.true/false` | qwen.md:94,110-121,586 | **UNVERIFIABLE — EXTERNAL** | §8.1 gives `instructions`+`criteria` to **choice**; `noul` returns one probability (rfp:1123-1132) | Qwen's entire question builder and Stage-A prompt depend on it. |
| Kimi treats Jev price, model id, question cap, latency as hypothetical/"not verified" | kimi.md:5,50,69,79-80,133,785-790 | **TRUE** compliance | §0.3(3), §8.2 | On the external axis Kimi is the RFP-compliant proposal; Qwen is the one that "upgraded" the status. |

## Top 10 defects that change the verdict on a proposal (ranked)

1. **Qwen's version premise is wrong.** `TaskPatch.version` is required and guards only
   Title/Description (`openapi.yaml:3066`, `architecture.md:227`, `tasks.go:499-502`), and
   sending it does not protect `tagIds`. On the RFP §7.7 question Kimi is right and adds
   `enforceVersion`; Qwen's assumption and sequence misdescribe the repo.
2. **Both pick migration 00017, which is reserved for `agent_tokens`** (phase M, task 081,
   `data-model.md:455,491`). The RFP itself says 00017 — the proposals inherited the trap and
   neither checked the migration order. Renumber to 00018+ or declare a dependency on 081.
3. **Both add new `ErrorCode`s against contract rule 5** (`api-planned.md:48-56`). The phase M
   precedent is one code, Owner-approved in a design task; neither proposal asks for that
   exception, and the RFP's paraphrase of rule 5 hides the ban.
4. **Qwen upgrades unverified vendor facts to "verified"** (`qwen.md:591`): price, context
   sizes, question cap, alias, no-training policy. RFP §0.3(3) and §8.2 forbid building on
   them; Kimi keeps them hypothetical. This is the clearest "does it follow the briefing" split.
5. **Qwen's ru.ts keys are the wrong shape** (`error.aiUnavailable` vs `errors.<code>`,
   `errors.ts:18`, `ru.ts:428-461`): the new codes would fail the typed `t()` or render no
   message. Kimi's keys are correct.
6. **Qwen's mockup deliverable is malformed**: `web/mockups/planned/` does not exist and the
   override rule is `planned/src/<product path>` (brief §14 rule 3); new frames belong in the
   `src/frames/` registry. Kimi puts frames in the right place but uses ids that violate
   `registry.test.ts:42` (`NN-slug`) and the README frame table.
7. **Qwen's DDL violates the schema conventions** (SQL length CHECK, missing boolean CHECKs;
   `data-model.md:10,12`), so it cannot be copied verbatim from data-model.md as the rules
   require; Kimi's description ALTER follows them.
8. **Qwen's "real seed request" maps the seed Tag ids wrong** (`t_1`=дом where id 1 is
   `выходной`, etc.; `seed.go:323`, `design/README.md:165`). It is not a usable golden
   fixture; Kimi's is correct.
9. **Neither proposal stages its API blocks in `docs/spec/api-planned.md` first** (rule 7) and
   neither writes the rule-2/rule-3 machinery for the write-only key and "Always sent" fields
   — both contract deltas are systematically under-specified.
10. **Both assume a catalog revision/fingerprint exists or is free**; it does not
    (`internal` grep: only the auth password fingerprint, and `planstore.Inputs` has no
    hash/version). Kimi hedges and names `planstore.Load`; Qwen claims "without a DB handle"
    and omits the loader, which is where a `*store.Queries` is actually needed.

*Per-table verdict counts: TRUE dominates Kimi (repo-fact claims hold), Qwen is right on
settings one-row, runes, ADR 0010, TagsInput orphan, Telegram error precedent, and honest
about not reading the repo (qwen.md:5, 581); its repo errors are version handling, seed ids,
DDL conventions, ru.ts keys and mockup paths.*
