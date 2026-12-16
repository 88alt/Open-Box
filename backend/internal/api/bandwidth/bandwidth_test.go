package bandwidth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	corebandwidth "github.com/timeflysoon/Open-Box/backend/internal/bandwidth"
)

func TestQueueValidationStatus(t *testing.T) {
	svc := &corebandwidth.Service{
		Nodes: func(context.Context) ([]corebandwidth.NodeRef, error) {
			return []corebandwidth.NodeRef{{Name: "n1", SubscriptionID: "s1"}}, nil
		},
		Subscriptions: func(context.Context) ([]corebandwidth.SubscriptionRef, error) {
			return []corebandwidth.SubscriptionRef{{ID: "s1", Enabled: true}, {ID: "s2", Enabled: false}}, nil
		},
	}
	mux := http.NewServeMux()
	Register(mux, Deps{Service: svc})

	call := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	for _, tc := range []struct {
		name string
		path string
		want int
	}{
		{"unknown subscription", "/api/openbox/bandwidth/subscriptions/missing", http.StatusNotFound},
		{"disabled subscription", "/api/openbox/bandwidth/subscriptions/s2", http.StatusConflict},
		{"unknown node", "/api/openbox/bandwidth/nodes/missing", http.StatusNotFound},
		{"valid node", "/api/openbox/bandwidth/nodes/n1", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if rec := call(tc.path); rec.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}
