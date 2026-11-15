# AI-assisted Tagging: consensus, divergence, and the Lead's recommendation

| Field | Value |
|---|---|
| Analyses | `docs/rfp/ai-tagging-proposal-kimi.md` (805 lines), `docs/rfp/ai-tagging-proposal-qwen.md` (591 lines) |
| Against | `docs/rfp/ai-tagging-rfp.md` v2 (1589 lines), repo `f7bce4a` + the uncommitted `docs/agent-access` material |
| Date | 2026-11-12 |
| Status | Analysis for the Owner. No design approved, no code written. |
| Evidence | [01-facts.md](analysis/01-facts.md) repo claims, [02-gates.md](analysis/02-gates.md) RFP contract, [03-design.md](analysis/03-design.md) design critique |

## 0. Verdict

1. **The gates do not separate them.** Both proposals pass all thirteen pass/fail gates of RFP
   §11.1 on paper (02-gates §A). The decision is about correctness, cost and shippability.
2. **Kimi is the better specification and the better base.** It describes this repository
   correctly (version gap, seed Tag ids, runes, DDL conventions, ru.ts keys, frame location) and
   it is the only one that closes the accept race and keeps the closed Tag set closed.
3. **Qwen is the better product plan.** It ships the local engine first, discloses the Stage B
   latency instead of promising it, defines a band-separation oracle, and handles the orphan Tag.
4. **Neither is shippable as written.** Both inherit the RFP's wrong migration number (00017 is
   reserved for phase M) and both add ErrorCode values that contract rule 5 forbids. Qwen's Suit
   filter silently removes the Tags that matter and its accept loses updates; Kimi's accept can
   write a set that the server never validated.
5. **Recommendation:** take Kimi's contract, data model and accept path; graft Qwen's staging,
   oracle and recovery UX; settle the seven decisions of §7 before a task list is written.

My scores on the RFP's own scoring rows (§11.2), 1-5:

| Criterion | Kimi | Qwen | Why |
|---|---:|---:|---|
| Fit with the repository | 4 | 3 | Kimi names the real seams (planstore.Load, tags.sql, updateTask, ru.ts); Qwen assumes an optional `version` and a DB-free planning snapshot that do not exist |
| Owner control | 5 | 4 | Kimi closes the write atomically; Qwen's union is a client-side promise |
| Stage A quality | 3 | 2 | Kimi: threshold rules contradict the fixtures (D7, D8); Qwen: the Suit filter is broken (D1) and the criteria premise is unverified |
| Stage B quality | 3 | 4 | Qwen validates shape, duplicates and orphan recovery better; Kimi is honest about the synonym limit |
| Privacy | 5 | 3 | Kimi: type gateway, no key fragment, hypothetical prices; Qwen: stored last4, Cycle test weaker, unverified "verified" claims |
| Failure behaviour | 4 | 3 | Kimi: one charge, predictable; Qwen: breaker is good, but a hidden second Stage B charge and an 8 s deadline equal to the shutdown drain |
| Testability | 4 | 4 | Both have fakes, fixtures and an Owner-held holdout; both need the plan-quality oracle of §6.6 |
| Cost and latency | 3 | 3 | Kimi's token model contradicts its own fixture and it promises 2 s for a generative call; Qwen's arithmetic has three errors and a price default it cannot verify |
| Rollout | 3 | 5 | Qwen's phase 1 is usable offline and the cloud is opt-in per engine; Kimi's phase 1 is the seam only |
| Risks | 4 | 4 | Both ranked with abandon triggers; Kimi's are more honest about the model, Qwen's about the vendor |
| **Total** | **38** | **35** | The margin is in the axes that are expensive to fix later |

Kimi wins on the axes that are expensive to change after the contract is written; Qwen wins on the
axis that is cheap to adopt (rollout order). That is why the recommendation is a hybrid, not a vote.

## 1. Method and limits

Three independent read-only audits were run against the same inputs, then this document merges
them and adds the Lead's position:

- **01-facts** checks every claim each proposal makes about this repository against the checkout
  (contract, schema, handlers, seed, contract rules, web, ADR numbering, vendor claims);
