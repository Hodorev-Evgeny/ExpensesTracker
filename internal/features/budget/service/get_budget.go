package budgetservice

import (
	"context"
	"fmt"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
)

func (s *BudgetService) GetBudget(ctx context.Context, userID int, budgetID string) (core_domain.Budget, error) {
	value, err := s.repository.GetBudget(ctx, userID, budgetID)
	if err != nil {
		return core_domain.Budget{}, fmt.Errorf("GetBudget: %w", err)
	}
	return value, nil
}
