CREATE TABLE trackerapp.spending_limit_archive AS
SELECT *
FROM trackerapp.spending_limit;

CREATE TABLE trackerapp.category_limit_archive AS
SELECT id AS category_id, limit_id
FROM trackerapp.categories
WHERE limit_id IS NOT NULL;

ALTER TABLE trackerapp.categories
DROP CONSTRAINT fk_transactions_spending_limit;

ALTER TABLE trackerapp.categories
DROP COLUMN limit_id;

DROP TABLE trackerapp.spending_limit;