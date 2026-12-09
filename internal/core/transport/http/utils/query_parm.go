package core_http_utils

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	core_errors "github.com/Hodorev-Evgeny/ExpensesTracker/internal/core/errors"
)

func GetIntQueryParm(r *http.Request, key string) (*int, error) {
	value := r.URL.Query().Get(key)

	if value == "" {
		return nil, nil
	}

	valueInt, err := strconv.Atoi(value)
	if err != nil {
		return nil, fmt.Errorf("invalid value for value %s: %w", key, core_errors.ErrValidation)
	}

	return &valueInt, nil
}

func GetDateQueryParm(r *http.Request, key string) (*time.Time, error) {
	value := r.URL.Query().Get(key)

	if value == "" {
		return nil, nil
	}

	valueDate, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return nil, fmt.Errorf("invalid value for value %s: %w", key, core_errors.ErrValidation)
	}

	return &valueDate, nil
}

func GetStringQueryParm(r *http.Request, key string) (string, error) {
	value := r.URL.Query().Get(key)

	if value == "" {
		return "", fmt.Errorf("invalid value for value %s: %w", key, core_errors.ErrValidation)
	}

	return value, nil
}
