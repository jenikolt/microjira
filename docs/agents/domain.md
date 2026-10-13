# Domain Docs

How the engineering skills consume this repo's domain documentation when
exploring the codebase.

## Before exploring, read these

- **`CONTEXT.md`** at the repo root. This repo calls its glossary
  `CONTEXT.md`, not `GLOSSARY.md`. It is the single glossary.
- **`docs/adr/`**: read the ADRs that touch the area you are about to work
  in. Decisions 0001–0005 exist (single Owner, completion via the Final
  Column, Markdown storage, contract-first OpenAPI, LAN-first deployment).
- **`docs/spec/`**: `product.md` (rules `P-n`), `architecture.md`
  (conventions `A-n`), `data-model.md` (the schema), `seed.md`.
- **`docs/design/`**: `brief.md` and `README.md` for UI work. Never open
  `docs/design/design.pen`; ask the `microjira-design-reader` agent for a
  frame spec instead (R14).

## Layout

Single-context repo. One glossary at the root, one ADR directory.

```
/
├── CONTEXT.md          ← the glossary
├── docs/
│   ├── adr/            ← system-wide decisions
│   ├── spec/           ← product rules, architecture, data model
│   └── tasks/          ← the issue tracker (see issue-tracker.md)
└── web/
```

Multi-context does not apply here: the repo has no workspaces and no
`packages/*`.

## Use the glossary's vocabulary

When your output names a domain concept, use the term as `CONTEXT.md`
defines it. AGENTS.md makes this a rule for code, API, docs and commit
messages. An _Avoid_ word never stands in for the term it is listed under: a
Column is never a `status`, an Estimate is never a `duration`.

If the concept you need is not in `CONTEXT.md`, that is a signal: either you
are inventing language the project does not use (reconsider), or there is a
real gap (note it for `/domain-modeling`).

## Flag ADR conflicts

If your output contradicts an existing ADR, surface it explicitly instead of
silently overriding it:

> _Contradicts ADR 0002 (completion via the Final Column), but worth
> reopening because…_
