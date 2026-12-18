package sub

import (
	"fmt"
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

// ParseChainNode 解析链式代理链接：HTTP(S) 代理与住宅代理纯文本是独立入口，
// 不受订阅分享链接里 http(s) 行 unsupported-type 的 511 规则影响(对应 462 parseChainNode / parseHttpProxyLink)。
func ParseChainNode(raw string) (*Node, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return nil, fmt.Errorf("节点内容不能为空")
	}
	if converted := ResidentialToShareLink(text); converted != "" {
		text = converted
	}
	low := strings.ToLower(text)
	if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") {
		if strings.ContainsAny(text, " \t\r\n") {
			return nil, fmt.Errorf("HTTP 代理链接不能包含空白")
		}
		n, err := parseHTTPProxy(text, strings.HasPrefix(low, "https://"))
		if err != nil || n == nil {
			return nil, fmt.Errorf("HTTP 代理账号格式不对")
		}
		return n, nil
	}
	res, err := Parse([]byte(text))
	if err != nil {
		return nil, err
	}
	if len(res.Nodes) == 0 && len(res.Skipped) > 0 {
		counts := map[string]int{}
		order := []string{}
		for _, sk := range res.Skipped {
			reason := "不支持这种协议"
			switch sk.Reason {
			case ReasonInvalid:
				reason = "链接或字段写法不对"
			case "unsupported-transport":
				reason = strings.ToUpper(strings.TrimPrefix(sk.Detail, "unsupported transport: ")) + " 传输,内核没有这种传输"
			case "unsupported-plugin":
				reason = sk.Detail + " 插件不支持"
			}
			label := sk.Type + "（" + reason + "）"
			if counts[label] == 0 {
				order = append(order, label)
			}
			counts[label]++
		}
		parts := make([]string, 0, len(order))
		for _, label := range order {
			parts = append(parts, fmt.Sprintf("%d 个 %s", counts[label], label))
		}
		format := res.Format
		if format == "" {
			format = "未知"
		}
		return nil, fmt.Errorf("订阅解析成功（%s 格式）,但节点都用不了:%s。", format, strings.Join(parts, "、"))
	}
	if len(res.Nodes) != 1 {
		return nil, fmt.Errorf("一条链式代理只能填一个节点")
	}
	n := res.Nodes[0]
	return &n, nil
}
