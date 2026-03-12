CREATE TABLE IF NOT EXISTS users (
    user_id       UUID PRIMARY KEY,
    email         VARCHAR(255) NOT NULL,
    mobile        VARCHAR(20)  NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name     VARCHAR(255) NOT NULL,
    dob           DATE         NOT NULL,
    country       VARCHAR(3)   NOT NULL,
    currency      VARCHAR(3)   NOT NULL DEFAULT 'USD',
    kyc_status    SMALLINT     NOT NULL DEFAULT 0,
    is_verified   BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_users_email  ON users (email);
CREATE UNIQUE INDEX idx_users_mobile ON users (mobile);
