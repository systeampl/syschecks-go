package syschecks_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	syschecks "github.com/systeampl/syschecks-go"
	"github.com/systeampl/syschecks-go/models"
)

func TestVersionHeaderIs060(t *testing.T) {
	if syschecks.Version != "0.6.2" {
		t.Fatalf("Version = %q, want 0.6.2", syschecks.Version)
	}
	var gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":1,"name":"ok"}`))
	}))
	defer srv.Close()

	if _, err := mustClient(t, srv.URL).Checks.GetCheckDetails(context.Background(), 1); err != nil {
		t.Fatalf("GetCheckDetails: %v", err)
	}
	if gotUA != "syschecks-go/0.6.2" {
		t.Fatalf("User-Agent = %q, want syschecks-go/0.6.2", gotUA)
	}
}

func TestMaintenanceWindowResponseAliasMatchesOut(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":11,"name":"deploy","start_time":"2026-12-12T00:00:00Z","end_time":"2026-12-12T01:00:00Z","show_on_status_page":true}`))
	}))
	defer srv.Close()

	show := true
	// Deprecated alias must remain assignable from CreateMaintenanceWindow (*MaintenanceWindowOut).
	var mw *models.MaintenanceWindowResponse
	var err error
	mw, err = mustClient(t, srv.URL).Maintenance.CreateMaintenanceWindow(context.Background(), models.MaintenanceWindowCreate{
		Name:             "deploy",
		StartTime:        "2026-12-12T00:00:00Z",
		EndTime:          "2026-12-12T01:00:00Z",
		ShowOnStatusPage: &show,
	})
	if err != nil {
		t.Fatalf("CreateMaintenanceWindow: %v", err)
	}
	if gotBody["show_on_status_page"] != true {
		t.Fatalf("request show_on_status_page = %v, want true", gotBody["show_on_status_page"])
	}
	if mw.Id != 11 || mw.StartTime != "2026-12-12T00:00:00Z" || mw.ShowOnStatusPage == nil || !*mw.ShowOnStatusPage {
		t.Fatalf("decoded MaintenanceWindowOut = %+v", mw)
	}
}

func TestNullableParticipantUserIdAndRotationFields(t *testing.T) {
	const payload = `{
		"id": 5,
		"name": "primary",
		"organization_id": 93,
		"rotation_length": 2,
		"rotation_unit": "weeks",
		"rotation_start": "2026-12-01T09:00:00Z",
		"participants": [
			{"id": 1, "position": 0, "user_id": 10, "user_name": "Alice"},
			{"id": 2, "position": 1, "user_id": null, "pending": true, "pending_membership_id": 77, "invited_email": "bob@example.com"},
			{"id": 3, "position": 2, "pending": true, "pending_membership_id": 78}
		]
	}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(payload))
	}))
	defer srv.Close()

	sched, err := mustClient(t, srv.URL).Oncall.GetSchedule(context.Background(), 93, 5)
	if err != nil {
		t.Fatalf("GetSchedule: %v", err)
	}
	if sched.RotationLength == nil || *sched.RotationLength != 2 {
		t.Fatalf("RotationLength = %v, want 2", sched.RotationLength)
	}
	if sched.RotationUnit == nil || *sched.RotationUnit != "weeks" {
		t.Fatalf("RotationUnit = %v, want weeks", sched.RotationUnit)
	}
	if sched.Participants == nil || len(*sched.Participants) != 3 {
		t.Fatalf("Participants = %v, want 3 entries", sched.Participants)
	}
	ps := *sched.Participants
	if ps[0].UserId == nil || *ps[0].UserId != 10 {
		t.Fatalf("ps[0].UserId = %v, want 10", ps[0].UserId)
	}
	if ps[1].UserId != nil || ps[1].PendingMembershipId == nil || *ps[1].PendingMembershipId != 77 {
		t.Fatalf("ps[1] pending participant decoded wrong: %+v", ps[1])
	}
	if ps[2].UserId != nil || ps[2].PendingMembershipId == nil || *ps[2].PendingMembershipId != 78 {
		t.Fatalf("ps[2] omitted user_id decoded wrong: %+v", ps[2])
	}
}

func TestStrictPlaybookCreateAndUpdatePayload(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":9,"organization_id":93,"name":"strict-pb","description":null,"is_active":false,"trigger_type":"check_status_change","trigger_conditions":{"logic":"AND","conditions":[{"field":"status","operator":"equals","value":"DOWN"}]},"service_id":null,"suppress_default_notifications":false,"steps":[],"created_by_id":1,"created_at":"2026-12-11T10:00:00Z","updated_at":"2026-12-11T10:00:00Z"}`))
	}))
	defer srv.Close()

	inactive := false
	logic := models.AND
	conds := []models.PlaybookCondition{
		{Field: "status", Operator: models.Equals, Value: "DOWN"},
	}
	pb, err := mustClient(t, srv.URL).Playbooks.CreatePlaybook(context.Background(), 93, models.PlaybookCreate{
		Name:        "strict-pb",
		TriggerType: "check_status_change",
		IsActive:    &inactive,
		TriggerConditions: &models.PlaybookConditions{
			Logic:      &logic,
			Conditions: &conds,
		},
	})
	if err != nil {
		t.Fatalf("CreatePlaybook: %v", err)
	}
	if gotBody["is_active"] != false {
		t.Fatalf("request is_active = %v, want false", gotBody["is_active"])
	}
	tc, _ := gotBody["trigger_conditions"].(map[string]any)
	if tc["logic"] != "AND" {
		t.Fatalf("request trigger_conditions.logic = %v, want AND", tc["logic"])
	}
	if pb.Id != 9 || pb.IsActive {
		t.Fatalf("decoded PlaybookResponse = %+v", pb)
	}
}

