package budgetrepository

import (
	"context"
	"fmt"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
)

func (r *BudgetRepository) ListBudgets(
	ctx context.Context,
	userID int,
	categoryID core_domain.Nullable[int64],
) ([]core_domain.Budget, error) {
	list, err := r.client.ListBudgets(ctx, userID, categoryID)
	if err != nil {
		return nil, fmt.Errorf("failed to list budgets: %w", err)
	}
	return list, nil
}
