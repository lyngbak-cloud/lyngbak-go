package lyngbak

import (
	"context"
	"net/http"
	"testing"
)

func TestLogStorageOnAppsAndServices(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		answer string
		want   string
	}{
		{`{"uuid":"x","log_storage":"off"}`, "off"},
		{`{"uuid":"x","log_storage":"on"}`, "on"},
		{`{"uuid":"x","log_storage":null}`, ""},
		{`{"uuid":"x"}`, ""},
	} {
		app, err := newTestClient(t, route(t, http.MethodGet, "/api/v1/apps/x", 200, tc.answer)).Apps.Get(ctx, "x")
		if err != nil {
			t.Fatal(err)
		}
		service, err := newTestClient(t, route(t, http.MethodGet, "/api/v1/services/x", 200, tc.answer)).Services.Get(ctx, "x")
		if err != nil {
			t.Fatal(err)
		}
		for _, got := range []*string{app.LogStorage, service.LogStorage} {
			if (got == nil) != (tc.want == "") || got != nil && *got != tc.want {
				t.Errorf("%s: log storage = %v", tc.answer, got)
			}
		}
	}
}
