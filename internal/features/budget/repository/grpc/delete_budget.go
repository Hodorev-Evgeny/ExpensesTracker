package budgetrepository

import (
	"context"
	"fmt"
)

func (r *BudgetRepository) DeleteBudget(
	ctx context.Context,
	userID int,
	budgetID string,
) error {
	status := r.client.DeleteBudget(ctx, budgetID, userID)
	if status != nil {
		return fmt.Errorf("delete budget error: %w", status)
	}
	return nil
}
