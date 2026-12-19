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
		if strings.ContainsAny(text, "\t\r\n") {
			return nil, fmt.Errorf("节点内容解析失败:HTTP 代理链接不能包含空白")
		}
		u, uerr := url.Parse(text)
		if uerr != nil || u.Hostname() == "" || u.Port() == "" {
			return nil, fmt.Errorf("节点内容解析失败:invalid server or port")
		}
		n, err := parseHTTPProxy(text, strings.HasPrefix(low, "https://"))
		if err != nil || n == nil {
			msg := "invalid server or port"
			if err != nil {
				msg = err.Error()
			}
			return nil, fmt.Errorf("节点内容解析失败:%s", msg)
		}
		return n, nil
	}
	res, err := Parse([]byte(text))
	if err != nil {
		if strings.Contains(err.Error(), "无法识别订阅内容") || strings.Contains(err.Error(), "订阅里没有可用的节点") {
			return nil, chainNoNodesError("")
		}
		return nil, fmt.Errorf("节点内容解析失败:%s", err.Error())
	}
	nodes := make([]Node, 0, len(res.Nodes))
	for _, n := range res.Nodes {
		if n.Type != "wireguard" {
			nodes = append(nodes, n)
		}
	}
	if len(nodes) == 0 {
		reason := ""
		if len(res.Skipped) > 0 {
			reason = res.Skipped[0].Reason
		}
		return nil, chainNoNodesError(reason)
	}
	if len(nodes) > 1 {
		return nil, fmt.Errorf("一条链式代理只能填一个节点,这里解析出了 %d 个", len(nodes))
	}
	n := nodes[0]
	return &n, nil
}

func chainNoNodesError(reason string) error {
	suffix := ""
	if reason != "" {
		suffix = "(" + reason + ")"
	}
	return fmt.Errorf("没有解析出可用的节点%s;支持分享链接(ss / vmess / vless / trojan / hysteria2 / tuic / anytls / mierus / socks5)、HTTP 代理(http:// https:// 或住宅代理的 主机:端口:用户名:密码),或一段 Clash / sing-box 节点配置", suffix)
}
