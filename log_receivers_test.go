package lyngbak

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"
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

func TestLogReceiverDecodesEveryField(t *testing.T) {
	client := newTestClient(t, route(t, http.MethodGet, "/api/v1/log_receivers/lr-1", 200,
		`{"uuid":"lr-1","name":"search","kind":"opensearch","enabled":true,"default_on":false,"sources":["app","database"],"endpoint":"https://search.example.com:9200","target_app_uuid":"app-1","target_port":9200,"target_scheme":"http","settings":{"index":"logs","mode":"data_stream","pipeline":"clean","parse_json":true,"json_field":"payload"},"credentials":{"type":"aws","set":["access_key_id","secret_access_key"]},"ca_certificate":"PEM","tls_server_name":"search.internal.example.com","created_at":"2026-01-02T03:04:05.006Z","updated_at":"2026-02-03T04:05:06.007Z"}`))
	got, err := client.LogReceivers.Get(context.Background(), "lr-1")
	if err != nil {
		t.Fatal(err)
	}
	want := &LogReceiver{
		UUID: "lr-1", Name: "search", Kind: "opensearch", Enabled: Ptr(true), DefaultOn: Ptr(false), Sources: []string{"app", "database"},
		Endpoint: Ptr("https://search.example.com:9200"), TargetAppUUID: Ptr("app-1"), TargetPort: Ptr(9200), TargetScheme: Ptr("http"),
		Settings:      &LogReceiverSettings{Index: "logs", Mode: "data_stream", Pipeline: "clean", ParseJSON: true, JSONField: "payload"},
		Credentials:   &LogReceiverCredentials{Type: "aws", Set: []string{"access_key_id", "secret_access_key"}},
		CACertificate: Ptr("PEM"), TLSServerName: Ptr("search.internal.example.com"),
		CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 6000000, time.UTC), UpdatedAt: time.Date(2026, 2, 3, 4, 5, 6, 7000000, time.UTC),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s, want %s", asJSON(t, got), asJSON(t, want))
	}
}

func asJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func everySettingsRequest() *LogReceiverSettingsRequest {
	return &LogReceiverSettingsRequest{Index: Ptr("logs"), Mode: Ptr("data_stream"), Pipeline: Ptr("clean"), ParseJSON: Ptr(true), JSONField: Ptr("payload")}
}

const everySettingsBody = `"settings":{"index":"logs","mode":"data_stream","pipeline":"clean","parse_json":true,"json_field":"payload"}`

