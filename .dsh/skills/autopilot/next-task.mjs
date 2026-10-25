#!/usr/bin/env node
// Deterministic task selector and wave planner for the microjira autopilot in DSH.
//
// State comes from four sources only:
//   - docs/tasks/README.md on `main`   : the status column for tasks without a branch
//   - docs/tasks/README.md on the branch: the status column for tasks with a branch. A worker
//     commits `review`/`blocked` on its own branch, so `main` alone would misread a finished
//     branch as `todo` and re-run it; the branch is the authority.
//   - git branches task/NNN-*          : a task that produced a branch is "produced"
//   - `## Files` tables                : hand-written files, used to keep parallel lanes disjoint
//
// A dependency is satisfied when its status on `main` is `done` (the Owner merged it) or when its
// branch exists (produced on a branch, waiting for the Owner). A task is eligible when it is
// `todo`, has no branch of its own, and every dependency is satisfied. A task with a branch whose
// own index still says `todo`/`in-progress` is `resumable`: a crashed or interrupted run that must
// be finished instead of silently waiting for a merge.
//
// An Owner task (its `## Dependencies` section names `/design-mockup-task` or says that the
// task-orchestrator or the autopilot does not run it: 065, 045–050) is worked with the Owner in a
// Claude Code session. It is listed under `owner` and never enters `eligible`, `resumable` or the
// wave.
//
// Usage: node .dsh/skills/autopilot/next-task.mjs [--lanes K] [--limit N]
//   --lanes K  plan a wave of up to K file-disjoint lanes (default 1)
//   --limit N  cap the eligible list printed (default: all)

import { readFileSync, existsSync } from "node:fs";
import { execFileSync, spawnSync } from "node:child_process";
import { join, relative } from "node:path";

const argv = process.argv.slice(2);

function argValue(name, fallback) {
  const i = argv.indexOf(name);
  if (i < 0) return fallback;
  const value = Number(argv[i + 1]);
  return Number.isFinite(value) && value > 0 ? Math.floor(value) : fallback;
}

const lanesWanted = argValue("--lanes", 1);
const printLimit = argValue("--limit", Number.POSITIVE_INFINITY);

function git(args, cwd) {
  try {
    return execFileSync("git", args, {
      cwd,
      encoding: "utf8",
      stdio: ["ignore", "pipe", "ignore"],
    });
  } catch {
    return "";
  }
}

const root = (git(["rev-parse", "--show-toplevel"], process.cwd()) || process.cwd()).trim();

const readmePath = join(root, "docs", "tasks", "README.md");
if (!existsSync(readmePath)) {
  console.log(JSON.stringify({ error: "docs/tasks/README.md not found", repo: root }, null, 2));
  process.exit(1);
}

const GENERATED_PREFIXES = [
  "internal/apigen/",
  "internal/db/store/",
  "web/src/api/gen/",
];

// Files several lanes may append to at once. They are still reported as shared, but they do not
// force lanes to run one at a time: `ru.ts` gains independent keys per feature.
const SOFT_SHARED = new Set(["web/src/i18n/ru.ts"]);

function isGenerated(path) {
  return GENERATED_PREFIXES.some((prefix) => path.startsWith(prefix));
}

// A path-shaped token: it has a separator or a file extension. This drops backticked symbols
// that appear in prose inside a Files cell, such as `DeleteProject` in
// "`internal/httpapi/projects.go` (010's file with `DeleteProject`)".
function isPathShaped(token) {
  return token.includes("/") || token.includes("\\") || /\.[a-z0-9]{1,8}$/i.test(token);
}

// Hand-written files from the task file's `## Files` table. Generated artefacts are excluded:
// two database tasks may both regenerate internal/db/store/models.go, and filtering them out
// keeps otherwise-independent lanes parallel. One cell may list several files
// (`go.mod`, `go.sum`), so every path-shaped backticked token in the first cell counts.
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

// Frame ids look like `50-task-modal`. Only ids that appear in the design frame table are real
// frames: task files also mention things like `39-card-states-drag` or `81-telegram-not-configured`
// that are not frames. The worker reads each frame as text from the mockup app (ADR 0008).
const designReadmePath = join(root, "docs", "design", "README.md");
const knownFrames = new Set(
  existsSync(designReadmePath)
    ? [...readFileSync(designReadmePath, "utf8").matchAll(/^\|\s*(\d{2}-[a-z][a-z0-9-]*)\s*\|/gm)].map(
        (match) => match[1],
      )
    : [],
);

