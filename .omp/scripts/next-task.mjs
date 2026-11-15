#!/usr/bin/env node
// Task selector and wave planner for the OMP task-orchestrator skill.
//
// Read-only. Every document is read from refs, never from a working tree, so the branch checked
// out in the main checkout does not matter. State comes from:
//   - docs/tasks/README.md on `main`: the status of a task without a branch
//   - docs/tasks/README.md on the task's branch: the status of a task with a branch (an executor
//     commits `review` or `blocked` on its own branch, so `main` alone would misread it)
//   - git branches task/NNN-* and git worktrees
//   - the `## Files` table of each task file: hand-written files, to keep parallel lanes disjoint
//   - the orchestrator ledger .omp/state/orchestrator.json: lanes started by the orchestrator
//   - the `## Dependencies` section of each task file: Owner tasks, which the orchestrator never runs
//
// A dependency is satisfied when it is `done` on `main`, or when its branch says `review` and the
// ledger holds no parked or unfinished lane for it. A blocked, parked or unfinished dependency
// never satisfies: a task must not build on unfinished work.
//
// Usage: node .omp/scripts/next-task.mjs [--lanes K] [--only 032,033,051-053]

import { readFileSync, existsSync } from "node:fs";
import { execFileSync, spawnSync } from "node:child_process";
import { dirname, join, relative } from "node:path";

const argv = process.argv.slice(2);

function argValue(name) {
  const i = argv.indexOf(name);
  return i < 0 ? null : argv[i + 1] ?? null;
}

const lanesWanted = Math.min(3, Math.max(1, Number(argValue("--lanes")) || 3));

// `--only 032,051-053` narrows the wave to these task numbers.
function parseOnly(value) {
  if (!value) return null;
  const set = new Set();
  for (const part of value.split(",").map((p) => p.trim()).filter(Boolean)) {
    const range = /^(\d{3})-(\d{3})$/.exec(part);
    if (range) {
      for (let n = Number(range[1]); n <= Number(range[2]); n++) set.add(String(n).padStart(3, "0"));
    } else if (/^\d{3}$/.test(part)) set.add(part);
  }
  return set;
}
const only = parseOnly(argValue("--only"));

function git(args) {
  try {
    return execFileSync("git", args, { cwd: root, encoding: "utf8", stdio: ["ignore", "pipe", "ignore"] });
  } catch {
    return "";
  }
}

// The main checkout is the parent of the common git dir, also when this runs inside a worktree.
let root = process.cwd();
const commonDir = git(["rev-parse", "--path-format=absolute", "--git-common-dir"]).trim();
root = commonDir ? dirname(commonDir) : root;

const MAIN = "refs/heads/main";
const onMain = (path) => git(["show", `${MAIN}:${path}`]);
const mainReadme = onMain("docs/tasks/README.md");
if (!mainReadme) {
  console.log(JSON.stringify({ error: "docs/tasks/README.md not found on " + MAIN, repo: root }, null, 2));
  process.exit(1);
}

const WORKTREE_DIR = ".omp/worktrees";
const LEDGER_PATH = join(root, ".omp", "state", "orchestrator.json");
const GENERATED_PREFIXES = ["internal/apigen/", "internal/db/store/", "web/src/api/gen/"];
// Several lanes may add keys to these files at once; they never force lanes apart.
const SOFT_SHARED = new Set(["web/src/i18n/ru.ts"]);
const IN_FLIGHT = new Set(["plan", "tests", "implement", "gate", "review", "repair"]);

const isGenerated = (path) => GENERATED_PREFIXES.some((prefix) => path.startsWith(prefix));
// A path-shaped token has a separator or a file extension; this drops backticked symbols such as
// `DeleteProject` that appear in the prose of a Files cell.
const isPathShaped = (token) => token.includes("/") || token.includes("\\") || /\.[a-z0-9]{1,8}$/i.test(token);
const norm = (path) => path.replace(/\\/g, "/");

