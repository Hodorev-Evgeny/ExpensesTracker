package budgetservice

import (
	"context"
	"fmt"
)

func (s *BudgetService) DeleteBudget(ctx context.Context, userID int, budgetID string) error {
	if err := s.repository.DeleteBudget(ctx, userID, budgetID); err != nil {
		return fmt.Errorf("DeleteBudget: %w", err)
	}
	return nil
}
