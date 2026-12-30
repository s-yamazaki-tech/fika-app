CREATE TABLE users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    login_id VARCHAR(20) NOT NULL UNIQUE,
    nickname VARCHAR(20) NOT NULL,
    birth_deta DATE NOT NULL,
    sexuality TEXT,
    password_hash TEXT NOT NULL
);