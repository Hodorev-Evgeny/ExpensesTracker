package core_domain

import (
	"fmt"

	core_errors "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/errors"
)

type Category struct {
	ID      int
	Name    string
	User_ID int
}

type CategoryUpdate struct {
	Name Nullable[string]
}

func (u *CategoryUpdate) Validate() error {
	if u.Name.Set && u.Name.Value == nil {
		return fmt.Errorf(
			"name cannot be nil: %w",
			core_errors.ErrBadRequest,
		)
	}

	return nil
}

func (c *Category) Validate() error {
	if c.Name == "" {
		return fmt.Errorf(
			"name is required: %w",
			core_errors.ErrBadRequest,
		)
	}

	if c.User_ID <= 0 {
		return fmt.Errorf(
			"user_id is uninitialized: %w",
			core_errors.ErrBadRequest,
		)
	}

	return nil
}

func (c *Category) Update(data CategoryUpdate) error {
	if err := data.Validate(); err != nil {
		return err
	}

	tmp := *c

	if data.Name.Set {
		tmp.Name = *data.Name.Value
	}

	if err := tmp.Validate(); err != nil {
		return fmt.Errorf("new category is invalid: %w", err)
	}

	*c = tmp

	return nil
}

func NewCategory(
	id int,
	name string,
	userID int,
) Category {
	return Category{
		ID:      id,
		Name:    name,
		User_ID: userID,
	}
}

func CreateUninitializedCategory(
	name string,
	userID int,
) Category {
	return NewCategory(
		UninitializedID,
		name,
		userID,
	)
}

func RequestUpdateFromDomain(
	title Nullable[string],
) CategoryUpdate {
	return CategoryUpdate{
		Name: title,
	}
}
