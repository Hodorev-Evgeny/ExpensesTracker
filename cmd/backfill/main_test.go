//go:build crossservice

package main

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/Hodorev-Evgeny/ExpensesTracker"
	corelogger "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/logger"
	pgpool "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/repository/postgresql/pool/pgx"
)

func TestIntegrationBackfillNullableComments(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(), 30*time.Second,
	)
	defer cancel()

	logger, err := corelogger.NewLogger(corelogger.MustNewConfig())
	if err != nil {
		t.Fatal(err)
	}
	defer logger.Close()

	pool := pgpool.CreatePoolMust(ctx, ExpensesTracker.MustPostgresConfig())
	defer pool.Close()

	var userID, categoryID int

	email := fmt.Sprintf("backfill-%d@example.com", time.Now().UnixNano())

	err = pool.QueryRow(ctx, `
		INSERT INTO trackerapp.users
			(full_name, email, password, time_add)
		VALUES ('Test User', $1, 'password', NOW())
		RETURNING id
	`, email).Scan(&userID)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(),
			`DELETE FROM trackerapp.users WHERE id = $1`, userID)
	})

	err = pool.QueryRow(ctx, `
		INSERT INTO trackerapp.categories (title, user_id)
		VALUES ('Backfill test', $1)
		RETURNING id
	`, userID).Scan(&categoryID)
	if err != nil {
		t.Fatal(err)
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO trackerapp.transactions
			(sum, type_transaction, date, category_id,
			 user_id, comments, time_create)
		VALUES
			(100, 'Expenditure', NOW(), $1, $2, 'Food', NOW()),
			(200, 'Expenditure', NOW(), $1, $2, NULL, NOW()),
			(300, 'Expenditure', NOW(), $1, $2, 'Taxi', NOW())
	`, categoryID, userID)
	if err != nil {
		t.Fatal(err)
	}

	if err := run(ctx, logger); err != nil {
		t.Fatalf("backfill failed: %v", err)
	}

	var count int

	err = pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM trackerapp.outbox o
		JOIN trackerapp.transactions t
			ON t.id = o.transaction_id
		WHERE t.user_id = $1 AND o.status = 'sent'
	`, userID).Scan(&count)
	if err != nil {
		t.Fatal(err)
	}

	if count != 3 {
		t.Fatalf("expected 3 sent transactions, got %d", count)
	}
}
