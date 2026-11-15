# 02 — Requirements audit: the RFP as contract

Scope: RFP v2 (1589 lines) vs kimi (805) vs qwen (591). Rule applied: an item is **cov**ered only when the proposal shows the artefact (DDL, JSON, code, string, number, test); a promise of future work is at best **part**. Gates use pass/part/fail; constraints use none/violation. Citations are file:line.
Bottom line: **no gate rejects either proposal** (all 13 pass or pass*); the separation is §7.10 quality, R-8, Q9/Stage B, the catalog cap and the price basis.

## A. §11.1 pass/fail gates (checked before scoring)

| Gate | kimi | qwen | Note for Owner |
|---|---|---|---|
| G-1 spec+gen | pass — 3 ops in openapi, gen:check named (kimi.md:385-449) | pass — 3 ops, oapi+orval (qwen.md:319-345) | both also change existing ops (Kimi TaskPatch, Qwen Settings) |
| G-2 browser out of cloud | pass — browser→Go→provider only (kimi.md:24-37, 482) | pass — Go adapters, browser same-origin (qwen.md:54, 182-198) | — |
| G-3 Cycle filter+test | pass — model-input type gateway + Cycle-configured golden payload (kimi.md:532-535, 696) | pass — positive whitelist query + byte-identical test (qwen.md:200, 516) | qwen's filter is stronger (whitelist vs type boundary); both have the test |
| G-4 no key/network | pass — sync only on explicit action, off-state no decrypt (kimi.md:110-111, 510-513) | pass — no new loop, offline unaffected (qwen.md:58, 467) | both still call once for the explicit key test (J4) |
| G-5 key not logged | pass — planted-key grep of logs/errors/GET/screenshots (kimi.md:512-513, 705) | pass — sentinel key grep (qwen.md:410, 519) | — |
| G-6 write via updateTask | pass — accept click → createTag then updateTask (kimi.md:39-41, 301-306) | pass — same, no new write op (qwen.md:12, 253, 386) | Kimi adds optional TaskPatch.enforceVersion; still one write path (R-8) |
| G-7 interface+fake | pass — Classifier/Generator + HTTP fakes (kimi.md:100-103, 703-705) | pass — ai.Classifier/Proposer + aitest fakes (qwen.md:44-57, 509) | — |
| G-8 numbers | pass — tokens/$ per Task/day/month, p50/p95 both stages (kimi.md:661-673) | pass — price table, per-hop p50/p95/hard limits (qwen.md:475-499) | different price basis (J7); neither has a measurement |
| G-9 rollout+flag | pass — 4 phases, aiEnabled (kimi.md:741-752) | pass — 5 phases, aiEnabled (qwen.md:532-542) | — |
| G-10 unverified | pass — §15 (kimi.md:785-805) | pass — §15 table (qwen.md:577-591) | qwen upgrades RFP "not verified" facts; check J7 |
| G-11 write-only key | pass — GET booleans only, AES-GCM env key, ADR 0010, planted-secret tests (kimi.md:391-393, 499-513) | pass* — write-only, GET returns last4 (allowed by RFP §6.5), AES-GCM, ADR 0010 (qwen.md:371, 408-410) | *qwen's last4 is a plaintext key fragment in every backup; Kimi stricter |
| G-12 Q7 opt-in | pass — transient per-call flag, default off, preview (kimi.md:249, 324-325, 535-537) | pass — per-request flag, preview (qwen.md:330, 418, 517) | Q7 says "per Task"; R-4 allows transient (J12) |
| G-13 budget from usage | pass — ai_usage_monthly, 80 % warn, projected cap, subscription bypass (kimi.md:353, 486, 646, 675-680) | pass — token+money caps, 80/100 %, subscription not blocked (qwen.md:281-290, 401-403, 461, 489) | qwen models billing mode for Stage B only (J13) |

## B. §9 hard constraints C1–C22

