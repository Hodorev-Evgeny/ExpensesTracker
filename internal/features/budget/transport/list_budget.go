package budgettransport

import (
	"net/http"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
	core_errors "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/errors"
	core_logger "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/logger"
	"github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/transport/http/response"
	core_http_utils "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/transport/http/utils"
)

func (h *BudgetTransport) ListBudgets(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ResponseHandler := response.NewHandlerResponse(core_logger.FromContext(ctx), w)
	userID, ok := core_domain.UserIDFromContext(ctx)
	if !ok {
		ResponseHandler.ErrorResponse(core_errors.ErrUnauthorized, "userID not found in context")
		return
	}
	val, err := core_http_utils.GetIntQueryParm(r, "category_id")
	if err != nil {
		ResponseHandler.ErrorResponse(err, "decoding category id")
		return
	}
	var categoryID int64
	if val != nil {
		categoryID = int64(categoryID)
	}

	filter := core_domain.Nullable[int64]{Value: &categoryID, Set: val != nil}
	value, err := h.service.ListBudgets(ctx, userID, filter)
	if err != nil {
		ResponseHandler.ErrorResponse(err, "ListBudgets")
		return
	}
	ResponseHandler.JSONResponseHandler(http.StatusOK, BudgetsToResponse(value))
}
