package client

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeListHandlesArrayAndEnvelope(t *testing.T) {
	var fromArray []AccountStakeholderTemplate
	next, err := decodeList([]byte(`[{"title":"a"},{"title":"b"}]`), &fromArray)
	if err != nil || next != "" || len(fromArray) != 2 {
		t.Fatalf("array: next=%q err=%v len=%d", next, err, len(fromArray))
	}

	var fromPage []AccountStakeholderTemplate
	body := `{"next":"http://localhost:8000/api/x/?page=2","previous":null,"results":[{"title":"c"}]}`
	next, err = decodeList([]byte(body), &fromPage)
	if err != nil || next != "http://localhost:8000/api/x/?page=2" || len(fromPage) != 1 {
		t.Fatalf("envelope: next=%q err=%v len=%d", next, err, len(fromPage))
	}

	var fromEmpty []AccountStakeholderTemplate
	next, err = decodeList([]byte(`{"next":null,"results":[]}`), &fromEmpty)
	if err != nil || next != "" || len(fromEmpty) != 0 {
		t.Fatalf("empty envelope: next=%q err=%v len=%d", next, err, len(fromEmpty))
	}
}

func TestNextPagePathKeepsPathAndQuery(t *testing.T) {
	got, err := nextPagePath("http://internal-host:8000/api/workflows/?page=3&page_size=50")
	if err != nil || got != "/api/workflows/?page=3&page_size=50" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestGetAllFollowsPagination(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "token t" {
			t.Errorf("missing auth header")
		}
		switch r.URL.RawQuery {
		case "":
			w.Write([]byte(`{"next":"` + server.URL + `/api/account/account-stakeholder-template/?page=2","results":[{"title":"one"}]}`))
		case "page=2":
			w.Write([]byte(`{"next":null,"results":[{"title":"two"}]}`))
		default:
			t.Errorf("unexpected query %q", r.URL.RawQuery)
		}
	}))
	defer server.Close()

	c, err := NewClient(&Config{BaseURL: server.URL, Token: "t"})
	if err != nil {
		t.Fatal(err)
	}
	templates, err := c.AccountStakeholderTemplate.GetAccountStakeholderTemplates()
	if err != nil {
		t.Fatal(err)
	}
	if len(templates) != 2 || templates[0].Title != "one" || templates[1].Title != "two" {
		t.Fatalf("got %+v", templates)
	}
}

// An unset urgency is omitted; a set one (even 0) is sent.
func TestHeartbeatOmitsUnsetUrgency(t *testing.T) {
	body, err := json.Marshal(Heartbeat{Name: "hb", IntervalSeconds: 60})
	if err != nil {
		t.Fatal(err)
	}
	s := string(body)
	for _, want := range []string{`"is_enabled":false`, `"ping_type":0`, `"interval_seconds":60`} {
		if !strings.Contains(s, want) {
			t.Errorf("body %s lacks %s", s, want)
		}
	}
	for _, reject := range []string{"alert_urgency", "ping_url", "status", "unique_id", "service"} {
		if strings.Contains(s, `"`+reject+`"`) {
			t.Errorf("body %s must omit %s", s, reject)
		}
	}
	low := 0
	body, _ = json.Marshal(Heartbeat{Name: "hb", IntervalSeconds: 60, AlertUrgency: &low})
	if !strings.Contains(string(body), `"alert_urgency":0`) {
		t.Errorf("a set urgency of 0 must be sent, got %s", body)
	}
}

