package sub

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchStopsAfterThreeRedirects(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, srv.URL+"/next", http.StatusFound)
	}))
	defer srv.Close()
	if _, err := Fetch(context.Background(), srv.Client(), srv.URL, ""); err == nil {
		t.Fatal("超过 3 次跳转必须失败")
	}
}
