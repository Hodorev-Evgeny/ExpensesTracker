package budgetservice

import (
	"context"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
)

type BudgetRepository interface {
	CreateBudget(
		ctx context.Context,
		budget core_domain.Budget,
	) (core_domain.Budget, error)

	GetBudget(
		ctx context.Context,
		userID int,
		budgetID string,
	) (core_domain.Budget, error)

	ListBudgets(
		ctx context.Context,
		userID int,
		categoryID core_domain.Nullable[int64],
	) ([]core_domain.Budget, error)

	UpdateBudget(
		ctx context.Context,
		userID int,
		budgetID string,
		budget core_domain.UpdateBudget,
	) (core_domain.Budget, error)

	DeleteBudget(
		ctx context.Context,
		userID int,
		budgetID string,
	) error
}

type BudgetService struct {
	repository BudgetRepository
}

func NewBudgetService(repository BudgetRepository) *BudgetService {
	return &BudgetService{
		repository: repository,
	}
}
