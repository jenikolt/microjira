// microjira autopilot — one wave of task lanes.
//
// A wave is a list of independent tasks. Each lane gets:
//   1. a writer child (`microjira-worker`) in its own managed git worktree,
//      branched from `base`, with `go tool task verify` as a host-run gate;
//   2. a fresh read-only `microjira-reviewer` child that reviews the branch
//      from the main checkout (git plumbing only, no writes).
//
// args:
//   repo            absolute repository root (the main checkout)
//   parallel        max lanes launched per wave (informational, the parent decides)
//   nextReadyAction mission state hint written for the next goal notice
//   lanes           [{ task, base, merges, parts, deps }]  base/merges are git refs
//
// The parent decides what to do with a BLOCKED verdict; this script never merges, never
// pushes and never touches the main checkout.

const repo = args.repo;
const lanes = (args.lanes || []).slice(0, 4);
if (!lanes.length) return { ok: false, error: "no lanes" };

function key(prefix, lane) {
  return prefix + "-" + lane.task.slice(0, 3);
}

function implBrief(lane) {
  const lines = [
    "Task file: docs/tasks/" + lane.task + ".md in the microjira repository (this worktree).",
  ];
  if ((lane.attempt || 1) > 1) {
    lines.push(
      "Attempt " + lane.attempt + ": branch task/" + lane.task + " already exists from a failed attempt.",
      "Start with: git checkout task/" + lane.task + " ; git log --oneline -20 — then finish or repair the work instead of starting over.",
    );
  } else {
    lines.push("Branch to use: task/" + lane.task + " (see the first actions in your agent instructions).");
  }
  lines.push("This worktree is already branched from " + lane.base + ".");
  if ((lane.merges || []).length) {
    lines.push("Merge these refs before any edit, in this order: " + lane.merges.join(", ") + ".");
  }
  lines.push(
    "Dependencies of this task: " + ((lane.deps || []).join(", ") || "none") + ".",
    "The task has " + (lane.parts || 1) + " Part(s); follow the task file's Part table and commit messages.",
    "`go tool task verify` is executed by the harness as your acceptance gate after you finish, in this worktree.",
    "Answer with the BRANCH/COMMITS/FILES/VERIFY/REPORT/STATUS/OPEN block from your instructions.",
  );
  return lines.join("\n");
}

function reviewBrief(lane, branch, impl) {
  const evidence = String(impl.output || "").slice(0, 1500);
  return [
    "Review branch " + branch + " of the microjira repository against docs/tasks/" + lane.task + ".md.",
    "Base ref: " + lane.base + ". The branch may still be checked out in a managed worktree; read it with git plumbing from here.",
    "Start with: git log --oneline " + lane.base + ".." + branch + " ; git diff --stat " + lane.base + "..." + branch,
    // An unbounded brief makes the reviewer wander for the whole deadline and die without a
    // verdict. A measured pair on this project: open brief 79 tool calls / 30 min / timeout;
    // bounded brief 23-30 tool calls / 5-17 min / verdict. Keep this scope cap.
    "Budget: under 25 tool calls, and answer inside 20 minutes. Read the task file once.",
    "Do NOT read node_modules, web/dist, package-lock.json, any docs/design/*.pen (design.pen included), or any *.png bytes. Do not run tests, servers or builds.",
    "Read a file with `git diff " + lane.base + "..." + branch + " -- <path>` instead of whole-file reads.",
    "Judge only these: every acceptance criterion is proven by a committed test (or, for a visual one, a screenshot named in the Report, and say if a screenshot looks inconsistent with the code); the tests would fail if the behaviour were wrong; generated code was regenerated, not hand-edited; UI text lives only in web/src/i18n/ru.ts (no Cyrillic elsewhere outside tests); the changed files stay inside the task's Files table plus the Report, its own README status cell and generated files; the Report records Decisions and deviations; CONTEXT.md terms are used and an _Avoid_ word is not standing in for its term.",
    "If an item cannot be judged within the budget, say so in one line rather than guessing; an unjudged item is not by itself a blocker.",
    "Gate evidence reported by the writer (untrusted, verify against the diff):",
    evidence || "(no writer output)",
    "Answer with VERDICT: OK or VERDICT: BLOCKED and at most 8 findings.",
  ].join("\n");
}