function framesOf(text) {
  const frames = new Set();
  const re = /\b(\d{2}-[a-z][a-z0-9-]*)\b/g;
  let match;
  while ((match = re.exec(text)) !== null) {
    if (knownFrames.has(match[1])) frames.add(match[1]);
  }
  return [...frames];
}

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

// Why a task is an Owner task, or null. A Files table that names an archived `docs/design/*.pen`
// file (R14) is held back the same way.
function ownerOf(text, files) {
  const deps = sectionOf(text, "Dependencies");
  if (/\/design-mockup-task\b/.test(deps)) return "worked with the Owner: /design-mockup-task";
  if (/task-orchestrator|autopilot/.test(deps)) return "worked with the Owner: its Dependencies exclude the runners";
  if (files.some((file) => /^docs\/design\/.*\.pen$/.test(file))) return "names an archived docs/design/*.pen file (R14)";
  return null;
}

function readTaskText(taskFile) {
  const path = join(root, "docs", "tasks", taskFile);
  return existsSync(path) ? readFileSync(path, "utf8") : "";
}

// The task index rows, parsed from any README text (main or a branch).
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

const mainStatus = parseIndex(readFileSync(readmePath, "utf8"));

const branches = git(["branch", "--list", "task/*", "--format=%(refname:short)"])
  .split("\n")
  .map((line) => line.trim())
  .filter(Boolean);

const branchOf = new Map();
for (const branch of branches) {
  const match = /^task\/(\d{3})-/.exec(branch);
  if (match) branchOf.set(match[1], branch);
}

function statusOnBranch(branch, number) {
  const index = parseIndex(git(["show", branch + ":docs/tasks/README.md"]));
  return index.get(number)?.status || null;
}

const tasks = new Map();
for (const [number, row] of mainStatus) {
  const branch = branchOf.get(number) || null;
  const text = readTaskText(row.task + ".md");
  const branchStatus = branch ? statusOnBranch(branch, number) : null;
  const files = filesOf(text);
  tasks.set(number, {
    ...row,
    mainStatus: row.status,
    status: branchStatus || row.status,
    branch,
    files,
    frames: framesOf(text),
    owner: ownerOf(text, files),
  });
}

const satisfiedBy = (dep) => {
  const task = tasks.get(dep);
  if (!task) return null; // unknown dependency id: unsatisfied
  if (task.mainStatus === "done") return "refs/heads/main";
  if (task.branch) return "refs/heads/" + task.branch;
  return null;
};

// Base ref plus the refs the worker merges before the first edit.
function laneOf(task) {
  const bases = task.deps.map(satisfiedBy).filter(Boolean);
  const base = bases.length ? bases[bases.length - 1] : "refs/heads/main";
  const merges = [];
  for (const ref of bases) if (ref !== base && !merges.includes(ref)) merges.push(ref);
  const anyDone = task.deps.some((dep) => tasks.get(dep)?.mainStatus === "done");
  if (bases.length && anyDone && !merges.includes("refs/heads/main")) merges.push("refs/heads/main");
  return {
    number: task.number,
    task: task.task,
    branch: task.branch || "task/" + task.task,
    worktree: ".worktrees/" + task.task,
    parts: task.parts,
    deps: task.deps,
    base,
    merges,
    files: task.files,
    frames: task.frames,
    status: task.status,
  };
}

const eligible = [];
const resumable = [];
const waiting = [];
const produced = [];
const owner = [];

for (const task of tasks.values()) {
  const missing = task.deps.filter((dep) => !satisfiedBy(dep));
  const hasBranch = Boolean(task.branch);

  if (task.mainStatus === "done") continue; // merged by the Owner, not work for this run
  if (task.owner) {
    owner.push({
      number: task.number,
      task: task.task,
      status: task.status,
      why: task.owner,
      waitingOn: missing.map((dep) => tasks.get(dep)?.task || dep),
    });
    continue;
  }
  if (task.status === "review") {
    if (hasBranch) produced.push({ ...laneOf(task), status: "review" });
    continue;
  }
  if (task.status === "blocked") continue;
  if (hasBranch) {
    // Branch exists but its own index never reached `review`: finish that attempt instead of
    // treating it as produced, otherwise it would wait for a merge that never comes.
    resumable.push({ ...laneOf(task), resume: true });
    continue;
  }
  if (task.status === "in-progress") {
    resumable.push({ ...laneOf(task), resume: false });
    continue;
  }
  if (missing.length) {
    waiting.push({
      number: task.number,
      task: task.task,
      waitingOn: missing.map((dep) => tasks.get(dep)?.task || dep),
    });
    continue;
  }
  eligible.push({ ...laneOf(task), resume: false });
}