- **02-gates** treats the RFP as the contract: G-1..G-13, C1..C22, Q1..Q10 + R-1..R-8, F1..F16,
  N1..N14, D1..D10, the ten UX states, the answer template, the acceptance criteria, and the
  ambiguities where the RFP itself does not say;
- **03-design** asks the Owner's real question (RFP §11.3): does the feature make the Plan better
  without making the app fragile? It hunts races, wrong numbers and seam bloat.

I re-verified the four facts that carry the verdict myself: `TaskPatch.version` is required but
guards only Title/Description; `00017` is reserved for `agent_tokens`; contract rule 5 bans new
ErrorCode values; `/stats` already carries an `untagged` series. Limits: no vendor call was made,
no code was written, and the RFP's own unverified rows stay unverified (RFP §8.2, §0.3 rule 3).

## 2. Consensus: what both proposals say, and whether I agree

Both proposals are independent, so agreement is evidence about the problem, not about the authors.

| # | Point both proposals make | My view | Basis |
|---|---|---|---|
| C1 | Stage A is one Jev request: one Noul per Tag plus a companion `fits_any`; Choice plus a second pass is rejected for v0 | Agree | The closed set is the native shape; multi-label falls out of per-Tag probabilities; "nothing fits" is a max, not a hallucinated label (RFP §8.3) |
| C2 | Stage B is a separate, explicit HTTP LLM call behind its own interface | Agree | A slow generator must not share Stage A's latency budget; Q4 fixed the shape, not the vendor |
| C3 | Both clients are Go interfaces with HTTP fakes; no vendor SDK; stdlib net/http; ProxyFromEnvironment | Agree | A-2/A-16 stay untouched, and C20/N7 become possible; it is the Telegram precedent (§6.4) |
| C4 | Zero automatic retries on the request path; one explicit timeout; 429 and Retry-After surfaced | Agree | A retry doubles the visible latency and the charge; a manual retry is honest |
| C5 | Suggestions are transient (Q3): no table, no GET, no job id | Agree | It removes the largest privacy and backup surface; the cost is a non-stable answer, stated by both |
| C6 | The only Tag write is `createTag` then `updateTask`; no new write endpoint; every write needs a click | Agree | C18/C19 and P-23; this is the rule that keeps the feature inside the product |
| C7 | A Tag gains a nullable description (Q2): 0-200 characters, contract delta on Tag/TagCreate/TagPatch, Settings field, seed descriptions | Agree | It is the largest quality lever for Stage A and the smallest schema delta |
| C8 | The key is AES-256-GCM ciphertext in the database, encrypted with an environment key outside the data directory, write-only, with a test and a clear action, ADR 0010, README note, planted-key greps | Agree | It is the only honest answer to R-1/C4b; "accepted risk" is not acceptable when the backups sit next to the database |
| C9 | The feature is off by default; one master toggle is the rollback; off means no call and no decrypt | Agree | Q10 and A-6; the toggle is the only rollback the Owner can use without a restart |
| C10 | Description is a per-call opt-in, default off, with a preview of what will be sent | Agree | Q7/R-4; transient avoids a lasting privacy permission |
| C11 | Sync (D8); no batch endpoint in v0 (D9); on-create is a flag and runs after create | Agree | Q6/Q9; createTask is on the fast path (P-4) |
| C12 | The model payload is a whitelist: Title, +opt-in Description, Tag names/descriptions/default Importance; never Cycle, dates, Project, Column, counters | Agree | ADR 0007 and C12; a whitelist builder is better than a blacklist filter |
| C13 | The server filters suggestions through `planning.Suit`; the model is never trusted to keep Suit | Agree | F3 and the only way to reach false-bind 0; RFP §4.3 |
| C14 | Spend is counted from the usage of each answer into a monthly aggregate; warn at 80 %, refuse at the limit; subscription mode is not blocked; a price change is not retroactive | Agree | F15/Q8; it also gives the Owner a visible number without storing any Task text |
| C15 | A local word-match baseline ships, is labelled as word match, and is never a silent substitute for the model | Agree | It is the offline path, the no-key path, and the only cheap way to prove the model adds value |
| C16 | UI: a panel below the Tags row, suggestions are not chips, bands are text, accept and remove, accept-all; archived Tasks have no affordance; no Card, filter or Telegram change | Agree | RFP §7.5; the Plan draft is the right precedent (§5.6) |
| C17 | The quality oracle is an Owner-held set of 100-150 real Tasks; the 15-Task seed proves behaviour only; no fine-tuning | Agree | C21/A.2; it is also the only defence against tuning on the test set |
| C18 | A phased rollout whose first phase adds the seam and the local engine without cloud | Agree | G-9; it is also how the contract cost is paid once |
| C19 | A new Settings section "AI" follows the TelegramSection pattern; new UI strings live in ru.ts | Agree | A-7/A-14 and the existing Settings pattern |