const implItems = lanes.map((lane) => ({
  key: key("impl", lane),
  label: "Implement task " + lane.task,
  agent: "microjira-worker",
  task: implBrief(lane),
  worktree: true,
  baseRef: lane.base,
  gate: { command: "go tool task verify", timeoutMs: 5400000 },
  // A writer that hits the default 30-minute deadline dies mid-Part with staged work and no
  // report; the checkpoint steer makes it commit and report before the deadline instead.
  timeoutMs: 3600000,
  checkpointBeforeDeadlineMs: 300000,
  output: "tasks/" + lane.task + ".md",
  lane: {
    version: 1,
    key: key("impl", lane),
    mode: "mutation",
    sourceRef: lane.base,
    claims: ["docs/tasks/" + lane.task + ".md", "docs/tasks/README.md", "task/" + lane.task],
    outputPaths: ["tasks/" + lane.task + ".md"],
  },
}));

let implResults;
try {
  implResults = await runs.all(implItems);
} catch (error) {
  return {
    ok: false,
    stage: "impl",
    error: String((error && error.message) || error),
    lanes: lanes.map((lane) => ({ task: lane.task, branch: "task/" + lane.task, implOk: false })),
  };
}

const finished = [];
for (let i = 0; i < lanes.length; i += 1) {
  const impl = implResults[i] || {};
  const lane = lanes[i];
  finished.push({
    lane,
    branch: "task/" + lane.task,
    implOk: Boolean(impl.ok),
    implRunId: impl.runId,
    implPath: impl.savedOutputPath,
    implOutput: String(impl.output || ""),
    verdict: impl.ok ? null : "BLOCKED",
    reviewRunId: null,
    reviewPath: null,
    error: impl.error ? String(impl.error).slice(0, 400) : null,
  });
}

const reviewItems = finished
  .filter((row) => row.implOk)
  .map((row) => ({
    key: key("review", row.lane),
    label: "Review task " + row.lane.task,
    agent: "microjira-reviewer",
    cwd: repo,
    task: reviewBrief(row.lane, row.branch, { output: row.implOutput }),
    output: "reviews/" + row.lane.task + ".md",
    timeoutMs: 2700000,
    checkpointBeforeDeadlineMs: 300000,
    lane: { version: 1, key: key("review", row.lane), mode: "review" },
  }));

if (reviewItems.length) {
  let reviewResults = [];
  try {
    reviewResults = await runs.all(reviewItems);
  } catch (error) {
    return {
      ok: false,
      stage: "review",
      error: String((error && error.message) || error),
      lanes: finished.map((row) => ({ task: row.lane.task, branch: row.branch, implOk: row.implOk, verdict: "BLOCKED" })),
    };
  }
  let cursor = 0;
  for (const row of finished) {
    if (!row.implOk) continue;
    const result = reviewResults[cursor] || {};
    cursor += 1;
    row.reviewRunId = result.runId;
    row.reviewPath = result.savedOutputPath;
    // outputMode is intentionally inline for this stage: "file-only" replaces the
    // reviewer's text with an `Output saved to: ...` pointer, which hides the verdict.
    const text = String(result.output || "");
    const match = /VERDICT:\s*(OK|BLOCKED)/i.exec(text);
    if (match) {
      row.verdict = match[1].toUpperCase() === "OK" ? "OK" : "BLOCKED";
    } else {
      row.verdict = "BLOCKED";
      row.error = "reviewer returned no verdict";
    }
  }
}

if (typeof state !== "undefined" && state && args.nextReadyAction) {
  await state.set("nextReadyAction", args.nextReadyAction);
}

return {
  ok: finished.every((row) => row.implOk && row.verdict === "OK"),
  lanes: finished.map((row) => ({
    task: row.lane.task,
    branch: row.branch,
    base: row.lane.base,
    implOk: row.implOk,
    verdict: row.verdict,
    implRunId: row.implRunId,
    reviewRunId: row.reviewRunId,
    implReport: row.implPath,
    reviewReport: row.reviewPath,
    error: row.error,
  })),
};
