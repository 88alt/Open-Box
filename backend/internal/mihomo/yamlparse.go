package mihomo

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// 把已部署的 mihomo.yaml 读回成 map,给路由推算用(规则路由 / 域名穿透)。
//
// 只认两种产出:自研装配用 MarshalYAML 写的缩进式 YAML(见 yaml.go),和上游面板写的单行 JSON。
// 所以这里不是通用 YAML 解析:支持块映射、块列表(含 `- key: value` 起头的映射项)、双引号 / 单引号 / 裸标量、
// `{}` / `[]`、null / 布尔 / 数字、整行与行尾 `#` 注释;锚点、流式集合(非空)、多行字符串、多文档一律报错,
// 宁可读不出来,也不猜。

// ParseYAML 解析 mihomo.yaml。顶层必须是映射。
func ParseYAML(raw []byte) (map[string]any, error) {
	text := strings.TrimPrefix(string(raw), "\ufeff")
	if t := strings.TrimSpace(text); strings.HasPrefix(t, "{") {
		var m map[string]any
		if err := json.Unmarshal([]byte(t), &m); err != nil {
			return nil, errors.New("mihomo 配置不是合法的 JSON / YAML")
		}
		return m, nil
	}
	var lines []yline
	for n, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		l = stripYAMLComment(l)
		if strings.TrimSpace(l) == "" {
			continue
		}
		if strings.Contains(l, "\t") && strings.TrimLeft(l, " ") != strings.TrimLeft(l, " \t") {
			return nil, fmt.Errorf("mihomo 配置第 %d 行用了制表符缩进", n+1)
		}
		if t := strings.TrimSpace(l); t == "---" || t == "..." {
			return nil, errors.New("mihomo 配置含多文档分隔符,不支持")
		}
		trim := strings.TrimLeft(l, " ")
		lines = append(lines, yline{indent: len(l) - len(trim), text: strings.TrimRight(trim, " "), no: n + 1})
	}
	if len(lines) == 0 {
		return nil, errors.New("mihomo 配置是空的")
	}
	p := &yparser{lines: lines}
	v, err := p.block(lines[0].indent)
	if err != nil {
		return nil, err
	}
	if p.i < len(lines) {
		return nil, fmt.Errorf("mihomo 配置第 %d 行缩进不对", lines[p.i].no)
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, errors.New("mihomo 配置顶层不是映射")
	}
	return m, nil
}

type yline struct {
	indent int
	text   string
	no     int
}

type yparser struct {
	lines []yline
	i     int
}

func (p *yparser) block(indent int) (any, error) {
	if p.i >= len(p.lines) {
		return nil, errors.New("mihomo 配置意外结束")
	}
	l := p.lines[p.i]
	if l.text == "-" || strings.HasPrefix(l.text, "- ") {
		return p.list(indent)
	}
	return p.mapping(indent)
}

func (p *yparser) mapping(indent int) (any, error) {
	out := map[string]any{}
	for p.i < len(p.lines) {
		l := p.lines[p.i]
		if l.indent < indent {
			break
		}
		if l.indent > indent {
			return nil, fmt.Errorf("mihomo 配置第 %d 行缩进不对", l.no)
		}
		if l.text == "-" || strings.HasPrefix(l.text, "- ") {
			break // 与键同缩进的列表由上一个键处理
		}
		key, rest, err := splitKey(l.text)
		if err != nil {
			return nil, fmt.Errorf("mihomo 配置第 %d 行: %w", l.no, err)
		}
		p.i++
		if rest != "" {
			v, err := scalarOrEmpty(rest)
			if err != nil {
				return nil, fmt.Errorf("mihomo 配置第 %d 行: %w", l.no, err)
			}
			out[key] = v
			continue
		}
		// 值在下面:更深缩进的块,或与键同缩进的列表(上游写法);都没有就是 null
		if p.i < len(p.lines) {
			n := p.lines[p.i]
			switch {
			case n.indent > indent:
				v, err := p.block(n.indent)
				if err != nil {
					return nil, err
				}
				out[key] = v
				continue
			case n.indent == indent && (n.text == "-" || strings.HasPrefix(n.text, "- ")):
				v, err := p.list(indent)
				if err != nil {
					return nil, err
				}
				out[key] = v
				continue
			}
		}
		out[key] = nil
	}
	return out, nil
}

func (p *yparser) list(indent int) (any, error) {
	out := []any{}
	for p.i < len(p.lines) {
		l := p.lines[p.i]
		if l.indent != indent || !(l.text == "-" || strings.HasPrefix(l.text, "- ")) {
			break
		}
		body := strings.TrimLeft(strings.TrimPrefix(l.text, "-"), " ")
		if body == "" { // 单独一行 `-`:子块在更深缩进
			p.i++
			if p.i < len(p.lines) && p.lines[p.i].indent > indent {
				v, err := p.block(p.lines[p.i].indent)
				if err != nil {
					return nil, err
				}
				out = append(out, v)
			} else {
				out = append(out, nil)
			}
			continue
		}
		if _, _, err := splitKey(body); err == nil && !isQuotedWhole(body) && !strings.HasPrefix(body, "{") && !strings.HasPrefix(body, "[") {
			// `- key: value`:把它当成缩进 +2 的映射第一行
			off := len(l.text) - len(body)
			p.lines[p.i] = yline{indent: indent + off, text: body, no: l.no}
			v, err := p.mapping(indent + off)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
			continue
		}
		v, err := scalarOrEmpty(body)
		if err != nil {
			return nil, fmt.Errorf("mihomo 配置第 %d 行: %w", l.no, err)
		}
		out = append(out, v)
		p.i++
	}
	return out, nil
}

