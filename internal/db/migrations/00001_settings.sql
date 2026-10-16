-- +goose Up
CREATE TABLE settings (
  id                    INTEGER PRIMARY KEY CHECK (id = 1),
  instance_id           TEXT    NOT NULL,             -- 8 lower-case hex chars, random at first start; cookie name suffix
  time_zone             TEXT,                         -- IANA name; NULL until the first login sets it
  public_url            TEXT,                         -- e.g. http://192.168.1.10:8080; NULL until the first login sets it
  notifications_enabled INTEGER NOT NULL DEFAULT 1 CHECK (notifications_enabled IN (0, 1)),
  digest_time           TEXT    NOT NULL DEFAULT '09:00',
  reminder_lead_minutes INTEGER NOT NULL DEFAULT 60 CHECK (reminder_lead_minutes IN (0, 15, 60, 180, 1440)), -- 0 = «Нет»
  quiet_enabled         INTEGER NOT NULL DEFAULT 1 CHECK (quiet_enabled IN (0, 1)),
  quiet_from            TEXT    NOT NULL DEFAULT '23:00',
  quiet_to              TEXT    NOT NULL DEFAULT '08:00',
  password_fingerprint  TEXT,                         -- argon2id(password, instance salt), base64; change => all sessions deleted
  password_salt         BLOB    NOT NULL,             -- 16 random bytes, set at first start
  last_digest_date      TEXT,                         -- local date of the last sent Digest
  last_backup_at        INTEGER,
  updated_at            INTEGER NOT NULL
);
