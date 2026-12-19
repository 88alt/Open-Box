// Package httpx 放各接口分组共用的 HTTP 小工具:JSON 响应、统一错误格式、请求体读取。
//
// 错误格式以前端 requestJson / extractErrorMessage 为准:失败返回非 2xx,
// 响应体里 `error`(优先)或 `message` 是给人看的中文信息。
// 鉴权相关接口另有约定(见 CodeError / ErrorCode)。
package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
)

// JSON 写出 JSON 响应。
func JSON(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		status, body = http.StatusInternalServerError, []byte(`{"error":"响应编码失败"}`)
	}
	writeJSON(w, status, body)
}

// JSONSorted 与 JSON 相同，但先把任意值转成通用 JSON 值再编码，让顶层与嵌套对象按键名字典序输出。
func JSONSorted(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		JSON(w, http.StatusInternalServerError, map[string]string{"error": "响应编码失败"})
		return
	}
	var generic any
	if err := json.Unmarshal(body, &generic); err != nil {
		JSON(w, http.StatusInternalServerError, map[string]string{"error": "响应编码失败"})
		return
	}
	out, err := json.Marshal(generic)
	if err != nil {
		JSON(w, http.StatusInternalServerError, map[string]string{"error": "响应编码失败"})
		return
	}
	writeJSON(w, status, out)
}

// JSONTopSorted 与 JSON 相同，但只让顶层对象的键按键名字典序输出，嵌套对象保持原有字段顺序。
// 用于 511 顶层是 map、嵌套是结构体（字段顺序固定）的响应，例如 traffic/month|day|drill。
func JSONTopSorted(w http.ResponseWriter, status int, v any) {
	body, err := json.Marshal(v)
	if err != nil {
		JSON(w, http.StatusInternalServerError, map[string]string{"error": "响应编码失败"})
		return
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(body, &obj); err != nil {
		JSON(w, http.StatusInternalServerError, map[string]string{"error": "响应编码失败"})
		return
	}
	out, err := json.Marshal(obj)
	if err != nil {
		JSON(w, http.StatusInternalServerError, map[string]string{"error": "响应编码失败"})
		return
	}
	writeJSON(w, status, out)
}

func writeJSON(w http.ResponseWriter, status int, body []byte) {
	body = append(body, '\n')
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// Error 写出统一错误响应 {"error":"..."}。
func Error(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, map[string]string{"error": msg})
}

// Message 写出 {"message":"..."}:上游 v0.1.509 的 /api/openbox/traffic/* 用这个形状
// (实测 day/hour/month/drill 的参数错误都是纯 {"message":"英文"} 的 400)。
func Message(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, map[string]string{"message": msg})
}

// MessageNoEscape 写出不转义 HTML 字符的 {"message":"..."}（511 的 samples 校验文案含 >=）。
func MessageNoEscape(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(map[string]string{"message": msg})
}

// CodeError 写出带机器码的错误:{"code":"X","error":"信息","message":"信息"}。
// 前端据 code 判断(例如 401 + ACCESS_PASSWORD_REQUIRED),据 error / message 展示。
func CodeError(w http.ResponseWriter, status int, code, msg string) {
	JSON(w, status, map[string]string{"code": code, "error": msg, "message": msg})
}

// ErrorCode 写出把机器码放在 error 字段的错误:{"error":"X","message":"信息"}。
// 前端的密码设置流程(PASSWORD_ALREADY_SET、PASSWORD_TOO_SHORT、PASSWORD_SETUP_REQUIRED)用这种格式。
func ErrorCode(w http.ResponseWriter, status int, code, msg string) {
	JSON(w, status, map[string]string{"error": code, "message": msg})
}

// NotFound 是路由层没有匹配时的 404:与上游 v0.1.509 一致,纯文本 "404 page not found\n"。
//
// 实测(.5 = v0.1.509,.7 = v0.1.462):未知路径、方法不匹配都是 http.NotFound 的那一份响应
// (Content-Type: text/plain; charset=utf-8,Content-Length: 19,没有 Allow 头)。业务层的
// 「这个对象不存在」不要用这个函数,用 Error(w, 404, ...) 保持 JSON 错误体。
func NotFound(w http.ResponseWriter, r *http.Request) {
	http.NotFound(w, r)
}

// Methods 按 HTTP 方法分发;方法不匹配时与上游一致返回 404(不是 405,也没有 Allow 头)。
// 注册 HEAD 以外的方法时,GET 会自动兼容 HEAD。
func Methods(m map[string]http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		method := r.Method
		h, ok := m[method]
		if !ok && method == http.MethodHead {
			h, ok = m[http.MethodGet]
		}
		if !ok {
			NotFound(w, r)
			return
		}
		h(w, r)
	}
}

// DecodeJSON 读取并解析 JSON 请求体。失败时已经写好响应,返回 false。
// maxBytes 是请求体上限(所有外部输入都要设上限)。
func DecodeJSON(w http.ResponseWriter, r *http.Request, v any, maxBytes int64) bool {
	return decodeJSON(w, r, v, maxBytes, Error)
}

// DecodeJSONMessage 与 DecodeJSON 相同,只是解析失败时写 {"message":"..."}(上游 511 的规则集接口)。
func DecodeJSONMessage(w http.ResponseWriter, r *http.Request, v any, maxBytes int64) bool {
	return decodeJSON(w, r, v, maxBytes, Message)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any, maxBytes int64, writeErr func(http.ResponseWriter, int, string)) bool {
	return decodeJSONMsg(w, r, v, maxBytes, writeErr, "body must be a JSON object")
}

// DecodeJSONObject 同 DecodeJSON,顶层不是对象时用调用方给的文案(上游各接口口径不完全一致)。
func DecodeJSONObject(w http.ResponseWriter, r *http.Request, v any, maxBytes int64, objMsg string) bool {
	return decodeJSONMsg(w, r, v, maxBytes, Error, objMsg)
}

func decodeJSONMsg(w http.ResponseWriter, r *http.Request, v any, maxBytes int64, writeErr func(http.ResponseWriter, int, string), objMsg string) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeErr(w, http.StatusRequestEntityTooLarge, "请求体过大")
			return false
		}
		writeErr(w, http.StatusBadRequest, err.Error())
		return false
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		// 511:空请求体当空对象/零值,由后续必填项校验给文案。
		return true
	}
	// 511 用 json.Unmarshal:语法错误原样返回 Go 的文案;顶层不是对象时统一报这个。
	if err := json.Unmarshal(trimmed, new(json.RawMessage)); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return false
	}
	if trimmed[0] != '{' {
		writeErr(w, http.StatusBadRequest, objMsg)
		return false
	}
	if err := json.Unmarshal(trimmed, v); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return false
	}
	return true
}

// DecodeJSONTolerant 与 DecodeJSON 一样读请求体,但解析失败时不写响应、直接返回 false,
// 由调用方决定「解析不出来」怎么处理。
//
// 用在两处上游语义是「坏请求体等于空参数」的接口(实测 v0.1.509):
//   - POST /api/auth/login 空体 / 坏 JSON → 401 ACCESS_PASSWORD_INVALID(当空密码试一次);
//   - POST /client/v1/{routerId}/pair 空体 → 404 {"error":"unpaired"}(先认路由器,再管请求体)。
func DecodeJSONTolerant(w http.ResponseWriter, r *http.Request, v any, maxBytes int64) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	return json.NewDecoder(r.Body).Decode(v) == nil
}

// NoStore 禁止缓存响应(鉴权、配置类接口用)。
func NoStore(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
}
