package budgetservice

import (
	"context"
	"fmt"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
)

func (s *BudgetService) ListBudgets(ctx context.Context, userID int, categoryID core_domain.Nullable[int64]) ([]core_domain.Budget, error) {
	value, err := s.repository.ListBudgets(ctx, userID, categoryID)
	if err != nil {
		return nil, fmt.Errorf("ListBudgets: %w", err)
	}
	return value, nil
}
