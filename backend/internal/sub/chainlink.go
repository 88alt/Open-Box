package sub

import (
	"net"
	"net/url"
	"strconv"
	"strings"
)

// ResidentialToShareLink 把住宅代理常见的纯文本账号写法转成 http:// 链接:
//
//	host:port
//	host:port:user:pass
//	user:pass@host:port
//
// 已经是 x:// 形式、含空白或字段不合法时返回空串。对应旧 Node
// engine/chain-proxy.mjs 的 residentialToShareLink。
func ResidentialToShareLink(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || strings.ContainsAny(s, " \t\r\n") || strings.Contains(s, "://") {
		return ""
	}
	if at := strings.LastIndex(s, "@"); at > 0 {
		cred, hostport := s[:at], s[at+1:]
		host, port, ok := splitHostPort(hostport)
		if !ok {
			return ""
		}
		user, pass, has := strings.Cut(cred, ":")
		if !has || user == "" {
			return ""
		}
		u := &url.URL{Scheme: "http", Host: net.JoinHostPort(host, strconv.Itoa(port)), User: url.UserPassword(user, pass)}
		return u.String()
	}
	parts := strings.Split(s, ":")
	if len(parts) != 2 && len(parts) < 4 {
		return ""
	}
	host, port, ok := splitHostPort(parts[0] + ":" + parts[1])
	if !ok {
		return ""
	}
	u := &url.URL{Scheme: "http", Host: net.JoinHostPort(host, strconv.Itoa(port))}
	if len(parts) >= 4 {
		user, pass := parts[2], strings.Join(parts[3:], ":")
		if user == "" {
			return ""
		}
		u.User = url.UserPassword(user, pass)
	}
	return u.String()
}

func splitHostPort(s string) (string, int, bool) {
	h, p, err := net.SplitHostPort(s)
	if err != nil || strings.TrimSpace(h) == "" {
		return "", 0, false
	}
	n, err := strconv.Atoi(p)
	if err != nil || n < 1 || n > 65535 {
		return "", 0, false
	}
	return h, n, true
}
