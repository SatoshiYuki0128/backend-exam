CREATE TABLE accounts
(
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name          TEXT   NOT NULL CHECK (btrim(name) <> ''),
    balance_minor BIGINT NOT NULL DEFAULT 1000000 CHECK (balance_minor >= 0)
);