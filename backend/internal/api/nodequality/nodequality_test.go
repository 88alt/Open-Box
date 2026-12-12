package nodequality

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	nq "github.com/timeflysoon/Open-Box/backend/internal/nodequality"
)

type fake struct {
	got       nq.Query
	scoresGot int
	histTag   string
	histLimit int
}

func (f *fake) Query(_ context.Context, q nq.Query) (nq.Result, error) {
	f.got = q
	return nq.Result{Subscriptions: []nq.SubscriptionQuality{{ID: "s1", Grade: "pending"}}}, nil
}

func (f *fake) Scores(context.Context) (nq.ScoresResult, error) {
	f.scoresGot++
	return nq.ScoresResult{At: 1, Scores: map[string]nq.NodeScore{"a": {State: "healthy"}}}, nil
}

func (f *fake) ScoreHistory(_ context.Context, tag string, limit int) nq.ScoreHistoryResult {
	f.histTag, f.histLimit = tag, limit
	return nq.ScoreHistoryResult{At: 1, Tag: tag, History: []nq.NodeScorePoint{}}
}

func serve(t *testing.T, f *fake, method, url string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	Register(mux, Deps{Service: f})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(method, url, nil))
	return rec
}

func TestParams(t *testing.T) {
	f := &fake{}
	rec := serve(t, f, http.MethodGet, "/api/openbox/node-quality?allSubscriptions=true&search=hk&details=s1&nodePageSize=10&allNodes=true&node=a%20b&page=2&pageSize=5&nodePage=3")
	if rec.Code != 200 {
		t.Fatalf("code=%d %s", rec.Code, rec.Body)
	}
	want := nq.Query{Page: 2, PageSize: 5, AllSubscriptions: true, Search: "hk", Details: "s1", NodePage: 3, NodePageSize: 10, AllNodes: true, Node: "a b"}
	if f.got != want {
		t.Fatalf("got %+v", f.got)
	}
	var body struct {
		Subscriptions []map[string]any `json:"subscriptions"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body.Subscriptions) != 1 {
		t.Fatalf("%v %s", err, rec.Body)
	}
	if v, ok := body.Subscriptions[0]["score"]; !ok || v != nil {
		t.Fatalf("score 要是 null 而不是缺键:%v %v", v, ok)
	}
}

// 上游对不认得的数字参数不报错,当没传,由服务按默认值和范围夹取。
func TestBadNumbersAreIgnoredAndMethod(t *testing.T) {
	f := &fake{}
	if rec := serve(t, f, http.MethodGet, "/api/openbox/node-quality?nodePageSize=x&pageSize=&page=-3&allNodes=yes"); rec.Code != 200 {
		t.Fatalf("code=%d", rec.Code)
	}
	if want := (nq.Query{Page: -3}); f.got != want {
		t.Fatalf("got %+v", f.got)
	}
	if rec := serve(t, &fake{}, http.MethodPost, "/api/openbox/node-quality"); rec.Code != http.StatusNotFound {
		t.Fatalf("POST → %d", rec.Code)
	}
}

// GET /node-quality/scores:一次给全部节点的分(对齐上游);只认 GET。
func TestScoresEndpoint(t *testing.T) {
	f := &fake{}
	rec := serve(t, f, http.MethodGet, "/api/openbox/node-quality/scores")
	if rec.Code != 200 {
		t.Fatalf("code=%d %s", rec.Code, rec.Body)
	}
	if f.scoresGot != 1 {
		t.Fatalf("Scores 调用次数=%d", f.scoresGot)
	}
	var body struct {
		At     int64                     `json:"at"`
		Scores map[string]map[string]any `json:"scores"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("%v %s", err, rec.Body)
	}
	if body.Scores["a"] == nil {
		t.Fatalf("缺少节点 a:%s", rec.Body)
	}
	if rec := serve(t, &fake{}, http.MethodPost, "/api/openbox/node-quality/scores"); rec.Code != http.StatusNotFound {
		t.Fatalf("POST → %d", rec.Code)
	}
}

// GET /node-quality/scores/history:默认/自定义 limit 都交给服务夹取;未知 tag 也是 200 + 空数组。
func TestScoreHistoryEndpoint(t *testing.T) {
	f := &fake{}
	rec := serve(t, f, http.MethodGet, "/api/openbox/node-quality/scores/history?tag=a&limit=3")
	if rec.Code != 200 {
		t.Fatalf("code=%d %s", rec.Code, rec.Body)
	}
	if f.histTag != "a" || f.histLimit != 3 {
		t.Fatalf("tag=%q limit=%d", f.histTag, f.histLimit)
	}
	var body struct {
		At      int64            `json:"at"`
		History []map[string]any `json:"history"`
		Tag     string           `json:"tag"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Tag != "a" || body.History == nil {
		t.Fatalf("%v %s", err, rec.Body)
	}
	f2 := &fake{}
	if rec := serve(t, f2, http.MethodGet, "/api/openbox/node-quality/scores/history?tag=x&limit=abc"); rec.Code != 200 || f2.histLimit != 0 {
		t.Fatalf("非法 limit 应交给服务按默认值: %d %+v", rec.Code, f2)
	}
	if rec := serve(t, &fake{}, http.MethodPost, "/api/openbox/node-quality/scores/history"); rec.Code != http.StatusNotFound {
		t.Fatalf("POST → %d", rec.Code)
	}
}
