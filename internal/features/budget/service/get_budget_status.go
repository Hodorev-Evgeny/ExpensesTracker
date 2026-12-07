package budgetservice

import (
	"context"
	"fmt"
	"time"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
	pb "github.com/diekinari/budget/api/budgetpb/budget/v1"
)

func (s *BudgetService) GetBudgetStatus(
	ctx context.Context,
	userID int,
	budgetID string,
	at core_domain.Nullable[time.Time],
) (*pb.GetBudgetStatusResponse, error) {
	value, err := s.repository.GetBudgetStatus(
		ctx, userID, budgetID, at,
	)
	if err != nil {
		return nil, fmt.Errorf("GetBudgetStatus: %w", err)
	}

	return value, nil
}
