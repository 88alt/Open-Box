package dnsplan

import (
	"strings"

	"github.com/timeflysoon/Open-Box/backend/internal/system"
)

// 正则 → dnsmasq 能写的转发后缀(上游 system/dns-forward.mjs 第四轮 T1)。
// 只接受能证明「原正则的匹配集合 ⊆ 转发覆盖范围」的转换:
//   · 顶层按 `|` 拆成各分支,每一分支都必须转换成功,否则整条不支持;
//   · 每一分支必须以 `$` 锚定结尾(不锚定的话 `^ads?\.x\.com` 也匹配 ads.x.com.evil,抠不出后缀);
//   · 从 `$` 往前收字面尾巴:字面字符、`\.` `\-` 这类转义字面、以及「纯字面的分组」((com|net)、(?:www\.)? ——
//     分组按每个选项分叉成多条尾巴);碰到 `.` `\d` `[...]` `*` `+` `{}` 等能匹配任意内容的东西就停;
//   · 停下来的位置必须是标签边界:要么尾巴自己以 `\.` 开头(任何匹配都以 ".x" 结尾 → 转 x),要么尾巴前面
//     就是 `^`(匹配就是这串字面本身 → 转它自己)。`^.*example\.com$` 这种停在 `.*` 后面、尾巴又不带点的,
//     notexample.com 也能匹配,dnsmasq 按标签匹配盖不住 → 不支持;
//   · 转出来的后缀至少两段标签(只剩 TLD 等于半个 all,按不支持处理)。
// dnsmasq 的 /x/ 同时盖住 x 和 *.x,所以转换结果永远是超集(可能多转发,写进 superset 供元数据标明),
// 不可能少转发。任何解析不了的正则(嵌套分组带量词、反向引用、类 …)一律不支持,由调用方降成 all。

// 展开预算(上游第四轮 U1):一条正则最多分叉出这么多条尾巴 / 这么多字节,超了就当「证明不了」(降 all),不能
// 生成完再截断——`^(a|b){22}\.example\.com$` 这种 126 字符的合法正则理论上 2^22 条尾巴。
const (
	RegexTailBudgetTails = 64
	RegexTailBudgetBytes = 8192
	// RulesetRegexEntryBudget:一份规则集里所有正则加起来的条目上限,超了整份不支持。
	RulesetRegexEntryBudget = 2048
)

// 节点种类:只识别转换需要的结构——顶层分支、锚点、字面、转义、分组(可带 ?)、以及「任意内容」占位(其它一切)。
const (
	nodeLit   = "lit"
	nodeAny   = "any"
	nodeBOL   = "bol"
	nodeEOL   = "eol"
	nodeGroup = "group"
)

type reNode struct {
	kind     string
	lit      string
	alts     [][]reNode // group:各选项
	optional bool       // group:带 `?`
}

// tailBudget 是 literalTailsOf 的哨兵返回值:超过预算(上游用 Symbol('budget'))。
type tailBudget struct{}

func (tailBudget) isTailResult() {}

// tailResult 是 literalTailsOf 的返回:[]string(成功) / nil(证明不了) / tailBudget(超预算)。
type tailResult interface{ isTailResult() }

type tailList []string

func (tailList) isTailResult() {}