function filesOf(text) {
  const files = [];
  let inFiles = false;
  for (const line of text.split(/\r?\n/)) {
    if (/^##\s+Files\s*$/.test(line)) {
      inFiles = true;
      continue;
    }
    if (inFiles && /^##\s+/.test(line)) break;
    if (!inFiles) continue;
    const row = /^\|\s*(.*?)\s*\|/.exec(line);
    if (!row) continue;
    for (const match of row[1].matchAll(/`([^`]+)`/g)) {
      if (!isGenerated(match[1]) && isPathShaped(match[1])) files.push(match[1]);
    }
  }
  return [...new Set(files)];
}

// Only ids from the frame table of docs/design/README.md are frames; task files also mention
// state names such as `39-card-states-drag` that are not. A task that builds no UI (no
// `web/src/` path in its Files table) gets no frames, even when it lists them: 032 names every
// frame as a screenshot target. Each frame comes with the registry file of the mockup app that
// holds its entry (ADR 0008), or null when the registry has none yet.
const knownFrames = new Set([...onMain("docs/design/README.md").matchAll(/^\|\s*(\d{2}-[a-z][a-z0-9-]*)\s*\|/gm)].map((m) => m[1]));
const registryOf = new Map();
for (const line of git(["grep", "-n", "-E", "id: '[0-9]{2}-", MAIN, "--", "web/mockups/src/frames"]).split(/\r?\n/)) {
  const hit = /^[^:]+:([^:]+):\d+:.*id: '(\d{2}-[a-z][a-z0-9-]*)'/.exec(line);
  if (hit && !registryOf.has(hit[2])) registryOf.set(hit[2], hit[1]);
}
const framesOf = (text, files) =>
  files.some((file) => file.startsWith("web/src/"))
    ? [...new Set([...text.matchAll(/\b(\d{2}-[a-z][a-z0-9-]*)\b/g)].map((m) => m[1]))]
        .filter((id) => knownFrames.has(id))
        .map((id) => ({ id, registry: registryOf.get(id) || null }))
    : [];

// An Owner task is worked with the Owner in the session, never by the orchestrator: its
// `## Dependencies` section names the design-mockup-task skill or says that the
// task-orchestrator does not run it (065, 045–050). A task whose Files table names an archived
// `docs/design/*.pen` file (R14) is held back the same way.
function sectionOf(text, name) {
  const lines = [];
  let inside = false;
  for (const line of text.split(/\r?\n/)) {
    if (/^##\s+/.test(line)) {
      if (inside) break;
      inside = line.replace(/^##\s+/, "").trim() === name;
      continue;
    }
    if (inside) lines.push(line);
  }
  return lines.join("\n");
}
function ownerOf(text, files) {
  const deps = sectionOf(text, "Dependencies");
  if (/\/(?:skill:)?design-mockup-task\b/.test(deps)) return "worked with the Owner: /skill:design-mockup-task";
  if (/task-orchestrator/.test(deps)) return "worked with the Owner: its Dependencies exclude the task-orchestrator";
  if (files.some((file) => /^docs\/design\/.*\.pen$/.test(file))) return "names an archived docs/design/*.pen file (R14)";
  return null;
}

function parseIndex(text) {
  const rows = new Map();
  for (const line of text.split(/\r?\n/)) {
    const row = /^\|\s*(\d{3})\s*\|/.exec(line);
    if (!row) continue;
    const cells = line.split("|").map((cell) => cell.trim());
    const link = /\((\d{3}-[a-z0-9-]+)\.md\)/.exec(cells[2] || "");
    if (!link) continue;
    const deps = (cells[3] || "").replace(/[—–]/g, "").replace(/\s/g, "");
    rows.set(row[1], {
      number: row[1],
      task: link[1],
      deps: deps ? deps.split(",").filter(Boolean) : [],
      parts: Number(cells[4]) || 1,
      status: (cells[5] || "").toLowerCase(),
    });
  }
  return rows;
}

function readLedger() {
  if (!existsSync(LEDGER_PATH)) return {};
  try {
    return JSON.parse(readFileSync(LEDGER_PATH, "utf8")).lanes || {};
  } catch {
    return { __invalid: true };
  }
}

function listWorktrees() {
  const list = [];
  let current = null;
  for (const raw of git(["worktree", "list", "--porcelain"]).split(/\r?\n/)) {
    const line = raw.trim();
    if (!line) {
      if (current?.path) list.push(current);
      current = null;
      continue;
    }
    if (line.startsWith("worktree ")) current = { path: line.slice(9) };
    else if (line.startsWith("branch ") && current) current.branch = line.slice(7).replace(/^refs\/heads\//, "");
  }
  if (current?.path) list.push(current);
  return list.map((entry) => {
    const rel = norm(relative(root, entry.path));
    return { path: norm(entry.path), rel, branch: entry.branch || null, main: rel === "", managed: rel.startsWith(WORKTREE_DIR + "/") };
  });
}

const ledgerRaw = readLedger();
const worktrees = listWorktrees();
const worktreeOfBranch = new Map(worktrees.filter((w) => w.branch && !w.main).map((w) => [w.branch, w]));

// A ledger entry counts only while its worktree exists; without it the Owner has settled the lane.
const ledger = {};
for (const [task, entry] of Object.entries(ledgerRaw)) {
  if (task === "__invalid") continue;
  const wt = worktrees.find((w) => w.managed && w.rel === `${WORKTREE_DIR}/${task}`);
  // A ledger written before ADR 0008 may hold the retired stage `design`: that lane never reached
  // its executor, so it resumes at planning.
  if (wt) ledger[task] = entry?.stage === "design" ? { ...entry, stage: "plan" } : entry;
}

const mainIndex = parseIndex(mainReadme);
const branchOf = new Map();
for (const branch of git(["branch", "--list", "task/*", "--format=%(refname:short)"]).split("\n").map((b) => b.trim()).filter(Boolean)) {
  const match = /^task\/(\d{3})-/.exec(branch);
  if (match) branchOf.set(match[1], branch);
}

const tasks = new Map();
for (const [number, row] of mainIndex) {
  const branch = branchOf.get(number) || null;
  const text = onMain(`docs/tasks/${row.task}.md`);
  const branchStatus = branch ? parseIndex(git(["show", branch + ":docs/tasks/README.md"])).get(number)?.status : null;
  const files = filesOf(text);
  tasks.set(number, {
    ...row,
    mainStatus: row.status,
    status: branchStatus || row.status,
    branch,
    files,
    frames: framesOf(text, files),
    owner: ownerOf(text, files),
    ledger: ledger[row.task] || null,
  });
}

function satisfiedBy(dep) {
  const task = tasks.get(dep);
  if (!task) return { ref: null, why: "unknown task " + dep };
  if (task.mainStatus === "done") return { ref: "refs/heads/main" };
  if (!task.branch) return { ref: null, why: task.task + " has no branch" };
  if (task.ledger?.stage === "parked") return { ref: null, why: task.task + " is parked" };
  if (task.ledger && IN_FLIGHT.has(task.ledger.stage)) return { ref: null, why: task.task + " is unfinished (" + task.ledger.stage + ")" };
  if (task.status !== "review") return { ref: null, why: task.task + " is " + task.status + " on its branch" };
  const holder = worktreeOfBranch.get(task.branch);
  if (holder && task.ledger?.stage !== "accepted") return { ref: null, why: task.task + " is held in " + (holder.rel || holder.path) };
  return { ref: "refs/heads/" + task.branch };
}

const SERVER = /^(cmd|internal)\//;
const WEB = /^web\//;
const CONTRACT = (file) => file === "api/openapi.yaml" || file === "docs/spec/data-model.md" || file.startsWith("internal/db/migrations/");

function routeOf(task, resume) {
  const why = [];
  if (task.parts >= 2) why.push(task.parts + " Parts");
  if (task.files.some(CONTRACT)) why.push("contract or schema");
  if (task.files.length > 8) why.push(task.files.length + " files");
  if (task.files.some((f) => SERVER.test(f)) && task.files.some((f) => WEB.test(f))) why.push("server + web");
  if (resume) why.push("resumed branch");
  return why.length
    ? { executor: "task-executor-complex", why: why.join(", ") }
    : { executor: "task-executor", why: `1 Part, ${task.files.length} files` };
}

function laneOf(task, resume) {
  const refs = task.deps.map((dep) => satisfiedBy(dep).ref).filter(Boolean);
  const base = refs.length ? refs[refs.length - 1] : "refs/heads/main";
  const merges = [];
  for (const ref of refs) if (ref !== base && !merges.includes(ref)) merges.push(ref);
  if (refs.length && refs.includes("refs/heads/main") && base !== "refs/heads/main" && !merges.includes("refs/heads/main")) merges.push("refs/heads/main");
  return {
    number: task.number,
    task: task.task,
    branch: task.branch || "task/" + task.task,
    worktree: `${WORKTREE_DIR}/${task.task}`,
    base,
    merges,
    parts: task.parts,
    deps: task.deps,
    files: task.files,
    frames: task.frames,
    plan: task.ledger?.plan || null,
    status: task.status,
    resume,
    ...routeOf(task, resume),
  };
}

const out = { recovered: [], resumable: [], eligible: [], produced: [], waiting: [], blocked: [], parked: [], owner: [], held: [], keptForReview: [] };

for (const task of tasks.values()) {
  if (task.mainStatus === "done") continue;
  const entry = task.ledger;
  const foreign = task.branch && worktreeOfBranch.get(task.branch);
  if (entry?.stage === "parked") {
    out.parked.push({ number: task.number, task: task.task, reason: entry.reason, worktree: `${WORKTREE_DIR}/${task.task}` });
    continue;
  }
  // The Owner works an Owner task in the session: it is listed with its dependencies, never
  // offered for a wave, recovered or resumed.
  if (task.owner) {
    const missing = task.deps.map(satisfiedBy).filter((s) => !s.ref).map((s) => s.why);
    out.owner.push({ number: task.number, task: task.task, status: task.status, why: task.owner, ...(missing.length ? { waitingOn: missing } : {}) });
    continue;
  }
  if (entry && IN_FLIGHT.has(entry.stage)) {
    // A branch that says `blocked` holds a questions file the Owner has not answered: park it.
    let next = "implement";
    if (task.status === "blocked") next = "park";
    else if (task.status === "review") next = "gate";
    else if (!entry.plan) next = "plan";
    else if (entry.stage === "tests" || !entry.tests) next = "tests";
    out.recovered.push({ ...laneOf(task, true), next, ledgerStage: entry.stage, ...(next === "park" ? { questions: `docs/tasks/${task.task}.questions.md` } : {}) });
    continue;
  }
  if (entry?.stage === "accepted") {
    if (entry.worktreeKept) out.keptForReview.push({ number: task.number, task: task.task, worktree: `${WORKTREE_DIR}/${task.task}` });
  } else if (foreign) {
    out.held.push({ number: task.number, task: task.task, worktree: foreign.rel || foreign.path, why: foreign.managed ? "worktree without a ledger entry" : "branch checked out in another worktree" });
    continue;
  }
  if (task.status === "review") {
    if (task.branch) out.produced.push({ number: task.number, task: task.task, branch: task.branch });
    continue;
  }
  if (task.status === "blocked") {
    out.blocked.push({ number: task.number, task: task.task, questions: `docs/tasks/${task.task}.questions.md` });
    continue;
  }
  const missing = task.deps.map(satisfiedBy).filter((s) => !s.ref).map((s) => s.why);
  if (missing.length) {
    out.waiting.push({ number: task.number, task: task.task, waitingOn: missing });
    continue;
  }
  if (task.branch) out.resumable.push(laneOf(task, true));
  else if (task.status === "in-progress") out.resumable.push(laneOf(task, false));
  else out.eligible.push(laneOf(task, false));
}

// Greedy file-disjoint wave: recovered lanes first (whatever --only says), then resumable, then
// eligible. Two lanes that touch the same hand-written file never run together.
const narrowed = (lane) => !only || only.has(lane.number);
const candidates = [...out.recovered, ...out.resumable.filter(narrowed), ...out.eligible.filter(narrowed)];
const wave = [];
const later = [];
const taken = new Set();
for (const lane of candidates) {
  const hard = lane.files.filter((file) => !SOFT_SHARED.has(file));
  const clash = hard.filter((file) => taken.has(file));
  if (wave.length >= lanesWanted || clash.length) {
    later.push({ number: lane.number, task: lane.task, why: clash.length ? "shares " + clash.join(", ") + " with a lane of this wave" : "no free lane" });
    continue;
  }
  wave.push(lane);
  for (const file of hard) taken.add(file);
}

const isIgnored = (path) => spawnSync("git", ["check-ignore", "-q", path], { cwd: root }).status === 0;

// For --only: where every named task stands, so the plan can say why a task is not in the wave.
const named = only
  ? [...only].map((number) => {
      const task = tasks.get(number);
      if (!task) return { number, class: "unknown" };
      if (task.mainStatus === "done") return { number, task: task.task, class: "done" };
      if (wave.some((lane) => lane.number === number)) return { number, task: task.task, class: "wave" };
      const deferred = later.find((item) => item.number === number);
      if (deferred) return { number, task: task.task, class: "later", why: deferred.why };
      for (const [cls, list] of Object.entries(out)) {
        const hit = list.find((item) => item.number === number);
        if (hit) return { number, task: task.task, class: cls, ...(hit.why ? { why: hit.why } : {}), ...(hit.waitingOn ? { waitingOn: hit.waitingOn } : {}) };
      }
      return { number, task: task.task, class: task.status };
    })
  : null;

console.log(
  JSON.stringify(
    {
      repo: root,
      lanes: lanesWanted,
      wave,
      later,
      named,
      ...out,
      preflight: {
        clean: git(["status", "--porcelain"]) === "",
        // Probe child paths: a trailing-slash ignore rule matches directories only.
        ignored: isIgnored(`${WORKTREE_DIR}/probe`) && isIgnored(".omp/state/probe"),
        ledgerValid: !ledgerRaw.__invalid,
        worktrees: worktrees.filter((w) => !w.main).map(({ rel, branch, managed }) => ({ path: rel, branch, managed })),
      },
    },
    null,
    2,
  ),
);
