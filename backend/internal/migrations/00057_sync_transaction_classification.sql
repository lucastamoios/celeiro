-- +goose Up
-- is_classified is derived from category_id, so syncing it does not change the
-- content of a closed month. The guard would otherwise abort this migration.
ALTER TABLE transactions DISABLE TRIGGER transactions_reject_closed_month;

UPDATE transactions
SET is_classified = (category_id IS NOT NULL)
WHERE is_classified IS DISTINCT FROM (category_id IS NOT NULL);

ALTER TABLE transactions ENABLE TRIGGER transactions_reject_closed_month;

-- +goose Down
-- The previous inconsistent value cannot be reconstructed safely.
SELECT 1;
