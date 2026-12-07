BEGIN;

ALTER TABLE trackerapp.categories
DROP CONSTRAINT fk_transactions_spending_limit;

ALTER TABLE trackerapp.categories
DROP COLUMN limit_id;

DROP TABLE trackerapp.spending_limit;

COMMIT;