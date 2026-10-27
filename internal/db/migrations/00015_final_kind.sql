-- +goose Up
-- The kind of a Final column (P-6): 'cancellation' only on a Final column; every other Column keeps 'completion'.
ALTER TABLE columns ADD COLUMN final_kind TEXT NOT NULL DEFAULT 'completion' CHECK (final_kind IN ('completion', 'cancellation') AND (final_kind = 'completion' OR is_final = 1));
