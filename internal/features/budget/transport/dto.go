package budgettransport

import (
	"time"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
	core_http_types "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/transport/http/types"
)

type CreateBudgetRequest struct {
	CategoryID int    `json:"category_id"`
	Period     int    `json:"period"`
	Limit      int    `json:"limit"`
	TimeZone   string `json:"timezone"`
}
type UpdateBudgetRequest struct {
	Limit    core_http_types.Nullable[int64]  `json:"limit" swaggertype:"integer"`
	TimeZone core_http_types.Nullable[string] `json:"timezone" swaggertype:"string"`
}
type MoneyResponse struct {
	AmountMinor int64  `json:"amount_minor"`
	Currency    string `json:"currency"`
}

type BudgetResponse struct {
	ID         string        `json:"id"`
	UserID     int64         `json:"user_id"`
	CategoryID int64         `json:"category_id"`
	Period     int           `json:"period"`
	Limit      MoneyResponse `json:"limit"`
	TimeZone   string        `json:"timezone"`
	CreatedAt  time.Time     `json:"created_at"`
}

func BudgetToResponse(b core_domain.Budget) BudgetResponse {
	return BudgetResponse{ID: b.Id, UserID: b.UserID, CategoryID: b.CategoryID, Period: b.Period, Limit: MoneyResponse{AmountMinor: b.Limit.AmountMinor, Currency: b.Limit.Currency}, TimeZone: b.TimeZone, CreatedAt: b.CreatedAt}
}

func BudgetsToResponse(b []core_domain.Budget) []BudgetResponse {
	result := make([]BudgetResponse, len(b))
	for i := range b {
		result[i] = BudgetToResponse(b[i])
	}
	return result
}
