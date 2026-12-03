package budgettransport

import (
	"context"
	"net/http"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
	httpserver "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/transport/server"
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
	}
}

func NewBudgetTransport(service BudgetService) *BudgetTransport {
	return &BudgetTransport{
		service: service,
	}
}