// Greedy file-disjoint wave, resume candidates first: a crashed lane is finished before new work
// starts, and two lanes that touch the same hand-written file never run together.
function planWave(candidates, count) {
  const wave = [];
  const taken = new Set();
  for (const lane of candidates) {
    if (wave.length >= count) break;
    const hard = lane.files.filter((file) => !SOFT_SHARED.has(file));
    if (!hard.length) {
      if (wave.length === 0) wave.push(lane);
      continue;
    }
    if (hard.some((file) => taken.has(file))) continue;
    wave.push(lane);
    for (const file of hard) taken.add(file);
  }
  const allFiles = wave.flatMap((lane) => lane.files);
  for (const lane of wave) {
    lane.sharedSoft = lane.files.filter(
      (file) => SOFT_SHARED.has(file) && allFiles.filter((other) => other === file).length > 1,
    );
  }
  return wave;
}

const wave = planWave([...resumable, ...eligible], lanesWanted).slice(0, printLimit);

function isAncestor(ancestor, descendant) {
  return spawnSync("git", ["merge-base", "--is-ancestor", ancestor, descendant], { cwd: root }).status === 0;
}

const unmerged = new Map();
for (const task of tasks.values()) {
  if (task.status === "review") unmerged.set(task.number, task);
}
const warnings = [];
for (const lane of wave) {
  const overlaps = [];
  const mergedByLane = new Set(lane.merges || []);
  for (const task of unmerged.values()) {
    if (task.number === lane.number) continue;
    if (mergedByLane.has("refs/heads/" + task.branch)) continue; // the worker merges it by design
    if (task.branch && isAncestor("refs/heads/" + task.branch, lane.base)) continue; // already in base
    const shared = lane.files.filter((file) => task.files.includes(file) && !SOFT_SHARED.has(file));
    if (shared.length) overlaps.push({ task: task.task, files: shared });
  }
  if (overlaps.length) warnings.push({ task: lane.task, overlapsUnmerged: overlaps });
  if (lane.sharedSoft?.length) warnings.push({ task: lane.task, softShared: lane.sharedSoft });
}

function worktrees() {
  const out = git(["worktree", "list", "--porcelain"]);
  const list = [];
  let current = null;
  for (const raw of out.split(/\r?\n/)) {
    const line = raw.trim();
    if (!line) {
      if (current?.path) list.push(current);
      current = null;
      continue;
    }
    if (line.startsWith("worktree ")) current = { path: line.slice("worktree ".length) };
    else if (line.startsWith("branch ") && current) current.branch = line.slice("branch ".length).replace(/^refs\/heads\//, "");
    else if (line === "detached" && current) current.detached = true;
  }
  if (current?.path) list.push(current);
  const prefix = ".worktrees" + (process.platform === "win32" ? "\\" : "/");
  return list.map((entry) => ({
    path: entry.path,
    branch: entry.branch || null,
    managed: relative(root, entry.path).startsWith(prefix),
  }));
}

function isIgnored(path) {
  return spawnSync("git", ["check-ignore", "-q", path], { cwd: root }).status === 0;
}

const preflight = {
  repo: root,
  clean: git(["status", "--porcelain"]) === "",
  // Probe a child path: a trailing-slash ignore rule matches directories, and `git check-ignore`
  // cannot know that a not-yet-created path is one.
  worktreesIgnored: isIgnored(".worktrees/probe") && isIgnored(".dsh/.state/probe"),
  worktrees: worktrees(),
};

console.log(
  JSON.stringify(
    {
      repo: root,
      main: "refs/heads/main",
      wave,
      eligible: eligible.slice(0, printLimit),
      resumable,
      produced,
      waiting,
      owner,
      blocked: [...tasks.values()]
        .filter((task) => task.status === "blocked")
        .map((task) => ({ number: task.number, task: task.task, questions: `docs/tasks/${task.task}.questions.md` })),
      warnings,
      preflight,
      counts: {
        total: tasks.size,
        todo: [...tasks.values()].filter((task) => task.status === "todo").length,
        eligible: eligible.length,
        resumable: resumable.length,
        produced: produced.length,
        waiting: waiting.length,
        owner: owner.length,
        wave: wave.length,
      },
    },
    null,
    2,
  ),
);