**One consensus is nevertheless wrong.** Both proposals accept two facts from the RFP that the
repository contradicts: the migration number 00017 (reserved for phase M) and the framing of
contract rule 5 as "a new code costs a ru.ts string" (the rule says *no new code*, with one
Owner-approved phase-M exception). Consensus is not proof when both sides inherit the same error.

## 3. Divergence: where they differ, and who is right

| # | Topic | Kimi | Qwen | My call and why |
|---|---|---|---|---|
| X1 | Stage A question text | Description inline in the Noul instruction; Default Importance appended | `criteria.true/false` per Noul, split from the Tag description | **Kimi.** Q2 gives ONE optional description, not two criteria, and RFP §8.1 gives `criteria` to `choice`, not to `noul`. Qwen's builder cannot be populated without asking the Owner for two texts per Tag |
| X2 | Bands and thresholds | act >= 0.85, ask 0.60-0.849, drop < 0.60; one visible floor | act >= 0.70, ask 0.45-0.699, weak 0.30-0.449, drop < 0.30 | **Qwen's placement, Kimi's single-knob intent.** 0.60 as the act floor is aggressive for an uncalibrated model; the vendor's own guidance is 0.7/0.3. Use one act knob, derive ask = max(0.30, act - 0.25) |
| X3 | "Nothing fits" rule | `fits_any` < 0.30 AND every p < 0.60 | max p < 0.30 OR `fits_any` < 0.30 | **Kimi.** The OR shows "no Tag fits" beside a 0.91 Tag (D6); contradictory model output must surface as low confidence, not as a fact |
| X4 | Catalog size above the cap | Hard `validation_failed` above 60 Tags | 120 questions, chunk 121-240, truncate > 240 by task_count | **Neither.** A hard 400 turns the feature off without a path; truncation answers from a partial closed set and creates false "nothing fits". Degrade visibly: cap the request, show "catalog too large", keep the baseline engine, never truncate |
| X5 | Accept atomicity | New optional `TaskPatch.enforceVersion`; accept is one conditional write | Re-read the Task, union, PATCH with `version` | **Kimi, decisively.** `version` is required in TaskPatch but the server checks it only for Title/Description (tasks.go:499-502), so Qwen's 'PATCH {tagIds, version}' cannot detect a lost update (D4). The atomicity must be server-side |
| X6 | Suit filter shape | Planned Task: the Plan date only. Unplanned: at least one suitable date in a 366-day horizon. Combined set checked | Every candidate must suit each of the next 14 dates | **Kimi's rule, Qwen's per-row check.** Qwen's AND is a blocker: a binding Tag is Missing on most dates, so no binding Tag can ever be suggested and a Task that already carries one drops every candidate (D1). Kimi's combined-set-only check is the other half of the bug (D2) |
| X7 | Stage B latency | p95 2.0 s for both stages, 2.5 s timeout | A: p95 1.2 s, hard 1.7 s. B: p95 4 s, hard 8 s, abort 10 s, flagged as open question | **Qwen's honesty, formalised.** No evidence supports a 400-token generation at 2 s p95; promising it makes the gate fail or the model worse. But Q9 is fixed input: the Owner must amend it for Stage B in an ADR, not the implementer |
| X8 | Repeated provider failure | No breaker; one stable error | Breaker: 3 consecutive failures, open 60 s; semaphore 2 | **Qwen's breaker, no semaphore.** A dead vendor should not cost 2.5 s per click; a single Owner never needs concurrency 2 |
| X9 | Malformed Stage B answer | Reject the whole answer, one attempt per click | One repair re-ask, then fail | **Kimi.** The repair is an automatic second charge that neither the cost table nor the budget guard sees coming (D15); a visible retry button is cheaper and honest |
| X10 | New-Tag near duplicates | Only case-folded `name_key` equality; the synonym limit is stated as unprovable | Adds an undefined `similar_name` token check and drops silently | **Neither as written.** Qwen's rule is untestable (D26) and a false positive silently deletes a valid name. Keep exact normalized equality; warn on near duplicates in the UI, never drop |
| X11 | Orphan Tag after a failed attach | Report "created but not attached", keep the Tag | "Attach" and "Delete Tag" actions, delete guarded by taskCount == 0 | **Qwen's UX, a stronger guard.** Deleting a Tag that a Cycle mapping or a Day rule now uses is worse than an orphan; guard on taskCount, dayRuleCount and usedByCycle |
| X12 | Key fragment | GET returns only "configured" booleans | GET returns "configured" plus the last four characters, stored in plaintext | **Kimi.** RFP §6.5 permits at most last4, but stored last4 is a key fragment in every unencrypted backup for no operational gain |
| X13 | Fallback engine switch | Per-request 'method: model|baseline' on the same operation | 'aiStageAProvider = local' as a Setting | **Kimi.** A fallback must not require the Owner to edit Settings and flip back; a per-request method keeps the primary engine the primary engine |
| X14 | Response payload | All per-Tag evaluations + `catalogRevision` + month budget object | Suggestions + filtered count/reasons + engine/model/elapsedMs | **Kimi's evaluations (F1 asks for every Tag) + Qwen's filtered reason; drop the month object from the modal.** Return the probabilities already computed, but design no consumer for them in v0 |
| X15 | Quality gates | P@3 >= 0.85, R@5 >= 0.90, no-fit >= 0.85, high-band >= 0.90, yield >= 0.60 | P@3 >= 0.70, R@5 >= 0.80, no-fit >= 0.80, act-band >= 0.90 vs weak <= 0.35, yield >= 0.40 | **Qwen.** Its numbers are achievable and it tests the thing that matters: that the bands separate. Kimi's 0.85/0.90 are aspirations that would block the release or force tuning on the holdout |
| X16 | Rollout | 4 phases: contract -> A -> B -> on-create | 5 phases: local engine first -> Jev -> B -> on-create -> optional batch | **Qwen's order, Kimi's size.** Phase 1 must be usable offline (that is also the comparison baseline); the batch phase is not v0 |
| X17 | Settings surface | 17 columns, 2 migrations; price per stage; billing per stage; floor as integer percent | 14 columns, 1 migration; act+ask; token cap; price defaults non-empty | **Neither.** 14 keys: enabled, on-create, provider+model per stage, two key slots, one threshold, token cap (always on), money budget (optional), price pair (empty by default), Stage B billing mode. Thresholds as REAL fractions |
| X18 | Schema conventions | Go validates lengths; nullable TEXT; booleans with CHECK; two files for two concerns | SQL 'CHECK (length(...) <= 200)'; booleans without CHECK; everything in one file | **Kimi's DDL, Qwen's one-file-per-phase layout.** data-model.md:10,12 forbids SQL length checks and requires the boolean CHECK, and its DDL is copied verbatim; so Qwen's block cannot pass the schema oracle (01-facts 3) |
| X19 | ru.ts keys | `errors.<snake_code>`, matching errors.ts | `error.<camelCase>` | **Kimi.** errors.ts builds `errors.` + code with a typed key; Qwen's keys fail tsc or render nothing (01-facts 2) |
| X20 | Mockup deliverable | 3 named frames in web/mockups/src/frames/ | 15 .tsx files under web/mockups/planned/ai-tags/ | **Neither literally.** Frames are registry entries with NN-slug ids and a README row; unbuilt UI is a planned override of the owning module under web/mockups/planned/src/ (ADR 0008, brief §14 rule 3). Two frames, states as variants |

