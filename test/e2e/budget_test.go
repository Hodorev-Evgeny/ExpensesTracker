//go:build e2e

package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	pb "github.com/diekinari/budget/api/budgetpb/budget/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type obj = map[string]any

func TestBudgetScenario(t *testing.T) {
	if os.Getenv("E2E_RUN") != "1" {
		t.Fatal("run only against isolated E2E compose")
	}

	project := os.Getenv("E2E_PROJECT")
	trackerAddr := os.Getenv("E2E_TRACKER_ADDR")
	budgetAddr := os.Getenv("E2E_BUDGET_ADDR")

	if project == "" || trackerAddr == "" || budgetAddr == "" {
		t.Fatal("E2E environment is not configured; use make test-e2e")
	}

	if !strings.HasPrefix(project, "expensestracker-e2e-") {
		t.Fatal("invalid E2E compose project")
	}

	root := os.Getenv("PROJECT_ROOT")

	if root == "" {
		var err error

		root, err = filepath.Abs("../..")
		if err != nil {
			t.Fatal(err)
		}
	}

	composeOutput := func(args ...string) (string, error) {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			2*time.Minute,
		)
		defer cancel()

		cmd := exec.CommandContext(
			ctx,
			"docker",
			append([]string{
				"compose",
				"-p", project,
				"--env-file", filepath.Join(root, ".env"),
				"-f", filepath.Join(
					root,
					"test/e2e/docker-compose.e2e.yaml",
				),
			}, args...)...,
		)

		cmd.Dir = root

		out, err := cmd.CombinedOutput()
		if err != nil {
			return "", fmt.Errorf(
				"compose %v: %w: %s", args, err, out,
			)
		}

		return strings.TrimSpace(string(out)), nil
	}

	compose := func(args ...string) error {
		_, err := composeOutput(args...)
		return err
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}

	hc := &http.Client{
		Jar:     jar,
		Timeout: 15 * time.Second,
	}

	base := "http://" + trackerAddr + "/api/v1"

	request := func(method, path string, body any, want int) []byte {
		t.Helper()

		var data []byte

		if body != nil {
			var err error

			data, err = json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
		}

		req, err := http.NewRequest(
			method,
			base+path,
			bytes.NewReader(data),
		)
		if err != nil {
			t.Fatal(err)
		}

		req.Header.Set("Content-Type", "application/json")

		resp, err := hc.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}

		if resp.StatusCode != want {
			t.Fatalf(
				"%s %s: got %d want %d: %s",
				method,
				path,
				resp.StatusCode,
				want,
				raw,
			)
		}

		return raw
	}

	decode := func(raw []byte) obj {
		t.Helper()

		var v obj

		d := json.NewDecoder(bytes.NewReader(raw))
		d.UseNumber()

		if err := d.Decode(&v); err != nil {
			t.Fatal(err)
		}

		return v
	}

	number := func(v any) int64 {
		t.Helper()

		n, err := strconv.ParseInt(fmt.Sprint(v), 10, 64)
		if err != nil {
			t.Fatalf("expected integer, got %v", v)
		}

		return n
	}

	equal := func(label string, got, want int64) {
		t.Helper()

		if got != want {
			t.Fatalf(
				"%s: got %d, want %d",
				label,
				got,
				want,
			)
		}
	}

	wait := func(label string, check func() bool) {
		t.Helper()

		deadline := time.Now().Add(60 * time.Second)

		for time.Now().Before(deadline) {
			if check() {
				return
			}

			time.Sleep(time.Second)
		}

		t.Fatalf("%s not ready", label)
	}

	wait("tracker", func() bool {
		resp, err := hc.Get(base + "/health")
		if err != nil {
			return false
		}

		resp.Body.Close()

		return resp.StatusCode == http.StatusOK
	})

	conn, err := grpc.NewClient(
		budgetAddr,
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		_ = conn.Close()
	}()

	budget := pb.NewBudgetServiceClient(conn)

	rpcContext := func() (context.Context, context.CancelFunc) {
		return context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
	}

	ready := func() bool {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			2*time.Second,
		)
		defer cancel()

		resp, err := grpc_health_v1.NewHealthClient(conn).
			Check(ctx, &grpc_health_v1.HealthCheckRequest{})

		return err == nil &&
			resp.GetStatus() ==
				grpc_health_v1.HealthCheckResponse_SERVING
	}

	wait("budget", ready)

	email := fmt.Sprintf(
		"e2e%d@example.com",
		time.Now().UnixNano(),
	)

	u := decode(request(
		"POST",
		"/users/register",
		obj{
			"email":     email,
			"password":  "E2ePassword123",
			"full_name": "E2E User",
			"phone":     "+79991234567",
		},
		201,
	))

	uid := number(u["id"])

	request(
		"POST",
		"/users/login",
		obj{
			"email":    email,
			"password": "E2ePassword123",
		},
		200,
	)

	category := func(name string) int64 {
		t.Helper()

		return number(decode(request(
			"POST",
			"/category",
			obj{
				"category_name": name,
			},
			201,
		))["ID"])
	}

	a := category("E2E Food")
	b := category("E2E Travel")

	at := time.Now().UTC().Truncate(time.Second)

	monthStart := time.Date(
		at.Year(),
		at.Month(),
		1,
		0, 0, 0, 0,
		time.UTC,
	)

	previous := monthStart.AddDate(0, -1, 14)

	statsFrom := monthStart.AddDate(0, -1, 0)
	statsTo := monthStart.AddDate(0, 1, 0)

	expense := func(cat, sum int64) int64 {
		t.Helper()

		return number(decode(request(
			"POST",
			"/transactions",
			obj{
				"category_id": cat,
				"sum":         sum,
				"type":        "Expenditure",
				"comments":    "e2e expense",
				"date":        at.Format(time.RFC3339),
			},
			201,
		))["id"])
	}

	txPath := func(id int64) string {
		return fmt.Sprintf("/transactions/%d", id)
	}

	createBudget := func(cat int64) {
		t.Helper()

		request(
			"POST",
			"/budget",
			obj{
				"category_id": cat,
				"period":      1,
				"limit":       100000,
				"timezone":    "UTC",
			},
			201,
		)
	}

	spent := func(cat int64, when time.Time) int64 {
		t.Helper()

		ctx, cancel := rpcContext()
		defer cancel()

		res, err := budget.ListBudgetStatuses(
			ctx,
			&pb.ListBudgetStatusesRequest{
				UserId:     uid,
				CategoryId: &cat,
				At:         timestamppb.New(when),
			},
		)
		if err != nil {
			t.Fatal(err)
		}

		raw, err := (protojson.MarshalOptions{
			UseProtoNames:   true,
			EmitUnpopulated: true,
		}).Marshal(res)

		if err != nil {
			t.Fatal(err)
		}

		v := decode(raw)

		list, ok := v["statuses"].([]any)
		if !ok || len(list) != 1 {
			t.Fatalf("expected one budget status: %s", raw)
		}

		s, ok := list[0].(map[string]any)
		if !ok {
			t.Fatalf("invalid status: %s", raw)
		}

		money, ok := s["spent"].(map[string]any)
		if !ok {
			t.Fatalf("spent missing: %s", raw)
		}

		return number(money["amount_minor"])
	}

	apply := func(id, cat, amount int64, when time.Time) {
		t.Helper()

		ctx, cancel := rpcContext()
		defer cancel()

		_, err := budget.ApplySpending(
			ctx,
			&pb.ApplySpendingRequest{
				UserId:        uid,
				TransactionId: id,
				CategoryId:    cat,
				Amount: &pb.Money{
					AmountMinor: amount,
					Currency:    "RUB",
				},
				OccurredAt: timestamppb.New(when),
			},
		)
		if err != nil {
			t.Fatal(err)
		}
	}

	getStats := func() obj {
		t.Helper()

		path := fmt.Sprintf(
			"/static?from=%s&to=%s",
			statsFrom.Format(time.RFC3339Nano),
			statsTo.Format(time.RFC3339Nano),
		)

		return decode(request(
			"GET",
			path,
			nil,
			200,
		))
	}

	checkBudgetStats := func(
		stats obj,
		categoryID int64,
		wantSpent int64,
	) {
		t.Helper()

		status, ok := stats["statistics_status"].(string)
		if !ok {
			t.Fatal("statistics_status missing")
		}

		if status != "" && status != "OK" {
			t.Fatalf(
				"unexpected statistics status: %s",
				status,
			)
		}

		budgetStats, ok := stats["static_budget"].(map[string]any)
		if !ok {
			t.Fatalf("static_budget missing: %+v", stats)
		}

		statuses, ok := budgetStats["statuses"].([]any)
		if !ok {
			t.Fatal("budget statuses missing")
		}

		for _, item := range statuses {
			s, ok := item.(map[string]any)
			if !ok {
				t.Fatal("invalid budget status")
			}

			b, ok := s["budget"].(map[string]any)
			if !ok {
				t.Fatal("budget missing")
			}

			if number(b["category_id"]) != categoryID {
				continue
			}

			money, ok := s["spent"].(map[string]any)
			if !ok {
				t.Fatal("spent missing")
			}

			var amount int64

			if value, exists := money["amount_minor"]; exists {
				amount = number(value)
			}

			equal(
				"static budget spending",
				amount,
				wantSpent,
			)

			if money["currency"] != "RUB" {
				t.Fatalf(
					"unexpected currency: %v",
					money["currency"],
				)
			}

			remaining, ok := s["remaining"].(map[string]any)
			if !ok {
				t.Fatal("remaining missing")
			}

			var remainingAmount int64

			if value, exists := remaining["amount_minor"]; exists {
				remainingAmount = number(value)
			}

			equal(
				"static budget remaining",
				remainingAmount,
				100000-wantSpent,
			)

			exceeded, _ := s["exceeded"].(bool)

			if exceeded != (wantSpent > 100000) {
				t.Fatalf(
					"unexpected exceeded value: %v",
					exceeded,
				)
			}

			return
		}

		t.Fatalf(
			"budget for category %d not found",
			categoryID,
		)
	}

	t.Log("expense before budget")

	id := expense(a, 100)

	createBudget(a)
	createBudget(b)

	equal(
		"initial spending",
		spent(a, at),
		10000,
	)

	t.Log("repeat Apply")

	apply(id, a, 10000, at)

	equal(
		"idempotent Apply",
		spent(a, at),
		10000,
	)

	t.Log("change category through Tracker")

	request(
		"PATCH",
		txPath(id),
		obj{
			"categoryId": b,
		},
		200,
	)

	equal("old category", spent(a, at), 0)
	equal("new category", spent(b, at), 10000)

	t.Log("change date through Tracker")

	request(
		"PATCH",
		txPath(id),
		obj{
			"date": previous.Format(time.RFC3339),
		},
		200,
	)

	updated := decode(
		request("GET", txPath(id), nil, 200),
	)

	updatedDate, err := time.Parse(
		time.RFC3339Nano,
		fmt.Sprint(updated["date"]),
	)
	if err != nil {
		t.Fatal(err)
	}

	if !updatedDate.Equal(previous) {
		t.Fatalf(
			"transaction date: got %s, want %s",
			updatedDate,
			previous,
		)
	}

	equal("current period", spent(b, at), 0)
	equal("previous period", spent(b, previous), 10000)

	t.Log("Revoke through Tracker DELETE")

	request("DELETE", txPath(id), nil, 204)
	request("GET", txPath(id), nil, 404)

	equal("revoked", spent(b, previous), 0)

	t.Log("statistics before Budget outage")

	stale := expense(a, 40)

	equal("before outage", spent(a, at), 4000)

	statsBefore := getStats()

	equal(
		"tracker statistics before outage",
		number(statsBefore["sum_expenditure"]),
		40,
	)

	checkBudgetStats(statsBefore, a, 4000)
	checkBudgetStats(statsBefore, b, 0)

	t.Log("Budget unavailable")

	if err := compose("stop", "budget"); err != nil {
		t.Fatal(err)
	}

	if ready() {
		t.Fatal("Budget is still reachable after stop")
	}

	missed := expense(a, 70)

	equal(
		"read offline",
		number(decode(
			request("GET", txPath(missed), nil, 200),
		)["sum"]),
		70,
	)

	request(
		"PATCH",
		txPath(missed),
		obj{
			"sum": 90,
		},
		200,
	)

	equal(
		"updated offline",
		number(decode(
			request("GET", txPath(missed), nil, 200),
		)["sum"]),
		90,
	)

	request("DELETE", txPath(stale), nil, 204)
	request("GET", txPath(stale), nil, 404)

	temporary := expense(b, 10)

	request("DELETE", txPath(temporary), nil, 204)
	request("GET", txPath(temporary), nil, 404)

	t.Log("statistics while Budget is unavailable")

	statsOffline := getStats()

	equal(
		"offline statistics",
		number(statsOffline["sum_expenditure"]),
		90,
	)

	budgetStats, exists := statsOffline["static_budget"]

	if !exists || budgetStats != nil {
		t.Fatalf(
			"expected null static_budget, got %v",
			budgetStats,
		)
	}

	budgetStatus := fmt.Sprint(
		statsOffline["statistics_status"],
	)

	if budgetStatus != "Unavailable" &&
		budgetStatus != "DeadlineExceeded" {
		t.Fatalf(
			"unexpected offline budget status: %s",
			budgetStatus,
		)
	}

	message, ok := statsOffline["message"].(string)

	if !ok || message == "" {
		t.Fatal("budget error message missing")
	}

	t.Log("restore Budget; no automatic reconciliation")

	if err := compose("start", "budget"); err != nil {
		t.Fatal(err)
	}

	newBudgetAddr, err := composeOutput(
		"port",
		"budget",
		"9091",
	)
	if err != nil {
		t.Fatal(err)
	}

	if newBudgetAddr == "" {
		t.Fatal("Budget published port missing")
	}

	newConn, err := grpc.NewClient(
		newBudgetAddr,
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	_ = conn.Close()

	conn = newConn
	budget = pb.NewBudgetServiceClient(conn)


	wait("tracker reconnected to budget", func() bool {
		stats := getStats()

		status, ok := stats["statistics_status"].(string)
		if !ok {
			return false
		}

		return (status == "" || status == "OK") &&
			stats["static_budget"] != nil
	})
	equal(
		"missed Apply and Revoke leave stale status",
		spent(a, at),
		4000,
	)

	equal(
		"tracker still has offline update",
		number(decode(
			request("GET", txPath(missed), nil, 200),
		)["sum"]),
		90,
	)

	statsRestored := getStats()

	equal(
		"tracker statistics after recovery",
		number(statsRestored["sum_expenditure"]),
		90,
	)

	checkBudgetStats(statsRestored, a, 4000)

	t.Log("new expense after Budget recovery")

	expense(a, 20)

	equal(
		"new Apply after recovery",
		spent(a, at),
		6000,
	)

	statsRecovered := getStats()

	equal(
		"recovered tracker statistics",
		number(statsRecovered["sum_expenditure"]),
		110,
	)

	checkBudgetStats(statsRecovered, a, 6000)
	checkBudgetStats(statsRecovered, b, 0)

	t.Log("delete category and revoke its spending")

	c := category("E2E Delete Category")

	createBudget(c)

	first := expense(c, 30)
	second := expense(c, 50)

	equal(
		"category spending before deletion",
		spent(c, at),
		8000,
	)

	statsBeforeDelete := getStats()

	equal(
		"tracker statistics before category deletion",
		number(statsBeforeDelete["sum_expenditure"]),
		190,
	)

	checkBudgetStats(statsBeforeDelete, c, 8000)

	request(
		"DELETE",
		fmt.Sprintf("/category/%d", c),
		nil,
		204,
	)

	request(
		"GET",
		fmt.Sprintf("/category/%d", c),
		nil,
		404,
	)

	request("GET", txPath(first), nil, 404)
	request("GET", txPath(second), nil, 404)

	equal(
		"deleted category spending revoked",
		spent(c, at),
		0,
	)

	equal(
		"unrelated category spending unchanged",
		spent(a, at),
		6000,
	)

	statsAfterDelete := getStats()

	equal(
		"tracker statistics after category deletion",
		number(statsAfterDelete["sum_expenditure"]),
		110,
	)

	checkBudgetStats(statsAfterDelete, a, 6000)
	checkBudgetStats(statsAfterDelete, c, 0)

	t.Log("budget integration scenario completed")
}