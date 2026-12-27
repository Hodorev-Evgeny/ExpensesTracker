package budgetrepository

import (
	"context"
	"fmt"
	"time"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
	pb "github.com/diekinari/budget/api/budgetpb/budget/v1"
)

func (r *BudgetRepository) GetBudgetStatus(
	ctx context.Context,
	userID int,
	budgetID string,
	at core_domain.Nullable[time.Time],
) (*pb.GetBudgetStatusResponse, error) {
	value, err := r.client.GetBudgetStatus(
		ctx, userID, budgetID, at,
	)
	if err != nil {
		return nil, fmt.Errorf("error getting budget status from repository: %w", err)
	}

	return value, nil
}