## 4. Defects that would bite, ranked

Blockers are wrong results or a gate that fails as designed. Numbers in brackets name the audit
row; the full list is in 03-design §1 and 01-facts.

1. **Qwen's Suit filter deletes the feature (D1, blocker).** Requiring a candidate to suit every
   one of the next 14 dates means a binding Tag is dropped on almost every date, and a Task that
   already carries a binding Tag drops every candidate. Stage A then only ever suggests Tags that
   do not change Suit, which is the opposite of the goal (G4).
2. **Qwen's accept is a lost update (D4, blocker).** 'PATCH {tagIds, version}' looks versioned but
   is not: a second tab's Tag disappears silently. The proposal's own claim "a stale answer can
   never overwrite newer Tags" is false against this repo.
3. **Kimi's accept can write a set the server never validated (D2, blocker).** The server checks
   the cumulative set; the UI lets the Owner accept one row. On the seed Task "Починить кран на
   кухне" (Plan D+0, date Tag "работа"), accepting only "выходной" from an answer where "работа"
   carried the check makes the Task miss its own Plan date.
4. **Kimi's threshold rules contradict its own fixtures and bands (D7, D8, major).** A 0.66 row
   cannot sit under 'kind: low_confidence' while the rule says "low_confidence only when no p
   reaches 0.60"; a floor of 0.30 lets a `do_not_act` row into `suggestions`, and a floor of 0.80
   can leave no kind defined at all. The first CI fixture would fail against one of the two texts.
