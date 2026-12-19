CREATE TABLE records (
  kind text NOT NULL CHECK (kind IN ('orders','cars')),
  id uuid NOT NULL,
  body jsonb NOT NULL,
  PRIMARY KEY (kind,id)
);
