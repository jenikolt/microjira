#!/usr/bin/env node
// Deterministic task selector for the microjira autopilot.
//
// State comes from two sources only:
//   - docs/tasks/README.md  : the status column (todo/in-progress/review/blocked/done)
//   - git branches task/NNN-*: a task that already produced a branch is "produced"
//
// A dependency is satisfied when its status is `done` (the Owner merged it) or when its
// branch exists (produced on a branch, waiting for the Owner). A task is eligible when it
// is `todo`, has no branch of its own, and every dependency is satisfied.
//
// Usage: node .pi/skills/autopilot/next-task.mjs [--limit N]

import { readFileSync, existsSync } from "node:fs";
import { execFileSync } from "node:child_process";
import { join } from "node:path";

const root = process.cwd();
const readmePath = join(root, "docs", "tasks", "README.md");
if (!existsSync(readmePath)) {
  console.log(JSON.stringify({ error: "docs/tasks/README.md not found", repo: root }, null, 2));
  process.exit(1);
}

function git(args) {
  try {
    return execFileSync("git", args, { cwd: root, encoding: "utf8", stdio: ["ignore", "pipe", "ignore"] });
  } catch {
    return "";
  }
}

const branches = git(["branch", "--list", "task/*", "--format=%(refname:short)"])
  .split("\n")
  .map((s) => s.trim())
  .filter(Boolean);

const branchOf = new Map();
for (const branch of branches) {
  const m = /^task\/(\d{3})-/.exec(branch);
  if (m) branchOf.set(m[1], branch);
}

const tasks = new Map();
for (const line of readFileSync(readmePath, "utf8").split("\n")) {
  const m = /^\|\s*(\d{3})\s*\|/.exec(line);
  if (!m) continue;
  const cells = line.split("|").map((s) => s.trim());
  const link = /\((\d{3}-[a-z0-9-]+)\.md\)/.exec(cells[2] || "");
  if (!link) continue;
  const deps = (cells[3] || "").replace(/[—–-]/g, "").replace(/\s/g, "");
  tasks.set(m[1], {
    number: m[1],
    task: link[1],
    deps: deps ? deps.split(",").filter(Boolean) : [],
    parts: Number(cells[4]) || 1,
    status: (cells[5] || "").toLowerCase(),
    branch: branchOf.get(m[1]) || null,
  });
}

const satisfiedBy = (dep) => {
  const t = tasks.get(dep);
  if (!t) return null;
  if (t.status === "done") return "refs/heads/main";
  if (t.branch) return "refs/heads/" + t.branch;
  return null;
};

const eligible = [];
const waiting = [];
const produced = [];

for (const t of tasks.values()) {
  const missing = t.deps.filter((d) => !satisfiedBy(d));
  if (t.status === "todo" && !t.branch && missing.length === 0) {
    const bases = t.deps.map(satisfiedBy).filter(Boolean);
    const base = bases.length ? bases[bases.length - 1] : "refs/heads/main";
    const merges = [];
    for (const ref of bases) if (ref !== base) merges.push(ref);
    if (bases.length && t.deps.some((d) => tasks.get(d).status === "done") && !merges.includes("refs/heads/main")) {
      merges.push("refs/heads/main");
    }
    eligible.push({ number: t.number, task: t.task, parts: t.parts, deps: t.deps, base, merges });
  } else if (t.branch) {
    produced.push({ number: t.number, task: t.task, branch: t.branch, status: t.status });
  } else if (t.status === "todo") {
    waiting.push({ number: t.number, task: t.task, waitingOn: missing.map((d) => tasks.get(d).task) });
  }
}

const limitArg = process.argv.indexOf("--limit");
const limit = limitArg > -1 ? Number(process.argv[limitArg + 1]) || eligible.length : eligible.length;

console.log(
  JSON.stringify(
    {
      repo: root,
      main: "refs/heads/main",
      eligible: eligible.slice(0, limit),
      produced,
      waiting,
      blocked: [...tasks.values()]
        .filter((t) => t.status === "blocked")
        .map((t) => ({ number: t.number, task: t.task, questions: `docs/tasks/${t.task}.questions.md` })),
      counts: { total: tasks.size, eligible: eligible.length, produced: produced.length, waiting: waiting.length },
    },
    null,
    2,
  ),
);