// parseRegexAlternatives 只识别转换需要的结构;解析不了(嵌套分组、命名组 / 标志、未闭合)返回 nil。
func parseRegexAlternatives(src string) [][]reNode {
	var nodes []reNode          // 当前分支的节点表
	var alternatives [][]reNode // 已完成的分支
	var groupAlts [][]reNode    // 正在读的分组:已完成的选项
	var groupCur []reNode       // 正在读的分组:当前选项
	inGroup := false
	push := func(n reNode) {
		if inGroup {
			groupCur = append(groupCur, n)
			return
		}
		nodes = append(nodes, n)
	}
	s := src
	i := 0
	for i < len(s) {
		ch := s[i]
		switch {
		case ch == '\\':
			if i+1 >= len(s) {
				return nil
			}
			nx := s[i+1]
			switch {
			case strings.IndexByte(".-_~:/@", nx) >= 0: // 字面转义
				push(reNode{kind: nodeLit, lit: string(nx)})
			case isASCIIAlnum(nx): // \d \w \S \b … 元字符类,范围说不清
				push(reNode{kind: nodeAny})
			default: // \\ \$ \| 之类的字面
				push(reNode{kind: nodeLit, lit: string(nx)})
			}
			i += 2
		case ch == '(':
			if inGroup {
				return nil // 嵌套分组不处理
			}
			inGroup = true
			groupAlts = nil
			groupCur = nil
			i++
			if strings.HasPrefix(s[i:], "?:") {
				i += 2
			} else if i < len(s) && s[i] == '?' {
				return nil // 其它 (? 语法(命名组 / 标志)不处理
			}
		case ch == ')':
			if !inGroup {
				return nil
			}
			groupAlts = append(groupAlts, groupCur)
			g := reNode{kind: nodeGroup, alts: groupAlts}
			inGroup = false
			groupAlts = nil
			groupCur = nil
			i++
			quant := ""
			if i < len(s) && s[i] == '?' {
				quant = "?"
				i++
			} else if i < len(s) && (s[i] == '*' || s[i] == '+' || s[i] == '{') {
				quant = "many"
			}
			if quant == "many" {
				nodes = append(nodes, reNode{kind: nodeAny})
				i++
				continue
			}
			// 分组里每个选项都得是纯字面(含 ^ 也算,给 (^|\.) 这种写法)
			if !allLiteralOptions(g.alts) {
				nodes = append(nodes, reNode{kind: nodeAny})
				continue
			}
			g.optional = quant == "?"
			nodes = append(nodes, g)
		case ch == '|':
			if inGroup {
				groupAlts = append(groupAlts, groupCur)
				groupCur = nil
				i++
				continue
			}
			alternatives = append(alternatives, nodes)
			nodes = nil
			i++
		case ch == '^':
			push(reNode{kind: nodeBOL})
			i++
		case ch == '$':
			push(reNode{kind: nodeEOL})
			i++
		case ch == '[': // 字符类:内容说不清,整段当任意
			if i+2 > len(s) {
				return nil
			}
			rel := strings.IndexByte(s[i+2:], ']')
			if rel < 0 {
				return nil
			}
			i = i + 2 + rel + 1
			push(reNode{kind: nodeAny})
		case ch == '.':
			push(reNode{kind: nodeAny})
			i++
		case ch == '*' || ch == '+' || ch == '?' || ch == '{':
			// 量词作用在前一个节点上:前一个节点不再是确定的字面
			var target []reNode
			if inGroup {
				target = groupCur
			} else {
				target = nodes
			}
			if len(target) == 0 {
				return nil
			}
			target[len(target)-1] = reNode{kind: nodeAny}
			if ch == '{' {
				rel := strings.IndexByte(s[i:], '}')
				if rel < 0 {
					return nil
				}
				i = i + rel + 1
			} else {
				i++
			}
		default:
			push(reNode{kind: nodeLit, lit: string(ch)})
			i++
		}
	}
	if inGroup {
		return nil
	}
	alternatives = append(alternatives, nodes)
	return alternatives
}

