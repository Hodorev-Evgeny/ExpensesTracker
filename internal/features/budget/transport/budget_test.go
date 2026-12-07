package budgettransport

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
	core_errors "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/errors"
	corelogger "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/logger"
	budgetrepository "github.com/Hodorev-Evgeny/ExpensesTracker/internal/features/budget/repository/grpc"
	budgetservice "github.com/Hodorev-Evgeny/ExpensesTracker/internal/features/budget/service"
	"github.com/Hodorev-Evgeny/ExpensesTracker/internal/infrastructure/grpcclient"
	pb "github.com/diekinari/budget/api/budgetpb/budget/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const testBudgetID = "550e8400-e29b-41d4-a716-446655440000"

type fakeBudgetServer struct {
	pb.UnimplementedBudgetServiceServer
	mu             sync.Mutex
	budget         *pb.Budget
	listRequests   []*pb.ListBudgetsRequest
	createRequests []*pb.CreateBudgetRequest
	updateRequests []*pb.UpdateBudgetRequest
	getRequests    []*pb.GetBudgetRequest
	statusRequests []*pb.GetBudgetStatusRequest
	rpcError       error
}

func (s *fakeBudgetServer) ListBudgets(
	ctx context.Context,
	req *pb.ListBudgetsRequest,
) (*pb.ListBudgetsResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.listRequests = append(s.listRequests, req)

	if s.rpcError != nil {
		return nil, s.rpcError
	}

	return &pb.ListBudgetsResponse{}, nil
}

func (s *fakeBudgetServer) CreateBudget(
	ctx context.Context,
	req *pb.CreateBudgetRequest,
) (*pb.CreateBudgetResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.createRequests = append(s.createRequests, req)

	if s.rpcError != nil {
		return nil, s.rpcError
	}

	budget := &pb.Budget{
		Id:         testBudgetID,
		UserId:     req.UserId,
		CategoryId: req.CategoryId,
		Period:     req.Period,
		Limit:      req.Limit,
		Timezone:   req.Timezone,
		CreatedAt:  timestamppb.Now(),
	}

	return &pb.CreateBudgetResponse{
		Budget: budget,
	}, nil
}

func (s *fakeBudgetServer) GetBudget(
	ctx context.Context,
	req *pb.GetBudgetRequest,
) (*pb.GetBudgetResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.getRequests = append(s.getRequests, req)

	if s.rpcError != nil {
		return nil, s.rpcError
	}

	return &pb.GetBudgetResponse{
		Budget: proto.Clone(s.budget).(*pb.Budget),
	}, nil
}

func (s *fakeBudgetServer) UpdateBudget(
	ctx context.Context,
	req *pb.UpdateBudgetRequest,
) (*pb.UpdateBudgetResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.updateRequests = append(s.updateRequests, req)

	if s.rpcError != nil {
		return nil, s.rpcError
	}

	if req.Limit != nil {
		s.budget.Limit = req.Limit
	}

	if req.Timezone != nil {
		s.budget.Timezone = *req.Timezone
	}

	return &pb.UpdateBudgetResponse{
		Budget: proto.Clone(s.budget).(*pb.Budget),
	}, nil
}

func (s *fakeBudgetServer) GetBudgetStatus(
	ctx context.Context,
	req *pb.GetBudgetStatusRequest,
) (*pb.GetBudgetStatusResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.statusRequests = append(s.statusRequests, req)

	if s.rpcError != nil {
		return nil, s.rpcError
	}

	if req.UserId != s.budget.UserId ||
		req.BudgetId != s.budget.Id {
		return nil, status.Error(
			codes.NotFound,
			"budget not found",
		)
	}

	return &pb.GetBudgetStatusResponse{
		Status: &pb.BudgetStatus{
			Budget: proto.Clone(s.budget).(*pb.Budget),

			Spent: &pb.Money{
				AmountMinor: 12000,
				Currency:    "RUB",
			},

			Remaining: &pb.Money{
				AmountMinor: -2000,
				Currency:    "RUB",
			},

			UsedPercent: 120,
			Exceeded:    true,

			PeriodStart: timestamppb.New(
				time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			),

			PeriodEnd: timestamppb.New(
				time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
			),
		},
	}, nil
}

