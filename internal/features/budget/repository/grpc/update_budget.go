package budgetrepository

import (
	"context"
	"fmt"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
)

func (r *BudgetRepository) UpdateBudget(
	ctx context.Context,
	userID int,
	budgetID string,
	budget core_domain.Budget,
) (core_domain.Budget, error) {
	ans, err := r.client.UpdateBudget(ctx, budget)
	if err != nil {
		return core_domain.Budget{}, fmt.Errorf("error updating budget: %w", err)
	}
	return ans, nil
}