func TestClearableFieldsAreAlwaysSent(t *testing.T) {
	body, err := json.Marshal(WebhookConfiguration{URL: "https://example.org/h", Event: []string{"incident_create"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"filter":""`) {
		t.Errorf("webhook body %s lacks an empty filter", body)
	}
	body, _ = json.Marshal(ServiceMaintenanceWindow{Name: "w"})
	if !strings.Contains(string(body), `"repeat_until":null`) || !strings.Contains(string(body), `"repeat_interval":0`) {
		t.Errorf("window body %s must send null repeat_until and 0 repeat_interval", body)
	}
}

func TestIncidentTypeInputSendsEmptyArrays(t *testing.T) {
	body, err := json.Marshal(&IncidentTypeInput{Name: "Outage"})
	if err != nil {
		t.Fatal(err)
	}
	s := string(body)
	if !strings.Contains(s, `"form_toggles":[]`) || !strings.Contains(s, `"custom_fields":[]`) {
		t.Errorf("got %s", s)
	}
	if strings.Contains(s, "is_active") {
		t.Errorf("unset is_active must be omitted, got %s", s)
	}
}

func TestWorkflowInputSendsEmptyArrays(t *testing.T) {
	body, err := json.Marshal(&WorkflowInput{Name: "w", Teams: []WorkflowTeamInput{{UniqueID: "team"}}})
	if err != nil {
		t.Fatal(err)
	}
	s := string(body)
	if !strings.Contains(s, `"teams":[{"unique_id":"team","services":[]}]`) {
		t.Errorf("got %s", s)
	}
	body, _ = json.Marshal(&WorkflowInput{Name: "w"})
	if !strings.Contains(string(body), `"teams":[]`) {
		t.Errorf("nil teams must be sent as [], got %s", body)
	}
}

func TestAccountSettingOmitsUnsetFields(t *testing.T) {
	f := false
	body, err := json.Marshal(AccountSetting{EnableRegenKey: &f})
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != `{"enable_regen_key":false}` {
		t.Errorf("got %s", body)
	}
}

func TestIncidentTypeReadShapeDecodes(t *testing.T) {
	body := `{"unique_id":"u","name":"Outage","is_default":true,"is_active":true,
	  "form_toggles":[{"impacted_services":{"enabled":true,"ui:widget":"x"}},{"responders":false}],
	  "custom_fields":{"type":"object","properties":{"custom_field_7":{"type":"string","title":"Region","default":"eu","position":1}},"required":["custom_field_7"]}}`
	var it IncidentType
	if err := json.Unmarshal([]byte(body), &it); err != nil {
		t.Fatal(err)
	}
	f := it.CustomFields.Properties["custom_field_7"]
	if f.Position != 1 || string(f.Default) != `"eu"` || it.CustomFields.Required[0] != "custom_field_7" {
		t.Errorf("got %+v", it.CustomFields)
	}
	if len(it.FormToggles) != 2 {
		t.Errorf("got %+v", it.FormToggles)
	}
}

// The stakeholder template serializer returns account as a numeric pk.
func TestStakeholderTemplateDecodesNumericAccount(t *testing.T) {
	var tpl AccountStakeholderTemplate
	if err := json.Unmarshal([]byte(`{"unique_id":"u","account":42,"title":"t","subject":"s","template":"","creation_date":"2026-10-28T10:00:00Z"}`), &tpl); err != nil {
		t.Fatal(err)
	}
	if tpl.UniqueID != "u" || tpl.Title != "t" {
		t.Errorf("got %+v", tpl)
	}
}

// The detail GET is forbidden for stakeholder templates, so Get goes through
// the list and reports a missing id as a 404.
func TestStakeholderTemplateGetUsesList(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/account/account-stakeholder-template/" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Write([]byte(`{"next":null,"results":[{"unique_id":"a","account":1,"title":"A"},{"unique_id":"b","account":1,"title":"B"}]}`))
	}))
	defer server.Close()
	c, _ := NewClient(&Config{BaseURL: server.URL, Token: "t"})
	got, err := c.AccountStakeholderTemplate.GetAccountStakeholderTemplate("b")
	if err != nil || got.Title != "B" {
		t.Fatalf("got %+v, %v", got, err)
	}
	_, err = c.AccountStakeholderTemplate.GetAccountStakeholderTemplate("zzz")
	if !IsNotFound(err) || err.Error() == "" {
		t.Fatalf("missing id must be a 404 error, got %v", err)
	}
}

// A nil secret keeps the stored value, so it must stay out of the request;
// an empty one clears it, so it must be sent.
func TestWebhookConfigurationMarshalsSecrets(t *testing.T) {
	body, err := json.Marshal(WebhookConfiguration{URL: "https://example.com/hook", Event: []string{"incident_create"}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "auth_secret_key") || strings.Contains(string(body), "api_key") {
		t.Errorf("nil secrets must be omitted, got %s", body)
	}

	empty := ""
	body, err = json.Marshal(WebhookConfiguration{AuthSecretKey: &empty, APIKey: &empty})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"auth_secret_key":""`) || !strings.Contains(string(body), `"api_key":""`) {
		t.Errorf("empty secrets must be sent, got %s", body)
	}
}

// is_enabled=false is the only way to disable a router.
func TestGlobalRouterMarshalsDisabled(t *testing.T) {
	body, err := json.Marshal(GlobalRouterPayload{Name: "router"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"is_enabled":false`) {
		t.Errorf("is_enabled=false must be sent, got %s", body)
	}
}

// Zero values that mean "clear this" must reach the server.
func TestResettableFieldsAreSent(t *testing.T) {
	body, err := json.Marshal(SLAObj{Name: "sla"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"resolve_time":0`) {
		t.Errorf("sla body %s lacks resolve_time 0", body)
	}
	body, err = json.Marshal(MaintenanceWindow{Name: "window"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"repeat_until":null`) || !strings.Contains(string(body), `"repeat_interval":0`) {
		t.Errorf("maintenance window body %s must clear the recurrence", body)
	}
	body, _ = json.Marshal(MaintenanceWindow{Name: "window", RepeatInterval: 86400, RepeatUntil: "2030-01-01T00:00:00Z"})
	if !strings.Contains(string(body), `"repeat_until":"2030-01-01T00:00:00Z"`) || !strings.Contains(string(body), `"repeat_interval":86400`) {
		t.Errorf("maintenance window body %s lost the recurrence", body)
	}
	body, err = json.Marshal(PostIncidentTaskObj{Title: "task"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"assigned_to":""`) {
		t.Errorf("task body %s lacks an empty assigned_to", body)
	}
}

func TestGetPermissionCatalogue(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/permissions/" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		w.Write([]byte(`{"api_permissions":["incident_read","incident_write"],"api_teams_permissions":["incident_read"],"category_permissions":{}}`))
	}))
	defer server.Close()
	c, _ := NewClient(&Config{BaseURL: server.URL, Token: "t"})
	catalogue, err := c.AccountRole.GetPermissionCatalogue()
	if err != nil {
		t.Fatal(err)
	}
	if len(catalogue.AccountRole) != 2 || len(catalogue.Team) != 1 || catalogue.Team[0] != "incident_read" {
		t.Errorf("catalogue = %+v", catalogue)
	}
}

// The detail GET is forbidden for postmortem fields, so Get goes through the
// list and reports a missing id as a 404.
func TestPostmortemFieldGetUsesList(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/postmortem/account_level_field/" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Write([]byte(`[{"unique_id":"a","field_name":"A","field_type":0},{"unique_id":"b","field_name":"B","field_type":2}]`))
	}))
	defer server.Close()
	c, _ := NewClient(&Config{BaseURL: server.URL, Token: "t"})
	got, err := c.Postmortem.GetPostmortemField("b")
	if err != nil || got.FieldName != "B" || got.FieldType != PostmortemFieldInteger {
		t.Fatalf("got %+v, %v", got, err)
	}
	if _, err = c.Postmortem.GetPostmortemField("zzz"); !IsNotFound(err) {
		t.Fatalf("missing id must be a 404 error, got %v", err)
	}
}