type fakeCategoryReader struct {
	categories map[int]core_domain.Category
}

func (f *fakeCategoryReader) GetCategoryByID(
	ctx context.Context,
	id int,
	userID int,
) (core_domain.Category, error) {
	category, ok := f.categories[id]

	if !ok || category.User_ID != userID {
		return core_domain.Category{}, core_errors.ErrNotFound
	}

	return category, nil
}

func setupBudgetTest(t *testing.T) (
	http.Handler,
	*fakeBudgetServer,
) {
	t.Helper()

	fake := &fakeBudgetServer{
		budget: &pb.Budget{
			Id:         testBudgetID,
			UserId:     42,
			CategoryId: 7,
			Period:     pb.Period_PERIOD_MONTH,
			Limit: &pb.Money{
				AmountMinor: 10000,
				Currency:    "RUB",
			},
			Timezone:  "Europe/Moscow",
			CreatedAt: timestamppb.Now(),
		},
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	server := grpc.NewServer()

	pb.RegisterBudgetServiceServer(server, fake)

	go func() {
		_ = server.Serve(listener)
	}()

	t.Cleanup(server.Stop)

	client, err := grpcclient.NewClientBudget(
		grpcclient.BudgetConfig{
			ADDR:    listener.Addr().String(),
			Timeout: 2 * time.Second,
		},
	)
	require.NoError(t, err)

	repository := budgetrepository.NewBudgetRepository(client)
	reader := &fakeCategoryReader{
		categories: map[int]core_domain.Category{
			7: {
				ID:      7,
				Name:    "Food",
				User_ID: 42,
			},
			8: {
				ID:      8,
				Name:    "Transport",
				User_ID: 99,
			},
		},
	}
	service := budgetservice.NewBudgetService(repository, reader)
	transport := NewBudgetTransport(service)

	mux := http.NewServeMux()

	for _, route := range transport.Router() {
		mux.HandleFunc(
			route.Method+" "+route.Path,
			route.Handler,
		)
	}

	return mux, fake
}

func budgetRequest(
	handler http.Handler,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	req := httptest.NewRequest(
		method,
		path,
		strings.NewReader(body),
	)

	req.Header.Set("Content-Type", "application/json")

	ctx := core_domain.UserIDToContext(
		req.Context(),
		42,
	)

	ctx = corelogger.ToContext(
		ctx,
		&corelogger.Logger{
			Logger: zap.NewNop(),
		},
	)

	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, req.WithContext(ctx))

	return recorder
}

func TestBudgetCategoryFilter(t *testing.T) {
	handler, fake := setupBudgetTest(t)

	resp := budgetRequest(
		handler,
		http.MethodGet,
		"/budget?category_id=7",
		"",
	)

	require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())

	fake.mu.Lock()
	defer fake.mu.Unlock()

	require.Len(t, fake.listRequests, 1)

	req := fake.listRequests[0]

	require.Equal(t, int64(42), req.UserId)
	require.NotNil(t, req.CategoryId)
	require.Equal(t, int64(7), *req.CategoryId)
}

func TestBudgetWithoutCategoryFilter(t *testing.T) {
	handler, fake := setupBudgetTest(t)

	resp := budgetRequest(
		handler,
		http.MethodGet,
		"/budget",
		"",
	)

	require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())

	fake.mu.Lock()
	defer fake.mu.Unlock()

	require.Len(t, fake.listRequests, 1)
	require.Equal(t, int64(42), fake.listRequests[0].UserId)
	require.Nil(t, fake.listRequests[0].CategoryId)
}

