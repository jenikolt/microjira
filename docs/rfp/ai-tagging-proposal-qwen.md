# Architecture proposal — AI-assisted Tagging for microjira

**Author:** AI architect (proposal only, no code, no repo edits) · **Target:** `microjira@f7bce4a`, branch `docs/agent-access` · **RFP:** v2, 2026-11-12 · **Date:** 2026-11-13

*Source-of-truth note (§0.3): I had the RFP only, not the repository. Every `P-n` / `A-n` / path citation below is a citation of the RFP's quote of that source. Where the spec or code at HEAD disagrees, the spec/code wins and this proposal must be corrected before implementation. §15 lists the checks.*

---

## 1. Recommendation in five lines

1. **Stage A = Jev Noul-per-Tag, one synchronous request** (`A1`), behind `ai.Classifier`; **Stage B = general LLM over HTTP** behind `ai.Proposer` (Q4); **B5 name-matching ships first as the `local` engine** and stays as the explicit offline fallback.
2. **Three new operations only**: `POST /tasks/{id}/tag-suggestions`, `POST /tasks/{id}/tag-proposals`, `POST /settings/ai/key-test`; key set/clear rides the existing `PATCH /settings`; **every Tag write stays `createTag` → `updateTask`** (C18, G-6).
3. **Nothing is stored about suggestions** (Q3). Two new tables only: `ai_credentials` (AES-256-GCM ciphertext, env-supplied key) and `ai_usage` (monthly token aggregates for Q8), plus `tags.description` (Q2) and ~14 `settings` columns.
4. **Failure is boring**: feature off by default (Q10), 1.7 s server deadline, no automatic retry in the request path, circuit breaker, one of four machine codes, manual Tag editing untouched (G-4, N4, N5).
5. **Cost is ~3 cents/month** for a 20-Tag catalog at 30 Tasks/day at the verified Jev price; the first three rollout steps are: (a) migration 00017 + Settings/key vault + ADR 0010, (b) the suggestion operation with the `local` engine and the full UI state set, (c) the Jev adapter + budget guard.

### 1.1 Variant matrix (§10.2, mandatory)

| Criterion | **V1 — Jev Noul-per-Tag (recommended)** | V2 — Jev Choice + companion Noul, 2 passes | V3 — one general LLM for A+B (B2) |
|---|---|---|---|
| Model shape | N Nouls + `fits_any`, 1 request | Choice(≤255) + Noul, then Nouls for the rest | JSON-schema chat completion |
| Quality on fixed set | best expected multi-label; **to be measured** (§11) | same model, but pass-2 truncation loses recall | good names, weak multi-label ranking |
| Calibration | native probability per Tag; bands from p | Choice `confidence` = distribution concentration, not P(correct) (§8.1) | self-reported confidence, unusable for bands |
| Latency p95 | 1 round trip; target ≤1.2 s, hard 1.7 s | 2 round trips ⇒ ~2×; risks Q9 | 2–8 s ⇒ breaks Q9 for Stage A |
| Cost / Task; month (20 Tags, 30/day, 22 d) | $0.000051; **$0.034** | ~0.6× tokens, but 2 calls | ~$0.0008–0.002; $0.5–1.3 |
| Privacy surface | Title (+opt-in Description) + Tag names/descriptions | identical | identical + longer prompt |
| Offline behaviour | `local` engine + manual Tags | same | same |
| Setup cost here | 3 ops, 2 tables, 1 column, ~14 settings, 1 adapter | same + beam logic + 2× latency tests | 1 adapter, but Stage A bands are fiction |
| Maintenance when Tags change | catalog rebuilt per call, no retrain | same | same |
| Failure modes | 429/5xx/timeout/malformed → 4 codes, breaker | + partial pass-2 failure | + JSON repair loop, cost spikes |
| **Verdict** | **ship it** | keep as a >240-Tag escape hatch | **use for Stage B only** (Q4) |

*B5 (baseline) is not a competing variant: it is the `local` engine inside V1 (Phase 1) and the named fallback. B1/B3/B4 are rejected in §13.*

### 1.2 Component diagram (§10.3)

```
web/src/features/task/TagSuggestions.tsx ──┐   web/src/features/settings/AiSection.tsx
        (orval hooks, same-origin)         │            (write-only key, test, toggle)
───────────────────────────────────────────┼──────────────────────────────────────────
internal/httpapi/ai.go  ── strict server ──┘   internal/httpapi/settings.go (extended)
        │                                             │
        ▼                                             ▼
internal/ai/            (orchestrator: no HTTP, no SQL of its own)
  catalog.go   builds the closed set  ← store.ListTagsForAI (whitelist, no Cycle)
  state.go     builds {title[,description]}   ← tasks row
  questions.go Noul prompt builder            → typesafe adapter
  bands.go     probability → act/ask/weak     (pure)
  suitfilter.go filters suggestions           → internal/planning.Suit (pure, §4.3)
  validate.go  new-Tag name checks            → store name_key lookup
  budget.go    month key + token guard        → store ai_usage (clock.Clock, A-9)
  vault.go     AES-GCM seal/open              → store ai_credentials + config env key
        │
        ├── internal/ai/typesafe   Classifier adapter (net/http, ProxyFromEnvironment)
        ├── internal/ai/llm        Proposer  adapter (net/http, JSON schema)
        ├── internal/ai/local      B5 deterministic engine (no I/O)
        └── internal/aitest        FakeClassifier / FakeProposer (C20, N7)
internal/app/app.go wires them; NO new background loop, NO new outbound path at startup.
```

---

## 2. Assumptions (one line each, with the falsifying check)

| # | Assumption | Check that would falsify it |
|---|---|---|
| A1 | `settings` is one row `id=1` and is read per request, so a toggle takes effect without restart (R-7). | read `internal/httpapi/settings.go` + `queries/settings.sql` |
| A2 | `TaskPatch` carries an optional `version` used for Title/Description only (RFP §7.7). | read `api/openapi.yaml` `TaskPatch`, `internal/httpapi/tasks.go` |
| A3 | Tag name length 1–40 counts runes, not bytes. | `internal/httpapi/tags.go` validation + a 40-Cyrillic-char test |
| A4 | `ErrorCode` is a closed generated enum; adding a value regenerates 3 trees (§6.6). | `go tool task gen && git status` |
| A5 | `planning.Suit` and `Calendar` are pure and callable from a new package without a DB handle. | RFP §4 quotes; `go doc ./internal/planning` |
| A6 | The next free ADR number is 0010 (0009 = agent access). | `ls docs/adr` |
| A7 | `MICROJIRA_AI_SECRET_KEY` fits the existing `secret()` env helper (NAME / NAME_FILE). | `internal/config/config.go` |
| A8 | Jev input price $0.042/Mtok, output free — **verified 2026-11-13** at `docs.typesafe.ai/models` [[3]]. | vendor price page changes |
| A9 | Russian text ≈2.5 chars/token for budgeting (my heuristic, not a vendor fact). | compare `usage.input_tokens` on 20 real calls |
| A10 | Stage B provider speaks OpenAI-compatible `chat/completions` with `response_format: json_schema`. | one live smoke call; adapter has a plain-JSON fallback |
| A11 | Owner's Instance can reach `api.typesafe.ai` (service is US-West based; early access) [[1]]. | `curl` from the NAS; measure RTT |
| A12 | 120 owner-labelled Tasks is an achievable evaluation set (A.2). | Owner agrees (open question 6) |

