-- Initial schema for the Todo Flow sync server.
-- All sync data is scoped by user_id; entity snapshots are stored as JSONB.

CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE users (
    id uuid PRIMARY KEY,
    email citext NOT NULL UNIQUE,
    password_hash text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE devices (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name text NOT NULL,
    platform text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    revoked boolean NOT NULL DEFAULT false
);

CREATE INDEX devices_user_id_idx ON devices (user_id);

CREATE TABLE entities (
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    entity text NOT NULL,
    entity_id text NOT NULL,
    payload jsonb NOT NULL,
    updated_at timestamptz NOT NULL,
    deleted boolean NOT NULL DEFAULT false,
    seq bigserial NOT NULL,
    PRIMARY KEY (user_id, entity, entity_id)
);

CREATE INDEX entities_user_seq_idx ON entities (user_id, seq);

CREATE TABLE sync_mutations (
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    mutation_id text NOT NULL,
    seq bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, mutation_id)
);