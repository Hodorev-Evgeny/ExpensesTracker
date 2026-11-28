package budgetservice

import (
	"context"
	"fmt"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
)

func (s *BudgetService) CreateBudget(ctx context.Context, budget core_domain.Budget) (core_domain.Budget, error) {
	value, err := s.repository.CreateBudget(ctx, budget)
	if err != nil {
		return core_domain.Budget{}, fmt.Errorf("CreateBudget: %w", err)
	}
	return value, nil
}
