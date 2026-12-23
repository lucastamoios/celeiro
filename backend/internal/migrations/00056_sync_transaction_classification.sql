-- +goose Up
UPDATE transactions
SET is_classified = (category_id IS NOT NULL)
WHERE is_classified IS DISTINCT FROM (category_id IS NOT NULL);

-- +goose Down
-- The previous inconsistent value cannot be reconstructed safely.
SELECT 1;
