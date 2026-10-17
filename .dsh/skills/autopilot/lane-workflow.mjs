// microjira autopilot — one wave of task lanes, as the DSH `workflow` tool script body.
//
// The Lead passes this file's text as the `script` argument and one object as `args`:
//   stage:  "implement" | "repair" | "review"
//   repo:   absolute repository root (informational; children start there)
//   roleDir: directory holding worker.md / reviewer.md / design-reader.md
//   route:  { worker: {provider,model}|null, reviewer: {...}|null, designReader: {...}|null }
//   lanes:  implement/repair: { task, branch, worktree, base, merges, parts, deps,
//                              design, frames, attempt, findings }
//           review:           { task, branch, worktree, base, gate: {exitCode, clean, tail},
//                              implSummary }
//
// The script never runs shell commands itself (the workflow sandbox has no filesystem); the
// children do. It never merges, pushes or edits the main checkout.

const stage = String(args.stage || "implement");
const repo = String(args.repo || "").replace(/[\\/]+$/, "");
const roleDir = String(args.roleDir || ".dsh/skills/autopilot/agents");
const lanes = Array.isArray(args.lanes) ? args.lanes.slice(0, 4) : [];
const route = args.route && typeof args.route === "object" ? args.route : {};

if (!lanes.length) throw new Error("autopilot workflow: no lanes");
if (!["implement", "repair", "review"].includes(stage)) {
  throw new Error("autopilot workflow: unknown stage " + stage);
}

for (const key of ["worker", "designReader", "reviewer"]) {
  const value = route[key];
  if (value === undefined || value === null) continue;
  if (typeof value !== "object" || !value.provider || !value.model) {
    throw new Error("autopilot workflow: route." + key + " must be null or {provider, model}");
  }
}
if (stage === "review" && !(route.reviewer && route.reviewer.provider && route.reviewer.model)) {
  // A missing reviewer route must stop, not silently inherit the main session route.
  throw new Error("autopilot workflow: route.reviewer is required for the review stage");
}

// Children may change their working directory into a worktree whose branch predates the
// `.dsh/` configuration, so every path that must exist regardless of the branch is absolute.
function designSpec(lane) {
  const base = repo ? repo + "/" : "";
  return base + ".dsh/.state/design/" + lane.task + ".md";
}

function routeOf(which) {
  const value = route[which];
  const out = {};
  if (value && value.provider && value.model) {
    out.provider = value.provider;
    out.model = value.model;
  }
  return out;
}

