package budgetrepository

import (
	"context"
	"fmt"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
)

func (r *BudgetRepository) CreateBudget(
	ctx context.Context,
	budget core_domain.Budget,
) (core_domain.Budget, error) {
	domain, err := r.client.CreateBudget(ctx, budget)
	if err != nil {
		return core_domain.Budget{}, fmt.Errorf("error creating budget: %w", err)
	}

	return domain, nil
}
