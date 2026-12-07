package core_domain

import (
	"fmt"
	"time"

	core_errors "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/errors"
)

type Transaction struct {
	ID          int
	Sum         int
	Type        string
	Date        time.Time
	CategoryID  int
	UserID      int
	Comments    string
	TimeCreated time.Time
	TimeChange  *time.Time
}

type FiltersTransaction struct {
	Limit      *int       `json:"limit" example:"5"`
	Offset     *int       `json:"offset" example:"0"`
	UserId     *int       `json:"user_id" example:"1"`
	CategoryId *int       `json:"category_id" example:"1"`
	Sum        *int       `json:"sum" example:"12134"`
	From       *time.Time `json:"from" example:"2006-01-02T15:04:05-07:00"`
	To         *time.Time `json:"to" example:"2006-01-02T15:04:05-07:00"`
}

type PatchTransaction struct {
	Sum             Nullable[int]
	CategoryId      Nullable[int]
	TypeTransaction Nullable[string]
	Comments        Nullable[string]
	Date            Nullable[time.Time]
}

type DeletedTransaction struct {
	ID     int
	UserID int
}

func NewTransactionPatch(
	sum Nullable[int],
	category Nullable[int],
	typeTransaction Nullable[string],
	comments Nullable[string],
	date Nullable[time.Time],
) PatchTransaction {
	return PatchTransaction{
		Sum:             sum,
		CategoryId:      category,
		TypeTransaction: typeTransaction,
		Comments:        comments,
		Date:            date,
	}
}

func NewUninitializedTransaction(
	Sum, CategoryID, UserID int,
	Type, Comments string,
	Date, TimeCreated time.Time,
	TimeChange *time.Time,
) Transaction {
	return Transaction{
		ID:          UninitializedID,
		Sum:         Sum,
		CategoryID:  CategoryID,
		UserID:      UserID,
		Type:        Type,
		Comments:    Comments,
		Date:        Date,
		TimeCreated: TimeCreated,
		TimeChange:  TimeChange,
	}
}

func (f *FiltersTransaction) Validate() error {
	if (f.Limit != nil && *f.Limit < 0) || (f.Offset != nil && *f.Offset < 0) {
		return fmt.Errorf("invalid filter parameters limit/offset")
	}

	if f.Limit != nil && *f.Limit > 500 {
		return fmt.Errorf("invalid filter parameters limit is greater than 500")
	}

	if f.Limit == nil {
		defaultLimit := 50
		f.Limit = &defaultLimit
	}

	if f.Sum != nil && *f.Sum < 0 {
		return fmt.Errorf("invalid filter parameters sum")
	}

	if (f.UserId != nil && *f.UserId == UninitializedID) || (f.CategoryId != nil && *f.CategoryId == UninitializedID) {
		return fmt.Errorf("invalid filter parameters categoryID/userID")
	}

	return nil
}

func (t *Transaction) Validate() error {
	if t.Sum <= 0 {
		return fmt.Errorf("invalid transaction sum: %d: %w", t.Sum, core_errors.ErrBadRequest)
	}

	if t.CategoryID == UninitializedID || t.UserID == UninitializedID {
		return fmt.Errorf("invalid transaction category id: %d: %w", t.CategoryID, core_errors.ErrBadRequest)
	}

	if t.Type != "Income" && t.Type != "Expenditure" {
		return fmt.Errorf("invalid transaction type: %s: %w", t.Type, core_errors.ErrBadRequest)
	}

	if len(t.Comments) >= 1000 {
		return fmt.Errorf("invalid transaction comments: %d:%w", len(t.Comments), core_errors.ErrBadRequest)
	}

	return nil
}

func (p *PatchTransaction) Validate() error {
	if p.Date.Set {
		if p.Date.Value == nil {
			return fmt.Errorf("date cannot be null: %w", core_errors.ErrValidation)
		}

		if p.Date.Value.IsZero() {
			return fmt.Errorf("date cannot be zero: %w", core_errors.ErrValidation)
		}
	}

	if p.Sum.Set && *p.Sum.Value <= 0 {
		return fmt.Errorf("invalid transaction sum: %d", p.Sum.Value)
	}

	if p.CategoryId.Set && *p.CategoryId.Value == UninitializedID {
		return fmt.Errorf("invalid transaction category id: %d", p.CategoryId.Value)
	}

	if p.TypeTransaction.Set && *p.TypeTransaction.Value != "Income" && *p.TypeTransaction.Value != "Expenditure" {
		return fmt.Errorf("invalid transaction type: %s", *p.TypeTransaction.Value)
	}

	if p.Comments.Set && len(*p.Comments.Value) >= 1000 {
		return fmt.Errorf("invalid transaction comments: %d", p.Comments.Value)
	}

	return nil
}

func (t *Transaction) ApplyPatch(patch PatchTransaction) error {
	if err := patch.Validate(); err != nil {
		return fmt.Errorf("invalid patch: %w", core_errors.ErrValidation)
	}

	tmp := *t

	if patch.Date.Set {
		tmp.Date = *patch.Date.Value
	}

	if patch.TypeTransaction.Set {
		tmp.Type = *patch.TypeTransaction.Value
	}

	if patch.CategoryId.Set {
		tmp.CategoryID = *patch.CategoryId.Value
	}

	if patch.Sum.Set {
		tmp.Sum = *patch.Sum.Value
	}

	if patch.Comments.Set {
		tmp.Comments = *patch.Comments.Value
	}

	if err := tmp.Validate(); err != nil {
		return fmt.Errorf("invalid patch: %w", err)
	}

	timeChanged := time.Now()
	tmp.TimeChange = &timeChanged

	*t = tmp

	return nil
}