func TestLogReceiversCreate(t *testing.T) {
	var body string
	client := newTestClient(t, capture(t, http.MethodPost, "/api/v1/log_receivers", 201, logReceiverAnswer, &body))
	created, err := client.LogReceivers.Create(context.Background(), &CreateLogReceiverRequest{
		Name: "search", Kind: "opensearch", Enabled: Ptr(false), DefaultOn: Ptr(false), Sources: &[]string{"app", "cron"},
		Endpoint: "https://search.example.com:9200", TargetAppUUID: "app-1", TargetPort: 9200, TargetScheme: "http",
		Settings:      everySettingsRequest(),
		Credentials:   &LogReceiverCredentialsRequest{Type: "basic", Username: "writer", Password: "s3cret"},
		CACertificate: "PEM", TLSServerName: "search.internal.example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.UUID != "lr-1" {
		t.Errorf("unexpected receiver: %+v", created)
	}
	want := `{"name":"search","kind":"opensearch","enabled":false,"default_on":false,"sources":["app","cron"],"endpoint":"https://search.example.com:9200","target_app_uuid":"app-1","target_port":9200,"target_scheme":"http",` + everySettingsBody + `,"credentials":{"type":"basic","username":"writer","password":"s3cret"},"ca_certificate":"PEM","tls_server_name":"search.internal.example.com"}`
	if body != want {
		t.Errorf("body = %s", body)
	}
}

func TestCreateLogReceiverSources(t *testing.T) {
	for want, sources := range map[string]*[]string{`{"name":"n"}`: nil, `{"name":"n","sources":[]}`: {}} {
		var body string
		client := newTestClient(t, capture(t, http.MethodPost, "/api/v1/log_receivers", 201, logReceiverAnswer, &body))
		if _, err := client.LogReceivers.Create(context.Background(), &CreateLogReceiverRequest{Name: "n", Sources: sources}); err != nil {
			t.Fatal(err)
		}
		if body != want {
			t.Errorf("body = %s, want %s", body, want)
		}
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
			`{"endpoint":null,"target_app_uuid":"app-1","target_port":9200,"target_scheme":"http","ca_certificate":null,"tls_server_name":null}`,
		},
		{
			UpdateLogReceiverRequest{Endpoint: Ptr("https://search.example.com"), TargetAppUUID: Ptr(""), TargetPort: Ptr(0), TargetScheme: Ptr("")},
			`{"endpoint":"https://search.example.com","target_app_uuid":null,"target_port":null,"target_scheme":null}`,
		},
		{
			UpdateLogReceiverRequest{
				Name: Ptr("n"), Enabled: Ptr(true), DefaultOn: Ptr(true), Sources: &[]string{"app"}, Endpoint: Ptr("https://search.example.com"),
				TargetAppUUID: Ptr("app-1"), TargetPort: Ptr(1), TargetScheme: Ptr("https"), Settings: everySettingsRequest(),
				Credentials: &LogReceiverCredentialsRequest{Type: "api_key", APIKey: "k"}, CACertificate: Ptr("PEM"), TLSServerName: Ptr("s.example.com"),
			},
			`{"name":"n","enabled":true,"default_on":true,"sources":["app"],` + everySettingsBody + `,"credentials":{"type":"api_key","api_key":"k"},"endpoint":"https://search.example.com","target_app_uuid":"app-1","target_port":1,"target_scheme":"https","ca_certificate":"PEM","tls_server_name":"s.example.com"}`,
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
		{422, `{"error":"Validation failed","details":{"name":["has already been taken"],"credentials":["need password","need username"],"base":["Set either one."]}}`, "lyngbak: API error 422: Validation failed (Set either one.; credentials need password, need username; name has already been taken)"},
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

func TestLogReceiversRetry(t *testing.T) {
	var body string
	client := newTestClient(t, capture(t, http.MethodPost, "/api/v1/log_receivers/lr-1/retry", 200, logReceiverAnswer, &body))
	got, err := client.LogReceivers.Retry(context.Background(), "lr-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.UUID != "lr-1" || got.Credentials == nil || got.Credentials.Type != "basic" || body != "" {
		t.Errorf("got %+v, body = %q", got, body)
	}

	client = newTestClient(t, route(t, http.MethodPost, "/api/v1/log_receivers/lr-1/retry", 422, `{"error":"This log receiver is paused. Turn it on first."}`))
	got, err = client.LogReceivers.Retry(context.Background(), "lr-1")
	if got != nil || err == nil || err.Error() != "lyngbak: API error 422: This log receiver is paused. Turn it on first." {
		t.Errorf("got %+v, err = %v", got, err)
	}
}

func TestLogReceiverErrorsNeverCarryCredentials(t *testing.T) {
	creds := &LogReceiverCredentialsRequest{
		Type:            "basic",
		Username:        "writer-zq1",
		Password:        `pa"ss<&>\zq2`,
		APIKey:          "key-zq3",
		AccessKeyID:     "akid-zq4",
		SecretAccessKey: "key-zq3-longer-zq5",
	}
	all := []string{creds.Username, creds.Password, creds.APIKey, creds.AccessKeyID, creds.SecretAccessKey}
	quoted := func(s string) string {
		b, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	echo := strings.Join(all, " ")
	answers := map[string]string{
		"error":   `{"error":` + quoted("bad "+echo) + `}`,
		"message": `{"message":` + quoted(echo) + `}`,
		"errors":  `{"errors":[` + quoted(echo) + `]}`,
		"single":  `{"errors":` + quoted(echo) + `}`,
		"details": `{"error":"Validation failed","details":{"credentials":[` + quoted(echo) + `]}}`,
		"nested":  `{"cells":[{"given":` + quoted(echo) + `,"error":` + quoted(echo) + `,"n":12345678901234567890}]}`,
		"text":    "<html>" + echo + " " + html.EscapeString(creds.Password) + " " + url.QueryEscape(creds.Password) + "</html>",
		"cut":     strings.Repeat("x", 195) + creds.SecretAccessKey,
	}
	leaks := []string{"zq1", "zq2", "zq3", "zq4", "zq5", "akid-", "key-z", "writer-"}
	for name, answer := range answers {
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnprocessableEntity)
			io.WriteString(w, answer)
		})
		_, createErr := client.LogReceivers.Create(context.Background(), &CreateLogReceiverRequest{Name: "n", Credentials: creds})
		_, updateErr := client.LogReceivers.Update(context.Background(), "lr-1", &UpdateLogReceiverRequest{Credentials: creds})
		for _, err := range []error{createErr, updateErr} {
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != 422 {
				t.Fatalf("%s: err = %v", name, err)
			}
			out := fmt.Sprintf("%v\n%+v\n%s\n%s\n%q\n%q", err, *apiErr, apiErr.Body, apiErr.Message, apiErr.Errors, apiErr.Details) + fmt.Sprintf("%q", apiErr.RefusedCells)
			for _, leak := range leaks {
				if strings.Contains(out, leak) {
					t.Errorf("%s: %q leaks in %s", name, leak, out)
					break
				}
			}
			if name == "nested" && !strings.Contains(string(apiErr.Body), "12345678901234567890") {
				t.Errorf("number changed: %s", apiErr.Body)
			}
			if name != "cut" && !strings.Contains(out, "[redacted]") {
				t.Errorf("%s: nothing marked: %s", name, out)
			}
		}
	}
	if creds.Password != `pa"ss<&>\zq2` {
		t.Errorf("the request was changed: %s", creds.Password)
	}
}

func TestLogReceiverRedactionLeavesOtherTextAlone(t *testing.T) {
	const answer = `{ "error": "Validation failed",  "details": {"target_app_uuid": ["must be an application"], "base": ["Set either a public endpoint or a target."], "credentials": ["need password"]} }`
	for _, creds := range []LogReceiverCredentialsRequest{
		{Type: "basic", Username: "app", Password: " "},
		{Type: "basic", Username: "uuid", Password: "   \t   "},
		{Type: "api_key", APIKey: "lication"},
	} {
		client := newTestClient(t, route(t, http.MethodPost, "/api/v1/log_receivers", 422, answer))
		_, err := client.LogReceivers.Create(context.Background(), &CreateLogReceiverRequest{Name: "n", Credentials: &creds})
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatal(err)
		}
		if creds.APIKey != "" {
			if strings.Contains(err.Error(), "lication") {
				t.Errorf("a long value stayed: %v", err)
			}
			if len(apiErr.Details["target_app_uuid"]) != 1 {
				t.Errorf("a field name changed: %v", apiErr.Details)
			}
			continue
		}
		want := "lyngbak: API error 422: Validation failed (Set either a public endpoint or a target.; credentials need password; target_app_uuid must be an application)"
		if err.Error() != want {
			t.Errorf("error = %q", err.Error())
		}
		if string(apiErr.Body) != answer {
			t.Errorf("body changed: %s", apiErr.Body)
		}
	}
}

