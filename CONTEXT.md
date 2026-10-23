# microjira

A self-hosted personal task tracker that sits between a todo list and Jira. One Owner keeps Projects as kanban Boards with Owner-defined Columns, records time spent on Tasks, and gets Telegram messages about Deadlines.

## Language

### People and installation

**Owner**:
The single person who uses a microjira Instance. An Instance has no other users.
_Avoid_: user, account, member

**Instance**:
One installation of microjira with its own data directory, Owner and Bot.
_Avoid_: server, deployment, tenant

**Owner time zone**:
The IANA time zone that defines "today", date-only Deadlines, Reminder times and Time entry dates for the Instance.
_Avoid_: server time, local time, browser time zone

### Work structure

**Project**:
A named container of Tasks with its own ordered set of Columns. A Project has exactly one Board.
_Avoid_: workspace, space

**Board**:
The kanban view of one Project: its Columns from left to right, each with its Tasks in order. A Board is a view of a Project, not a separate thing.
_Avoid_: kanban, sprint board

**Column**:
An Owner-named, ordered part of a Project's Board that holds Tasks. Every Task is in exactly one Column.
_Avoid_: status, state, stage, lane, list

**Final column**:
A Column that the Owner marks as final. A Task in a Final column is Completed. A Project may have zero, one or several Final columns.
_Avoid_: done status, closed state

**Position**:
The place of a Column among its Project's Columns, or of a Task among its Column's Tasks. The Owner sets it by hand.
_Avoid_: rank, order index, sort order

### Tasks

**Task**:
A unit of work that sits in one Column of one Project.
_Avoid_: ticket, issue, item, todo

**Title**:
The one-line name of a Task.
_Avoid_: name, summary, subject

**Card**:
The compact view of a Task on the Board.
_Avoid_: tile, sticker

**Description**:
The rich-text body of a Task, kept as Markdown.
_Avoid_: body, content, notes

**Checklist item**:
A task-list line in a Description that is either checked or unchecked.
_Avoid_: subtask, todo

**Attachment**:
An image file that belongs to one Task. The Description may show it inline.
_Avoid_: file, media, upload

**Deadline**:
The optional moment by which a Task should be Completed. It is a date with an optional time; a date without a time means the end of that day in the Owner time zone.
_Avoid_: due date, due

**Estimate**:
The planned effort for a Task, as a length of time.
_Avoid_: duration, length

**Time entry**:
A record of time the Owner actually spent on one Task on one date.
_Avoid_: worklog, log

**Spent time**:
The total of a Task's Time entries.
_Avoid_: actual time, logged time

### Derived task states

**Completed**:
A Task that is in a Final column. A Completed Task gets no Reminders and is never Overdue.
_Avoid_: done, closed, resolved

**Overdue**:
A Task that is not Completed and whose Deadline has passed.
_Avoid_: late, expired

**Due today**:
A Task that is not Completed and whose Deadline is later today in the Owner time zone.
_Avoid_: due soon, urgent

**Archived**:
A Completed Task that the Owner has removed from the Board without deleting it.
_Avoid_: deleted, hidden, trashed

### Views

**Agenda**:
The cross-project list of Tasks that have a Deadline and are not Completed, grouped into Overdue, Today and Upcoming (the next 7 days).
_Avoid_: dashboard, inbox, today view

**Archive**:
The per-Project list of Archived Tasks.
_Avoid_: trash, history

**Timesheet**:
The weekly view of all Time entries across Projects, grouped by day, with day and week totals.
_Avoid_: report, time log, worklog

### Notifications

**Bot**:
The Instance's Telegram bot: the only channel for messages to the Owner outside the web app.
_Avoid_: notifier, telegram (as a noun)

**Linked chat**:
The one private Telegram chat that receives the Bot's messages and whose button presses the Bot accepts.
_Avoid_: subscriber, recipient

**Reminder**:
A Bot message about one Task, sent at a moment computed from its Deadline.
_Avoid_: alert, ping, notification

**Digest**:
The daily Bot message that lists Overdue Tasks and Tasks due today and tomorrow.
_Avoid_: summary, report, newsletter

**Muted**:
Said of a Task that gets no Reminders. A Muted Task still appears in the Digest.
_Avoid_: silenced, snoozed

**Postpone**:
To move a Task's Deadline to tomorrow from a Bot message, keeping its time of day.
_Avoid_: snooze, defer, delay

**Quiet hours**:
The nightly period in the Owner time zone when Bot messages arrive without sound.
_Avoid_: do not disturb, mute hours
