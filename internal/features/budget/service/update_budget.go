package budgetservice

import (
	"context"
	"fmt"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
)

func (s *BudgetService) UpdateBudget(ctx context.Context,
	userID int,
	budgetID string,
	patch core_domain.UpdateBudget,
) (core_domain.Budget, error) {
	if err := patch.Validate(); err != nil {
		return core_domain.Budget{}, err
	}

	domain, err := s.repository.GetBudget(ctx, userID, budgetID)
	if err != nil {
		return core_domain.Budget{}, fmt.Errorf("error get budget for update: %w", err)
	}
	if err := domain.ApplyPatch(patch); err != nil {
		return core_domain.Budget{}, fmt.Errorf("error apply patch: %w", err)
	}
	value, err := s.repository.UpdateBudget(ctx, userID, budgetID, patch)
	if err != nil {
		return core_domain.Budget{}, fmt.Errorf("UpdateBudget: %w", err)
	}
	return value, nil
}