func TestLogReceiverRedactionWordBoundary(t *testing.T) {
	for _, tc := range []struct{ secret, message, want string }{
		{"app", "app", "[redacted]"},
		{"app", `user "app", app.`, `user "[redacted]", [redacted].`},
		{"app", "application snapp app1 2app my_app app_id", "application snapp app1 2app my_app app_id"},
		{"app", "żapp appł", "żapp appł"},
		{"abcdefg", "xxabcdefgxx abcdefg", "xxabcdefgxx [redacted]"},
		{"abcdefgh", "xxabcdefghxx", "xx[redacted]xx"},
		{"żółćżół", "xżółćżółx", "xżółćżółx"},
		{"ab cd", "(ab cd) xab cdx", "([redacted]) xab cdx"},
	} {
		client := newTestClient(t, route(t, http.MethodPost, "/api/v1/log_receivers", 422, `{"error":`+asJSON(t, tc.message)+`}`))
		_, err := client.LogReceivers.Create(context.Background(), &CreateLogReceiverRequest{Name: "n", Credentials: &LogReceiverCredentialsRequest{Type: "basic", Password: tc.secret}})
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.Message != tc.want {
			t.Errorf("%q in %q: %v", tc.secret, tc.message, err)
		}
	}
}

func TestLogReceiverRequestsDoNotLogCredentials(t *testing.T) {
	creds := LogReceiverCredentialsRequest{Type: "basic", Username: "s3cret-u", Password: "s3cret-p", APIKey: "s3cret-k", AccessKeyID: "s3cret-a", SecretAccessKey: "s3cret-s"}
	create := CreateLogReceiverRequest{Name: "visible-name", Credentials: &creds}
	update := UpdateLogReceiverRequest{Name: Ptr("visible-name"), Credentials: &creds}
	for _, value := range []any{creds, &creds, create, &create, update, &update} {
		for _, newHandler := range []func(io.Writer) slog.Handler{
			func(w io.Writer) slog.Handler { return slog.NewJSONHandler(w, nil) },
			func(w io.Writer) slog.Handler { return slog.NewTextHandler(w, nil) },
		} {
			var out strings.Builder
			slog.New(newHandler(&out)).Info("sending", "request", value)
			if strings.Contains(out.String(), "s3cret") || !strings.Contains(out.String(), "basic") && !strings.Contains(out.String(), "visible-name") {
				t.Errorf("%T: %s", value, out.String())
			}
		}
	}
	if create.Credentials.Password != "s3cret-p" || update.Credentials.Password != "s3cret-p" {
		t.Errorf("logging changed the request")
	}
	if !strings.Contains(asJSON(t, create), "s3cret-p") || !strings.Contains(asJSON(t, update), "s3cret-p") {
		t.Errorf("the request body lost the credentials")
	}
}