---

## 3. Stage A design

### 3.1 Where it runs

Synchronous REST operation `POST /api/v1/tasks/{id}/tag-suggestions` (option 1 in §6.2). **D8 = sync**: one model round trip inside the Q9 budget; no queue, no outbox, no marker table (§6.3 says none exists, Q3 forbids storing results). Asynchrony, where needed (on-create, Q6), lives **in the browser**, not in the server — see §3.7.

Budget: server per-attempt deadline **1700 ms**, handler deadline **1900 ms**, browser `AbortController` **2500 ms** (Q9 wants a client timeout above 2 s). **Zero automatic retries in this path** (a retry doubles both latency and spend, C15). `Retry-After` from a 429 is surfaced to the Owner as `retryAfterSeconds`, and the retry button is disabled until it expires.

### 3.2 Question set: N Nouls + one companion `fits_any`

Choice picks one option; Tags are a set (§8.3). Nouls give one calibrated probability per Tag, multi-label directly, and "nothing fits" is `max p < floor`. Verified: **there is no vendor limit on the number of questions**, only context limits (64k/request, 32k/question) [[3]] — so my cap is a latency/token policy, not an API constraint.

- One Noul per Tag: `instructions` = fit statement; `criteria.true` / `criteria.false` = the Owner's Tag description split (the `criteria` object is verified in the API reference [[13]]).
- One `fits_any` Noul as the companion "none of the above" signal (§8.1).
- Question ids are `t_<tagId>` — the model never invents an id, and the server maps answers back by id (F2).
- **Catalog policy**: all Tags, ordered `name_key`; soft cap **120 questions/request**; 121–240 Tags → 2 parallel requests; >240 → keep the 240 with the highest `task_count`, set `catalogTruncated: true` (V2 becomes the escape hatch). Estimated worst case 120×~58 tok ≈ 7k input, far under 64k [[3]].

### 3.3 Real request for a seed Task (A.1: «Починить кран на кухне», Tags `дом`)

```json
POST https://api.typesafe.ai/v1/systemone
Authorization: Bearer <decrypted key, never logged>
{
  "model": "jev-latest",
  "state": { "title": "Починить кран на кухне" },
  "questions": {
    "t_1": { "type": "noul",
      "instructions": "This Task should carry the Tag «дом».",
      "criteria": { "true": "Work in the Owner's flat in town: repairs, cleaning, bills, groceries.",
                    "false": "Work at the country house, paid work, or health appointments." } },
    "t_2": { "type": "noul", "instructions": "This Task should carry the Tag «работа».",
      "criteria": { "true": "Paid work for clients or the employer.", "false": "Personal chores." } },
    "t_4": { "type": "noul", "instructions": "This Task should carry the Tag «дача».",
      "criteria": { "true": "Work at the country house: garden, repairs, trips there.",
                    "false": "Work in the town flat." } },
    "t_7": { "type": "noul", "instructions": "This Task should carry the Tag «тяжёлое»." },
    "fits_any": { "type": "noul",
      "instructions": "At least one Tag in this catalog describes this Task.",
      "criteria": { "true": "The Task clearly belongs to one or more listed Tags.",
                    "false": "No listed Tag describes this Task." } }
  }
}
```

Tags with no description (Q2 nullable) get `instructions` only — **no invented semantics**. `defaultImportance` is appended as `Default importance: high.` when set (D5), with a fixed preamble instruction that fit is topical, not importance-based. Response (verified shape [[13]]):

```json
{ "model": "jev-1.14.0",
  "answers": { "t_1": {"type":"noul","noul":0.94}, "t_2": {"type":"noul","noul":0.03},
               "t_4": {"type":"noul","noul":0.31}, "t_7": {"type":"noul","noul":0.42},
               "fits_any": {"type":"noul","noul":0.97} },
  "usage": { "input_tokens": 402, "output_tokens": 12 } }
```

### 3.4 Thresholds and bands (F6; initial values, tuned in Phase 4)

| Band | Probability | Owner sees | Behaviour |
|---|---|---|---|
| **act** | p ≥ 0.70 | «Подходит» | included in «Принять всё» (still one click, C19) |
| **ask** | 0.45 ≤ p < 0.70 | «Возможно» | per-row «Принять» only |
| **weak** | 0.30 ≤ p < 0.45 | «Слабое совпадение» | shown last, collapsed under «Ещё N» |
| drop | p < 0.30 | — | not returned |

Vendor guidance is act >0.7 / do-not-act <0.3 (§8.1); the 0.30–0.70 middle gets its own two visible outcomes. **Noul returns no `confidence` field** [[13]] — so the API exposes `probability` + `band`, never a fabricated confidence number. `nothingFits = (max p < 0.30) OR (fits_any < 0.30)`. Stage B is offered when `nothingFits` **or** no act-band row exists **or** `fits_any < 0.50` (F7/F8: offer, never auto-run).

Ordering: probability desc, then `name_key` (deterministic tiebreak). Cap: `min(10, 10 − len(currentTagIds))` (F2, P-23). Tags already on the Task are **input but never output** (F4).

### 3.5 Suit (F3) — the server **filters**, never rejects the request

For each candidate `T`: build `current ∪ {T}` and call `planning.Suit` (§4.3) against (a) the Task's Plan date Tags if `planDate != nil`, and (b) each of the next 14 local dates from **Day rules only**. Any `Missing`/`Incompatible` ⇒ drop the candidate, increment `filteredCount` with machine reason `breaks_plan_date` / `incompatible_tag`. Result: **false-bind rate = 0 by construction** (A.3), and the Owner sees «Скрыто: N — не подходят по тегам дат». Date Tags are computed locally and **never sent** (C12).

This filter constrains the *suggestion list* only. The write path is unchanged `updateTask` (C18); if the Owner later changes Day rules, the existing Conflict machinery handles it (P-24, §2.4 `plan_conflicts`).

### 3.6 Sequence diagram (§10.3)

