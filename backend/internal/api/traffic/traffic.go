// Package traffic 实现 /api/openbox/traffic/*(每日流量,只读):month、day、drill、usage。
// 数据由 internal/traffic 的采集器记,这里只解析参数、调用、补终端名。
package traffic

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/httpx"
	"github.com/timeflysoon/Open-Box/backend/internal/traffic"
)

// Source 是流量库的读接口(*traffic.Store 实现它)。
type Source interface {
	Month(month string, countDirect bool) (traffic.MonthResult, error)
	DayView(day string, limit int, hour *int, countDirect bool) (traffic.DayResult, error)
	Drill(day string, hour *int, kind, key, by string, limit int, countDirect bool) (traffic.DrillResult, error)
	Usage() traffic.UsageResult
}

// Deps 是接口的依赖。Names 返回「终端 IP → 主机名」(DHCP 租约),为空或没有就不带 name。
type Deps struct {
	Source Source
	Names  func() map[string]string
	// Self 判断来源地址是不是路由器自己的;为空时不做这个判断(不带 self 字段)。
	Self func(addr string) (kind, iface string, ok bool)
}

// Register 挂载 /api/openbox/traffic/*。
func Register(mux *http.ServeMux, d Deps) {
	get := func(h http.HandlerFunc) http.HandlerFunc {
		return httpx.Methods(map[string]http.HandlerFunc{http.MethodGet: func(w http.ResponseWriter, r *http.Request) {
			if d.Source == nil {
				httpx.Error(w, http.StatusServiceUnavailable, "流量统计不可用")
				return
			}
			h(w, r)
		}})
	}
	mux.HandleFunc("/api/openbox/traffic/usage", get(func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSONSorted(w, http.StatusOK, d.Source.Usage())
	}))
	mux.HandleFunc("/api/openbox/traffic/month", get(func(w http.ResponseWriter, r *http.Request) {
		month := r.URL.Query().Get("month")
		if month != "" && !monthRe.MatchString(month) {
			// 与上游 v0.1.509 一致:纯 message 字段、英文文案(462 是 {"error":"month 应为 YYYY-MM"})
			httpx.Message(w, http.StatusBadRequest, "month must be YYYY-MM")
			return
		}
		res, err := d.Source.Month(month, countDirect(r))
		reply(w, res, err)
	}))
	mux.HandleFunc("/api/openbox/traffic/day", get(func(w http.ResponseWriter, r *http.Request) {
		day, limit, ok := dayParams(w, r)
		if !ok {
			return
		}
		hour, ok := hourParam(w, r)
		if !ok {
			return
		}
		res, err := d.Source.DayView(day, limit, hour, countDirect(r))
		if err == nil {
			d.name(res.Clients)
		}
		reply(w, res, err)
	}))
	mux.HandleFunc("/api/openbox/traffic/drill", get(func(w http.ResponseWriter, r *http.Request) {
		day, limit, ok := dayParamsMsg(w, r, "invalid day or key")
		if !ok {
			return
		}
		q := r.URL.Query()
		kind, key, by := q.Get("kind"), q.Get("key"), q.Get("by")
		// 511:kind/by 不合法或相同 -> invalid kind or by; day/key 不合法 -> invalid day or key。
		if key == "" {
			httpx.Message(w, http.StatusBadRequest, "invalid day or key")
			return
		}
		// 511 的校验顺序:day → key → hour → kind/by。
		hour, ok := hourParam(w, r)
		if !ok {
			return
		}
		if !validDim(kind) || !validDim(by) || kind == by {
			httpx.Message(w, http.StatusBadRequest, "invalid kind or by")
			return
		}
		res, err := d.Source.Drill(day, hour, kind, key, by, limit, countDirect(r))
		if err == nil && res.By == "client" {
			d.name(res.Rows)
		}
		reply(w, res, err)
	}))
}

// countDirect:direct=0 表示不统计直连,其余(含不带)都统计。
func countDirect(r *http.Request) bool { return r.URL.Query().Get("direct") != "0" }

// dayParams 解析 day(必填)、limit(缺省交给库用 500)、hour(可选 0 到 23)。
// dayParams 按上游 v0.1.509 的口径解析 day / limit / hour:
//   - day 缺省取今天(462 那版是必填,509 改成缺省今天);
//   - day 格式不对 → 400 {"message":"day must be YYYY-MM-DD"};
//   - limit 夹在 1..2000、缺省 500,非法值直接当缺省(上游 `Number(x)||500` 的语义,不报错);
//   - hour 缺省不筛;给了但不是 0..23 → 400 {"message":"hour must be 0..23"}。
func dayParams(w http.ResponseWriter, r *http.Request) (day string, limit int, ok bool) {
	return dayParamsMsg(w, r, "day must be YYYY-MM-DD")
}

func dayParamsMsg(w http.ResponseWriter, r *http.Request, badDayMsg string) (day string, limit int, ok bool) {
	q := r.URL.Query()
	day = q.Get("day")
	if day == "" {
		day = time.Now().Format(dayLayout)
	}
	if !dayRe.MatchString(day) {
		httpx.Message(w, http.StatusBadRequest, badDayMsg)
		return "", 0, false
	}
	limit = 500
	if s := q.Get("limit"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > 2000 {
		limit = 2000
	}
	return day, limit, true
}

// hourParam 解析可选的 hour(0..23);非法回 400 {"message":"hour must be 0..23"}。
func hourParam(w http.ResponseWriter, r *http.Request) (*int, bool) {
	s := r.URL.Query().Get("hour")
	if s == "" {
		return nil, true
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 || n > 23 {
		httpx.Message(w, http.StatusBadRequest, "hour must be 0..23")
		return nil, false
	}
	return &n, true
}

// validDim 判断 drill 的维度名是否合法(上游只认这三个)。
func validDim(s string) bool { return s == "client" || s == "node" || s == "host" }

var (
	dayLayout = "2006-01-02"
	monthRe   = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)
	dayRe     = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01])$`)
)

// name 给「终端」那一维补两样东西:DHCP 主机名,以及「这个地址是路由器自己的」。
// 两样都缺时原样返回,不往响应里塞空字段。
func (d Deps) name(rows []traffic.Row) {
	if len(rows) == 0 {
		return
	}
	var names map[string]string
	if d.Names != nil {
		names = d.Names()
	}
	for i := range rows {
		if names != nil {
			rows[i].Name = names[rows[i].Key]
		}
		// 本机地址不当终端显示:交给前端标注成「本机 · WAN/LAN 网卡名」
		if d.Self != nil {
			if kind, iface, ok := d.Self(rows[i].Key); ok {
				rows[i].Self = &traffic.SelfRef{Kind: kind, Iface: iface}
			}
		}
	}
}

func reply(w http.ResponseWriter, v any, err error) {
	var ie *traffic.InputError
	switch {
	case errors.As(err, &ie):
		httpx.Error(w, http.StatusBadRequest, ie.Msg)
	case err != nil:
		httpx.Error(w, http.StatusInternalServerError, "读取流量统计失败: "+err.Error())
	default:
		httpx.JSONTopSorted(w, http.StatusOK, v)
	}
}
