CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE employees (
  id TEXT PRIMARY KEY,
  company_id TEXT NOT NULL,
  name TEXT NOT NULL,
  email CITEXT NOT NULL,
  phone TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_employees_company ON employees(company_id);
CREATE INDEX idx_employees_name_gin ON employees USING GIN (to_tsvector('simple', name));