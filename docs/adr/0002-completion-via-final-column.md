# Completion is a property of the Column, not of the Task

Columns are Owner-defined, so the system cannot know which one means "done". Any Column can be marked Final; a Task is Completed exactly when it sits in a Final column. The server sets `completed_at` when a Task enters a Final column and clears it when the Task leaves. We rejected a separate "done" checkbox on the Task (two sources of truth) and having no completion concept (Reminders for finished work).

## Consequences

- Changing a Column's Final flag completes or un-completes all of its Tasks at once.
- A Task that stops being Completed also stops being Archived.
