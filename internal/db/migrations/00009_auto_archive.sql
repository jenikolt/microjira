-- +goose Up
-- «Архивировать выполненные задачи» (P-13): days without a change; 0 = «Никогда».
ALTER TABLE settings ADD COLUMN auto_archive_days INTEGER NOT NULL DEFAULT 7 CHECK (auto_archive_days IN (0, 3, 7, 14, 30));
-- Local date of the last auto-archive check; NULL = no check yet (the first check only records the date).
ALTER TABLE settings ADD COLUMN last_auto_archive_date TEXT;