```
Owner   Browser(SPA)        Go /api/v1            internal/ai            Jev
  │ click «Предложить теги»    │                      │                    │
  ├──────────►│ POST tag-suggestions {includeDescription:false, taskVersion:7}
  │           ├─────────────────►│ session+CSRF (C17) │                    │
  │           │                  ├─ off/no-key? ──► 409 ai_unavailable (0 calls)
  │           │                  ├─ budget/concurrency/breaker check       │
  │           │                  ├──────────────────►│ catalog+state (whitelist)
  │           │                  │                   ├── POST /v1/systemone ──►│
  │           │                  │                   │◄── answers+usage ───────┤
  │           │                  │◄─ bands+Suit filter+usage ─┤ (1.7s deadline)
  │           │◄─ 200 TagSuggestionSet (nothing persisted, Q3) │
  │  sees rows: name • band • Принять / Убрать                  │
  ├─ «Принять» ─►│ GET /tasks/{id} (freshest) → union ≤10 → PATCH {tagIds, version}
  │              ├─────────────────►│ writeTaskTags (§5.2), version++ , no AI involved
  │              │◄─ 200 Task ── invalidate tasks/board/plan queries ─► Tags feed Suit/Importance
```

### 3.7 Triggers, freshness, staleness (D7, §7.7, R-8)

- **On demand** from the Task modal (default).
- **On create** behind `aiOnCreateEnabled` (Q6): `createTask` returns first, unchanged (R-6, P-4); the SPA then fires the same operation in a background mutation and shows a notification «Предложить теги для «…»» → opens the modal with the result. If the tab closes, the answer is simply lost — no server state, Q3 intact.
- **No automatic re-run** on Title/Description/catalog/Day-rule edits. Instead the panel marks itself stale (`catalogFingerprint` or `taskVersion` changed) and shows «Обновить предложения». No full-catalog sweep (D9 deferred, §10).
- **Stale answer**: the response echoes `taskVersion` + `catalogFingerprint`. Accept always re-reads the Task and unions with the *current* `tagIds`, so a stale answer can never overwrite newer Tags (§7.5 "stale"). Tags whose id disappeared are dropped client-side; `updateTask` would 404 anyway (§5.3).

### 3.8 Privacy data-flow diagram (§10.3, C12/G-3)

```
INSIDE the Instance                          │ LEAVES the Instance (HTTPS, Go process only)
tasks.title ────────────── whitelist ────────┼──► state.title            (always)
tasks.description ── opt-in checkbox ────────┼──► state.description      (only if Owner ticked, ≤2000 chars)
tags.name, tags.description, default_imp ────┼──► questions.t_<id>.{instructions,criteria}
Authorization: Bearer key (from vault) ──────┼──► header only
─────────────────────────────────────────────┼─────────────────────────────────────────────
settings.cycle_*, cycle_periods,             │ ✗ never (ADR 0007 / C12)
predictedTagIds, Cycle date Tags             │ ✗ never
day_rules, capacity, plan dates, Suit result │ ✗ never (used locally only)
task ids, project names, attachments,        │ ✗ never
time_entries, deadline, estimate             │ ✗ never
logs: requestId, taskId, tagCount, ms, code, │ ✗ no key, no prompt, no Description (C14, N3)
      tokens, model                          │
```

Enforcement is a **whitelist builder**, not a blacklist: `catalog.go` uses a new `ListTagsForAI` query selecting only `id, name, description, default_importance` (no join to `settings`, unlike `ListTags` in §5.2), and `state.go` constructs a fresh 2-field struct — it never marshals a `Task` or `Settings` value. Test: with a Cycle mapping configured, the captured payload must be **byte-identical** to the run without it (§11).

---

## 4. Stage B design

**Trigger (F8):** only after `nothingFits` / no act-band row, or an explicit Owner click «Предложить новый тег». Separate operation, separate provider (Q4), separate latency budget.

**Prompt (verbatim, `internal/ai/llm/prompt.go`; Cyrillic is fine here — the ban is only in `openapi.yaml`, C10):**

```
SYSTEM:
Ты помогаешь владельцу персонального трекера задач придумывать короткие теги.
Тег — это глобальная метка на задачах, а не категория проекта и не статус.
Верни строго JSON по схеме. Никакого текста вне JSON.
Правила:
1) 1–5 тегов, каждый 1–40 символов, в нижнем регистре, существительное в именительном падеже.
2) Тег должен быть переиспользуемым: под него должны подходить и другие задачи владельца.
3) Не повторяй и не перефразируй существующие теги (список ниже).
4) Не предлагай тег, противоречащий текущим тегам задачи или их несовместимостям.
5) reason — одна фраза до 80 символов, по-русски, почему тег подходит этой задаче.
6) Не выдумывай факты о задаче: опирайся только на текст ниже.

USER:
Задача: «{{.Title}}»
{{if .Description}}Описание: «{{.Description}}»{{end}}
Текущие теги задачи: {{.CurrentTagNames}}
Несовместимости текущих тегов: {{.IncompatiblePairs}}
Существующие теги (не повторять): {{.CatalogNames}}
Заголовок — единственное описание сути задачи; если данных мало, предложи 1 тег.
```

**Output JSON schema** (sent as `response_format: json_schema`, `strict: true`; A10):

```json
{"type":"object","additionalProperties":false,"required":["tags"],
 "properties":{"tags":{"type":"array","minItems":1,"maxItems":5,
   "items":{"type":"object","additionalProperties":false,"required":["name","reason"],
     "properties":{"name":{"type":"string","minLength":1,"maxLength":40},
                   "reason":{"type":"string","minLength":1,"maxLength":120}}}}}}
```

**Server validation (F9/F10), in order, each drop carries a machine reason:**

| Check | Rule | Reason code |
|---|---|---|
| shape | JSON parses, ≤5 items, strings only; strip control chars/markdown | `malformed` → `ai_error` if nothing survives |
| length | trim, 1–40 runes (P-23, A3) | `too_long` / `empty` |
| uniqueness | `name_key` case-fold vs catalog **and** within the answer (F9) | `duplicate_name` |
| near-duplicate | B5 normalized-token match against existing names (e.g. «спортзал» vs «спорт») | `similar_name` |
| Suit | **structurally safe**: a brand-new Tag has no Day rule and no incompatibilities, so it is non-binding and cannot change `Suit` (§4.3). The server asserts this invariant instead of pretending to detect semantics. | — |
| incompatibility | the prompt receives the directed pairs; the server cannot judge synonyms — the Owner sees the reason and the catalog and decides (C19) | residual risk R-4 in §13 |

**Accept path (F11, Q5):** one click «Создать и принять» → `createTag({name})` → re-read Task → `updateTask({tagIds: current ∪ {newId}, version})`. **No new write endpoint** (C18). Failure between the two writes:

