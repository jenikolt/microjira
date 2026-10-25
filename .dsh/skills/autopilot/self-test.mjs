#!/usr/bin/env node
// Static, dry and stub checks for the DSH autopilot configuration. No model calls, no repository
// writes (the selector fixture lives in the OS temp directory and is removed).
//
// Usage: node .dsh/skills/autopilot/self-test.mjs
// Exit code 0 when every check passes; 1 with a list of failures otherwise.

import { existsSync, mkdtempSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { execFileSync, spawnSync } from "node:child_process";
import { dirname, join } from "node:path";
import { tmpdir } from "node:os";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const repo = (execFileSync("git", ["rev-parse", "--show-toplevel"], { cwd: here, encoding: "utf8" }) || "").trim();
const failures = [];

async function check(name, fn) {
  try {
    const detail = await fn();
    console.log("PASS " + name + (detail ? " — " + detail : ""));
  } catch (error) {
    failures.push(name + ": " + String((error && error.message) || error));
    console.log("FAIL " + name + " — " + String((error && error.message) || error));
  }
}

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

const routePath = join(here, "route.json");
const workflowPath = join(here, "lane-workflow.mjs");
const skillPath = join(here, "SKILL.md");
const selectorPath = join(here, "next-task.mjs");
const roles = ["worker.md", "reviewer.md"].map((file) => join(here, "agents", file));

const AsyncFunction = Object.getPrototypeOf(async function () {}).constructor;

async function runWorkflowScript(source, args) {
  const fn = new AsyncFunction("args", "agent", "pipeline", "parallel", "phase", "log", source);
  const calls = [];
  const agent = async (prompt, opts) => {
    calls.push({ prompt, opts: opts || {} });
    return opts && opts.provider ? "VERDICT: OK" : "STATUS: review";
  };
  const parallel = async (thunks) => Promise.all(thunks.map((thunk) => thunk()));
  const pipeline = async (items, ...stages) =>
    Promise.all(
      items.map(async (item, index) => {
        let previous = item;
        for (const stage of stages) previous = await stage(previous, item, index);
        return previous;
      }),
    );
  const result = await fn(args, agent, pipeline, parallel, () => {}, () => {});
  return { result, calls };
}

await check("SKILL.md frontmatter", () => {
  assert(existsSync(skillPath), "SKILL.md missing");
  const text = readFileSync(skillPath, "utf8");
  const match = /^---\r?\n([\s\S]*?)\r?\n---/.exec(text);
  assert(match, "no YAML frontmatter");
  assert(/^name:\s*autopilot\s*$/m.test(match[1]), "frontmatter name must be autopilot");
  assert(/^description:\s*\S/m.test(match[1]), "frontmatter description missing");
  return "name/description present";
});

await check("invocation documents the task count", () => {
  const text = readFileSync(skillPath, "utf8");
  assert(/number of tasks to complete/i.test(text), "task-count invocation is not documented");
  assert(/lanes=K/.test(text), "lanes=K is not documented");
  assert(/\bdry\b/.test(text), "dry run is not documented");
  assert(/pendingReview/.test(text), "crash-recovery review pass is not documented");
  return "count, lanes, dry and pending review documented";
});

await check("role briefs exist", () => {
  for (const file of roles) assert(existsSync(file), "missing " + file);
  return roles.length + " role files";
});

await check("route.json", () => {
  const route = JSON.parse(readFileSync(routePath, "utf8"));
  const valid = (value) => value === null || (typeof value === "object" && value.provider && value.model);
  for (const key of ["worker", "reviewer"]) {
    assert(key in route, "missing route key " + key);
    assert(valid(route[key]), "route " + key + " must be null or {provider, model}");
  }
  assert(route.reviewer !== null, "reviewer route must be explicit");
  assert(route.worker === null, "worker must inherit the main session route");
  return "reviewer " + route.reviewer.provider + "/" + route.reviewer.model + ", others inherit";
});

await check("selector runs on the real repository", () => {
  const out = execFileSync(process.execPath, [selectorPath, "--lanes", "2"], { cwd: repo, encoding: "utf8" });
  const state = JSON.parse(out);
  for (const key of ["wave", "eligible", "resumable", "produced", "waiting", "owner", "blocked", "preflight", "counts"]) {
    assert(key in state, "selector output missing " + key);
  }
  assert(state.main === "refs/heads/main", "unexpected main ref");
  for (const lane of [...state.wave, ...state.eligible]) {
    assert(!("design" in lane), lane.task + " still carries a design flag");
    assert(!state.owner.some((task) => task.number === lane.number), lane.task + " is an Owner task in the wave");
  }
  return state.counts.eligible + " eligible, wave " + state.counts.wave;
});

await check("worktree ignore rules", () => {
  for (const probe of [".worktrees/probe", ".dsh/.state/probe"]) {
    const result = spawnSync("git", ["check-ignore", "-q", probe], { cwd: repo });
    assert(result.status === 0, probe + " is not gitignored");
  }
  return ".worktrees/ and .dsh/.state/ ignored";
});

await check("selector classification on a fixture repository", () => {
  const dir = mkdtempSync(join(tmpdir(), "dsh-autopilot-fixture-"));
  const git = (args) => execFileSync("git", args, { cwd: dir, stdio: ["ignore", "pipe", "ignore"] });
  const commit = (message) => git(["-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-q", "-m", message]);
  try {
    mkdirSync(join(dir, "docs", "tasks"), { recursive: true });
    mkdirSync(join(dir, "docs", "design"), { recursive: true });
    writeFileSync(join(dir, "docs", "design", "README.md"), "| Frame | Variants |\n|---|---|\n| 50-task-modal | desktop |\n");
    writeFileSync(
      join(dir, "docs", "tasks", "001-alpha.md"),
      [
        "# 001",
        "",
        "## Files",
        "",
        "| Path | Action | Purpose |",
        "|---|---|---|",
        "| `go.mod`, `go.sum` | modify | dependency |",
        "| `internal/httpapi/projects.go` (010's file with `DeleteProject`) | modify | prose symbol |",
        "",
      ].join("\n"),
    );
    writeFileSync(join(dir, "docs", "tasks", "002-beta.md"), "# 002\n\n## Files\n\n| Path | Action |\n|---|---|\n| `web/src/b.ts` | create |\n");
    writeFileSync(join(dir, "docs", "tasks", "003-gamma.md"), "# 003\n");
    writeFileSync(
      join(dir, "docs", "tasks", "004-delta.md"),
      "# 004\n\n## Dependencies\n\n- Worked with `/design-mockup-task` and the Owner.\n\n## Files\n\n| Path | Action |\n|---|---|\n| `web/mockups/planned/src/x.ts` | create |\n",
    );
    const index = (status001) =>
      [
        "# Tasks",
        "",
        "| # | Task | Depends on | Parts | Status | Summary |",
        "|---|---|---|---|---|---|",
        `| 001 | [Alpha](001-alpha.md) | — | 1 | ${status001} | a |`,
        "| 002 | [Beta](002-beta.md) | 001 | 1 | todo | b |",
        "| 003 | [Gamma](003-gamma.md) | 002 | 1 | blocked | c |",
        "| 004 | [Delta](004-delta.md) | — | 1 | todo | d |",
        "",
      ].join("\n");
    writeFileSync(join(dir, "docs", "tasks", "README.md"), index("todo"));
    git(["init", "-q", "-b", "main"]);
    git(["add", "-A"]);
    commit("init");
    git(["checkout", "-q", "-b", "task/001-alpha"]);
    writeFileSync(join(dir, "docs", "tasks", "README.md"), index("review"));
    git(["add", "-A"]);
    commit("review");
    git(["checkout", "-q", "main"]);

    const state = JSON.parse(execFileSync(process.execPath, [selectorPath, "--lanes", "2"], { cwd: dir, encoding: "utf8" }));
    const alpha = state.produced.find((task) => task.task === "001-alpha");
    assert(alpha, "a branch whose index says review must be produced");
    assert(!state.resumable.some((task) => task.task === "001-alpha"), "a reviewed branch was misclassified resumable");
    assert(!state.eligible.some((task) => task.task === "001-alpha"), "a reviewed branch is still eligible");
    assert(state.eligible.some((task) => task.task === "002-beta"), "002-beta should be eligible");
    assert(state.blocked.some((task) => task.task === "003-gamma"), "003-gamma should be blocked");
    assert(state.owner.some((task) => task.task === "004-delta"), "an Owner task (/design-mockup-task) must be listed under owner");
    assert(!state.eligible.some((task) => task.task === "004-delta"), "an Owner task is eligible");
    assert(alpha.files.includes("go.sum"), "a multi-path Files cell lost go.sum");
    assert(!alpha.files.includes("DeleteProject"), "a backticked symbol was parsed as a file");
    return "produced/resumable/blocked/owner and Files parsing correct";
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
});

await check("workflow script routes the reviewer and parses verdicts", async () => {
  const source = readFileSync(workflowPath, "utf8");
  assert(existsSync(workflowPath), "lane-workflow.mjs missing");
  assert(/routeOf\("reviewer"\)/.test(source), "review stage does not route the reviewer");

  const reviewer = { provider: "opencode-go", model: "qwen3.8-flash" };
  const reviewArgs = {
    stage: "review",
    repo: "D:/repo",
    roleDir: "D:/repo/.dsh/skills/autopilot/agents",
    route: { reviewer },
    lanes: [
      {
        task: "001-alpha",
        branch: "task/001-alpha",
        worktree: ".worktrees/001-alpha",
        base: "refs/heads/main",
        gate: { exitCode: 0, clean: true, tail: "ok" },
      },
    ],
  };
  const { result, calls } = await runWorkflowScript(source, reviewArgs);
  assert(result.lanes[0].verdict === "OK", "VERDICT: OK was not parsed");
  assert(calls.length === 1, "the review stage must start exactly one agent");
  assert(calls[0].opts.provider === "opencode-go" && calls[0].opts.model === "qwen3.8-flash", "reviewer route was not passed");
  assert(calls[0].prompt.includes("D:/repo/.dsh/skills/autopilot/agents/reviewer.md"), "reviewer role path is not absolute");

  let threw = false;
  try {
    await runWorkflowScript(source, { ...reviewArgs, route: {} });
  } catch {
    threw = true;
  }
  assert(threw, "the review stage accepted a missing reviewer route");

  const implementArgs = {
    stage: "implement",
    repo: "D:/repo",
    roleDir: "D:/repo/.dsh/skills/autopilot/agents",
    route: { worker: null, reviewer },
    lanes: [
      {
        task: "002-beta",
        branch: "task/002-beta",
        worktree: ".worktrees/002-beta",
        base: "refs/heads/main",
        merges: [],
        parts: 1,
        deps: [],
        frames: [],
      },
    ],
  };
  const impl = await runWorkflowScript(source, implementArgs);
  assert(impl.result.lanes[0].ok, "a worker result was dropped");
  assert(impl.calls.length === 1, "an implement lane must start only the worker");
  assert(impl.calls[0].opts.provider === undefined, "the worker must inherit the main route when route.worker is null");
  return "reviewer route, verdict parsing and worker inheritance verified";
});

await check("lane-workflow.mjs parses as a workflow body", () => {
  const source = readFileSync(workflowPath, "utf8");
  new AsyncFunction("args", "agent", "pipeline", "parallel", "phase", "log", source);
  return "syntax OK";
});

await check("role files forbid unsafe actions", () => {
  const worker = readFileSync(join(here, "agents", "worker.md"), "utf8");
  assert(/docs\/design\/\*\.pen/.test(worker), "worker role does not forbid the archived docs/design/*.pen files");
  assert(/git push/.test(worker), "worker role does not forbid push");
  const reviewer = readFileSync(join(here, "agents", "reviewer.md"), "utf8");
  assert(/read-only/i.test(reviewer), "reviewer role is not read-only");
  return "worker/reviewer constraints present";
});

if (failures.length) {
  console.log("\n" + failures.length + " check(s) failed");
  process.exit(1);
}
console.log("\nall autopilot configuration checks passed");