5. **Both use migration 00017, reserved for `agent_tokens` (01-facts 3, blocker for the task
   list).** The RFP itself says 00017 (Q2, §5.1) and is wrong; the reservation lives in
   data-model.md:455 and task 081. Renumber to 00018+ or declare a dependency on 081.
6. **Both add new ErrorCode values against contract rule 5 (01-facts 2, blocker for the
   contract).** The rule bans them; phase M has one Owner-approved exception. Kimi adds 5, Qwen 4,
   and neither asks for the exception or stages its strings in a design task.
7. **Qwen's local engine cannot fill its own response schema (D10, major).** 'probability' and
   `band` are required numbers/enums; a deterministic word match has neither. Kimi's union
   ('probability: null, matchScore: n, source: baseline') is the shape that works.
8. **Kimi's timeouts race (D13, major).** Server and client timeout are both 2.5 s, so an answer
   at 2.4 s is charged and never shown. Layer them: server 2.0 s, client 3.0 s.
9. **Qwen's Stage B deadline equals the shutdown drain (D14, major).** 8 s handler deadline and
   8 s app drain mean a restart can close the DB under a live handler; the charge stands and the
   answer is lost.
10. **Qwen's "verified" vendor facts (01-facts 10, major).** Price, context sizes, question count,
    model alias and the no-training policy are marked verified and one price is shipped as a DB
    default. RFP §0.3 rule 3 and §8.2 forbid that; a stale default also silently misreports spend.
11. **Qwen's schema block cannot be copied into data-model.md (01-facts 3, major).** A SQL length
    CHECK and missing boolean CHECKs fail the conventions the migration must follow verbatim.
12. **Neither stages its API blocks in api-planned.md (rule 7, major for the task list).** Both
    write straight to openapi.yaml; a task list built from either will miss the staging step.

## 5. My position

### 5.1 Where I agree with both, without qualification

The shape of the feature is right: a closed-set classifier that only proposes, a separate
generator behind a toggle, transient answers, one Owner click per write, the server as the
validator of Suit, the key encrypted with an environment key, and a local baseline that ships
first. I would not re-open any of those. They are also the parts where two independent
proposals said the same thing, which is the cheapest form of review available here.

### 5.2 Where I side with Kimi

- **The accept must be atomic on the server.** This is the single most important technical
  difference between the proposals. Kimi found the gap the RFP pointed at (§7.7) and closed it;
  Qwen designed around a guarantee this repo does not give.
- **The closed set must stay closed.** No truncation, no chunked half-catalogs. A partial catalog
  produces "nothing fits" answers that are artefacts of the implementation.
- **New-Tag validation should reject the whole answer.** Predictable cost beats a hidden repair
  call.
- **Return the per-Tag probabilities.** They are already computed, F1 asks for them, and they are
  the only material for a future "why not this Tag?" affordance.
- **Keep hypothetical prices hypothetical.** Kimi labels them; Qwen upgrades them. When the
  briefing says "not verified", the answer is a required Owner input, not a default.
