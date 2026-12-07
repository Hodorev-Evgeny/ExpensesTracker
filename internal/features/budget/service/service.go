package budgetservice

import (
	"context"
	"time"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
	pb "github.com/diekinari/budget/api/budgetpb/budget/v1"
)

type CategoryReader interface {
	GetCategoryByID(
		ctx context.Context,
		id int,
		userID int,
	) (core_domain.Category, error)
}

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

	GetBudgetStatus(
		ctx context.Context,
		userID int,
		budgetID string,
		at core_domain.Nullable[time.Time],
	) (*pb.GetBudgetStatusResponse, error)
}

type BudgetService struct {
	repository     BudgetRepository
	categoryReader CategoryReader
}

func NewBudgetService(repository BudgetRepository, reader CategoryReader) *BudgetService {
	return &BudgetService{
		repository:     repository,
		categoryReader: reader,
	}
}
