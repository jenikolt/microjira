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

### Agent access

**Agent**:
(phase M) An AI program that works with the Instance's Projects and Tasks on the Owner's request, holding an Agent token.
_Avoid_: bot, assistant, integration, client

**Agent token**:
(phase M) A named secret that the Owner creates in Settings and gives to an Agent. It lets that Agent act for the Owner until the Owner revokes it or changes the password.
_Avoid_: API key, access token, personal access token, PAT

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
A Column that the Owner marks as final. A Task in a Final column is Completed. A Project may have zero, one or several Final columns. (phase E) Each Final column is of kind completion (the default) or cancellation.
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
A Completed Task removed from the Board without deleting it: by the Owner, or (phase A) by the Instance when the Task has not changed for the Owner-set number of days.
_Avoid_: deleted, hidden, trashed

### Planning

Planned terms: product.md P-1 gives their phases.

**Tag**:
An Owner-named mark on Tasks and, through Day rules, on dates. Tasks and dates share one set of Tags.
_Avoid_: label, category, context

**Importance**:
The Owner's rating of how much a Task matters: low, normal or high. It is set on the Task or inherited from its Tags.
_Avoid_: priority, urgency

**Pool column**:
A Column whose Tasks the Owner offers for planning. A Column is never both a Pool column and a Final column.
_Avoid_: inbox, backlog, queue

**Plan date**:
The local date on which the Owner intends to work on a Task. It is independent of the Deadline.
_Avoid_: start date, do date, scheduled date

**Day plan**:
The Tasks from all Projects whose Plan date is one given date.
_Avoid_: schedule, calendar, today view

**Day rule**:
An Owner-defined rule that gives one Tag to a set of dates: some weekdays, a date range, or both.
_Avoid_: day mark, day tag, calendar event

**Day capacity**:
The time the Owner can give to Tasks on one date: the smallest own value of the Day rules that cover the date, else the Settings value.
_Avoid_: workload, availability, hours

**Slack**:
The number of dates with a non-zero Day capacity, from today to the Deadline date, that remain after the Task's remaining work (Estimate − Spent time) is spread over their Day capacity; below 0 when they are too few. A Task without a Deadline has no Slack.
_Avoid_: urgency, urgent, buffer, float

**Plan draft**:
The Tasks that the Instance proposes for the Day plan of one date. The Owner accepts or removes each of them; only an accepted Task gets the Plan date.
_Avoid_: suggestion, auto-plan, schedule

**Recurrence**:
A rule on a Task that creates the next copy of the Task when the Task becomes Completed.
_Avoid_: repeat, routine, recurring event

**Cycle**:
The Owner's record of period start dates and the periods predicted from it. Like a Day rule, it gives Tags to dates.
_Avoid_: women's calendar, period tracker, health data

**Conflict**:
A Task whose Plan date no longer suits its Tags because the Cycle changed.
_Avoid_: clash, violation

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

**Statistics**:
(phase E) The cross-project view of recent weeks: Spent time by Tag and by Project, Tasks Completed per week in a Final column of the kind completion, and how Spent time compares with Estimates.
_Avoid_: report, dashboard, analytics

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
The daily Bot message that lists Overdue Tasks, Tasks due today and tomorrow, and (phase C1) today's Day plan.
_Avoid_: summary, report, newsletter

**Muted**:
Said of a Task that gets no Reminders. A Muted Task still appears in the Digest.
_Avoid_: silenced, snoozed

**Postpone**:
To move a Task's Deadline later from a Bot message or (phase R) the web app: to tomorrow, (phase R) to the next Monday, (phases R, T) to a week from today, or (phase T, Bot only) by one hour. A move to another date keeps the time of day.
_Avoid_: snooze, defer, delay

**Quiet hours**:
The nightly period in the Owner time zone when Bot messages arrive without sound.
_Avoid_: do not disturb, mute hours