- **Stay faithful to the verified `noul` API.** One instruction string per Tag, description
  inline. Qwen's 'criteria.true/false' is an unverified field populated from a column that does
  not exist yet in that shape.

### 5.3 Where I side with Qwen

- **The rollout order.** Local engine first is not a preference; it is the only way the first
  phase is useful, the only offline path, and the only baseline that can prove the paid model
  adds value. Kimi ships the same baseline but behind the seam, not first.
- **Disclose the Stage B latency problem instead of promising it away.** Kimi's 2 s p95 for a
  generative call is the weakest claim in either document. Qwen is right that it cannot be
  promised; it is wrong that the implementer may simply break a fixed Owner decision.
- **The band-separation oracle.** "Act band correct >= 0.90, weak band <= 0.35" is a real test of
  calibration; Kimi's "review band must be materially worse" is not testable as written.
- **The orphan-Tag recovery.** The Owner needs an action, not a sentence, and the manual TagsInput
  already leaves the same residue.
- **The circuit breaker, minus the semaphore.** A dead provider should fail fast after a few
  attempts, not cost a timeout on every click.
- **One file per phase for the schema.** data-model.md:211 asks for one migration per phase; Kimi's
  two files are defensible but cost two reserved numbers.

### 5.4 Where I side with neither

- **The catalog cap needs a third answer.** Not a hard 400 (Kimi), not silent truncation (Qwen):
  a request cap with a visible degraded state, the baseline engine still working, and a documented
  product limit. Truncation is the one option that can produce a confidently wrong "nothing fits".
- **Thresholds need one knob, not two.** Two configurable bands can invert; derive the second
  from the first. Store fractions (REAL), not integer percent, to avoid a silent /100.
- **The money guard should not be the primary guard.** With unverified prices, a token cap bounds
  the blast radius without pretending to know money; the money guard turns on when the Owner
  enters prices. Qwen has the token cap, Kimi has the discipline, neither has both.
- **The model-written reason is data, but it is also on screen.** Both pass it as data (correct
  under C8), but a model-authored Russian sentence displayed in the UI is copy that never went
  through ru.ts review. Show it as a quoted suggestion, never as a label, and say so in the ADR.
- **The evaluation set is extraction, not new work.** Both proposals imply the Owner must label
  100-150 Tasks. The Owner's existing Tags are the labels: export the Tasks that already have
  Tags, hide them, and score top-3 against them; add 20-30 Tasks the Owner confirms must stay
  untagged for the no-fit set. That is an evening, not a project.
- **Neither proposal measures the thing G4 promises.** See §6.6: the repo already has the two
  signals that show whether the Plan got better.

## 6. The recommended hybrid

### 6.1 What to keep, and from where

    Kimi                                Qwen                          my amendments
    ----------------------------------  ----------------------------  --------------------------------
    Stage A contract, Noul question     local engine as provider     one threshold knob
    text, response shape, evaluations   `local` default + Phase 1    token cap + optional money
    channels (settings) as source       engine as Phase 1 default    budget; empty price defaults
    updateTask accept + enforceVersion  band-separation oracle       migration 00018/00019
    no truncation, one request          Stage B disclosure in ADR    ErrorCode exception (2 codes)
    hypothetical prices, no defaults    orphan-Tag attach/delete     plan-quality oracle (§6.6)
    type-gateway payload + golden test  near-duplicate as a warning  visible degraded catalog state
    Stage B reject-all, one charge      breaker without semaphore    rule 7 staging in api-planned.md

### 6.2 Flow (one suggestion, one accept)

    Owner   Browser (SPA)          Go /api/v1                 internal/tagsuggest        Provider
      | click "Suggest tags"          |                             |                       |
      |----------------------------->| session + CSRF + off check   |                       |
      |                              | budget / catalog / task ver. |                       |
      |                              |---- whitelist state + Nouls ->|---- HTTPS, 2.0 s ---->|
      |                              |                             |<--- p per Tag + usage -|
      |                              |<-- bands + per-row Suit ----|                       |
      |<-- 200 TagSuggestionSet -----|   (transient; nothing stored)|                       |
      | accept one / all             |                             |                       |
      |---- PATCH /tasks/{id} ------>| inTx: version guard,        |                       |
      |     {tagIds + enforceVersion}| delete+insert task_tags     |                       |
      |<-- Task (version+1) ---------| invalidate board/plan/tags  |                       |

