package grpcclient

import (
	"context"
	"fmt"
	"time"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
	pb "github.com/diekinari/budget/api/budgetpb/budget/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type BudgetService interface {
	CreateBudget(
		ctx context.Context,
		budget core_domain.Budget,
	) (core_domain.Budget, error)

	GetBudget(
		ctx context.Context,
		userID int,
		budgetID string,
	) (core_domain.Budget, error)

	ListBudgets(
		ctx context.Context,
		userID int,
		categoryID core_domain.Nullable[int64],
	) ([]core_domain.Budget, error)

	UpdateBudget(
		ctx context.Context,
		userID int,
		budgetID string,
		limit core_domain.Nullable[int64],
		timezone core_domain.Nullable[string],
	) (core_domain.Budget, error)

	DeleteBudget(
		ctx context.Context,
		budgetID string,
		userID int,
	) error

	ApplySpending(
		ctx context.Context,
		transaction core_domain.Transaction,
	) (*pb.ApplySpendingResponse, error)

	RevokeSpending(
		ctx context.Context,
		transaction core_domain.DeletedTransaction,
	) (*pb.RevokeSpendingResponse, error)

	ListBudgetStatuses(
		ctx context.Context,
		user_id int64,
		args OptionalArgsStatus,
	) (*pb.ListBudgetStatusesResponse, error)

	GetBudgetStatus(
		ctx context.Context,
		userID int,
		budgetID string,
		at core_domain.Nullable[time.Time],
	) (*pb.GetBudgetStatusResponse, error)

	GetTimeOut() time.Duration
}

type BudgetClient struct {
	client pb.BudgetServiceClient
	conf   BudgetConfig
}

func newBudgetClient(
	conn grpc.ClientConnInterface,
	conf BudgetConfig,
) *BudgetClient {
	return &BudgetClient{
		client: pb.NewBudgetServiceClient(conn),
		conf:   conf,
	}
}

func (c *BudgetClient) CreateBudget(
	ctx context.Context,
	budget core_domain.Budget,
) (core_domain.Budget, error) {
	ctx, cancel := context.WithTimeout(ctx, c.conf.Timeout)
	defer cancel()

	period, err := getPeriod(budget.Period)
	if err != nil {
		return core_domain.Budget{}, err
	}

	ans, err := c.client.CreateBudget(ctx, &pb.CreateBudgetRequest{
		UserId:     budget.UserID,
		CategoryId: budget.CategoryID,
		Period:     period,
		Limit: &pb.Money{
			AmountMinor: budget.Limit.AmountMinor,
			Currency:    budget.Limit.Currency,
		},
		Timezone: budget.TimeZone,
	})
	if err != nil {
		return core_domain.Budget{}, MappingError(err)
	}

	domain := core_domain.ProtoToDomain(ans.Budget)
	return domain, nil
}

func (c *BudgetClient) GetBudget(
	ctx context.Context,
	userID int,
	budgetID string,
) (core_domain.Budget, error) {
	ctx, cancel := context.WithTimeout(ctx, c.conf.Timeout)
	defer cancel()

	ans, err := c.client.GetBudget(ctx, &pb.GetBudgetRequest{
		UserId:   int64(userID),
		BudgetId: budgetID,
	})
	if err != nil {
		return core_domain.Budget{}, MappingError(err)
	}
	return core_domain.ProtoToDomain(ans.Budget), nil
}

func (c *BudgetClient) ListBudgets(
	ctx context.Context,
	userID int,
	categoryID core_domain.Nullable[int64],
) ([]core_domain.Budget, error) {
	ctx, cancel := context.WithTimeout(ctx, c.conf.Timeout)
	defer cancel()

	req := &pb.ListBudgetsRequest{
		UserId: int64(userID),
	}
	if categoryID.Set {
		req.CategoryId = categoryID.Value
	}
	req.UserId = int64(userID)

	list, err := c.client.ListBudgets(ctx, req)
	if err != nil {
		return nil, MappingError(err)
	}

	domainList := core_domain.ProtoListToDomain(list)
	return domainList, nil
}