| C | kimi | qwen | Note for Owner |
|---|---|---|---|
| C1 owner/roles | none | none | no user table, no author mark |
| C2 CSP | none — server-side adapters | none — server-side only | — |
| C3 plain HTTP | none — static bearer, no OAuth redirect (kimi.md:492-493) | none — subscription bearer (qwen.md:76, 398) | — |
| C4 secrets env→DB | none — ADR 0010, write-only, test, clear, mitigation (kimi.md:499-513) | none — ADR 0010, write-only, test, clear (qwen.md:408-410) | Q1 departure handled by both |
| C4b backup | none — AES-256-GCM, env key outside data dir (kimi.md:499-508) | none — same, ADR + README (qwen.md:410) | both name residual risk; no plaintext fallback |
| C5 CGO/one binary | none — stdlib only (kimi.md:502) | none — net/http + stdlib (qwen.md:54) | — |
| C6 pinned versions | none — "no new dependency" (kimi.md:502) | none — no dependency named; silent on A-2 | qwen should state "stdlib only" |
| C7 contract-first | none (kimi.md:385-387) | none (qwen.md:319) | — |
| C8 no UI text from server | none — machine codes + ru.ts (kimi.md:453-468) | none — model reason declared data (qwen.md:362) | J9: both display model-written reason |
| C9 new code→string | none — 5 codes + strings (kimi.md:453-468) | none — 4 codes + keys + why-not-reuse (qwen.md:379-386) | N5 "one code" read per failure class |
| C10 no Cyrillic in YAML | none (kimi.md:386) | none — English spec (qwen.md:319) | qwen's Russian prompt is code-side |
| C11 clock/Owner TZ | none — clock.Clock, month key in Owner TZ (kimi.md:360-361) | none (qwen.md:507) | — |
| C12 Cycle never leaves | none — filter + golden test (kimi.md:532-535, 696) | none — whitelist + test (qwen.md:200, 516) | as G-3 |
| C13 backups get stored data | none — aggregates only, no Task id/text (kimi.md:377) | none — "aggregates only, backups gain nothing personal" (qwen.md:312) | Kimi keeps ciphertext in settings; qwen adds last4 (G-11) |
| C14 no secrets/prompts/logs | none — counts/codes/durations only (kimi.md:467-468) | none — log allow-list (qwen.md:196) | — |
| C15 timeout/retry/429 | none — 2.5 s, zero auto retry, Retry-After surfaced (kimi.md:113-116) | none — 1.7 s, zero path retry, 429+Retry-After, breaker (qwen.md:88, 457-458) | qwen's one Stage-B repair re-ask is a charged second call (qwen.md:460); budgeted, but automatic |
| C16 degrade one feature | none | none | — |
| C17 session+CSRF | none — generated chain (kimi.md:385) | none — drawn in sequence (qwen.md:162) | — |
| C18 one Tag write path | none — updateTask only; enforceVersion closes the known version gap (kimi.md:396-399) | none on writes; accept trusts a fresh GET + union, no server version check on tagIds (qwen.md:253, 436) | R-8 only half-closed in qwen: a GET→PATCH race still replaces a newer set |
| C19 Owner decides | none — explicit click at every band (kimi.md:168-169) | none — same (qwen.md:140) | — |
| C20 tests real SQLite/no net | none — fakes, no socket (kimi.md:703-705) | none (qwen.md:509, 526) | — |
| C21 seed=behaviour | none — seed never a quality set (kimi.md:722-723) | none (qwen.md:528) | but §7.10#1 says "20 seed Tasks" — RFP contradicts itself (J11) |
| C22 autopilot keyless | none — tests need no key, live gates Owner-run (kimi.md:716-739) | none — ai:eval manual only, never CI (qwen.md:528) | — |

## C. §12 Owner decisions Q1–Q10 and consequences R-1…R-8

