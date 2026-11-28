package core_domain

import (
	"time"

	pb "github.com/diekinari/budget/api/budgetpb/budget/v1"
)

type (
	Money struct {
		AmountMinor int64
		Currency    string
	}

	Budget struct {
		Id         string
		UserID     int64
		CategoryID int64
		Period     int
		Limit      Money
		TimeZone   string
		CreatedAt  time.Time
	}

	UpdateBudget struct {
		Limit    Nullable[int64]
		TimeZone Nullable[string]
	}
)

func (b *Budget) ApplyPatch(patch UpdateBudget) error {
	tmp := *b
	if patch.Limit.Set {
		tmp.Limit.AmountMinor = *patch.Limit.Value
	}
	if patch.TimeZone.Set {
		tmp.TimeZone = *patch.TimeZone.Value
	}

	*b = tmp
	return nil
}

func NewBudget(
	userID, categoryID int64,
	period int,
	limit Money,
	timeZone string,
) Budget {
	return Budget{
		UserID:     userID,
		CategoryID: categoryID,
		Period:     period,
		Limit:      limit,
		TimeZone:   timeZone,
	}
}

func NewUpdateBudget(limit Nullable[int64], timeZone Nullable[string]) UpdateBudget {
	return UpdateBudget{
		Limit:    limit,
		TimeZone: timeZone,
	}
}

func ProtoToDomain(req *pb.Budget) Budget {
	return Budget{
		Id:         req.Id,
		UserID:     req.UserId,
		CategoryID: req.CategoryId,
		Period:     int(req.Period),
		Limit: Money{
			req.Limit.AmountMinor,
			req.Limit.Currency,
		},
		TimeZone:  req.Timezone,
		CreatedAt: req.CreatedAt.AsTime(),
	}
}

func ProtoListToDomain(req *pb.ListBudgetsResponse) []Budget {
	var budgets []Budget
	for _, budget := range req.Budgets {
		domain := ProtoToDomain(budget)
		budgets = append(budgets, domain)
	}
	return budgets
}

func NewMoney(amount int64) Money {
	return Money{
		AmountMinor: amount,
		Currency:    "RUB",
	}
}