func (c *BudgetClient) UpdateBudget(
	ctx context.Context,
	userID int,
	budgetID string,
	limit core_domain.Nullable[int64],
	timezone core_domain.Nullable[string],
) (core_domain.Budget, error) {
	ctx, cancel := context.WithTimeout(ctx, c.conf.Timeout)
	defer cancel()

	req := &pb.UpdateBudgetRequest{
		UserId:   int64(userID),
		BudgetId: budgetID,
	}
	if limit.Set {
		req.Limit = &pb.Money{
			AmountMinor: *limit.Value,
			Currency:    "RUB",
		}
	}
	if timezone.Set {
		req.Timezone = timezone.Value
	}

	updated, err := c.client.UpdateBudget(ctx, req)
	if err != nil {
		return core_domain.Budget{}, MappingError(err)
	}

	return core_domain.ProtoToDomain(updated.Budget), nil
}

func (c *BudgetClient) DeleteBudget(
	ctx context.Context,
	budgetID string,
	userID int,
) error {
	ctx, cancel := context.WithTimeout(ctx, c.conf.Timeout)
	defer cancel()

	_, err := c.client.DeleteBudget(ctx, &pb.DeleteBudgetRequest{
		UserId:   int64(userID),
		BudgetId: budgetID,
	})
	if err != nil {
		return MappingError(err)
	}

	return nil
}

func (c *BudgetClient) ApplySpending(
	ctx context.Context,
	transaction core_domain.Transaction,
) (*pb.ApplySpendingResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.conf.Timeout)
	defer cancel()

	amount, err := toMinor(transaction.Sum)
	if err != nil {
		return nil, fmt.Errorf("could not convert transaction amount: %w", MappingError(err))
	}

	ans, err := c.client.ApplySpending(ctx, &pb.ApplySpendingRequest{
		TransactionId: int64(transaction.ID),
		UserId:        int64(transaction.UserID),
		CategoryId:    int64(transaction.CategoryID),
		Amount: &pb.Money{
			AmountMinor: amount,
			Currency:    "RUB",
		},
		OccurredAt: timestamppb.New(transaction.Date),
	})
	if err != nil {
		return nil, fmt.Errorf("could not apply spending request: %w", MappingError(err))
	}

	return ans, nil
}

func (c *BudgetClient) RevokeSpending(
	ctx context.Context,
	transaction core_domain.DeletedTransaction,
) (*pb.RevokeSpendingResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.conf.Timeout)
	defer cancel()

	ans, err := c.client.RevokeSpending(ctx, &pb.RevokeSpendingRequest{
		TransactionId: int64(transaction.ID),
		UserId:        int64(transaction.UserID),
	})
	if err != nil {
		return nil, fmt.Errorf("could not revoke spending transaction: %w", MappingError(err))
	}

	return ans, nil
}

func (c *BudgetClient) ListBudgetStatuses(
	ctx context.Context,
	user_id int64,
	args OptionalArgsStatus,
) (*pb.ListBudgetStatusesResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.conf.Timeout)
	defer cancel()

	var req pb.ListBudgetStatusesRequest
	if args.CategoryID.Set {
		req.CategoryId = args.CategoryID.Value
	}
	if args.At.Set {
		req.At = timestamppb.New(*args.At.Value)
	}
	req.UserId = user_id

	ans, err := c.client.ListBudgetStatuses(ctx, &req)
	if err != nil {
		return nil, fmt.Errorf("could not list budget statuses: %w", err)
	}
	return ans, nil
}

func (c *BudgetClient) GetBudgetStatus(
	ctx context.Context,
	userID int,
	budgetID string,
	at core_domain.Nullable[time.Time],
) (*pb.GetBudgetStatusResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.conf.Timeout)
	defer cancel()

	req := &pb.GetBudgetStatusRequest{
		UserId:   int64(userID),
		BudgetId: budgetID,
	}
	if at.Set {
		req.At = timestamppb.New(*at.Value)
	}

	ans, err := c.client.GetBudgetStatus(ctx, req)
	if err != nil {
		return nil, MappingError(err)
	}

	return ans, nil
}

func (c *BudgetClient) GetTimeOut() time.Duration {
	return c.conf.Timeout
}

func NewClientBudget(conf BudgetConfig) (*BudgetClient, error) {
	conn, err := grpc.NewClient(
		conf.ADDR,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}
	return newBudgetClient(conn, conf), nil
}