| Item | kimi | qwen | Note for Owner |
|---|---|---|---|
| Q1 key in DB | assumed — settings BLOB, write-only, test, clear, ADR 0010 (kimi.md:341-357, 391-393, 499-508) | assumed — ai_credentials table, write-only+last4, test, clear (qwen.md:272-279, 408) | both comply; see R-1 |
| Q2 Tag description | assumed — 00017 tags.description, Go 0–200, Tag/TagCreate/TagPatch, Settings, seed (kimi.md:327-336) | assumed — one 00017 with CHECK ≤200, contract, Settings, seed (qwen.md:269-270, 376, 421, 313) | migration numbering differs from Q2's letter (J8) |
| Q3 no suggestion stored | assumed — no table, self-contained answer, accept writes only (kimi.md:225-228, 379-381) | assumed — no table; lost answer is lost (qwen.md:309) | both add monthly usage aggregates — J3 |
| Q4 Stage B LLM | assumed — Generator interface, provider/model/base URL settings (kimi.md:100-103, 480) | assumed — Proposer interface + ai_stage_b_* settings (qwen.md:55, 295-298) | — |
| Q5 per-row+all | assumed — accept-all covers all retained rows, one updateTask (kimi.md:303-306, 547) | assumed — per-row + accept-all; recommends act band only (qwen.md:418, open q4) | "accept all" scope differs (J5) |
| Q6 on-create flag | assumed — create returns first, browser suggests after (kimi.md:477, 551-553) | assumed — same, browser-side (qwen.md:178, 419) | both keep P-4 path |
| Q7 Title default | assumed — per-call Description opt-in + preview (kimi.md:324-325, 535-537) | assumed — same (qwen.md:330, 418) | R-4 allows transient |
| Q8 budget modes | assumed — billing mode per stage, budget, warn/refuse (kimi.md:345, 350, 486) | assumed — token+money caps, subscription bypass; billing mode for B only (qwen.md:297-298, 401-403) | qwen treats Stage A as always metered (J13) |
| Q9 2 s p95 | **promises it for both stages**: A 0.6/2.0 s, B 1.0/2.0 s, timeout 2.5 s (kimi.md:672-673) | **A: browser ≤1.2 s, 1.7 s hard; B: p95 4 s, 8 s hard, abort 10 s, flagged** (qwen.md:88, 259, 493-498, 567) | qwen contradicts Q9 for Stage B but discloses it; Kimi promises a generative call in 2 s p95 — unverified (kimi.md:72-73) |
| Q10 toggle | assumed — aiEnabled=false, key→test→on, toggle is rollback (kimi.md:474-477, 510-513) | assumed — false, key→test→on (qwen.md:394, 401) | test action is the off-state exception (J4) |
| R-1 backup | handled — AES-GCM, env key lost ⇒ re-enter keys (kimi.md:499-508) | handled — same + README, lost env key ⇒ treat as no key (qwen.md:408-410) | main Q1 cost closed by both |
| R-2 write-only | handled — GET booleans only, PATCH-only write (kimi.md:391-392) | handled — GET configured+last4, PATCH-only write (qwen.md:371, 408) | — |
| R-3 descriptions cost | handled — 200 cap, ~75 tok/Tag, 5 k input at 60 Tags (kimi.md:70, 333, 655-659) | handled — 200 cap + token table by description length (qwen.md:269-270, 477-481) | — |
| R-4 per-Task opt-in | handled — transient, false again next call (kimi.md:324-325) | handled — per request, never stored (qwen.md:330) | — |
| R-5 spend accounting | handled — price columns, cost fixed at answer time (kimi.md:354-357, 375-376) | handled — price settings, non-retroactive (qwen.md:403) | qwen ships a non-zero price default (J7) |
| R-6 create fast path | handled — browser after success, failure keeps Task (kimi.md:551-553) | handled — same; create-latency proof in Phase 4 (qwen.md:419, 539) | — |
| R-7 no restart | handled — same process (kimi.md:505-507) | handled — decrypt per call, no cache (qwen.md:408) | — |
| R-8 unstable answer | handled — declares it; accept guarded by server enforceVersion (kimi.md:225-228, 396-399) | part — declares it; accept unions from a fresh GET, no server enforcement on tagIds (qwen.md:180, 436, 523) | Kimi atomic, qwen leaves a race (also C18) |

