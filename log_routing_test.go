package lyngbak

import (
	"context"
	"net/http"
	"testing"
)

const logRoutingAnswer = `{"receivers":[{"uuid":"lr-1","name":"search","enabled":false},{"uuid":"lr-2","name":"names only"}],
"rows":[{"level":"app","uuid":"a-1","name":"api","project_uuid":"p-1","parent_uuid":null,"free":false,"cells":{
"log_storage":{"set":"inherit","result":"off","from":{"level":"workspace","uuid":"ws-1","name":"Acme"},"automatic":false,"reason":null},
"lr-1":{"set":"off","result":"off","from":null,"automatic":true,"reason":"free"}}},
{"level":"addon","uuid":"d-1","name":"db","project_uuid":"p-1","parent_uuid":"a-1","free":true,"cells":{"log_storage":{"set":null,"result":"on","from":null,"automatic":false,"reason":"free"}}}],
"pagination":{"page":2,"limit":2,"total":5}}`

func TestLogRoutingGet(t *testing.T) {
	var query string
	next := route(t, http.MethodGet, "/api/v1/log_routing", 200, logRoutingAnswer)
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		next(w, r)
	})
	got, err := client.LogRouting.Get(context.Background(), &LogRoutingOptions{ProjectUUID: "p-1", ReceiverUUID: "lr-1", Page: 2, Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if query != "limit=2&page=2&project_uuid=p-1&receiver_uuid=lr-1" {
		t.Errorf("query = %s", query)
	}
	if len(got.Receivers) != 2 || got.Receivers[0].Enabled == nil || *got.Receivers[0].Enabled || got.Receivers[1].Enabled != nil {
		t.Errorf("unexpected receivers: %+v", got.Receivers)
	}
	if got.Pagination != (LogRoutingPagination{Page: 2, Limit: 2, Total: 5}) {
		t.Errorf("unexpected pagination: %+v", got.Pagination)
	}
	app, db := got.Rows[0], got.Rows[1]
	if app.Level != "app" || app.UUID != "a-1" || app.Name != "api" || app.ProjectUUID == nil || *app.ProjectUUID != "p-1" || app.ParentUUID != nil || app.Free {
		t.Errorf("unexpected row: %+v", app)
	}
	storage := app.Cells[LogStorageColumn]
	if storage.Set == nil || *storage.Set != "inherit" || storage.Result != "off" || storage.Automatic || storage.Reason != nil {
		t.Errorf("unexpected storage cell: %+v", storage)
	}
	if storage.From == nil || *storage.From != (LogRoutingSource{Level: "workspace", UUID: "ws-1", Name: "Acme"}) {
		t.Errorf("unexpected source: %+v", storage.From)
	}
	free := app.Cells["lr-1"]
	if !free.Automatic || free.From != nil || free.Reason == nil || *free.Reason != "free" {
		t.Errorf("unexpected receiver cell: %+v", free)
	}
	if db.ParentUUID == nil || *db.ParentUUID != "a-1" || !db.Free || db.Cells[LogStorageColumn].Set != nil {
		t.Errorf("unexpected database row: %+v", db)
	}
}

func TestLogRoutingGetWithoutOptions(t *testing.T) {
	next := route(t, http.MethodGet, "/api/v1/log_routing", 200, `{"receivers":[],"rows":[],"pagination":{}}`)
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		next(w, r)
	})
	for _, opts := range []*LogRoutingOptions{nil, {}} {
		if _, err := client.LogRouting.Get(context.Background(), opts); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLogRoutingUpdate(t *testing.T) {
	var body string
	client := newTestClient(t, capture(t, http.MethodPut, "/api/v1/log_routing", 200,
		`{"cells":[{"level":"app","uuid":"a-1","column":"log_storage","value":"off"}]}`, &body))
	change, err := client.LogRouting.Update(context.Background(), &UpdateLogRoutingRequest{Cells: []LogRoutingSetting{
		{Level: "app", UUID: "a-1", Column: LogStorageColumn, Value: "off"},
		{Level: "project", UUID: "p-1", Column: "lr-1", Value: "inherit"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"cells":[{"level":"app","uuid":"a-1","column":"log_storage","value":"off"},{"level":"project","uuid":"p-1","column":"lr-1","value":"inherit"}]}`
	if body != want {
		t.Errorf("body = %s", body)
	}
	if len(change.Cells) != 1 || change.Cells[0] != (LogRoutingSetting{Level: "app", UUID: "a-1", Column: "log_storage", Value: "off"}) {
		t.Errorf("unexpected change: %+v", change)
	}
}

func TestLogRoutingErrors(t *testing.T) {
	for status, answer := range map[int]string{
		400: `{"error":"cells is missing"}`,
		401: `{"error":"Unauthorized"}`,
		403: `{"error":"Forbidden","cells":[]}`,
		404: `{"error":"Project not found"}`,
		422: `{"error":"This workspace has no such log receiver.","cells":[{"level":"app","uuid":"a-1","column":"x","value":"on","error":"This workspace has no such log receiver."}]}`,
	} {
		client := newTestClient(t, route(t, http.MethodPut, "/api/v1/log_routing", status, answer))
		_, err := client.LogRouting.Update(context.Background(), &UpdateLogRoutingRequest{})
		apiErr, ok := err.(*APIError)
		if !ok || apiErr.StatusCode != status || apiErr.Message == "" || string(apiErr.Body) != answer {
			t.Errorf("status %d: err = %#v", status, err)
		}
	}
}
