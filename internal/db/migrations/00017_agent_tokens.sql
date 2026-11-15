-- +goose Up
-- Agent tokens of the MCP endpoint (P-30, ADR 0009). The value is never stored:
-- only the SHA-256 of its 32 random bytes, as for sessions (A-8).
CREATE TABLE agent_tokens (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  name         TEXT    NOT NULL,          -- 1–100 characters (P-30)
  name_key     TEXT    NOT NULL UNIQUE,   -- Go-normalized name (Conventions)
  token_hash   BLOB    NOT NULL UNIQUE,   -- SHA-256 of the 32 random bytes of the token
  created_at   INTEGER NOT NULL,
  last_used_at INTEGER                    -- NULL until the first /mcp request; updated at most once per minute
);