## D. §7 F1–F16 and N1–N14

| Item | kimi | qwen | Note for Owner |
|---|---|---|---|
| F1 every Tag+prob+confidence | cov — Noul per Tag + fits_any, probability + derived band (kimi.md:120-179) | cov — same + band (qwen.md:90-145) | neither fabricates a "confidence" number (correct); qwen uses 4 bands (F6) |
| F2 ≤10, no invented ids | cov — cap at free slots, ids from catalog (kimi.md:191-194) | cov — min(10, 10−current) (qwen.md:147) | — |
| F3 Suit before showing | cov — filters candidates, says so (kimi.md:181-198) | cov — filters, never rejects the request (qwen.md:149-153) | F3 allows either; both filter |
| F4 current Tags are input | cov — currentTags in state (kimi.md:143-145) | **part** — asserted as input, but the Stage A state carries title only, no current list (qwen.md:106-123, 147) | require current Tags in the request |
| F5 modal, fast | cov — p95 2.0 s at 60 Tags (kimi.md:50, 69-73) | cov — p95 ≤1.2 s but stated for 20 Nouls; 60-Tag latency not given (qwen.md:493-497) | qwen needs a 60-Tag latency line |
| F6 three bands | cov — act 0.85 / ask 0.60 / stop (kimi.md:166-172) | **part** — act 0.70 / ask 0.45 / weak 0.30 / drop (qwen.md:136-145) | F6 fixes three bands; vendor guidance supports a middle outcome (RFP §8.1) — Owner must accept 4 |
| F7 no-fit offers B | cov — stageBOffered (kimi.md:173-179, 406) | cov — «Предложить новый тег» (qwen.md:145, 431) | — |
| F8 B only after no-fit/low/click | cov — click only, never automatic (kimi.md:245-250) | cov (qwen.md:206) | — |
| F9 1–5 names, 1–40, unique | cov — schema + server validation (kimi.md:274-285) | cov (qwen.md:232-251) | — |
| F10 no contradiction | part — synonym proof impossible without a forbidden table; prompt+dup+Suit (kimi.md:287-299) | part — near-dup token check; "server cannot judge synonyms" (qwen.md:249-251) | honest in both; qwen's similar_name is a heuristic, not a guarantee |
| F11 create→attach recovery | cov — no compensating delete, reported residue (kimi.md:301-318) | cov — attach retry + deleteTag, but guarded only by taskCount=0 (qwen.md:253-257) | a fresh Tag can gain a Day rule before the delete; guard needs dayRuleCount/usedByCycle too |
| F12 proposal never a Tag | cov — no row on reject (kimi.md:306-318) | cov — no row; only the orphan Tag on partial failure (qwen.md:256-257) | — |
| F13 Q7 payload | cov — Title default, per-call opt-in, preview (kimi.md:324, 535-537) | cov (qwen.md:330, 418) | — |
| F14 key UX | cov (kimi.md:391-393, 443-449, 510-513) | cov (qwen.md:371-376, 408) | qwen returns last4 (G-11) |
| F15 budget | cov (kimi.md:353, 675-680) | cov (qwen.md:281-290, 489) | — |
| F16 Tag description | cov — 0–200, Settings «Теги», criteria text (kimi.md:333-336, 147-154) | cov — CHECK ≤200, textarea, criteria.true/false (qwen.md:269-270, 110-111, 421) | qwen's criteria-on-noul is not in RFP §8.1 — verify (D5) |
| N1 call from Go | cov (kimi.md:92-98) | cov (qwen.md:54, 182-198) | — |
| N2 no Cycle | cov — filter + golden test (kimi.md:532-535) | cov — whitelist + byte-identical test (qwen.md:200, 516) | — |
| N3 key never visible | cov — greps logs/errors/responses/screenshots (kimi.md:512-513) | cov — logs/errors/responses (qwen.md:519) | — |
| N4 offline app | cov — no call on start/save/plan (kimi.md:110-111) | cov (qwen.md:467) | — |
| N5 one stable code | cov* — 5 new codes, each one message + retry (kimi.md:453-468) | cov* — 4 new codes (qwen.md:379-386) | read "one" per failure class; more codes = more ru.ts debt |
| N6 timeout/retry/429 | cov — 2.5 s, 0 retries, Retry-After (kimi.md:113-116) | cov — 1.7 s, breaker, one B repair (qwen.md:457-460) | repair re-ask = automatic second charge |
| N7 fake+no net | cov (kimi.md:100-103, 703-705) | cov (qwen.md:57, 509) | — |
| N8 fixture+independent oracle | cov — Owner-frozen eval file (kimi.md:716-739) | cov — 120-Task eval harness (qwen.md:528) | — |
| N9 CGO/pins | cov — no new dep (kimi.md:502) | cov* — stdlib only, but A-2 not stated (qwen.md:54) | thin statement |
| N10 one binary | cov — no separate runtime (kimi.md:741-752) | cov — no new process/loop (qwen.md:58) | — |
| N11 ru.ts strings | cov — §8.2 strings + codes (kimi.md:581-621) | cov — §8 ru.ts list (qwen.md:440) | — |
| N12 cost visible | cov — per Task/day/month + request caps (kimi.md:655-673) | cov — token cap + money cap + cost table (qwen.md:475-489) | — |
| N13 key in backups | cov — encryption (kimi.md:499-508) | cov — encryption (qwen.md:410) | — |
| N14 toggle off | **part** — test action decrypts/calls while off (kimi.md:443-449); no Task-side strings, Settings section visible | **part** — same, and states the reading (qwen.md:442) | N14 is absolute; Q10 requires key→test→enable — settle the exception (J4) |

