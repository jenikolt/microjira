-- +goose Up
CREATE TABLE tags (
  id                 INTEGER PRIMARY KEY AUTOINCREMENT,
  name               TEXT    NOT NULL,
  name_key           TEXT    NOT NULL UNIQUE,
  default_importance TEXT    CHECK (default_importance IS NULL OR default_importance IN ('low', 'normal', 'high')), -- NULL = none
  created_at         INTEGER NOT NULL,
  updated_at         INTEGER NOT NULL
);

CREATE TABLE tag_incompatibilities (
  tag_id              INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE, -- the Tag of a date
  incompatible_tag_id INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE, -- a Task with this Tag does not suit such a date
  PRIMARY KEY (tag_id, incompatible_tag_id),
  CHECK (incompatible_tag_id <> tag_id)
);
CREATE INDEX tag_incompatibilities_incompatible ON tag_incompatibilities(incompatible_tag_id);

CREATE TABLE task_tags (
  task_id INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
  tag_id  INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
  PRIMARY KEY (task_id, tag_id)
);
CREATE INDEX task_tags_tag ON task_tags(tag_id);

-- The Task's own Importance (P-23); NULL = «По тегам», inherited from its Tags.
ALTER TABLE tasks ADD COLUMN importance TEXT CHECK (importance IS NULL OR importance IN ('low', 'normal', 'high'));
