# One Owner per Instance

microjira is a personal tracker, so an Instance has exactly one Owner: no registration, no user table, no sharing and no roles. The data model carries no user or owner foreign keys. Supporting several people later means a schema migration and an auth redesign; we accept that cost to keep v1 small.