// An update names its own id in the body, or the API refuses it as a
// duplicate of itself; a requirement is deleted by the id of its field.
func TestAccountConfigurationRequestShapes(t *testing.T) {
	var calls []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		calls = append(calls, r.Method+" "+r.URL.Path+" "+string(body))
		w.Write([]byte(`{"unique_id":"row"}`))
	}))
	defer server.Close()
	c, _ := NewClient(&Config{BaseURL: server.URL, Token: "t"})

	if _, err := c.RestrictedEmailDomain.UpdateRestrictedEmailDomain("abc", &RestrictedEmailDomain{Domain: "example.com"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Postmortem.CreateTeamRequiredPostmortemField("team", "field"); err != nil {
		t.Fatal(err)
	}
	if err := c.Postmortem.DeleteTeamRequiredPostmortemField("team", "field"); err != nil {
		t.Fatal(err)
	}
	want := []string{
		`PATCH /api/account/restricted_email_domains/abc/ {"unique_id":"abc","domain":"example.com","is_enabled":false,"stakeholder_comms_restricted":false,"outgoing_comms_restricted":false,"user_profile_restricted":false,"user_invite_restricted":false}`,
		`POST /api/account/teams/team/team_required_field/ {"custom_pm_template":"field"}`,
		`DELETE /api/account/teams/team/team_required_field/field/ `,
	}
	if strings.Join(calls, "\n") != strings.Join(want, "\n") {
		t.Errorf("calls:\n%s\nwant:\n%s", strings.Join(calls, "\n"), strings.Join(want, "\n"))
	}
}
