BEGIN;

CREATE TABLE trackerapp.spending_limit (
    id SERIAL PRIMARY KEY,
    duration TIMESTAMP,
    amount_limit INTEGER,
    user_id INTEGER NOT NULL
    REFERENCES trackerapp.users(id)
        ON DELETE CASCADE
);

ALTER TABLE trackerapp.categories
    ADD COLUMN limit_id INTEGER;

ALTER TABLE trackerapp.categories
    ADD CONSTRAINT fk_transactions_spending_limit
        FOREIGN KEY (limit_id)
            REFERENCES trackerapp.spending_limit(id)
            ON DELETE SET NULL;

COMMIT;