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
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	compose := func(args ...string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		root = os.Getenv("PROJECT_ROOT")
		cmd := exec.CommandContext(
			ctx,
			"docker",
			append([]string{
				"compose",
				"-p", "expensestracker-e2e",
				"--env-file", filepath.Join(root, ".env"),
				"-f", filepath.Join(root, "test/e2e/docker-compose.e2e.yaml"),
			}, args...)...,
		)

		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("compose %v: %w: %s", args, err, out)
		}
		return nil
	}
	if os.Getenv("E2E_RUN") != "1" {
		t.Fatal("run only against isolated E2E compose: set E2E_RUN=1")
	}
	jar, _ := cookiejar.New(nil)
	hc := &http.Client{Jar: jar, Timeout: 15 * time.Second}
	base := "http://127.0.0.1:18080/api/v1"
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
		req, err := http.NewRequest(method, base+path, bytes.NewReader(data))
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
			t.Fatalf("%s %s: got %d want %d: %s", method, path, resp.StatusCode, want, raw)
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
			t.Fatalf("%s: got %d, want %d", label, got, want)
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
		r, e := hc.Get(base + "/health")
		if e != nil {
			return false
		}
		r.Body.Close()
		return r.StatusCode == 200
	})
	conn, err := grpc.NewClient("127.0.0.1:19091", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	budget := pb.NewBudgetServiceClient(conn)
	rpcContext := func() (context.Context, context.CancelFunc) {
		return context.WithTimeout(context.Background(), 10*time.Second)
	}
	ready := func() bool {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		r, e := grpc_health_v1.NewHealthClient(conn).Check(ctx, &grpc_health_v1.HealthCheckRequest{})
		return e == nil && r.GetStatus() == grpc_health_v1.HealthCheckResponse_SERVING
	}
	wait("budget", ready)
	email := fmt.Sprintf("e2e%d@example.com", time.Now().UnixNano())
	u := decode(request("POST", "/users/register", obj{"email": email, "password": "E2ePassword123", "full_name": "E2E User", "phone": "+79991234567"}, 201))
	uid := number(u["id"])
	request("POST", "/users/login", obj{"email": email, "password": "E2ePassword123"}, 200)
	category := func(name string) int64 {
		return number(decode(request("POST", "/category",
			obj{"category_name": name}, 201))["ID"])
	}
	a, b := category("E2E Food"), category("E2E Travel")
	now := time.Now().UTC()
	at := time.Date(now.Year(), now.Month(), 15, 12, 0, 0, 0, time.UTC)
	previous := at.AddDate(0, -1, 0)
	expense := func(cat, sum int64) int64 {
		return number(decode(request("POST", "/transactions", obj{"category_id": cat, "sum": sum, "type": "Expenditure", "comments": "e2e expense", "date": at.Format(time.RFC3339)}, 201))["id"])
	}
	txPath := func(id int64) string { return fmt.Sprintf("/transactions/%d", id) }

	periodField := (&pb.CreateBudgetRequest{}).ProtoReflect().Descriptor().Fields().ByName("period")
	if periodField == nil || periodField.Enum() == nil {
		t.Fatal("period enum missing")
	}
	period := int32(0)
	vals := periodField.Enum().Values()
	for i := 0; i < vals.Len(); i++ {
		v := vals.Get(i)
		if v.Name() == "BUDGET_PERIOD_MONTH" || v.Name() == "PERIOD_MONTH" || v.Name() == "BUDGET_PERIOD_MONTHLY" || v.Name() == "PERIOD_MONTHLY" || v.Name() == "MONTH" || v.Name() == "MONTHLY" {
			period = int32(v.Number())
			break
		}
	}
	if period == 0 {
		t.Fatal("monthly period not found; inspect generated proto enum")
	}
	createBudget := func(cat int64) {
		request("POST", "/budget", obj{"category_id": cat, "period": period, "limit": 100000, "timezone": "UTC"}, 201)
	}
	spent := func(cat int64, when time.Time) int64 {
		t.Helper()
		ctx, cancel := rpcContext()
		defer cancel()
		res, err := budget.ListBudgetStatuses(ctx, &pb.ListBudgetStatusesRequest{UserId: uid, CategoryId: &cat, At: timestamppb.New(when)})
		if err != nil {
			t.Fatal(err)
		}
		raw, err := (protojson.MarshalOptions{UseProtoNames: true, EmitUnpopulated: true}).Marshal(res)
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
		value, ok := s["spent"]
		if !ok {
			t.Fatalf("spent missing: %s", raw)
		}
		if m, ok := value.(map[string]any); ok {
			value = m["amount_minor"]
		}
		return number(value)
	}
	apply := func(id, cat, amount int64, when time.Time) {
		t.Helper()
		ctx, cancel := rpcContext()
		defer cancel()
		_, err := budget.ApplySpending(ctx, &pb.ApplySpendingRequest{UserId: uid, TransactionId: id, CategoryId: cat, Amount: &pb.Money{AmountMinor: amount, Currency: "RUB"}, OccurredAt: timestamppb.New(when)})
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Log("expense before budget")
	id := expense(a, 100)
	createBudget(a)
	createBudget(b)
	equal("initial spending", spent(a, at), 10000)
	t.Log("repeat Apply")
	apply(id, a, 10000, at)
	equal("idempotent Apply", spent(a, at), 10000)
	t.Log("change category through Tracker")
	request("PATCH", txPath(id), obj{"categoryId": b}, 200)
	equal("old category", spent(a, at), 0)
	equal("new category", spent(b, at), 10000)
	t.Log("change date through Budget RPC: Tracker PATCH has no date field in inspected branch")
	apply(id, b, 10000, previous)
	equal("current period", spent(b, at), 0)
	equal("previous period", spent(b, previous), 10000)
	t.Log("Revoke through Tracker DELETE")
	request("DELETE", txPath(id), nil, 204)
	equal("revoked", spent(b, previous), 0)
	t.Log("Budget unavailable")
	stale := expense(a, 40)
	equal("before outage", spent(a, at), 4000)
	if err := compose("stop", "budget"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := compose("up", "-d", "--no-build", "budget"); err != nil {
			t.Error(err)
		}
	})
	if ready() {
		t.Fatal("Budget is still reachable after stop")
	}
	missed := expense(a, 70)
	equal("read offline", number(decode(request("GET", txPath(missed), nil, 200))["sum"]), 70)
	request("PATCH", txPath(missed), obj{"sum": 90}, 200)
	equal("updated offline", number(decode(request("GET", txPath(missed), nil, 200))["sum"]), 90)
	request("DELETE", txPath(stale), nil, 204)
	temporary := expense(b, 10)
	request("DELETE", txPath(temporary), nil, 204)
	request("GET", txPath(temporary), nil, 404)
	stats := decode(request("GET", fmt.Sprintf("/static?from=%s&to=%s", at.AddDate(0, -1, 0).UTC().Format(time.RFC3339Nano), at.AddDate(0, 1, 0).UTC().Format(time.RFC3339Nano)), nil, 200))
	equal("offline statistics", number(stats["sum_expenditure"]), 90)
	t.Log("restore Budget; no automatic reconciliation")
	if err := compose("up", "-d", "--no-build", "budget"); err != nil {
		t.Fatal(err)
	}
	wait("recovered budget", ready)
	equal("missed Apply and Revoke leave stale status", spent(a, at), 4000)
	equal("tracker still has offline update", number(decode(request("GET", txPath(missed), nil, 200))["sum"]), 90)
	expense(a, 20)
	equal("new Apply after recovery", spent(a, at), 6000)
	t.Log("new calls succeed; missed calls were not automatically replayed")
}