Stage B is the same picture with a different adapter, a different budget, a 5 s server
ceiling amended in the ADR, and `createTag` before the same accept PATCH.

### 6.3 Settings (fourteen keys, not seventeen)

| Key | Default | Why it exists |
|---|---|---|
| `aiEnabled` | off | master toggle and rollback (Q10) |
| `aiSuggestOnCreate` | off | second entry point (Q6) |
| `aiStageAProvider` | `local` | local first, cloud is opt-in (Qwen) |
| `aiStageAModel` | `jev-latest` | alias is unverified until the console check |
| `aiStageBBaseUrl`, `aiStageBModel` | empty | empty hides Stage B (Q4) |
| `aiStageBKeyCiphertext`, `aiStageAKeyCiphertext` | NULL | AES-GCM, env key outside the data dir |
| `aiActThreshold` | 0.70 | single knob; ask = max(0.30, act - 0.25) |
| `aiMonthlyTokenCap` | 2,000,000 | always-on guard while prices are unknown |
| `aiMonthlyBudgetMicros` | 0 (off) | metered guard once the Owner enters prices |
| `aiPriceInputPerMtokMicros`, `aiPriceOutputPerMtokMicros` | NULL | required before a metered call |
| `aiStageBBilling` | `metered` | a subscription ignores the money guard (Q8) |

Not settings: the description cap (constant 2000), the request token caps, the retry policy, the
per-call timeout (code constants, A-2).

### 6.4 Latency and limits (targets, to be measured)

| Path | p50 | p95 target | Server deadline | Client abort | Retries |
|---|---|---|---|---|---|
| Stage A, 60 Tags | 0.6 s | 1.5 s | 2.0 s | 3.0 s | 0 |
| Stage B | 2 s | 4 s | 5 s (below the 8 s shutdown drain) | 6 s | 0 |
| Key test | 0.4 s | 1 s | 2 s | 4 s | 0 |
| Local baseline | 20 ms | 50 ms | - | - | - |

Q9 stays as written for the always-available path (Stage A). Stage B is a rare, explicit,
cancellable action, so its ceiling is an ADR amendment the Owner signs, not a silent deviation.
No handler holds `inTx` across a model call ('BEGIN IMMEDIATE' would block every writer), and no
request-timeout middleware exists, so each handler derives its own context deadline.

### 6.5 Contract and task-list order

1. ADR 0010 (P-18 departure, key scheme, Stage B latency, error-code exception) and the contracts
   in api-planned.md first (rule 7), then the same commit moves them into api/openapi.yaml.
2. Migration 00018 (00019 if the pair is split), DDL copied verbatim from data-model.md.
3. Two ErrorCode values, not four or five: `ai_unavailable` (409 when the feature is off or not
   configured, 502 for a provider failure, 429 for an upstream rate limit - one message class, three
   statuses) and `ai_budget_exceeded` (429, seconds to the next month); the exception is requested in
   the design task exactly as phase M did.
4. The three operations: suggestions, proposals, key test. No accept operation.
5. Tag description as part of the same migration set; seed descriptions are data, not planning.

### 6.6 Oracles: what proves the feature works

| Oracle | What it proves | Cost |
|---|---|---|
| Owner-held quality set (existing Tags as labels + confirmed no-fit Tasks): P@3 >= 0.70, R@5 >= 0.80, no-fit >= 0.80, false-bind 0, act-band >= 0.90 vs weak <= 0.35 | The model is better than the baseline | One evening of export; one manual run, never in CI |
| `/stats` `untagged` series before/after (openapi.yaml:4183-4197, planning/stats.go:24) | G4: fewer Tasks carry no Tag at all | Already built; no new table |
| `planstore.CountActiveConflicts` before/after (conflicts.go:110) | G4: Tags make the Plan more suitable, not just fuller | Already built; one query |
| Golden payload with a Cycle mapping configured + sentinel key grep | Privacy (G-3, G-5) | Fixtures, no network |
| Fake provider at each deadline, one call and one usage row | Failure layering and cost accounting | Handler tests |
| `go tool task verify` + gen:check + mockup shots | Contract, schema, visual | The gate |