func TestCheckBotUaGeoAndStatusPageAndIntegrationKeyPatch(t *testing.T) {
	var paths []string
	var bodies []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.RequestURI())
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		bodies = append(bodies, b)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/checks/":
			_, _ = w.Write([]byte(`{"id":21,"name":"bot-check","bot_ua_comparison_enabled":true,"bot_ua_interval":600,"created_at":"2026-12-11T10:00:00Z"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/status-pages/":
			_, _ = w.Write([]byte(`{"id":31,"name":"QA Status","slug":"qa-status","accent_color":"#10b981","theme":"dark"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/api/organizations/93/integration-keys/41":
			_, _ = w.Write([]byte(`{"id":41,"alert_timeout_seconds":3600}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/incidents":
			_, _ = w.Write([]byte(`{"incidents":[]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	sc := mustClient(t, srv.URL)
	botOn := true
	botInt := 600
	excl := []int{3, 7}
	// Note: AuthPassword intentionally omitted (nil) so it is never serialized on the wire.
	chk, err := sc.Checks.CreateNewCheck(context.Background(), models.CheckCreate{
		Name:                   "bot-check",
		ProjectId:              93,
		BotUaComparisonEnabled: &botOn,
		BotUaInterval:          &botInt,
		GeoExcludedLocations:   &excl,
	})
	if err != nil {
		t.Fatalf("CreateNewCheck: %v", err)
	}
	if _, leaked := bodies[0]["auth_password"]; leaked {
		t.Fatalf("omitted auth_password should not be present in JSON body: %v", bodies[0])
	}
	if bodies[0]["bot_ua_comparison_enabled"] != true || bodies[0]["bot_ua_interval"] != float64(600) {
		t.Fatalf("check body missing bot_ua fields: %v", bodies[0])
	}
	if chk.BotUaComparisonEnabled == nil || !*chk.BotUaComparisonEnabled {
		t.Fatalf("decoded check BotUaComparisonEnabled = %v", chk.BotUaComparisonEnabled)
	}

	orgID := 93
	accent := "#10b981"
	theme := "dark"
	if _, err := sc.StatusPages.CreateStatusPage(context.Background(), models.StatusPageCreate{
		Name:           "QA Status",
		Slug:           "qa-status",
		OrganizationId: &orgID,
		AccentColor:    &accent,
		Theme:          &theme,
	}); err != nil {
		t.Fatalf("CreateStatusPage: %v", err)
	}
	if bodies[1]["organization_id"] != float64(93) || bodies[1]["accent_color"] != "#10b981" || bodies[1]["theme"] != "dark" {
		t.Fatalf("status-page body mismatch: %v", bodies[1])
	}

	timeout := 3600
	if _, err := sc.IntegrationKeys.UpdateIntegrationKey(context.Background(), 93, 41, models.IntegrationKeyUpdate{
		AlertTimeoutSeconds: &timeout,
	}); err != nil {
		t.Fatalf("UpdateIntegrationKey: %v", err)
	}
	if bodies[2]["alert_timeout_seconds"] != float64(3600) {
		t.Fatalf("integration-key patch body mismatch: %v", bodies[2])
	}

	cid := 21
	if _, err := sc.Incidents.ListIncidents(context.Background(), &models.ListIncidentsParams{CheckId: &cid}); err != nil {
		t.Fatalf("ListIncidents: %v", err)
	}
	if !strings.Contains(paths[3], "check_id=21") {
		t.Fatalf("ListIncidents query = %q, want check_id=21", paths[3])
	}
}

func TestOrgSettingsUptimeMaintenancePolicy(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"organization_id":93,"uptime_exclude_maintenance":true,"slo_exclude_maintenance":false,"warroom_jitsi_base_url":"https://meet.jit.si","updated_at":"2026-12-11T10:00:00Z"}`))
	}))
	defer srv.Close()

	upExcl := true
	sloExcl := false
	jitsi := "https://meet.jit.si"
	res, err := mustClient(t, srv.URL).Organizations.UpdateOrganizationSettings(context.Background(), 93, models.OrganizationSettingsUpdate{
		UptimeExcludeMaintenance: &upExcl,
		SloExcludeMaintenance:    &sloExcl,
		WarroomJitsiBaseUrl:      &jitsi,
	})
	if err != nil {
		t.Fatalf("UpdateOrgSettings: %v", err)
	}
	if gotBody["uptime_exclude_maintenance"] != true || gotBody["slo_exclude_maintenance"] != false {
		t.Fatalf("org settings body mismatch: %v", gotBody)
	}
	if res.UptimeExcludeMaintenance == nil || !*res.UptimeExcludeMaintenance {
		t.Fatalf("response UptimeExcludeMaintenance = %v, want true", res.UptimeExcludeMaintenance)
	}
	if res.SloExcludeMaintenance == nil || *res.SloExcludeMaintenance {
		t.Fatalf("response SloExcludeMaintenance = %v, want false", res.SloExcludeMaintenance)
	}
}

func TestGeneratedModelsExcludeAdminAndBillingAdminSurface(t *testing.T) {
	raw, err := os.ReadFile("models/models.gen.go")
	if err != nil {
		t.Fatalf("read models/models.gen.go: %v", err)
	}
	src := string(raw)
	deniedTypeRe := regexp.MustCompile(`(?m)^type (Admin|BillingMode|CustomPrice)[A-Za-z0-9_]*\b`)
	if matches := deniedTypeRe.FindAllString(src, -1); len(matches) > 0 {
		t.Fatalf("denied admin/billing-admin Go models leaked into SDK: %v", matches)
	}
	for _, forbiddenPath := range []string{
		"/api/admin/",
		"/api/billing/",
		"/internal/",
		"/api/status-pages/public/",
		"/imports/opsgenie",
		"/api/profile/password",
	} {
		if strings.Contains(src, forbiddenPath) {
			t.Fatalf("forbidden path %q leaked into models/models.gen.go", forbiddenPath)
		}
	}
}

func TestCheckCreateIncludesEscalationPolicyId(t *testing.T) {
	polID := 42
	body := models.CheckCreate{
		Name:               "API Health",
		ProjectId:          93,
		EscalationPolicyId: &polID,
	}
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal CheckCreate: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal CheckCreate: %v", err)
	}
	if v, ok := got["escalation_policy_id"]; !ok || v != float64(42) {
		t.Fatalf("expected escalation_policy_id=42 in JSON body, got %#v (raw=%s)", v, string(raw))
	}
}
