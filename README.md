# microjira

A self-hosted personal task tracker between a todo list and Jira, for one **Owner**. Projects are
kanban Boards with Owner-defined Columns; Tasks carry a Markdown Description, image Attachments, a
Deadline, an Estimate and Time entries; a Telegram Bot sends Reminders and a daily Digest. Go +
SQLite server, React + Mantine SPA embedded in one binary, deployed on a home server or NAS.

## Documents

- [AGENTS.md](AGENTS.md) — what microjira is, how to work on it, the Definition of Done.
- [DESCRIPTION.md](DESCRIPTION.md) — the short project description.
- [CONTEXT.md](CONTEXT.md) — the glossary; its terms are used everywhere.
- [docs/spec/](docs/spec/) — product rules (`product.md`), architecture conventions
  (`architecture.md`), the schema (`data-model.md`) and the demo dataset (`seed.md`).
- [docs/tasks/](docs/tasks/) — the task list, worked one file at a time.

## Quick start

Go 1.24+ with network once (`GOTOOLCHAIN=auto` fetches go1.27.2). Run `go tool task setup`, then `go tool task verify`. Full development guide: task 005.