func isQuotedWhole(s string) bool {
	if len(s) < 2 {
		return false
	}
	q := s[0]
	if q != '"' && q != '\'' {
		return false
	}
	end := closingQuote(s)
	return end == len(s)-1
}

// closingQuote 返回 s 开头那个引号串的结束下标;没闭合返回 -1。
func closingQuote(s string) int {
	q := s[0]
	for i := 1; i < len(s); i++ {
		switch {
		case q == '"' && s[i] == '\\':
			i++
		case s[i] == q:
			if q == '\'' && i+1 < len(s) && s[i+1] == '\'' {
				i++
				continue
			}
			return i
		}
	}
	return -1
}

// splitKey 把 `key: value` / `key:` 拆开;key 可以带引号。找不到键值分隔就返回 error。
func splitKey(s string) (key, rest string, err error) {
	if s == "" {
		return "", "", errors.New("空行")
	}
	if s[0] == '"' || s[0] == '\'' {
		end := closingQuote(s)
		if end < 0 {
			return "", "", errors.New("引号没闭合")
		}
		k, err := unquoteScalar(s[:end+1])
		if err != nil {
			return "", "", err
		}
		after := strings.TrimLeft(s[end+1:], " ")
		if !strings.HasPrefix(after, ":") {
			return "", "", errors.New("缺少冒号")
		}
		return k.(string), strings.TrimSpace(after[1:]), nil
	}
	if strings.HasPrefix(s, "&") || strings.HasPrefix(s, "*") || strings.HasPrefix(s, "|") || strings.HasPrefix(s, ">") {
		return "", "", errors.New("不支持锚点 / 多行字符串")
	}
	if strings.HasSuffix(s, ":") {
		return strings.TrimSpace(s[:len(s)-1]), "", nil
	}
	i := strings.Index(s, ": ")
	if i < 0 {
		return "", "", errors.New("缺少冒号")
	}
	return strings.TrimSpace(s[:i]), strings.TrimSpace(s[i+2:]), nil
}

func scalarOrEmpty(s string) (any, error) {
	switch s {
	case "{}":
		return map[string]any{}, nil
	case "[]":
		return []any{}, nil
	}
	if strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[") {
		var v any
		if err := json.Unmarshal([]byte(s), &v); err != nil {
			return nil, errors.New("不支持这种流式集合写法")
		}
		return v, nil
	}
	if strings.HasPrefix(s, "&") || strings.HasPrefix(s, "*") || strings.HasPrefix(s, "|") || strings.HasPrefix(s, ">") {
		return nil, errors.New("不支持锚点 / 多行字符串")
	}
	return unquoteScalar(s)
}

func unquoteScalar(s string) (any, error) {
	if s == "" {
		return "", nil
	}
	switch s[0] {
	case '"':
		end := closingQuote(s)
		if end != len(s)-1 {
			return nil, errors.New("引号没闭合")
		}
		var v string
		if err := json.Unmarshal([]byte(s), &v); err != nil {
			return nil, errors.New("双引号字符串里有不认识的转义")
		}
		return v, nil
	case '\'':
		end := closingQuote(s)
		if end != len(s)-1 {
			return nil, errors.New("引号没闭合")
		}
		return strings.ReplaceAll(s[1:end], "''", "'"), nil
	}
	switch s {
	case "null", "~", "Null", "NULL":
		return nil, nil
	case "true", "True", "TRUE":
		return true, nil
	case "false", "False", "FALSE":
		return false, nil
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return float64(n), nil
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil && !strings.ContainsAny(s, "xXnNiI_") {
		return f, nil
	}
	return s, nil
}

// stripYAMLComment 去掉行尾注释:`#` 在引号外、且在行首或前面是空白。
func stripYAMLComment(l string) string {
	var q byte
	for i := 0; i < len(l); i++ {
		c := l[i]
		switch {
		case q != 0:
			if q == '"' && c == '\\' {
				i++
			} else if c == q {
				q = 0
			}
		case c == '"' || c == '\'':
			// 只有值开头的引号才算引号串(避免 don't 之类的裸标量里的撇号)
			if i == 0 || l[i-1] == ' ' || l[i-1] == '[' || l[i-1] == '{' || l[i-1] == ',' {
				q = c
			}
		case c == '#' && (i == 0 || l[i-1] == ' ' || l[i-1] == '\t'):
			return l[:i]
		}
	}
	return l
}