- `createTag` fails (409 duplicate / validation) → row stays a proposal, message from the existing field code; nothing created.
- `createTag` succeeds, `updateTask` fails (version conflict, archived, 404) → the Tag exists globally, unattached. The row switches to **«Тег создан, но не прикреплён»** with «Прикрепить» (retries `updateTask` only) and «Удалить тег» (`deleteTag`, offered only while `taskCount == 0`). **No automatic compensating delete** — that would be a write without an Owner action (C19) and could race. This is exactly the residue today's `TagsInput` Enter-creates already produces (§5.5).
- F12: a *rejected* proposal leaves **no row anywhere** (Q3). The only possible residue is the orphan Tag above, visible in Settings «Теги» with `taskCount = 0`.

**Latency tension, named not hidden:** Q9 sets 2 s p95 "for one Task". A generative call cannot honestly promise that. Design: server deadline **8 s**, browser abort **10 s**, target p95 ≤4 s, cancellable spinner, modal fully usable. This is a *deliberate, flagged* deviation for Stage B only → **open question 1** (§14). Stage A never inherits it.

---

## 5. Data model delta

`internal/db/migrations/00017_ai_tagging.sql` (goose, forward-only, embedded; DDL copied verbatim into `docs/spec/data-model.md`, §5.1):

```sql
-- +goose Up
ALTER TABLE tags ADD COLUMN description TEXT
  CHECK (description IS NULL OR length(description) <= 200);          -- Q2, F16

CREATE TABLE ai_credentials (                                          -- Q1, R-1
  slot       TEXT PRIMARY KEY CHECK (slot IN ('stage_a','stage_b')),
  ciphertext BLOB NOT NULL,            -- AES-256-GCM sealed key
  nonce      BLOB NOT NULL,
  last4      TEXT NOT NULL,            -- the only part ever returned
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE TABLE ai_usage (                                                -- Q8, F15
  month         TEXT    NOT NULL,      -- 'YYYY-MM' in the Owner time zone (A-9, C11)
  slot          TEXT    NOT NULL CHECK (slot IN ('stage_a','stage_b')),
  calls         INTEGER NOT NULL DEFAULT 0,
  input_tokens  INTEGER NOT NULL DEFAULT 0,
  output_tokens INTEGER NOT NULL DEFAULT 0,
  cost_micros   INTEGER NOT NULL DEFAULT 0,   -- 0 when no price is configured
  updated_at    INTEGER NOT NULL,
  PRIMARY KEY (month, slot)
);

ALTER TABLE settings ADD COLUMN ai_enabled            INTEGER NOT NULL DEFAULT 0;
ALTER TABLE settings ADD COLUMN ai_stage_a_provider   TEXT    NOT NULL DEFAULT 'local';
ALTER TABLE settings ADD COLUMN ai_stage_a_model      TEXT    NOT NULL DEFAULT 'jev-latest';
ALTER TABLE settings ADD COLUMN ai_stage_b_base_url   TEXT    NOT NULL DEFAULT '';
ALTER TABLE settings ADD COLUMN ai_stage_b_model      TEXT    NOT NULL DEFAULT '';
ALTER TABLE settings ADD COLUMN ai_stage_b_billing    TEXT    NOT NULL DEFAULT 'metered'
  CHECK (ai_stage_b_billing IN ('metered','subscription'));
ALTER TABLE settings ADD COLUMN ai_threshold_act      REAL    NOT NULL DEFAULT 0.70;
ALTER TABLE settings ADD COLUMN ai_threshold_ask      REAL    NOT NULL DEFAULT 0.45;
ALTER TABLE settings ADD COLUMN ai_on_create_enabled  INTEGER NOT NULL DEFAULT 0;
ALTER TABLE settings ADD COLUMN ai_monthly_token_cap  INTEGER NOT NULL DEFAULT 1000000;
ALTER TABLE settings ADD COLUMN ai_monthly_budget_micros INTEGER NOT NULL DEFAULT 1000000;
ALTER TABLE settings ADD COLUMN ai_price_input_per_mtok_micros  INTEGER NOT NULL DEFAULT 42000;
ALTER TABLE settings ADD COLUMN ai_price_output_per_mtok_micros INTEGER NOT NULL DEFAULT 0;
ALTER TABLE settings ADD COLUMN ai_description_max_chars INTEGER NOT NULL DEFAULT 2000;
```

- **No suggestion table, no accept/event table, no source column on `task_tags`** (Q3, D6). `task_tags`, `tag_incompatibilities`, `tasks` are **unchanged**.
- **No new indexes**: `ai_usage` is ≤24 rows, `ai_credentials` ≤2 rows; the catalog query already orders by `name_key`.
- **Existing rows**: `tags.description = NULL` → criteria fall back to the name; `settings` row `id=1` gets `ai_enabled=0`, provider `local` → the feature is invisible until the Owner acts (Q10, N14).
- **Retention**: `ai_usage` older than 12 months deleted on the first call of a new month. Aggregates only — no text, so backups (C13) gain nothing personal.
- **Seed**: `docs/spec/seed.md` gains the 8 Tag descriptions (Q2); expected derived values in §4.6 do not change (descriptions affect no planning rule).

---

## 6. API delta

Three operations, four error codes, all through `api/openapi.yaml` → `oapi-codegen` + `orval` (C7, G-1). English only in the spec (C10).

```yaml
/api/v1/tasks/{id}/tag-suggestions:
  post:
    operationId: suggestTaskTags
    requestBody:
      content: {application/json: {schema: {
        type: object, required: [taskVersion],
        properties: {
          taskVersion: {type: integer, format: int64},
          includeDescription: {type: boolean, default: false}   # Q7, per request, never stored
        }}}}
    responses:
      '200': {content: {application/json: {schema: {$ref: '#/components/schemas/TagSuggestionSet'}}}}
      '404': not_found | '409': ai_unavailable, version_conflict | '429': ai_rate_limited, ai_budget_exceeded
      '502': ai_error

/api/v1/tasks/{id}/tag-proposals:      # Stage B, same request schema
  post: {operationId: proposeTaskTags, responses: {'200': NewTagProposalSet, ...same codes}}

/api/v1/settings/ai/key-test:
  post:
    operationId: testAiKey
    requestBody: {slot: {type: string, enum: [stage_a, stage_b]}}
    responses: {'200': AiKeyTestResult}   # never an error: status is data
```

