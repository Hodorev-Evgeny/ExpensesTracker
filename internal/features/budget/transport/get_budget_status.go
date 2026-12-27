package budgettransport

import (
	"net/http"
	"time"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
	core_errors "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/errors"
	core_logger "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/logger"
	"github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/transport/http/response"
	core_http_utils "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/transport/http/utils"
)

func (h *BudgetTransport) GetBudgetStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	ResponseHandler := response.NewHandlerResponse(log, w)

	userID, ok := core_domain.UserIDFromContext(ctx)
	if !ok {
		ResponseHandler.ErrorResponse(core_errors.ErrUnauthorized, "userID not found in context")
		return
	}

	budgetID, err := core_http_utils.GetStringQueryParm(r, "id")
	if err != nil {
		ResponseHandler.ErrorResponse(err, "decoding budget id")
		return
	}

	at, err := core_http_utils.GetDateQueryParm(r, "at")
	if err != nil {
		ResponseHandler.ErrorResponse(err, "decoding at")
		return
	}

	optionalAt := core_domain.Nullable[time.Time]{
		Set:   at != nil,
		Value: at,
	}

	value, err := h.service.GetBudgetStatus(ctx, userID, budgetID, optionalAt)
	if err != nil {
		ResponseHandler.ErrorResponse(err, "GetBudgetStatus")
		return
	}

	ResponseHandler.JSONResponseHandler(http.StatusOK, value)
}