## E. §7.6 data-model decisions D1–D10

| D | kimi | qwen | Note |
|---|---|---|---|
| D1 key storage | settings BLOB + AES-GCM + ADR 0010 + write-only + backup mitigation (kimi.md:346, 351, 499-508); cost: env-key rotation forces re-entry | ai_credentials (ciphertext+nonce+last4) + AES-GCM + ADR 0010 (qwen.md:272-279, 408-410); cost: lost env key ⇒ treat as no key | both state the cost; qwen's last4 lands in backups |
| D2 settings | 16 keys with defaults, per-stage provider/model/billing/price (kimi.md:341-357, 474-490) | 15 keys with defaults, act/ask thresholds, token cap (qwen.md:292-306, 392-406) | both cover the mandated list |
| D3 no suggestion stored | no table; self-contained response; accept writes (kimi.md:379-381) | no table; response lost with the tab (qwen.md:309) | J3 |
| D4 Tag description | 00017 DDL, 0–200 code points, contract, Settings, seed (kimi.md:327-336) | 00017 DDL with CHECK, contract, Settings, seed (qwen.md:269-270, 376, 421, 313) | both complete |
| D5 catalog to model | names + descriptions + default Importance; 5 k input/60 Tags (kimi.md:147-154, 663) | instructions + criteria.true/false + importance; token table by size (qwen.md:126, 477-481) | both state token cost; qwen's criteria-on-noul needs vendor confirmation |
| D6 accept recorded (open) | choose nothing; cost: no private text in backups (kimi.md:380-382) | choose nothing (qwen.md:309) | both state the retention cost |
| D7 triggers | on demand + on create behind flag; create-first (kimi.md:477, 551-553) | same; browser-side async (qwen.md:175-180) | both prove create never waits |
| D8 sync/async (open) | sync both, 2.5 s timeout, no queue (kimi.md:84-121) | sync A; B sync at 8 s, flagged (qwen.md:86-88, 259) | the Q9 split (J1) |
| D9 batch (open) | no v0 batch; future ≤20 with estimate, $0.24/re-run (kimi.md:682-685) | deferred to Phase 5, client loop ≤20; 150-Task re-run $0.0076 (qwen.md:540, 484) | both costed |
| D10 Stage B seam | Generator interface + settings + verbatim prompt + JSON schema (kimi.md:252-282) | Proposer interface + settings + prompt + schema (qwen.md:208-240) | complete in both |

