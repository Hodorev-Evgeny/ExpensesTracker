package categoryrepo

import (
	"context"
	"errors"
	"fmt"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
	core_errors "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/errors"
	core_repository_pool "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/repository/postgresql/pool"
)

func (r *CategoryRepository) RenameCategory(
	ctx context.Context,
	id int,
	userID int,
	category core_domain.Category,
) (core_domain.Category, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetTimeout())
	defer cancel()

	query := `
		UPDATE trackerapp.categories
		SET title = $1
		WHERE id = $2 AND user_id = $3
		RETURNING id, title, user_id;
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		category.Name,
		id,
		userID,
	)

	var categoryUpdated core_domain.Category

	err := row.Scan(
		&categoryUpdated.ID,
		&categoryUpdated.Name,
		&categoryUpdated.User_ID,
	)
	if err != nil {
		if errors.Is(err, core_repository_pool.ErrNoRows) {
			return core_domain.Category{}, fmt.Errorf(
				"category not found: %w",
				core_errors.ErrNotFound,
			)
		}

		return core_domain.Category{}, fmt.Errorf(
			"rename category: %w", err,
		)
	}

	return categoryUpdated, nil
}
