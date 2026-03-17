-- Enforce idempotency for debit/credit operations per (reference_type, reference_id, type).
-- This is a DB-level safety net in addition to application checks.
CREATE UNIQUE INDEX IF NOT EXISTS idx_wallet_tx_idempotency
    ON wallet_transactions (reference_type, reference_id, type);