## F. §7.5 UX states (ten)

| State | kimi | qwen | Note |
|---|---|---|---|
| idle | state row; «Предложить теги», absent when off (kimi.md:566, 582) | button absent when aiEnabled=false (qwen.md:428, 440) | — |
| loading | spinner «Получаем предложения…», other props editable (kimi.md:567, 585) | «Подбираем теги…», edits/save/close live (qwen.md:429, 440) | both keep the modal usable |
| result | ≤10 rows, band text, accept/remove; never looks applied (kimi.md:568, 584) | same, band as text (qwen.md:430) | — |
| no-fit | «Подходящих существующих тегов не найдено» + B (kimi.md:570, 597) | «Ни один существующий тег не подходит.» + B (qwen.md:431) | — |
| new Tag | «Новый тег», reason, «Создать и принять» (kimi.md:571, 595) | same (qwen.md:432) | — |
| low confidence | «Низкая уверенность: {p}%» text (kimi.md:572, 590) | «Возможно» / «Слабое совпадение» text (qwen.md:433) | qwen's weak band is extra; both text-not-colour |
| error | one sentence + retry + word match, save unaffected (kimi.md:573, 593) | «Не удалось получить предложения» + retry (qwen.md:434) | — |
| offline/no key | banner + baseline action; no key → setup (kimi.md:574-575, 618) | «нет связи с моделью» / «ключ не задан» + local (qwen.md:435) | — |
| stale | «Предложения устарели. Обновить» (kimi.md:577, 603) | «Задача изменилась. Обновить предложения» (qwen.md:436) | — |
| archived | no affordance, task_archived (kimi.md:577) | no panel, no button (qwen.md:437) | — |

## G. §10.1 template 1–15, §10.2 matrix, §10.3 diagrams

| Template | kimi | qwen | Note |
|---|---|---|---|
| 1 five lines+diagram+3 steps | present (kimi.md:7-37) | present (qwen.md:9-59) | — |
| 2 assumptions+checks | present — 7 (kimi.md:64-80) | present — 12 (qwen.md:63-78) | — |
| 3 Stage A | present — request/response, Noul set, bands, Suit, seed JSON (kimi.md:82-228) | present — same (qwen.md:82-198) | qwen misses current Tags in state (F4) |
| 4 Stage B | present — verbatim prompt, schema, validation, accept failure (kimi.md:243-318) | present — same (qwen.md:204-257) | — |
| 5 data model | present — DDL, no-change list, existing rows (kimi.md:320-382) | present — DDL, no-change, retention, seed (qwen.md:263-313) | qwen merges everything into 00017 (J8) |
| 6 API delta | present — sketch per op, codes, generated types (kimi.md:383-468) | present — YAML sketch, codes, types (qwen.md:317-386) | Kimi also changes TaskPatch (J14) |
| 7 settings/secrets | present — keys, defaults, storage (kimi.md:470-513) | present (qwen.md:390-410) | — |
| 8 UI delta | present — surfaces, states, ru.ts, frames (kimi.md:539-627) | present — surfaces, states, ru.ts, frames (qwen.md:414-444) | Kimi puts unbuilt frames in web/mockups/src/frames/; repo convention is web/mockups/planned/ (J10) |
| 9 failure/degradation | present — 17-row table (kimi.md:629-647) | present — 18-row table (qwen.md:448-467) | — |
| 10 cost/latency | present — table, 4 phases of numbers (kimi.md:653-685) | present — verified-price table, per-hop budget (qwen.md:471-501) | — |
| 11 tests+oracles | present — unit, fakes, eval file, commands (kimi.md:687-739) | present — unit/handler/web/eval, commands (qwen.md:505-528) | — |
| 12 rollout | present — 4 phases + proof + switch (kimi.md:741-752) | present — 5 phases + proof + switch (qwen.md:532-542) | — |
| 13 risks | present — 9 ranked + abandon triggers (kimi.md:754-766) | present — 10 ranked + abandon triggers (qwen.md:546-559) | — |
| 14 open questions | present — 5, options+recommendation (kimi.md:768-783) | present — 7, options+recommendation (qwen.md:565-573) | — |
| 15 could not verify | present (kimi.md:785-805) | present (qwen.md:577-591) | qwen's "verified today" block is the J7 issue |
| 10.2 variant matrix | present — V1/V2/V3, V1 first, all 11 criteria (kimi.md:45-57) | present — V1/V2/V3, V1 first, all 11 criteria (qwen.md:19-31) | both mandatory matrix complete |
| 10.3 three diagrams | present — seq (kimi.md:24-37), component (86-98), privacy (517-530) | present — component (qwen.md:37-59), seq (157-173), privacy (182-198) | Kimi uses ASCII flows, content complete |

