package syschecks_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/systeampl/syschecks-go/models"
)

func TestPostmortemReviewPublicationAndJiraCalls(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		seen = append(seen, r.Method+" "+r.URL.RequestURI()+" "+string(body))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	ctx, sc := context.Background(), mustClient(t, srv.URL)

	calls := []func() error{
		func() error {
			_, err := sc.Postmortems.RequestReview(ctx, 1, 2, models.ReviewRequest{UserIds: []int{7}})
			return err
		},
		func() error {
			_, err := sc.Postmortems.SetApproval(ctx, 1, 2, models.ApprovalIn{Approved: true})
			return err
		},
		func() error {
			_, err := sc.Postmortems.PublishOnStatusPage(ctx, 1, 2, 3, models.PublishRequest{})
			return err
		},
		func() error {
			_, err := sc.ActionItems.CreateJiraTicket(ctx, 1, 9, models.JiraTicketCreate{ChannelId: 4})
			return err
		},
	}
	for _, call := range calls {
		if err := call(); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{
		`POST /api/organizations/1/postmortems/2/review {"user_ids":[7]}`,
		`PUT /api/organizations/1/postmortems/2/review {"approved":true}`,
		`PUT /api/organizations/1/postmortems/2/status-pages/3 {}`,
		`POST /api/organizations/1/action-items/9/jira {"channel_id":4}`,
	}
	if !reflect.DeepEqual(seen, want) {
		t.Fatalf("requests:\n%q\nwant:\n%q", seen, want)
	}
}

func TestExportPostmortemReturnsTheFileForCustomers(t *testing.T) {
	const pdf = "%PDF-1.7 \xff\x00 body"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("audience"); got != "customer" {
			t.Errorf("audience = %q", got)
		}
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte(pdf))
	}))
	defer srv.Close()

	audience := models.ExportPostmortemParamsAudience("customer")
	got, err := mustClient(t, srv.URL).Postmortems.ExportPostmortem(context.Background(), 1, 2,
		&models.ExportPostmortemParams{Format: "pdf", Audience: &audience})
	if err != nil || string(got) != pdf {
		t.Fatalf("got %q, %v", got, err)
	}
}
