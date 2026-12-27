package budgettransport

import (
	"net/http"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
	core_errors "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/errors"
	core_logger "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/logger"
	"github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/transport/http/response"
	core_http_utils "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/transport/http/utils"
)

func (h *BudgetTransport) CreateBudget(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ResponseHandler := response.NewHandlerResponse(core_logger.FromContext(ctx), w)
	userID, ok := core_domain.UserIDFromContext(ctx)
	if !ok {
		ResponseHandler.ErrorResponse(core_errors.ErrUnauthorized, "userID not found in context")
		return
	}
	var req CreateBudgetRequest
	if err := core_http_utils.DecodeJSON(&req, r); err != nil {
		ResponseHandler.ErrorResponse(err, "decoding request body")
		return
	}

	budget := core_domain.NewBudget(
		int64(userID),
		int64(req.CategoryID),
		req.Period,
		core_domain.NewMoney(int64(req.Limit)),
		req.TimeZone,
	)
	value, err := h.service.CreateBudget(ctx, budget)
	if err != nil {
		ResponseHandler.ErrorResponse(err, "CreateBudget")
		return
	}
	ResponseHandler.JSONResponseHandler(http.StatusCreated, BudgetToResponse(value))
}