## H. §7.10 acceptance 1–10 and Appendix A.4 1–5

| Criterion | kimi | qwen | Note |
|---|---|---|---|
| 7.10#1 top-3 on 20 seed Tasks, Suit safe | part — seed quality refused (C21), replaced by 100–150-Task holdout; Suit tested on seed (kimi.md:697-699, 722-735) | part — same, 120-Task holdout (qwen.md:514, 528) | RFP defect: says 20 seed Tasks, seed has 15 (A.1) and A.2 forbids seed quality (J11) |
| 7.10#2 no-fit + B 4/5 | covered — 5 verified no-fit Tasks, 4/5 (kimi.md:732) | covered — 4/5 usable (qwen.md:528) | — |
| 7.10#3 version rises, views refetch | covered — enforceVersion, version test, refetch fixtures (kimi.md:710-712) | covered (qwen.md:522) | — |
| 7.10#4 key removed, every page works | part — startup + off-state tested; "every page" not named (kimi.md:709) | part — design guarantee + manual-Tags test; no every-page test (qwen.md:467, 526) | add one test |
| 7.10#5 network blocked | covered — timeout fake + offline state + manual editing (kimi.md:703-709) | covered (qwen.md:521, 526) | — |
| 7.10#6 no network, no key | covered (kimi.md:704) | covered (qwen.md:526) | — |
| 7.10#7 no key/prompt/Description in logs | part — greps key and prompt; full Description not explicitly sentinel-tested (kimi.md:705, 512) | covered — key + full Description (qwen.md:519) | Kimi add a Description sentinel |
| 7.10#8 payload Title/both | covered (kimi.md:690-692) | covered (qwen.md:517) | — |
| 7.10#9 off→stable code, 0 calls | covered (kimi.md:456, 709) | covered (qwen.md:518) | — |
| 7.10#10 budget | covered — cap, projected cap, subscription bypass (kimi.md:706) | covered (qwen.md:520) | — |
| A.4#1 fixed fixture, same sets | part — golden request + seed Suit fixtures, but no "same Tag set every run" handler test named (kimi.md:689-699) | covered — seed fixture → identical sets (qwen.md:513) | Kimi add the handler test |
| A.4#2 Suit-breaking fake rejected | covered (kimi.md:697-699) | covered (qwen.md:514) | — |
| A.4#3 41-char/duplicate rejected | covered (kimi.md:702) | covered (qwen.md:515) | — |
| A.4#4 no socket, log grep | covered (kimi.md:704-705) | covered (qwen.md:519, 526) | — |
| A.4#5 updateTask, version, refetch | covered (kimi.md:710-712) | covered (qwen.md:522) | — |

## I. §9.1 must-not list

Items 1–9 clear in both: no browser call, no Cycle, no key/prompt/Description logged, no unattended write, no save/startup wait, no SQL/schema/generated-tree access, every code has its string, no fine-tuning, no MCP dependency. Item 10 clear in both (ADR 0010 + encryption). **No proposal asserts a forbidden behaviour.** Borderline, outside the must-not list: qwen's "verified price" against RFP §8.2 (J7), qwen's catalog truncation against F1 (J2), qwen's Stage-B 8 s against Q9 (J1), Kimi's mockup tree against repo convention (J10).

