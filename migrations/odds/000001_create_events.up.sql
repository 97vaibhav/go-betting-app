CREATE TABLE IF NOT EXISTS football_events (
    event_id      UUID PRIMARY KEY,
    home_team     VARCHAR(255) NOT NULL,
    away_team     VARCHAR(255) NOT NULL,
    competition   VARCHAR(255) NOT NULL,
    kick_off_time TIMESTAMPTZ  NOT NULL,
    status        SMALLINT     NOT NULL DEFAULT 0,
    home_score    INTEGER      NOT NULL DEFAULT 0,
    away_score    INTEGER      NOT NULL DEFAULT 0,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_events_status      ON football_events (status);
CREATE INDEX idx_events_competition ON football_events (competition);
CREATE INDEX idx_events_kick_off    ON football_events (kick_off_time);

CREATE TABLE IF NOT EXISTS markets (
    market_id      UUID PRIMARY KEY,
    event_id       UUID         NOT NULL REFERENCES football_events (event_id),
    market_type    VARCHAR(50)  NOT NULL,
    status         SMALLINT     NOT NULL DEFAULT 0,
    suspend_reason VARCHAR(255) NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_markets_event_id ON markets (event_id);

CREATE TABLE IF NOT EXISTS selections (
    selection_id   UUID PRIMARY KEY,
    market_id      UUID           NOT NULL REFERENCES markets (market_id),
    name           VARCHAR(255)   NOT NULL,
    odds_decimal   NUMERIC(10, 4) NOT NULL,
    odds_updated_at TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_at     TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_selections_market_id ON selections (market_id);
