package statstransport

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	core_domain "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/domain"
	corelogger "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/logger"
	statsservice "github.com/Hodorev-Evgeny/ExpensesTracker/internal/features/static/service"
	pb "github.com/diekinari/budget/api/budgetpb/budget/v1"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestBudgetStatistics(t *testing.T) {
	tests := []struct {
		name string
		code codes.Code
		body string
	}{
		{
			name: "Success",
			code: codes.OK,
			body: `{
				"statuses": [{
					"spent": {
						"amount_minor": 33300,
						"currency": "RUB"
					},
					"remaining": {
						"amount_minor": 66700,
						"currency": "RUB"
					},
					"used_percent": 37,
					"exceeded": false
				}]
			}`,
		},
		{
			name: "Empty list",
			code: codes.OK,
			body: `{}`,
		},
		{
			name: "Zero spending",
			code: codes.OK,
			body: `{
				"statuses": [{
					"spent": {
						"amount_minor": 0,
						"currency": "RUB"
					},
					"remaining": {
						"amount_minor": 100000,
						"currency": "RUB"
					},
					"used_percent": 0,
					"exceeded": false
				}]
			}`,
		},
		{
			name: "Exceeded",
			code: codes.OK,
			body: `{
				"statuses": [{
					"spent": {
						"amount_minor": 125000,
						"currency": "RUB"
					},
					"remaining": {
						"amount_minor": -25000,
						"currency": "RUB"
					},
					"used_percent": 125,
					"exceeded": true
				}]
			}`,
		},
		{
			name: "Invalid argument",
			code: codes.InvalidArgument,
		},
		{
			name: "Unavailable",
			code: codes.Unavailable,
		},
		{
			name: "Deadline exceeded",
			code: codes.DeadlineExceeded,
		},
		{
			name: "Out of range",
			code: codes.OutOfRange,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := statsservice.NewMockStaticeRepository(t)
			service := statsservice.NewStaticService(repo)
			handler := NewStaticHTTPHandler(service)

			req := httptest.NewRequest(
				http.MethodGet,
				"/static?category_id=7",
				nil,
			)

			ctx := core_domain.UserIDToContext(
				req.Context(), 42,
			)

			ctx = corelogger.ToContext(
				ctx,
				&corelogger.Logger{
					Logger: zap.NewNop(),
				},
			)

			req = req.WithContext(ctx)

			categoryID := 7
			budgetCategoryID := int64(categoryID)

			filters := core_domain.FiltersStatic{
				UserID:     42,
				CategoryID: &categoryID,
			}

			categories := []core_domain.Category{
				{
					ID:   7,
					Name: "Food",
				},
			}

			transactions := []core_domain.Transaction{
				{
					Type:       "Income",
					Sum:        5000,
					CategoryID: 7,
				},
				{
					Type:       "Expenditure",
					Sum:        2000,
					CategoryID: 7,
				},
			}

			repo.EXPECT().
				GetStaticCategories(ctx, filters).
				Return(categories, nil).
				Times(1)

			repo.EXPECT().
				GetStaticTransactions(ctx, filters).
				Return(transactions, nil).
				Times(1)

			var budgetResponse *pb.ListBudgetStatusesResponse
			var budgetErr error

			if tt.code == codes.OK {
				budgetResponse = &pb.ListBudgetStatusesResponse{}

				require.NoError(t, protojson.Unmarshal(
					[]byte(tt.body),
					budgetResponse,
				))
			} else {
				budgetErr = status.Error(
					tt.code,
					"budget error",
				)
			}

			repo.EXPECT().
				GetBudgetStatus(
					ctx,
					int64(42),
					core_domain.Nullable[int64]{
						Set:   true,
						Value: &budgetCategoryID,
					},
					core_domain.Nullable[time.Time]{},
				).
				Return(budgetResponse, budgetErr).
				Times(1)

			recorder := httptest.NewRecorder()
			handler.GetStatic(recorder, req)

			require.Equal(t, http.StatusOK, recorder.Code)

			var resp StaticResponse

			require.NoError(t, json.Unmarshal(
				recorder.Body.Bytes(),
				&resp,
			))

			require.Equal(t, 5000, resp.SumIncome)
			require.Equal(t, 2000, resp.SumExpenditure)
			require.Equal(t, float64(3000), resp.Difference)
			require.Equal(t, 2, resp.CountOperation)
			require.Equal(t, "Food", resp.CostCategory)
			require.Equal(t, float64(100), resp.ShareCategory["Food"])

			if tt.code == codes.OK {
				require.NotNil(t, resp.StaticBudget)
				require.Empty(t, resp.Message)

				expected, err := json.Marshal(budgetResponse)
				require.NoError(t, err)

				actual, err := json.Marshal(resp.StaticBudget)
				require.NoError(t, err)

				require.JSONEq(
					t,
					string(expected),
					string(actual),
				)
			} else {
				require.Nil(t, resp.StaticBudget)
				require.Equal(
					t,
					tt.code.String(),
					resp.StatusStaticBudget,
				)
				require.NotEmpty(t, resp.Message)
			}
		})
	}
}
