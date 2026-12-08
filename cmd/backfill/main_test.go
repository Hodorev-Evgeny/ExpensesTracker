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
	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
	"github.com/Hodorev-Evgeny/ExpensesTracker/internal/infrastructure/grpcclient"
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
	t.Cleanup(pool.Close)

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
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		_, err := pool.Exec(
			cleanupCtx,
			`DELETE FROM trackerapp.users WHERE id = $1`,
			userID,
		)
		if err != nil {
			t.Errorf("failed to delete test user: %v", err)
		}
	})

	budgetClient, err := grpcclient.NewClientBudget(
		grpcclient.MustGetBudgetConfig(),
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			15*time.Second,
		)
		defer cancel()

		rows, err := pool.Query(
			cleanupCtx,
			`SELECT id
         FROM trackerapp.transactions
         WHERE user_id = $1
           AND type_transaction = 'Expenditure'`,
			userID,
		)
		if err != nil {
			t.Errorf("failed to get test transactions: %v", err)
			return
		}

		var transactionIDs []int

		for rows.Next() {
			var id int

			if err := rows.Scan(&id); err != nil {
				rows.Close()
				t.Errorf("failed to scan transaction: %v", err)
				return
			}

			transactionIDs = append(transactionIDs, id)
		}

		rows.Close()

		if err := rows.Err(); err != nil {
			t.Errorf("failed to read transactions: %v", err)
			return
		}

		for _, id := range transactionIDs {
			_, err := budgetClient.RevokeSpending(
				cleanupCtx,
				core_domain.DeletedTransaction{
					ID:     id,
					UserID: userID,
				},
			)

			if err != nil {
				t.Errorf(
					"failed to revoke transaction %d: %v",
					id,
					err,
				)
			}
		}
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
