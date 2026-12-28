package lyngbak

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func capture(t *testing.T, method, path string, status int, answer string, sent *string) http.HandlerFunc {
	t.Helper()
	next := route(t, method, path, status, answer)
	return func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		*sent = string(b)
		next(w, r)
	}
}

const logReceiverAnswer = `{"uuid":"lr-1","name":"search","kind":"opensearch","enabled":false,"default_on":true,"sources":["app","worker"],"endpoint":"https://search.example.com:9200","target_app_uuid":null,"target_port":null,"target_scheme":null,"settings":{"index":"logs-{app}","mode":"index","pipeline":"","parse_json":true,"json_field":"json"},"credentials":{"type":"basic","set":["username","password"],"password":"leaked"},"ca_certificate":null,"tls_server_name":null,"created_at":"2026-01-02T03:04:05Z","updated_at":"2026-01-02T03:04:05Z"}`

func TestLogReceiversListAndGet(t *testing.T) {
	client := newTestClient(t, route(t, http.MethodGet, "/api/v1/log_receivers", 200, "["+logReceiverAnswer+`,{"uuid":"lr-2","name":"names only"}]`))
	list, err := client.LogReceivers.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].UUID != "lr-1" || list[1].Name != "names only" {
		t.Fatalf("unexpected receivers: %+v", list)
	}
	if list[1].Enabled != nil || list[1].DefaultOn != nil || list[1].Settings != nil || list[1].Credentials != nil {
		t.Errorf("absent fields must stay nil: %+v", list[1])
	}

	client = newTestClient(t, route(t, http.MethodGet, "/api/v1/log_receivers/lr-1", 200, logReceiverAnswer))
	got, err := client.LogReceivers.Get(context.Background(), "lr-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Enabled == nil || *got.Enabled || got.DefaultOn == nil || !*got.DefaultOn || got.Kind != "opensearch" {
		t.Errorf("unexpected flags: %+v", got)
	}
	if got.Endpoint == nil || *got.Endpoint != "https://search.example.com:9200" || got.TargetAppUUID != nil || got.TargetPort != nil {
		t.Errorf("unexpected destination: %+v", got)
	}
	if got.Settings == nil || got.Settings.Index != "logs-{app}" || !got.Settings.ParseJSON || got.Settings.JSONField != "json" {
		t.Errorf("unexpected settings: %+v", got.Settings)
	}
	if got.Credentials == nil || got.Credentials.Type != "basic" || len(got.Credentials.Set) != 2 || got.CreatedAt.IsZero() {
		t.Errorf("unexpected credentials: %+v", got.Credentials)
	}
	printed, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(printed), "leaked") {
		t.Errorf("a returned type holds a credential: %s", printed)
	}
}

