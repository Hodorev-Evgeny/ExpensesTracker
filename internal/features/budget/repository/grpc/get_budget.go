package budgetrepository

import (
	"context"
	"fmt"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
)

func (r *BudgetRepository) GetBudget(
	ctx context.Context,
	userID int,
	budgetID string,
) (core_domain.Budget, error) {
	domain, err := r.client.GetBudget(ctx, userID, budgetID)
	if err != nil {
		return core_domain.Budget{}, fmt.Errorf("error get budget from repository: %w", err)
	}
	return domain, nil
}