```yaml
TagSuggestionSet:
  required: [taskVersion, catalogFingerprint, engine, model, fitsAnyProbability, nothingFits,
             suggestions, filteredCount, filteredReasons, catalogTruncated, usage, elapsedMs]
  properties:
    engine: {type: string, enum: [typesafe, local]}
    model: {type: string}                       # '' for local
    suggestions:
      type: array, maxItems: 10
      items: {required: [tagId, probability, band],
              properties: {tagId: int64, probability: number, band: {enum: [act, ask, weak]}}}
    filteredReasons: {type: array, items: {enum: [breaks_plan_date, incompatible_tag]}}
    usage: {inputTokens: int, outputTokens: int}
NewTagProposalSet:
  required: [taskVersion, proposals, dropped, model, usage, elapsedMs]
  proposals: {items: {name: string, reason: string}, maxItems: 5}   # reason is DATA, not UI copy (C8)
  dropped:   {items: {reasonCode: {enum: [too_long, empty, duplicate_name, similar_name]}}}
AiKeyTestResult:
  required: [status, latencyMs]
  status: {enum: [ok, invalid_key, unreachable, unsupported_model, not_configured, encryption_unavailable]}
Settings (added, always sent):
  aiEnabled, aiStageAProvider, aiStageAModel, aiStageBBaseUrl, aiStageBModel, aiStageBBilling,
  aiThresholdAct, aiThresholdAsk, aiOnCreateEnabled, aiMonthlyTokenCap, aiMonthlyBudgetMicros,
  aiPriceInputPerMtokMicros, aiPriceOutputPerMtokMicros, aiDescriptionMaxChars,
  aiKeyConfigured, aiKeyLast4, aiStageBKeyConfigured, aiStageBKeyLast4, aiEncryptionReady,
  aiUsage: {month, calls, inputTokens, outputTokens, costMicros|null}
SettingsPatch (added, WRITE-ONLY, never in any response):
  aiKey: {type: string, nullable: true}        # absent = unchanged; null/"" = clear
  aiStageBKey: {type: string, nullable: true}
Tag / TagCreate / TagPatch: + description {type: string, nullable: true, maxLength: 200}
```

| New ErrorCode | HTTP | ru.ts key | Why not reuse |
|---|---|---|---|
| `ai_unavailable` | 409 | `error.aiUnavailable` | off / no key / undecryptable key; `telegram_error` would lie about the service |
| `ai_error` | 502 | `error.aiError` | mirrors `telegram_error` (§6.4) for timeout/5xx/malformed |
| `ai_rate_limited` | 429 | `error.aiRateLimited` | carries `retryAfterSeconds` like `too_many_attempts`, different cause |
| `ai_budget_exceeded` | 429 | `error.aiBudgetExceeded` | Q8 needs a distinct, non-retryable-now message |

Generated types: `SuggestTaskTagsRequest/Response`, `ProposeTaskTagsRequest/Response`, `TestAiKeyRequest/Response`, `TagSuggestionSet`, `NewTagProposalSet`, `AiKeyTestResult`, `AiUsage`, 4 enum constants + the orval hooks `useSuggestTaskTags`, `useProposeTaskTags`, `useTestAiKey`. Accept reuses `useCreateTag` / `useUpdateTask` — **no new write operation** (G-6).

---

## 7. Settings and secrets

| Key | Default | Storage | Notes |
|---|---|---|---|
| `aiEnabled` | **false** | settings | Q10 master switch = rollback; off ⇒ 0 calls, key never read (N14) |
| `aiStageAProvider` | `local` | settings | `local` (B5) \| `typesafe` |
| `aiStageAModel` | `jev-latest` | settings | alias verified → `jev-1.14.0` [[3]] |
| `aiStageBBaseUrl` / `aiStageBModel` | `''` / `''` | settings | empty ⇒ Stage B hidden (Q4) |
| `aiStageBBilling` | `metered` | settings | `subscription` ⇒ money/token guard off (Q8, acceptance §7.10) |
| `aiThresholdAct` / `aiThresholdAsk` | 0.70 / 0.45 | settings | floor 0.30 is a constant, not a knob |
| `aiOnCreateEnabled` | false | settings | Q6 |
| `aiMonthlyTokenCap` | 1 000 000 | settings | always enforced for metered (≈$0.042 at the verified price) |
| `aiMonthlyBudgetMicros` | 1 000 000 ($1.00) | settings | enforced only when prices are configured |
| `aiPriceInputPerMtokMicros` / `…Output…` | 42000 / 0 | settings | seeded from the **verified** Jev price [[3]]; Owner-editable; a price change applies to *future* calls only, past `cost_micros` stays as recorded (R-5) |
| `aiDescriptionMaxChars` | 2000 | settings | truncation cap for the Q7 opt-in |
| `MICROJIRA_AI_SECRET_KEY(_FILE)` | — | **env** | 32-byte base64 AES key; infrastructure secret, stays env-only (A-5) |
| model keys | — | `ai_credentials` | ciphertext only |

**Key lifecycle (Q1, R-2, G-11).** `PATCH /settings {aiKey}` → requires `aiEncryptionReady`, else `validation_failed` on field `aiKey` with code `encryption_unavailable`; seal with AES-256-GCM (fresh 12-byte nonce, AAD = slot name), store ciphertext + nonce + last4. `GET /settings` returns **only** `aiKeyConfigured` + `aiKeyLast4` — this is the write-only pattern the codebase lacks (R-2); unlike the Agent token (P-30) the value is **never shown, not even once**. «Проверить ключ» → `POST /settings/ai/key-test` sends one tiny Noul (`state: "ping"`, 1 question, ~15 tokens, <$0.000001) and returns `status` + `latencyMs` + concrete model. «Удалить ключ» → `PATCH {aiKey: null}` deletes the row **and sets `aiEnabled = false`** in the same transaction. Decryption happens per call, in memory, no cache ⇒ R-7 satisfied (no restart), and a cleared key is effective immediately.

**Backup mitigation (R-1, C4b, N13) — chosen: encryption, not accepted risk.** Backups (P-21, 7 unencrypted daily copies) contain ciphertext + nonce only; the AES key lives in systemd/compose env, **outside the data directory and outside every backup**. `ADR 0010 — AI model key in the database` records the P-18 departure, the scheme, the residual risk (an attacker with both the backup and the env key wins), and the recovery rule: **env key lost or rotated ⇒ GCM open fails ⇒ treated as "no key"**, feature says unavailable, Owner re-enters the key. README gains one paragraph. A test greps the whole test log for the sentinel key string (§11).

---

## 8. UI delta

| Surface | Change |
|---|---|
| **Task modal, row «Теги»** (§5.5) | below the existing `TagsInput`, a bordered panel «Предложения» — **never chips inside the input** (a suggestion must not look applied, §7.5). Rows: Tag name • band text • «Принять» / «Убрать»; footer «Принять всё» (act band only, disabled when empty) + «Предложить новый тег». Header carries «Отправить описание задачи» (unchecked) and «Показать, что уйдёт» → a preview listing exactly `title` (+ first 2000 chars of Description when ticked). Choice: **per-row accept + accept-all** (Q5), because one accept = one `updateTask` and the Owner keeps granular control (C19). |
| **New Task dialog** | unchanged; suggestion fires *after* create when `aiOnCreateEnabled` (Q6, R-6) |
| **Card / Board filter / Plan page / Telegram** | **no change** in v0 (P-23 has no Tag color; A-11 keeps Tags out of Telegram; D9 deferred) |
| **Settings «Теги»** | + «Описание» textarea, 0–200 chars, counter |
| **Settings «ИИ»** (new `AiSection.tsx`, pattern of `TelegramSection.tsx`) | toggle, provider/model, key field (write-only, «Ключ задан …1234»), «Проверить ключ», «Удалить ключ», thresholds, budget + usage line, on-create flag |

