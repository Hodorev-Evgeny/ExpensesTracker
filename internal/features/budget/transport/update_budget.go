package budgettransport

import (
	"net/http"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
	core_errors "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/errors"
	core_logger "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/logger"
	"github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/transport/http/response"
	core_http_utils "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/transport/http/utils"
)

func (h *BudgetTransport) UpdateBudget(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ResponseHandler := response.NewHandlerResponse(core_logger.FromContext(ctx), w)
	userID, ok := core_domain.UserIDFromContext(ctx)
	if !ok {
		ResponseHandler.ErrorResponse(core_errors.ErrUnauthorized, "userID not found in context")
		return
	}
	budgetID, err := core_http_utils.GetValuePathString(r, "id")
	if err != nil {
		ResponseHandler.ErrorResponse(err, "decoding budget id")
		return
	}
	var req UpdateBudgetRequest
	if err := core_http_utils.DecodeJSON(&req, r); err != nil {
		ResponseHandler.ErrorResponse(err, "decoding request body")
		return
	}
	updateBudgetDomain := core_domain.NewUpdateBudget(req.Limit.Nullable, req.TimeZone.Nullable)
	value, err := h.service.UpdateBudget(ctx, userID, budgetID, updateBudgetDomain)
	if err != nil {
		ResponseHandler.ErrorResponse(err, "UpdateBudget")
		return
	}
	ResponseHandler.JSONResponseHandler(http.StatusOK, BudgetToResponse(value))
}
