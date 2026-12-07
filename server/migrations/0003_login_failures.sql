-- Per-account login failure tracking; 5 failures lock the account for 15 minutes.
CREATE TABLE login_failures (
    email        text PRIMARY KEY,
    failures     integer NOT NULL DEFAULT 0,
    locked_until timestamptz,
    updated_at   timestamptz NOT NULL DEFAULT now()
);