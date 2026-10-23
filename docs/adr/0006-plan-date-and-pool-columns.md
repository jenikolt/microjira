# Planning is a Plan date on the Task, not a move between Columns

A Day plan mixes Tasks from all Projects, while a Column belongs to one Project and shows where a Task stands in that Project's work. So the Owner plans by giving a Task a Plan date, and the Task stays in its Column (phase C1). Each Project may mark one Column as its Pool column; its Tasks that are not Completed and have no Plan date are what the Owner plans from. The Instance only proposes: it builds a Plan draft (phase C2), and only the Owner's accept sets a Plan date. The Instance never moves an accepted Task and never changes a Plan date by itself. Tag suitability (binding and incompatible Tags, P-23) filters the Plan draft but never blocks manual planning: an unsuitable Tag, like a Plan date after the Deadline or a day over its Day capacity, only shows a warning.

## Considered Options

- A «На сегодня» Column that Tasks move into: rejected. The Task would lose its Column while planned, a Column holds the Tasks of one Project only, and a move into or out of a Final column changes whether the Task is Completed (ADR 0002).
- One cross-project Column for Tasks to plan: rejected because a Column always belongs to one Project. The Pool columns of all Projects give the same choice, and no Task leaves its Project.
- Fully automatic planning, where the Instance sets and reshuffles Plan dates as Deadlines, Estimates and Day rules change: rejected because the plan would churn and the Owner could not rely on the plan accepted in the morning.

## Consequences

- Slack is derived from the Deadline, the remaining Estimate and Day capacity each time it is shown, and is never stored. Importance (phase B) is the only rating stored on a Task.
- Columns gain a Pool flag: at most one Pool column per Project, never a Final column at the same time (a schema CHECK). New Projects have none. Any Task can still be planned by hand, in a Pool column or not.
- A Plan date survives moves between Columns, moving the Task to another Project, and the Task becoming Completed. A Task that is not Completed on its Plan date keeps that date and shows on the Plan page for today under «Не сделано раньше» until the Owner plans it again or removes it from the plan.
- When the Cycle changes, planned Tasks that no longer suit their Tags become Conflicts (phase D). The Owner handles each one; the Instance moves nothing.
