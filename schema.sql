CREATE TABLE users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    login_id VARCHAR(20) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE CHECK (email = LOWER(email)),
    nickname VARCHAR(20) NOT NULL,
    birth_date DATE NOT NULL,
    sexuality TEXT,
    password_hash TEXT NOT NULL
);