func TestLogReceiversCreate(t *testing.T) {
	var body string
	client := newTestClient(t, capture(t, http.MethodPost, "/api/v1/log_receivers", 201, logReceiverAnswer, &body))
	created, err := client.LogReceivers.Create(context.Background(), &CreateLogReceiverRequest{
		Name:        "search",
		Endpoint:    "https://search.example.com:9200",
		DefaultOn:   Ptr(false),
		Settings:    &LogReceiverSettingsRequest{Index: Ptr("logs")},
		Credentials: &LogReceiverCredentialsRequest{Type: "basic", Username: "writer", Password: "s3cret"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.UUID != "lr-1" {
		t.Errorf("unexpected receiver: %+v", created)
	}
	want := `{"name":"search","default_on":false,"endpoint":"https://search.example.com:9200","settings":{"index":"logs"},"credentials":{"type":"basic","username":"writer","password":"s3cret"}}`
	if body != want {
		t.Errorf("body = %s", body)
	}
}

func TestLogReceiverCredentialsAllFieldsAreSent(t *testing.T) {
	for want, creds := range map[string]LogReceiverCredentialsRequest{
		`{"type":"none"}`:                  {Type: "none"},
		`{"type":"api_key","api_key":"k"}`: {Type: "api_key", APIKey: "k"},
		`{"type":"aws","access_key_id":"a","secret_access_key":"b","region":"r","service":"es"}`: {Type: "aws", AccessKeyID: "a", SecretAccessKey: "b", Region: "r", Service: "es"},
	} {
		got, err := json.Marshal(creds)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}

func TestUpdateLogReceiverSendsOnlySetFields(t *testing.T) {
	for _, tc := range []struct {
		req  UpdateLogReceiverRequest
		want string
	}{
		{UpdateLogReceiverRequest{}, `{}`},
		{UpdateLogReceiverRequest{Name: Ptr("renamed"), Enabled: Ptr(false), DefaultOn: Ptr(false)}, `{"name":"renamed","enabled":false,"default_on":false}`},
		{
			UpdateLogReceiverRequest{Endpoint: Ptr(""), TargetAppUUID: Ptr("app-1"), TargetPort: Ptr(9200), TargetScheme: Ptr("http"), CACertificate: Ptr(""), TLSServerName: Ptr("")},
			`{"endpoint":"","target_app_uuid":"app-1","target_port":9200,"target_scheme":"http","ca_certificate":"","tls_server_name":""}`,
		},
		{UpdateLogReceiverRequest{Sources: &[]string{}, Settings: &LogReceiverSettingsRequest{Pipeline: Ptr(""), ParseJSON: Ptr(false)}}, `{"sources":[],"settings":{"pipeline":"","parse_json":false}}`},
		{UpdateLogReceiverRequest{Settings: &LogReceiverSettingsRequest{Mode: Ptr("data_stream"), JSONField: Ptr("")}}, `{"settings":{"mode":"data_stream","json_field":""}}`},
	} {
		var body string
		client := newTestClient(t, capture(t, http.MethodPatch, "/api/v1/log_receivers/lr-1", 200, logReceiverAnswer, &body))
		if _, err := client.LogReceivers.Update(context.Background(), "lr-1", &tc.req); err != nil {
			t.Fatal(err)
		}
		if body != tc.want {
			t.Errorf("body = %s, want %s", body, tc.want)
		}
	}
}

func TestLogReceiversDeleteAndTest(t *testing.T) {
	client := newTestClient(t, route(t, http.MethodDelete, "/api/v1/log_receivers/lr-1", 204, ""))
	if err := client.LogReceivers.Delete(context.Background(), "lr-1"); err != nil {
		t.Fatal(err)
	}
	client = newTestClient(t, route(t, http.MethodPost, "/api/v1/log_receivers/lr-1/test", 202, `{"regions":["eu-east-1"]}`))
	res, err := client.LogReceivers.Test(context.Background(), "lr-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Regions) != 1 || res.Regions[0] != "eu-east-1" {
		t.Errorf("unexpected result: %+v", res)
	}
}

func TestLogReceiverErrors(t *testing.T) {
	for _, tc := range []struct {
		status int
		answer string
		want   string
	}{
		{400, `{"error":"credentials[type] does not have a valid value"}`, "lyngbak: API error 400: credentials[type] does not have a valid value"},
		{401, `{"error":"Unauthorized"}`, "lyngbak: API error 401: Unauthorized"},
		{403, `{"error":"Forbidden"}`, "lyngbak: API error 403: Forbidden"},
		{404, `{"error":"Log receiver not found"}`, "lyngbak: API error 404: Log receiver not found"},
		{422, `{"error":"Validation failed","details":{"name":["has already been taken"],"credentials":["need password","need username"]}}`, "lyngbak: API error 422: Validation failed (credentials need password, need username; name has already been taken)"},
		{429, `{"error":"Try again in a minute."}`, "lyngbak: API error 429: Try again in a minute."},
		{503, `{"error":"The test event could not be sent. Try again."}`, "lyngbak: API error 503: The test event could not be sent. Try again."},
	} {
		client := newTestClient(t, route(t, http.MethodPost, "/api/v1/log_receivers", tc.status, tc.answer))
		_, err := client.LogReceivers.Create(context.Background(), &CreateLogReceiverRequest{Name: "n", Credentials: &LogReceiverCredentialsRequest{Type: "basic", Password: "s3cret"}})
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != tc.status {
			t.Fatalf("status %d: err = %v", tc.status, err)
		}
		if err.Error() != tc.want {
			t.Errorf("error = %q, want %q", err.Error(), tc.want)
		}
		if IsNotFound(err) != (tc.status == 404) {
			t.Errorf("IsNotFound(%d) = %v", tc.status, IsNotFound(err))
		}
	}
}

func TestLogReceiverRequestsDoNotPrintCredentials(t *testing.T) {
	creds := LogReceiverCredentialsRequest{Type: "aws", Username: "s3cret-u", Password: "s3cret-p", APIKey: "s3cret-k", AccessKeyID: "s3cret-a", SecretAccessKey: "s3cret-s", Region: "r", Service: "es"}
	for _, value := range []any{
		creds, &creds, []LogReceiverCredentialsRequest{creds},
		CreateLogReceiverRequest{Credentials: &creds}, &UpdateLogReceiverRequest{Credentials: &creds},
		struct{ C LogReceiverCredentialsRequest }{creds},
	} {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
			if out := fmt.Sprintf(verb, value); strings.Contains(out, "s3cret") {
				t.Errorf("%s prints a credential: %s", verb, out)
			}
		}
	}
}
