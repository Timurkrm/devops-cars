ALTER TABLE records ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();