**Every state of §7.5:**

| State | Owner sees |
|---|---|
| idle | «Предложить теги» button (absent when `aiEnabled = false`) |
| loading | spinner in the panel + «Подбираем теги…»; modal edits, save and close stay live |
| result | ≤10 rows, band as **text**, accept/dismiss |
| no-fit | «Ни один существующий тег не подходит.» + «Предложить новый тег» |
| new Tag | name marked «Новый тег», reason line, «Создать и принять» |
| low confidence | «Возможно» / «Слабое совпадение» text, weak rows collapsed |
| error | one sentence + «Повторить»; Task save unaffected |
| offline / no key | «Предложения недоступны: нет связи с моделью» / «…ключ не задан» + «Подобрать по названию» (B5, local, free) |
| stale | «Задача изменилась. Обновить предложения»; accept re-reads and unions |
| archived | no panel, no button |
| >10 Tags | «У задачи уже 10 тегов», accept disabled |

**ru.ts additions (proposed):** `ai.suggest` «Предложить теги» · `ai.suggesting` «Подбираем теги…» · `ai.title` «Предложения» · `ai.accept` «Принять» · `ai.acceptAll` «Принять всё» · `ai.dismiss` «Убрать» · `ai.bandAct` «Подходит» · `ai.bandAsk` «Возможно» · `ai.bandWeak` «Слабое совпадение» · `ai.more` «Ещё {count}» · `ai.nothingFits` «Ни один существующий тег не подходит.» · `ai.proposeNew` «Предложить новый тег» · `ai.proposingNew` «Придумываем теги…» · `ai.newTag` «Новый тег» · `ai.createAndAccept` «Создать и принять» · `ai.includeDescription` «Отправить описание задачи» · `ai.preview` «Показать, что уйдёт» · `ai.filtered` «Скрыто: {count} — не подходят по тегам дат» · `ai.truncated` «Показаны не все теги: каталог слишком большой» · `ai.stale` «Задача изменилась. Обновить предложения» · `ai.limit` «У задачи уже 10 тегов» · `ai.createdNotAttached` «Тег создан, но не прикреплён к задаче» · `ai.attach` «Прикрепить» · `ai.local` «Подобрать по названию» · `ai.error` «Не удалось получить предложения» · `ai.retry` «Повторить» · `ai.noKey` «Предложения недоступны: ключ не задан» · `ai.offline` «Предложения недоступны: нет связи с моделью» · `ai.settings.*` (title «ИИ-подсказки тегов», enable, key, keySet «Ключ задан …{last4}», keyTest «Проверить ключ», keyClear «Удалить ключ», keyOk «Ключ работает: {model}, {ms} мс», keyBad «Ключ не принят моделью», budget, usage «{month}: {tokens} токенов, {calls} запросов», onCreate, encryptionMissing «Задайте MICROJIRA_AI_SECRET_KEY, чтобы хранить ключ») · 4 `error.*` strings (§6).

**Interpretation of N14:** with the toggle off, no AI string appears in Task/Board/Plan; the Settings «ИИ» section necessarily shows its own toggle — that is the switch itself, not a leak.

**Mockup frames for the design task:** `web/mockups/planned/ai-tags/{idle,loading,result,no-fit,new-tag,weak,error,offline,stale,limit}.tsx`, `web/mockups/planned/ai-settings/{off,no-key,key-ok,budget,encryption-missing}.tsx`; proof `go tool task mockups:shots`.

---

## 9. Failure and degradation

| Case | Detection | Owner message | Action / guarantee |
|---|---|---|---|
| Feature off (Q10) | `aiEnabled = false` | none (no affordance) | 409 `ai_unavailable`, **0 outbound calls** (fake counts 0) |
| No key / cleared | no `ai_credentials` row | `ai.noKey` | 409; manual Tags work |
| Env AES key missing | `aiEncryptionReady = false` | `ai.settings.encryptionMissing` | key PATCH rejected with field code; nothing stored in plaintext, ever |
| Env key rotated/lost | GCM open fails | `ai.noKey` | treat as unconfigured; Owner re-enters |
| Wrong key (401/403) | adapter `ErrAuth` | `ai.settings.keyBad` / `ai.error` | 502 `ai_error`; breaker counts a failure; no retry |
| 429 + Retry-After | adapter `ErrRateLimited` [[3]] | `error.aiRateLimited` | 429 + `retryAfterSeconds`; retry button locked until then (C15) |
| 5xx / outage | adapter `ErrUpstream` | `ai.error` | 502; **breaker: 3 consecutive failures ⇒ open 60 s**, calls fail fast without a socket |
| Timeout (>1.7 s) | `context.DeadlineExceeded` | `ai.error` at ~2 s | no auto-retry; pessimistic input tokens still counted (§10) |
| Malformed answer | missing/duplicate question ids, p∉[0,1] | `ai.error` | Stage A: reject whole answer. Stage B: **one** repair re-ask, then fail (bounded, C15) |
| Budget reached | `ai_usage` ≥ cap, metered | `error.aiBudgetExceeded` | 429 + seconds to month start; subscription mode never blocked (Q8) |
| Concurrency | semaphore (2 in flight) | `error.aiRateLimited` | 429, `retryAfterSeconds = 2`; protects p95 and spend |
| Empty catalog | 0 Tags | «Сначала создайте тег» (existing Tags UX) | 200 with `nothingFits`, no call |
| Stale Task/catalog | version/fingerprint mismatch | `ai.stale` | accept re-reads + unions; never overwrites (§3.7) |
| Accept conflicts | `version_conflict` from `updateTask` | existing conflict UI | reload Task, re-union, Owner retries |
| Orphan new Tag | `createTag` ok, `updateTask` fails | `ai.createdNotAttached` | «Прикрепить» / «Удалить тег» (§4) |
| No network at all | dial error | `ai.offline` | app, save, plan, login, startup unaffected (N4, G-4) |

---

## 10. Cost and latency

**Price is now verified, not assumed:** Jev input **$0.042 / Mtok, output free** [[3]]. Token counts are my estimate (A9); money = `input_tokens × price`.

