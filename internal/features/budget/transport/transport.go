package budgettransport

import (
	"context"
	"net/http"
	"time"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
	httpserver "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/transport/server"
	pb "github.com/diekinari/budget/api/budgetpb/budget/v1"
)

type BudgetService interface {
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

type BudgetTransport struct {
	service BudgetService
}

func (h BudgetTransport) Router() []httpserver.Route {
	return []httpserver.Route{
		{
			Method:  http.MethodPost,
			Path:    "/budget",
			Handler: h.CreateBudget,
		},
		{
			Method:  http.MethodGet,
			Path:    "/budget",
			Handler: h.ListBudgets,
		},
		{
			Method:  http.MethodGet,
			Path:    "/budget/{id}",
			Handler: h.GetBudget,
		},
		{
			Method:  http.MethodPatch,
			Path:    "/budget/{id}",
			Handler: h.UpdateBudget,
		},
		{
			Method:  http.MethodDelete,
			Path:    "/budget/{id}",
			Handler: h.DeleteBudget,
		},
		{
			Method:  http.MethodGet,
			Path:    "/budget/status",
			Handler: h.GetBudgetStatus,
		},
	}
}

func NewBudgetTransport(service BudgetService) *BudgetTransport {
	return &BudgetTransport{
		service: service,
	}
}