func TestBudgetCreateWeekly(t *testing.T) {
	handler, fake := setupBudgetTest(t)

	resp := budgetRequest(
		handler,
		http.MethodPost,
		"/budget",
		`{
			"category_id": 7,
			"period": 2,
			"limit": 10000,
			"timezone": "Europe/Moscow"
		}`,
	)

	require.Equal(t, http.StatusCreated, resp.Code, resp.Body.String())

	fake.mu.Lock()
	defer fake.mu.Unlock()

	require.Len(t, fake.createRequests, 1)

	req := fake.createRequests[0]

	require.Equal(t, int64(42), req.UserId)
	require.Equal(t, int64(7), req.CategoryId)
	require.Equal(t, pb.Period_PERIOD_WEEK, req.Period)
	require.Equal(t, "Europe/Moscow", req.Timezone)

	require.NotNil(t, req.Limit)
	require.Equal(t, int64(10000), req.Limit.AmountMinor)
	require.Equal(t, "RUB", req.Limit.Currency)
}

func TestBudgetCreateUnknownPeriod(t *testing.T) {
	for _, period := range []string{"0", "999", "-1"} {
		t.Run(period, func(t *testing.T) {
			handler, fake := setupBudgetTest(t)

			resp := budgetRequest(
				handler,
				http.MethodPost,
				"/budget",
				`{
					"category_id": 7,
					"period": `+period+`,
					"limit": 10000,
					"timezone": "Europe/Moscow"
				}`,
			)

			require.Contains(t, []int{
				http.StatusBadRequest,
				http.StatusUnprocessableEntity,
			}, resp.Code, resp.Body.String())

			fake.mu.Lock()
			defer fake.mu.Unlock()

			require.Empty(t, fake.createRequests)
		})
	}
}