## J. Where the RFP is under-specified and the two proposals read it differently

1. **Q9 scope.** Kimi reads 2 s p95 as applying to both stages (kimi.md:672-673); qwen reads it as Stage A only and openly ships Stage B at 4 s p95 / 8 s hard (qwen.md:259, 493-498, open q1). §12 Q9 says "for one Task", not "per stage". Owner must rule: Stage-B exception (then say so in the ADR) or async Stage B.
2. **Is the Tag catalog cap a product limit?** Kimi refuses >60 Tags as validation_failed and never truncates (kimi.md:68-69, 418); qwen chunks 120 and truncates >240 with catalogTruncated (qwen.md:97), which contradicts F1 "answers for every Tag in the catalog". Decide the cap, the behaviour above it, and whether F1 permits partial answers.
3. **"No storage" vs a usage table.** Q3/D3 forbid storing a suggestion; both add monthly token/cost aggregates (kimi.md:359-368; qwen.md:281-290) and qwen stores key last4. Agree that aggregates are not "storage of a suggestion", and whether cost/tokens per month may enter backups.
4. **N14 vs Q10.** Both decrypt and call for «Проверить ключ» with the feature off and show Settings AI strings (kimi.md:443-449; qwen.md:442). N14 says "no call, no key read, no new UI string" — state the key-test exception in the ADR/contract, or the gate will be read as failed by one Owner and passed by another.
5. **«Принять всё» scope.** Kimi accepts all retained rows (kimi.md:303-306, 547); qwen recommends act-band only (qwen.md:418, open q4). Q5 fixed the controls, not the set.
6. **F4 current Tags as input.** Kimi sends currentTags in the state (kimi.md:143-145); qwen asserts it but the request has title only (qwen.md:106-123, 147). Decide whether excluding current Tags from the output is enough for F4.
7. **Price basis.** RFP §8.2: pricing "not verified" and "must not build a budget … on the unverified rows"; qwen declares $0.042/Mtok verified on 2026-11-13 and ships it as a DB default and budget basis (qwen.md:74, 304-305, 403, 473, 591); Kimi requires Owner-entered prices (kimi.md:486, 774-775). Owner: accept the vendor page as evidence (then update §8.2) or force empty defaults.
8. **Q2 migration letter.** Q2 says "migration 00017 for «tags.description»": Kimi has 00017 desc + 00018 AI (kimi.md:327-338); qwen has one 00017 for everything (qwen.md:265-307). Cosmetic, but the task list will follow one numbering.
9. **Model reason on screen.** C8/A-7: the server never sends UI text; both return a model-authored reason string that the browser shows (kimi.md:429; qwen.md:362). Confirm model text is data, not a UI string.
10. **Mockup location.** qwen puts unbuilt-feature frames under web/mockups/planned/ (qwen.md:444); Kimi names web/mockups/src/frames/ (kimi.md:624). The repo convention (ADR 0008 / AGENTS.md) is planned overrides for unbuilt features; the design task needs one answer.
11. **§7.10#1 "20 seed Tasks".** The seed has 15 Tasks (A.1) and A.2/C21 forbid seed quality numbers; both proposals correctly replace it with an Owner-labelled holdout. Rewrite the criterion before scoring it.
12. **Q7 "per Task" vs R-4 "transient".** Q7 says the Owner enables Description "for that Task"; R-4 allows a transient choice; both choose transient per call (kimi.md:324-325; qwen.md:330). Confirm the transient reading is the fixed one.
13. **Stage A billing mode.** Q8's two billing modes are modelled per stage by Kimi (kimi.md:345, 350) but only for Stage B by qwen (qwen.md:297-298). Decide whether a subscription can serve Stage A too.
14. **Kimi's TaskPatch.enforceVersion.** An optional contract delta, justified under §7.2 ("any other schema delta must be optional and justified") and the only atomic fix for R-8/C18; qwen leaves the race. Accept it or require another atomic mechanism.