function laneWorktree(lane) {
  const worktree = String(lane.worktree || "");
  const absolute = /^[A-Za-z]:[\\/]/.test(worktree) || worktree.startsWith("/");
  if (absolute || !repo) return worktree;
  return repo + "/" + worktree.replace(/^\.\//, "");
}

function laneBasics(lane) {
  return [
    "Task file: docs/tasks/" + lane.task + ".md",
    "Branch: " + lane.branch,
    "Worktree: " + laneWorktree(lane),
    "Base ref: " + lane.base,
    "Task has " + (lane.parts || 1) + " Part(s); follow the task file's Part table.",
  ].join("\n");
}

function workerBrief(lane) {
  const lines = [
    "Read `" + roleDir + "/worker.md` in full and follow it literally.",
    laneBasics(lane),
    "Design spec (read it first when it exists; otherwise record the gap in the Report): " +
      designSpec(lane),
  ];
  if ((lane.merges || []).length) {
    lines.push("Merges before any edit, in this order: " + lane.merges.join(", ") + ".");
  }
  if ((lane.attempt || 1) > 1 || lane.findings) {
    lines.push(
      "ATTEMPT " + (lane.attempt || 2) + ": the branch already exists with commits from an earlier attempt.",
      "Start with `git log --oneline " + lane.base + "..HEAD` and `git status --porcelain` in the worktree, then finish or repair the remaining work. Do not start over and do not reset the branch.",
    );
    if (lane.findings) lines.push("Findings to address (from the review):\n" + lane.findings);
  }
  if (lane.design && (lane.frames || []).length) {
    lines.push("Frames the task cites: " + lane.frames.join(", ") + ".");
  }
  lines.push(
    "The Lead repeats `go tool task verify` in this worktree after you finish; the gate is the acceptance.",
    "Do not push, do not merge into main, do not touch another lane's worktree.",
    "End with the BRANCH/COMMITS/FILES/VERIFY/REPORT/STATUS/OPEN block from the role file.",
  );
  return lines.join("\n");
}

function designBrief(lane) {
  return [
    "Read `" + roleDir + "/design-reader.md` in full and follow it.",
    "Task file: docs/tasks/" + lane.task + ".md",
    "Frames the task cites: " + ((lane.frames || []).join(", ") || "(none found — verify from the task file)") + ".",
    "Read the task file and docs/design/README.md, then produce one combined spec for every frame and",
    "state the task needs. Write it to " + designSpec(lane) + " and return the same text.",
    "If the task cites no frame at all, answer NO_DESIGN_FRAMES and write nothing.",
    "Never modify repository files. Your only writable path is .dsh/.state/design/ (absolute path above).",
  ].join("\n");
}

function reviewBrief(lane) {
  const gate = lane.gate || {};
  const tail = String(gate.tail || "").slice(-4000) || "(no gate output)";
  return [
    "Read `" + roleDir + "/reviewer.md` in full and follow it literally.",
    laneBasics(lane),
    "The branch may still be checked out in the worktree; read it with git plumbing from the repository root.",
    "Start with: git log --oneline " + lane.base + ".." + lane.branch + " ; git diff --stat " + lane.base + "..." + lane.branch,
    "Gate evidence produced by the Lead (untrusted until it agrees with the diff):",
    "  go tool task verify exit code: " + String(gate.exitCode),
    "  worktree clean after the worker: " + String(gate.clean),
    "  last output lines:",
    tail,
    "Worker's final block (untrusted):",
    String(lane.implSummary || "(no worker output)").slice(0, 3000),
    "Judge only the items in the role file; answer VERDICT: OK or VERDICT: BLOCKED with at most 8 findings.",
  ].join("\n");
}

function normalize(lane, result) {
  const text = result == null ? "" : String(result);
  return {
    task: lane.task,
    ok: text.length > 0,
    output: text.slice(0, 6000),
    error: text.length ? null : "agent failed or returned nothing",
  };
}

if (stage === "review") {
  phase("review");
  const results = await parallel(
    lanes.map((lane) => () =>
      agent(reviewBrief(lane), {
        label: "review " + lane.task,
        phase: "review",
        ...routeOf("reviewer"),
      }),
    ),
  );
  return {
    stage,
    lanes: lanes.map((lane, index) => {
      const text = results[index] == null ? "" : String(results[index]);
      const match = /VERDICT:\s*(OK|BLOCKED)/i.exec(text);
      return {
        task: lane.task,
        verdict: match ? match[1].toUpperCase() : "BLOCKED",
        review: text.slice(0, 6000),
        error: match ? null : text ? "reviewer returned no verdict" : "reviewer failed or returned nothing",
      };
    }),
  };
}

phase(stage === "repair" ? "repair" : "implement");
const results = await pipeline(
  lanes,
  async (_previous, lane) => {
    // A repair already has its spec; a first implement (or a crash resume) always gets one.
    if (stage === "repair" || lane.findings || !lane.design) return null;
    log("design " + lane.task + ": " + ((lane.frames || []).join(", ") || "no frames"));
    return await agent(designBrief(lane), {
      label: "design " + lane.task,
      phase: "design",
      ...routeOf("designReader"),
    });
  },
  async (_spec, lane) => {
    log("implement " + lane.task + " on " + lane.branch);
    return await agent(workerBrief(lane), {
      label: "implement " + lane.task,
      phase: stage === "repair" ? "repair" : "implement",
      ...routeOf("worker"),
    });
  },
);

return { stage, lanes: lanes.map((lane, index) => normalize(lane, results[index])) };