func TestBudgetInvalidPatch(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "null limit",
			body: `{"limit": null}`,
		},
		{
			name: "null timezone",
			body: `{"timezone": null}`,
		},
		{
			name: "empty patch",
			body: `{}`,
		},
		{
			name: "null limit with valid timezone",
			body: `{
				"limit": null,
				"timezone": "Europe/Berlin"
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, fake := setupBudgetTest(t)

			var resp *httptest.ResponseRecorder

			require.NotPanics(t, func() {
				resp = budgetRequest(
					handler,
					http.MethodPatch,
					"/budget/"+testBudgetID,
					tt.body,
				)
			})

			require.Contains(t, []int{
				http.StatusBadRequest,
				http.StatusUnprocessableEntity,
			}, resp.Code, resp.Body.String())

			fake.mu.Lock()
			defer fake.mu.Unlock()

			require.Empty(t, fake.updateRequests)
		})
	}
}

func TestBudgetPartialUpdate(t *testing.T) {
	handler, fake := setupBudgetTest(t)

	limitResp := budgetRequest(
		handler,
		http.MethodPatch,
		"/budget/"+testBudgetID,
		`{"limit": 15000}`,
	)

	require.Equal(
		t,
		http.StatusOK,
		limitResp.Code,
		limitResp.Body.String(),
	)

	timezoneResp := budgetRequest(
		handler,
		http.MethodPatch,
		"/budget/"+testBudgetID,
		`{"timezone": "Europe/Berlin"}`,
	)

	require.Equal(
		t,
		http.StatusOK,
		timezoneResp.Code,
		timezoneResp.Body.String(),
	)

	fake.mu.Lock()
	defer fake.mu.Unlock()

	require.Len(t, fake.updateRequests, 2)

	first := fake.updateRequests[0]

	require.Equal(t, int64(42), first.UserId)
	require.Equal(t, testBudgetID, first.BudgetId)
	require.NotNil(t, first.Limit)
	require.Equal(t, int64(15000), first.Limit.AmountMinor)
	require.Nil(t, first.Timezone)

	second := fake.updateRequests[1]

	require.Equal(t, int64(42), second.UserId)
	require.Equal(t, testBudgetID, second.BudgetId)
	require.Nil(t, second.Limit)
	require.NotNil(t, second.Timezone)
	require.Equal(t, "Europe/Berlin", *second.Timezone)

	require.Equal(t, int64(15000), fake.budget.Limit.AmountMinor)
	require.Equal(t, "Europe/Berlin", fake.budget.Timezone)
}

func TestBudgetConcurrentPartialUpdate(t *testing.T) {
	handler, fake := setupBudgetTest(t)

	bodies := []string{
		`{"limit": 15000}`,
		`{"timezone": "Europe/Berlin"}`,
	}

	results := make([]*httptest.ResponseRecorder, len(bodies))

	var wg sync.WaitGroup

	start := make(chan struct{})

	for i, body := range bodies {
		wg.Add(1)

		go func(i int, body string) {
			defer wg.Done()

			<-start

			results[i] = budgetRequest(
				handler,
				http.MethodPatch,
				"/budget/"+testBudgetID,
				body,
			)
		}(i, body)
	}

	close(start)
	wg.Wait()

	for _, resp := range results {
		require.Equal(
			t,
			http.StatusOK,
			resp.Code,
			resp.Body.String(),
		)
	}

	fake.mu.Lock()
	defer fake.mu.Unlock()

	require.Len(t, fake.updateRequests, 2)

	for _, req := range fake.updateRequests {
		require.True(t,
			(req.Limit != nil && req.Timezone == nil) ||
				(req.Limit == nil && req.Timezone != nil),
		)
	}

	require.Equal(t, int64(15000), fake.budget.Limit.AmountMinor)
	require.Equal(t, "Europe/Berlin", fake.budget.Timezone)
}

func TestBudgetHTTPErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		code       codes.Code
		wantStatus int
	}{
		{
			name:       "InvalidArgument",
			code:       codes.InvalidArgument,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "NotFound",
			code:       codes.NotFound,
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "AlreadyExists",
			code:       codes.AlreadyExists,
			wantStatus: http.StatusConflict,
		},
		{
			name:       "OutOfRange",
			code:       codes.OutOfRange,
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:       "FailedPrecondition",
			code:       codes.FailedPrecondition,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "Unavailable",
			code:       codes.Unavailable,
			wantStatus: http.StatusServiceUnavailable,
		},
		{
			name:       "DeadlineExceeded",
			code:       codes.DeadlineExceeded,
			wantStatus: http.StatusGatewayTimeout,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, fake := setupBudgetTest(t)

			fake.mu.Lock()
			fake.rpcError = status.Error(
				tt.code,
				"budget test error",
			)
			fake.mu.Unlock()

			resp := budgetRequest(
				handler,
				http.MethodGet,
				"/budget",
				"",
			)

			require.Equal(
				t,
				tt.wantStatus,
				resp.Code,
				resp.Body.String(),
			)

			fake.mu.Lock()
			defer fake.mu.Unlock()

			require.Len(t, fake.listRequests, 1)
		})
	}
}

func TestBudgetCreateCategoryOwnership(t *testing.T) {
	tests := []struct {
		name       string
		categoryID string
		statusCode int
		rpcCalls   int
	}{
		{
			name:       "own category",
			categoryID: "7",
			statusCode: http.StatusCreated,
			rpcCalls:   1,
		},
		{
			name:       "foreign category",
			categoryID: "8",
			statusCode: http.StatusNotFound,
			rpcCalls:   0,
		},
		{
			name:       "missing category",
			categoryID: "999",
			statusCode: http.StatusNotFound,
			rpcCalls:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, fake := setupBudgetTest(t)

			resp := budgetRequest(
				handler,
				http.MethodPost,
				"/budget",
				`{
                    "category_id": `+tt.categoryID+`,
                    "period": 1,
                    "limit": 10000,
                    "timezone": "Europe/Moscow"
                }`,
			)

			require.Equal(
				t,
				tt.statusCode,
				resp.Code,
				resp.Body.String(),
			)

			fake.mu.Lock()
			defer fake.mu.Unlock()

			require.Len(t, fake.createRequests, tt.rpcCalls)

			if tt.rpcCalls > 0 {
				req := fake.createRequests[0]

				require.Equal(t, int64(42), req.UserId)
				require.Equal(t, int64(7), req.CategoryId)
			}
		})
	}
}

func TestGetBudgetStatus(t *testing.T) {
	tests := []struct {
		name  string
		query string
	}{
		{
			name:  "with at",
			query: "&at=2026-12-07T12:30:00Z",
		},
		{
			name:  "without at",
			query: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, fake := setupBudgetTest(t)

			resp := budgetRequest(
				handler,
				http.MethodGet,
				"/budget/status?id="+testBudgetID+tt.query,
				"",
			)

			require.Equal(t, http.StatusOK, resp.Code, resp.Body.String())

			fake.mu.Lock()
			defer fake.mu.Unlock()

			require.Len(t, fake.statusRequests, 1)

			req := fake.statusRequests[0]

			require.Equal(t, int64(42), req.UserId)
			require.Equal(t, testBudgetID, req.BudgetId)

			if tt.query == "" {
				require.Nil(t, req.At)
			} else {
				require.NotNil(t, req.At)

				expected := time.Date(
					2026, 12, 7, 12, 30, 0, 0, time.UTC,
				)

				require.True(t, expected.Equal(req.At.AsTime()))
			}
		})
	}
}

func TestGetForeignBudgetStatus(t *testing.T) {
	handler, fake := setupBudgetTest(t)

	fake.mu.Lock()
	fake.budget.UserId = 99
	fake.mu.Unlock()

	resp := budgetRequest(
		handler,
		http.MethodGet,
		"/budget/status?id="+testBudgetID,
		"",
	)

	require.Equal(t, http.StatusNotFound, resp.Code, resp.Body.String())

	fake.mu.Lock()
	defer fake.mu.Unlock()

	require.Len(t, fake.statusRequests, 1)
	require.Equal(t, int64(42), fake.statusRequests[0].UserId)
	require.Equal(t, testBudgetID, fake.statusRequests[0].BudgetId)
}

func TestGetBudgetStatusInvalidAt(t *testing.T) {
	for _, at := range []string{
		"invalid-date",
		"2026-12-07",
		"2026-13-07T12:30:00Z",
	} {
		t.Run(at, func(t *testing.T) {
			handler, fake := setupBudgetTest(t)

			resp := budgetRequest(
				handler,
				http.MethodGet,
				"/budget/status?id="+testBudgetID+"&at="+at,
				"",
			)

			require.Equal(
				t,
				http.StatusUnprocessableEntity,
				resp.Code,
				resp.Body.String(),
			)

			fake.mu.Lock()
			defer fake.mu.Unlock()

			require.Empty(t, fake.statusRequests)
		})
	}
}

func TestGetBudgetStatusErrors(t *testing.T) {
	tests := []struct {
		name       string
		code       codes.Code
		wantStatus int
	}{
		{
			name:       "unavailable",
			code:       codes.Unavailable,
			wantStatus: http.StatusServiceUnavailable,
		},
		{
			name:       "deadline exceeded",
			code:       codes.DeadlineExceeded,
			wantStatus: http.StatusGatewayTimeout,
		},
		{
			name:       "invalid argument",
			code:       codes.InvalidArgument,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "out of range",
			code:       codes.OutOfRange,
			wantStatus: http.StatusUnprocessableEntity,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, fake := setupBudgetTest(t)

			fake.mu.Lock()
			fake.rpcError = status.Error(tt.code, "budget error")
			fake.mu.Unlock()

			resp := budgetRequest(
				handler,
				http.MethodGet,
				"/budget/status?id="+testBudgetID,
				"",
			)

			require.Equal(
				t,
				tt.wantStatus,
				resp.Code,
				resp.Body.String(),
			)

			fake.mu.Lock()
			defer fake.mu.Unlock()

			require.Len(t, fake.statusRequests, 1)
		})
	}
}
