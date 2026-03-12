CREATE TABLE IF NOT EXISTS bet_slips (
    slip_id              UUID PRIMARY KEY,
    user_id              UUID        NOT NULL,
    bet_type             SMALLINT    NOT NULL DEFAULT 0,
    total_stake_cents    BIGINT      NOT NULL,
    potential_payout_cents BIGINT    NOT NULL,
    status               SMALLINT    NOT NULL DEFAULT 0,
    idempotency_key      VARCHAR(255),
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    settled_at           TIMESTAMPTZ
);

CREATE INDEX idx_bet_slips_user_id ON bet_slips (user_id);
CREATE INDEX idx_bet_slips_status  ON bet_slips (status);
CREATE UNIQUE INDEX idx_bet_slips_idempotency ON bet_slips (idempotency_key) WHERE idempotency_key IS NOT NULL;

CREATE TABLE IF NOT EXISTS bet_legs (
    leg_id            UUID PRIMARY KEY,
    slip_id           UUID           NOT NULL REFERENCES bet_slips (slip_id),
    selection_id      UUID           NOT NULL,
    event_id          UUID           NOT NULL,
    market_type       VARCHAR(50)    NOT NULL,
    selection_name    VARCHAR(255)   NOT NULL,
    odds_at_placement NUMERIC(10, 4) NOT NULL,
    stake_cents       BIGINT         NOT NULL,
    result            SMALLINT       NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_bet_legs_slip_id  ON bet_legs (slip_id);
CREATE INDEX idx_bet_legs_event_id ON bet_legs (event_id);
