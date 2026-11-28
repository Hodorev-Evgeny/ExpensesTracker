package budgetrepository

import "github.com/Hodorev-Evgeny/ExpensesTracker/internal/infrastructure/grpcclient"

type BudgetRepository struct {
	client grpcclient.BudgetService
}

func NewBudgetRepository(client grpcclient.BudgetService) *BudgetRepository {
	return &BudgetRepository{
		client: client,
	}
}
