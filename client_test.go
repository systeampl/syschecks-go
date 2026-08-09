package syschecks_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	syschecks "github.com/systeampl/syschecks-go"
)

func TestNewValidation(t *testing.T) {
	if _, err := syschecks.New("", "tok"); err == nil {
		t.Error("expected error for empty baseURL")
	}
	if _, err := syschecks.New("https://api.syschecks.com", ""); err == nil {
		t.Error("expected error for empty token")
	}
	if _, err := syschecks.New("https://api.syschecks.com", "tok"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGetCheckDetailsTypedSuccess(t *testing.T) {
	var gotAuth, gotUA, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotUA = r.Header.Get("User-Agent")
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":42,"name":"api-prod","status":"UP"}`))
	}))
	defer srv.Close()

	sc := mustClient(t, srv.URL)
	check, err := sc.Checks.GetCheckDetails(context.Background(), 42)
	if err != nil {
		t.Fatalf("GetCheckDetails: %v", err)
	}
	if check.Id != 42 || check.Name != "api-prod" {
		t.Errorf("decoded check = %+v, want id=42 name=api-prod", check)
	}
	if gotPath != "/api/checks/42" {
		t.Errorf("path = %q, want /api/checks/42", gotPath)
	}
	if gotAuth != "Bearer sk_test" {
		t.Errorf("Authorization = %q, want Bearer sk_test", gotAuth)
	}
	if !strings.HasPrefix(gotUA, "syschecks-go/") {
		t.Errorf("User-Agent = %q, want syschecks-go/ prefix", gotUA)
	}
}

func TestUnexpectedStatusReturnsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"detail":"not found"}`))
	}))
	defer srv.Close()

	sc := mustClient(t, srv.URL)
	_, err := sc.Checks.GetCheckDetails(context.Background(), 999999)
	if err == nil {
		t.Fatal("expected error for 404")
	}
	var apiErr *syschecks.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("error is %T, want *syschecks.Error", err)
	}
	if apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d, want 404", apiErr.StatusCode)
	}
	if !strings.Contains(string(apiErr.Body), "not found") {
		t.Errorf("Body = %q, want it to contain 'not found'", apiErr.Body)
	}
}

func TestTypedListChecksReturnsParsedModels(t *testing.T) {
	// ListChecks gained a typed 200 response in the OpenAPI spec, so the facade
	// now returns parsed models instead of raw JSON.
	const payload = `[{"id":1,"name":"a"},{"id":2,"name":"b"}]`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(payload))
	}))
	defer srv.Close()

	sc := mustClient(t, srv.URL)
	checks, err := sc.Checks.ListChecks(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListChecks: %v", err)
	}
	if checks == nil || len(*checks) != 2 {
		t.Fatalf("got %v checks, want 2 parsed CheckResponse items", checks)
	}
	if (*checks)[0].Id != 1 || (*checks)[1].Name != "b" {
		t.Errorf("parsed models do not match payload: %+v", *checks)
	}
}

func TestUntypedEndpointReturnsRawJSON(t *testing.T) {
	const payload = `{"total":3,"open":2}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(payload))
	}))
	defer srv.Close()

	sc := mustClient(t, srv.URL)
	raw, err := sc.ActionItems.GetActionItemsSummary(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetActionItemsSummary: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("raw payload is not valid JSON: %v", err)
	}
	if out["total"] != float64(3) {
		t.Errorf("raw payload mismatch: %v", out)
	}
}

func mustClient(t *testing.T, baseURL string) *syschecks.Client {
	t.Helper()
	sc, err := syschecks.New(baseURL, "sk_test")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return sc
}
