CREATE TABLE IF NOT EXISTS wallets (
    wallet_id          UUID PRIMARY KEY,
    user_id            UUID        NOT NULL,
    currency           VARCHAR(3)  NOT NULL DEFAULT 'USD',
    real_balance_cents  BIGINT     NOT NULL DEFAULT 0,
    bonus_balance_cents BIGINT     NOT NULL DEFAULT 0,
    version            INTEGER     NOT NULL DEFAULT 1,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_real_balance_non_negative  CHECK (real_balance_cents  >= 0),
    CONSTRAINT chk_bonus_balance_non_negative CHECK (bonus_balance_cents >= 0)
);

CREATE UNIQUE INDEX idx_wallets_user_id ON wallets (user_id);

CREATE TABLE IF NOT EXISTS wallet_transactions (
    tx_id              UUID PRIMARY KEY,
    wallet_id          UUID        NOT NULL REFERENCES wallets (wallet_id),
    type               SMALLINT    NOT NULL,
    amount_cents       BIGINT      NOT NULL,
    balance_after_cents BIGINT     NOT NULL,
    reference_id       VARCHAR(255) NOT NULL,
    reference_type     SMALLINT    NOT NULL DEFAULT 0,
    description        TEXT        NOT NULL DEFAULT '',
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_wallet_tx_wallet_id    ON wallet_transactions (wallet_id);
CREATE INDEX idx_wallet_tx_reference_id ON wallet_transactions (reference_id);
