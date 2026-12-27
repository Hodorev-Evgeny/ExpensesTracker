package budgetservice

import (
	"context"
	"fmt"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
)

func (s *BudgetService) CreateBudget(ctx context.Context, budget core_domain.Budget) (core_domain.Budget, error) {
	if _, err := s.categoryReader.GetCategoryByID(ctx, int(budget.CategoryID), int(budget.UserID)); err != nil {
		return core_domain.Budget{}, fmt.Errorf("error check userID: %w", err)
	}

	value, err := s.repository.CreateBudget(ctx, budget)
	if err != nil {
		return core_domain.Budget{}, fmt.Errorf("CreateBudget: %w", err)
	}
	return value, nil
}
