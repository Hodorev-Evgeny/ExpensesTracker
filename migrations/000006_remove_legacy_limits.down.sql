CREATE TABLE trackerapp.spending_limit (
    id SERIAL PRIMARY KEY,
    duration TIMESTAMP,
    amount_limit INTEGER,
    user_id INTEGER NOT NULL
    REFERENCES trackerapp.users(id)
        ON DELETE CASCADE
);

INSERT INTO trackerapp.spending_limit (
    id,
    duration,
    amount_limit,
    user_id
)
SELECT
    archive.id,
    archive.duration,
    archive.amount_limit,
    archive.user_id
FROM trackerapp.spending_limit_archive AS archive
         JOIN trackerapp.users AS users
              ON users.id = archive.user_id;

SELECT setval(
    pg_get_serial_sequence(
        'trackerapp.spending_limit',
        'id'
        ),
        COALESCE(MAX(id), 1),
        MAX(id) IS NOT NULL
    )
FROM trackerapp.spending_limit;

ALTER TABLE trackerapp.categories
    ADD COLUMN limit_id INTEGER;

UPDATE trackerapp.categories AS categories
SET limit_id = archive.limit_id
    FROM trackerapp.category_limit_archive AS archive
JOIN trackerapp.spending_limit AS limits
ON limits.id = archive.limit_id
WHERE categories.id = archive.category_id;

ALTER TABLE trackerapp.categories
    ADD CONSTRAINT fk_transactions_spending_limit
        FOREIGN KEY (limit_id)
            REFERENCES trackerapp.spending_limit(id)
            ON DELETE SET NULL;

DROP TABLE trackerapp.category_limit_archive;

DROP TABLE trackerapp.spending_limit_archive;