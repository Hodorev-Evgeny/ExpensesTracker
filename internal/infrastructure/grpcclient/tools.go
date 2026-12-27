package grpcclient

import (
	"fmt"
	"math"

	core_errors "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/errors"
	pb "github.com/diekinari/budget/api/budgetpb/budget/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func toMinor(sum int) (int64, error) {
	amount := int64(sum)

	if amount > math.MaxInt64/100 ||
		amount < math.MinInt64/100 {
		return 0, fmt.Errorf("amount overflow: %d", amount)
	}

	return amount * 100, nil
}

func getPeriod(p int) (pb.Period, error) {
	switch p {
	case 1:
		return pb.Period_PERIOD_MONTH, nil
	case 2:
		return pb.Period_PERIOD_WEEK, nil
	default:
		return pb.Period_PERIOD_UNSPECIFIED, fmt.Errorf("invalid period: %d: %w", p, core_errors.ErrBadRequest)

	}
}

func MappingError(err error) error {
	st, ok := status.FromError(err)
	if !ok {
		return err
	}

	switch st.Code() {
	case codes.InvalidArgument:
		return fmt.Errorf("%w : %s", core_errors.ErrBadRequest, st.Message())
	case codes.NotFound:
		return fmt.Errorf("%w : %s", core_errors.ErrNotFound, st.Message())
	case codes.OutOfRange:
		return fmt.Errorf("%w : %s", core_errors.ErrValidation, st.Message())
	case codes.AlreadyExists:
		return fmt.Errorf("%w : %s", core_errors.ErrConflict, st.Message())
	case codes.FailedPrecondition:
		return fmt.Errorf("%w : %s", core_errors.ErrBadRequest, st.Message())
	case codes.Unavailable:
		return fmt.Errorf("%w : %s", core_errors.ErrHealthCheck, st.Message())
	case codes.DeadlineExceeded:
		return fmt.Errorf("%w : %s", core_errors.ErrTimeout, st.Message())
	}

	return err
}