| Scenario | in tok | out tok | $/Task | $/day | $/month (22 d) |
|---|---|---|---|---|---|
| 8 Tags, no descriptions (seed) | 325 | 68 | 0.000014 | 0.0004 (30) | 0.009 |
| **20 Tags, 60-char descriptions, 30 Tasks/day** | 1 213 | 140 | **0.000051** | **0.0015** | **0.034** |
| 20 Tags, 200-char descriptions (cap) | 2 333 | 140 | 0.000098 | 0.0029 | 0.065 |
| 60 Tags, 60-char descriptions, 50 Tasks/day | 3 533 | 380 | 0.000148 | 0.0074 | 0.163 |
| 60 Tags, 200-char descriptions | 6 893 | 380 | 0.000290 | 0.0145 | 0.319 |
| Q7 Description opt-in (+2000 chars) | +806 | 0 | +0.000034 | — | — |
| Stage B, general LLM (**illustrative** $1/M in, $4/M out) | 650 | 200 | 0.00145 | 0.0073 (5) | 0.159 |
| Batch re-run, 150 Tasks, 20 Tags (D9, deferred) | 202 950 total | — | — | — | **0.0076 one-off** |
| Evaluation, 120 Tasks × 3 runs | 485 k total | — | — | — | **0.018 one-off** |

**Conclusion for "why pay at all" (§8.5):** Stage A costs **~3 cents/month** — cheaper than the electricity of the NAS. The real costs are the key in the database (R-1), the payload privacy (Q7), and the engineering surface, not tokens. B5 is free but expected to miss synonyms and Tags whose name is absent from the Title; the evaluation (§11) decides whether the 3 cents buy measurable precision.

**Budget guard:** default cap 1 000 000 tokens/month ≈ 739 Tasks at 20 Tags ≈ $0.042; money budget $1.00 is a second ceiling. On timeout with no `usage`, the guard adds the *estimated* input tokens, so a retry storm cannot hide spend. Warn at 80 % in Settings, refuse at 100 % (F15).

**Latency (targets, not guarantees):**

| Hop | p50 target | p95 target | hard limit |
|---|---|---|---|
| Jev call, 20 Nouls | 300 ms | 900 ms | 1 700 ms |
| Handler total (catalog + Suit + vault) | 350 ms | 1 000 ms | 1 900 ms |
| Browser perceived | 400 ms | **≤1.2 s (Q9: 2 s)** | abort 2 500 ms |
| Stage B | 2 s | 4 s | 8 000 ms (flagged, §14 q1) |
| Batch 20 (if ever shipped) | — | 20 × p50 / concurrency 2 ≈ 4 s | client-side, cancellable |

Vendor claims 70–500 ms end-to-end, measured from US-West laptops [[1]] — **not an SLA**; an EU/RU LAN adds RTT. Keep-alive connection reuse avoids a TLS handshake per call. **Abandon trigger:** measured p95 > 1.7 s at 20 Tags on the Owner's own network ⇒ shrink to a B5-prefiltered top-15 question set, or move Stage A to the deferred async batch; do not raise the timeout past Q9.

---

## 11. Test plan and oracles

**Unit (pure, no DB):** question builder golden files (Cyrillic names, NULL description, 200-char cap, importance suffix); band boundaries 0.29/0.30/0.44/0.45/0.69/0.70; `nothingFits` truth table; Suit filter with the seed's «Разобрать балкон» + «работа» date (must drop); name validator (41 chars, duplicate case-fold, near-duplicate, control chars); catalog whitelist; month key across a DST/month boundary with a fixed `clock.Clock` in the Owner tz (A-9, C11); vault seal/open + wrong-key failure.

**Handler (real SQLite in `t.TempDir()`, real router, `aitest.FakeClassifier` — C20, N7):**

| Test | Oracle |
|---|---|
| seed fixture answers | identical Tag sets every run (A.4) |
| fake answer breaks Suit | filtered, `filteredReasons=["breaks_plan_date"]`, false-bind = 0 |
| fake Stage B: duplicate + 41-char names | dropped with `duplicate_name` / `too_long` |
| **Cycle isolation (G-3)** | payload with a Cycle mapping configured is **byte-identical** to the payload without it; no `predictedTagIds`, no `cycle_*` substring |
| **Q7 payload** | opt-in off ⇒ `state` has exactly `{"title":…}`; on ⇒ both fields, truncated at 2000 |
| **Q10 off** | 409 `ai_unavailable`, `fake.Calls == 0`, vault never opened |
| **G-5 / N3 log grep** | sentinel key `mj-test-key-DO-NOT-LOG-9f3c` absent from every log line, error body and response; also no full Description |
| budget | at cap ⇒ 429 `ai_budget_exceeded`, 0 calls; `subscription` ⇒ allowed; usage increments from `usage` tokens |
| 429 / timeout / malformed | one stable code each, `retryAfterSeconds` honoured, breaker opens after 3 |
| accept | `updateTask` only, version rises, board/agenda/plan refetch shows Tags (§7.10) |
| stale | answer at v7, Task now v8 ⇒ accept unions with v8 Tags, nothing lost |
| archived | 404/409, no affordance |

**Web:** MSW handlers for all three operations + every §7.5 state; Playwright: suggest → accept → chip appears on Card; error → modal still saves; offline → manual Tags still work. **Gate:** `go tool task verify` (gen:check + lint + test + build), `go tool task test:go:one PKG=./internal/ai RUN=TestSuitFilter`, `go tool task mockups:shots`. No test opens a socket; no test needs a live key (C22 — the autopilot never blocks).

**Quality oracle, independent of the implementation session (N8, A-15):** the Owner labels **120 Tasks** (10 per Tag × 8 = 80, plus 40 no-fit Tasks), exported to `ai-eval.jsonl` outside the repo. `go tool task ai:eval --file=… --engine=typesafe|local` runs **only manually, with a key**, never in CI; CI replays recorded fixtures. Targets: precision@3 ≥ 0.70, recall@5 ≥ 0.80, no-fit precision ≥ 0.80, false-bind = 0, act-band precision ≥ 0.90 vs weak-band ≤ 0.35 (bands must separate), new-Tag yield ≥ 0.4 with ≥1 usable name in 4/5 no-fit Tasks (§7.10). The same harness scores B5 — that comparison is the pay/no-pay decision. The seed (15 Tasks) proves behaviour only (C21).

---

## 12. Rollout