func isASCIIAlnum(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// allLiteralOptions:每个选项的每个节点都是字面(bol 也算,给 (^|\.) 这种写法)。
func allLiteralOptions(alts [][]reNode) bool {
	for _, alt := range alts {
		for _, n := range alt {
			if n.kind != nodeLit && n.kind != nodeBOL {
				return false
			}
		}
	}
	return true
}

// literalTailsOf 一个分支的所有可能「字面尾巴」(带边界证明)。
// 返回 nil 表示证明不了,tailBudget{} 表示超过预算。
func literalTailsOf(alt []reNode) tailResult {
	if len(alt) == 0 || alt[len(alt)-1].kind != nodeEOL {
		return nil
	}
	// 从尾巴往前:tails 是若干条「已经收下来的尾巴字符串」(分组分叉)
	tails := []string{""}
	k := len(alt) - 2
	for ; k >= 0; k-- {
		n := alt[k]
		if n.kind == nodeLit {
			for i, t := range tails {
				tails[i] = n.lit + t
			}
			continue
		}
		if n.kind == nodeGroup {
			// 已经收到的尾巴都以 "." 开头 = 已经到了标签边界,这些尾巴本身就是可证明的超集(任何匹配都以
			// ".x" 结尾),不必再把前面的分组枚举进去——`(a|b)(a|b)…\.example\.com$` 直接得 example.com
			if len(tails) > 0 && allStartWithDot(tails) {
				break
			}
			options := make([]string, 0, len(n.alts))
			hasNull := false
			for _, o := range n.alts {
				if !allLitNodes(o) {
					hasNull = true
					break
				}
				var b strings.Builder
				for _, x := range o {
					b.WriteString(x.lit)
				}
				options = append(options, b.String())
			}
			if hasNull {
				break // 含 ^ 的分组:当边界处理
			}
			// 先算这一组会分叉成多少条,超预算立即终止,不生成
			count := len(tails) * len(options)
			if n.optional {
				count += len(tails)
			}
			if count > RegexTailBudgetTails {
				return tailBudget{}
			}
			next := make([]string, 0, count)
			bytes := 0
			for _, t := range tails {
				for _, o := range options {
					v := o + t
					bytes += len(v)
					next = append(next, v)
				}
			}
			if n.optional {
				for _, t := range tails {
					bytes += len(t)
					next = append(next, t)
				}
			}
			if bytes > RegexTailBudgetBytes {
				return tailBudget{}
			}
			tails = next
			continue
		}
		break
	}
	// 边界:停在开头且开头是 ^(整串就是字面)→ 尾巴按原样;否则尾巴必须以 "." 开头
	anchoredStart := k == 0 && alt[k].kind == nodeBOL
	out := make([]string, 0, len(tails))
	for _, t := range tails {
		if anchoredStart && !strings.HasPrefix(t, ".") {
			out = append(out, t)
			continue
		}
		if !strings.HasPrefix(t, ".") {
			return nil
		}
		out = append(out, t[1:])
	}
	return tailList(out)
}

func allStartWithDot(tails []string) bool {
	for _, t := range tails {
		if !strings.HasPrefix(t, ".") {
			return false
		}
	}
	return true
}

func allLitNodes(nodes []reNode) bool {
	for _, n := range nodes {
		if n.kind != nodeLit {
			return false
		}
	}
	return true
}

// RegexDetail 是 regexForwardSuffixesDetail 的返回:Suffixes 为 nil 表示转不了,Reason 说明为什么
// ("unsupported" 证明不了 / "budget" 超过预算)。
type RegexDetail struct {
	Suffixes []string
	Reason   string
}

// RegexForwardSuffixesDetail 一条正则 → 转发后缀列表;转不了回 {nil, reason}。
func RegexForwardSuffixesDetail(re string) RegexDetail {
	alternatives := parseRegexAlternatives(re)
	if alternatives == nil {
		return RegexDetail{Reason: "unsupported"}
	}
	var out []string
	seen := map[string]bool{}
	total := 0
	for _, alt := range alternatives {
		tails := literalTailsOf(alt)
		if _, over := tails.(tailBudget); over {
			return RegexDetail{Reason: "budget"}
		}
		list, ok := tails.(tailList)
		if !ok || len(list) == 0 {
			return RegexDetail{Reason: "unsupported"}
		}
		total += len(list)
		if total > RegexTailBudgetTails {
			return RegexDetail{Reason: "budget"}
		}
		for _, t := range list {
			safe, ok := system.DnsmasqSafeDomain(t)
			if !ok || strings.Count(safe, ".")+1 < 2 {
				return RegexDetail{Reason: "unsupported"}
			}
			if !seen[safe] {
				seen[safe] = true
				out = append(out, safe)
			}
		}
	}
	if len(out) == 0 {
		return RegexDetail{Reason: "unsupported"}
	}
	return RegexDetail{Suffixes: out}
}

// RegexForwardSuffixes 是 regexForwardSuffixesDetail 的简写:转不了回 nil。
func RegexForwardSuffixes(re string) []string { return RegexForwardSuffixesDetail(re).Suffixes }

// RegexLiteralSuffix 兼容上游的旧名字:多分支时回第一条,转不了回空串。
func RegexLiteralSuffix(re string) string {
	list := RegexForwardSuffixes(re)
	if len(list) == 0 {
		return ""
	}
	return list[0]
}