The two plan-quality oracles are the part neither proposal has: they answer the Owner's real
question ("did the Plan get better?") with signals the repo already computes, without storing a
single suggestion.

### 6.7 Rollout (four phases, each reversible)

| Phase | Ships | Proof | Off switch |
|---|---|---|---|
| 1. Seam, no cloud | ADR 0010, migrations, Tag description, settings, key vault, contract, local engine, full UI states, mocks | verify, offline suite, Owner-approved frames | aiEnabled = off (default) |
| 2. Stage A cloud | Jev adapter, bands, Suit filter, accept with the version guard, budget guards | fake suite, 20-Task live probe (p95, usage), quality gates | aiStageAProvider = local |
| 3. Stage B | LLM adapter, prompt, validators, create-and-accept, orphan recovery | validator suite, 4/5 usable-name check, no rows before accept | empty aiStageBModel |
| 4. On-create and tuning | post-create flag, threshold tuning from the holdout, usage view | create latency unchanged, holdout above gates | aiOnCreateEnabled = off |

## 7. What the Owner must decide

| # | Decision | Options | My recommendation |
|---|---|---|---|
| 1 | Does Q9's 2 s p95 cover Stage B? | (a) amend it by ADR for Stage B only; (b) require a <= 2 s model; (c) async with a stored job | (a). Stage B is explicit and cancellable; an async job would break Q3 |
| 2 | Catalog size and behaviour above the cap | (a) 120 questions, visible "catalog too large", baseline still works; (b) 60 hard error; (c) truncate by usage | (a). Never truncate a closed set; never fail silently either |
| 3 | New ErrorCode exception | (a) request the phase-M-style exception for 2 codes; (b) reuse existing codes; (c) 5 new codes | (a). Two codes, two strings, one design-task approval |
| 4 | Price defaults | (a) empty; metered calls refused until the Owner enters prices; (b) ship a vendor price default | (a). A stale price silently misreports money and violates §8.2 |
| 5 | Migration numbering | (a) 00018+ now; (b) depend on task 081 and take 00017 | (a). The AI feature need not wait for phase M |
| 6 | Keep accept/reject history? (D6) | (a) none; (b) a small event table | (a) for v1. Revisit only if precision@3 < 0.70 and tuning needs the signal |
| 7 | Scope of "Accept all" | (a) act-band rows only; (b) every visible row | (a). The weak band must stay a deliberate per-row choice |

## 8. What remains unproven, and what would prove it

- **Did the Plan get better?** Neither proposal measures it, and the RFP's acceptance criteria
  measure tagging, not planning. §6.6 gives the two cheap oracles; they must be written into the
  acceptance criteria before the feature ships.
- **Quality on real Tasks.** No number from the 15-Task seed means anything (C21/A.2). The
  holdout is the gate.
- **Jev's price, limits, retention and latency.** Unverified in the RFP, unverifiable offline.
  The design must work with prices and limits as Owner inputs; a console check and a 20-call probe
  are the cheapest proof.
- **Whether a generative Stage B can meet even 4 s on the Owner's LAN.** Measure before choosing
  the model; keep the abandon trigger.
- **Whether the model's reason text is acceptable Russian copy.** It is data, but the Owner will
  read it; review it on the holdout, not on the seed.

## 9. Provenance

- `docs/rfp/analysis/01-facts.md` - repo fact-check (claim-by-claim verdicts, top 10 defects).
- `docs/rfp/analysis/02-gates.md` - RFP contract audit (13 gates, 22 constraints, decisions,
  requirements, UX states, template coverage, 14 RFP ambiguities).
- `docs/rfp/analysis/03-design.md` - design critique (32 defects with counterexamples, seam cost,
  top five implementation traps).
- The Lead re-verified: `TaskPatch.version` behaviour (tasks.go:499-502, openapi.yaml:3066),
  `00017` reservation (data-model.md:455,491), contract rule 5 (api-planned.md:48-56), `/stats`
  untagged series (openapi.yaml:4183-4197), `planstore.Load`/`Inputs` (load.go:20-34).
- Not done: no vendor call, no code change, no `go tool task verify` (nothing to verify), no
  commit.