| Phase | Ships | Owner can | Proof | Kill switch |
|---|---|---|---|---|
| **1 — seam, no cloud** | 00017, settings, vault, ADR 0010, contract + 3 ops, `local` engine, full UI state set, Tag description field | write Tag descriptions; get free name-match suggestions | `verify`; offline handler suite; mockups | `aiEnabled=false` (default) |
| **2 — Jev Stage A** | typesafe adapter, key test, budget guard, breaker | key → test → toggle on; real suggestions on their own Tasks | fixtures + a manual 20-Task live probe recording p95 and `usage`; log-grep test | `aiStageAProvider=local` |
| **3 — Stage B** | llm adapter, prompts, validators, create-and-accept + orphan recovery | new Tag names when nothing fits | validator suite; 10 no-fit Tasks yield check | clear `aiStageBModel` |
| **4 — on-create + tuning** | `aiOnCreateEnabled`, eval harness, threshold tuning from the 120-Task set | suggestions right after quick add; measured quality | create latency unchanged (P-4 benchmark); metrics table | `aiOnCreateEnabled=false` |
| **5 — optional batch (D9)** | Plan-page «Предложить теги» as a cancellable client loop, concurrency 2, cap 20 | re-tag a day's candidates for ~$0.001 | cost/latency measured; no new endpoint | not shipped by default |

Every phase is independently shippable and reversible; the master toggle is the rollback (Q10).

---

## 13. Risks (ranked, with abandon triggers)

| # | Risk | Mitigation | Abandon trigger |
|---|---|---|---|
| 1 | **Key in unencrypted backups** (R-1, C4b) | AES-GCM with env key outside the data dir; ADR 0010 + README; write-only API; log-grep test | Owner refuses the env key ⇒ stop and re-open Q1, do **not** silently store plaintext |
| 2 | **Vendor is early access**, per-org rate limits unknown [[1]][[3]] | adapter behind an interface; `local` engine; breaker; 4 codes | vendor outage > 1 day or p95 > 1.7 s persistently ⇒ ship `local` only, re-evaluate V3 |
| 3 | **Latency from the Owner's region** (service US-West) | keep-alive, 1 request, question cap, measured probe in Phase 2 | see §10 abandon trigger |
| 4 | **Stage B breaks the Q9 reading** | separate operation, cancellable, declared 8 s ceiling | Owner rejects ⇒ Stage B ships only with a ≤2 s model or stays off (§14 q1) |
| 5 | **Thin Tag descriptions ⇒ poor fit** (R-3) | 200-char cap, Settings nudges, `criteria.true/false`, eval before tuning | precision@3 < 0.5 after descriptions ⇒ keep `local`, ask Owner to curate |
| 6 | **Wrong Tag silently changes the plan** (§4.1 importance, §4.3 binding) | Suit filter, bands as text, no auto-write, Conflicts unchanged | any false-bind in the eval ⇒ block release |
| 7 | **Semantic duplicate new Tags** | prompt constraints + `name_key` + near-duplicate check; Owner sees the catalog | yield < 0.2 ⇒ drop Stage B |
| 8 | **Catalog growth** (R-3) | 120-question cap, chunking, truncation flag | > 240 Tags ⇒ V2 Choice pass |
| 9 | **Spend runaway** | token cap + money cap + concurrency 2 + breaker + pessimistic timeout accounting | cap hit twice in a month ⇒ lower default |
| 10 | **Scope creep into MCP/queue/batch** | phase M untouched, no new loop, no batch endpoint in v0 | — |

*Rejected variants:* **B1** AutoML needs a training lifecycle and a retrain per new Tag (§8.5) — incompatible with an Owner who edits Tags daily. **B3** kNN cold-starts with 15 Tasks and 2 empty classes (C21) and a similarity score is not a probability. **B4** local model breaks N10/C5 (one binary, distroless, CGO off).

---

## 14. Open questions for the Owner (≤7)

1. **Stage B latency vs Q9.** (a) accept an 8 s cancellable ceiling for Stage B only **[recommended]**; (b) require a ≤2 s model; (c) allow a short-lived in-memory job store (a Q3 departure). 
2. **Env encryption key.** Accept a one-time `MICROJIRA_AI_SECRET_KEY` in compose/systemd **[recommended]**, or accept the documented plaintext risk (R-1)? Without one of the two, Q1 cannot be implemented safely.
3. **Budget defaults.** 1 M tokens + $1.00/month **[recommended]**, or tighter? Currency for `cost_micros` — USD **[recommended]** or RUB?
4. **«Принять всё» semantics.** act band only **[recommended]**, or every visible row?
5. **Stage B provider/model + billing mode.** Which endpoint and model, metered or subscription (Q4/Q8)? Default is empty ⇒ Stage B hidden.
6. **Evaluation set.** Will you label 120 Tasks (10 per Tag + 40 no-fit) **[recommended]**, or a 80-Task stratified sample? Without it, thresholds stay unvalidated guesses.
7. **Catalog > 120 Tags.** Parallel chunking **[recommended]**, or truncate by `taskCount` with a visible flag?

---

## 15. What I could not verify (and the cheapest check)

| Fact | Status | Cheapest check |
|---|---|---|
| Repo line numbers, `TaskPatch.version`, `ErrorCode` enum, settings handler shape, rune-vs-byte name length | **not verified** — RFP quotes only | `git show f7bce4a:api/openapi.yaml`, read `internal/httpapi/{tags,tasks,settings}.go`; `go tool task gen:check` |
| Next free ADR number, `docs/spec/data-model.md` DDL wording | not verified | `ls docs/adr`, read data-model.md |
| Exact task names for web tests / mockups | partly verified (Appendix C) | `go tool task --list` |
| Jev **per-org rate limits** (tokens/s, req/s) | not verified — console-only [[3]] | read the developer console after signup |
| Jev **latency from the Owner's LAN** | vendor claim 70–500 ms, US-West [[1]] | 20-call probe in Phase 2, record p50/p95 |
| **Data retention period / region / ZDR** | "not trained on customer requests or responses" verified [[3]]; fixed retention period and ZDR are enterprise-only, secondary sources disagree | read `docs.typesafe.ai/legal` + the DPA before enabling; until then assume Title text may be retained |
| Token estimates (A9) | my heuristic | compare `usage.input_tokens` on 20 real calls; correct §10 |
| Stage B provider prices, JSON-schema support, latency | **not verified** — §10 row is illustrative | one live smoke call; Owner enters real prices in Settings |
| Quality of any variant on real Owner Tasks | **unknown** — the seed proves behaviour, not quality (C21) | the 120-Task evaluation (§11) |

**Verified today (2026-11-13), upgrading RFP §8.2:** model ids `jev-1.14.0` / `jev-1.13.0`, alias `jev-latest → jev-1.14.0`; price **$0.042/Mtok input, output free**; context **64k per request / 32k per question**, 262k with the long-context header; **no limit on question count**; 429 + `retry-after`; `noul` supports `criteria.true/false`; "Jev is not trained on customer requests or responses" [[3]]. Request/response shape (`model`, `state`, `questions` → `answers`, `usage.input_tokens/output_tokens`) re-confirmed against the API reference [[13]]. Early access confirmed by the launch post [[1]].
