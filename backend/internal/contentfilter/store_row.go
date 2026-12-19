package contentfilter

// openbox/content-filter 这一行的读写。
//
// 与官方同一格式:库里是裸数组 [{id, name, dialect, sourceUrl, text, rules, hostnames,
// arguments, scripts, enabled, updatedAt, skippedScripts, ...}, ...],每份规则集的原文(text)
// 和结构化结果(rules / hostnames / scripts)都在自己那个元素里。
//
// 写回时不丢字段:本包不认识的键(官方以后加的、skippedUnsupported 之类)按 id 原样带回去,
// 官方版和自研版可以交替读写同一个 openbox.sqlite。
// main 早期的 {"sets":[...]} 对象格式也能读,写回一律用官方的裸数组。

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
)

// 官方行里的几个「跳过」计数。本包只用它们的总和显示;没重新分析过就原样写回。
var skippedKeys = []string{"skippedScripts", "skippedUnsupported", "skippedRouting", "skippedUnrepresentable"}

// 本包直接读写的键;不在这里的键进 extra,原样带回去。
var knownKeys = map[string]bool{
	"id": true, "name": true, "dialect": true, "sourceUrl": true, "enabled": true, "updatedAt": true,
	"hostnames": true, "arguments": true, "text": true, "rules": true, "scripts": true,
	"incomplete": true, "ruleCount": true, "scriptCount": true, "skipped": true,
}

// file 是 openbox/content-filter 在库里的内容。
type file struct {
	Sets   []Set
	text   map[string]string                     // id → 规则原文
	body   map[string]storedSet                  // id → 结构化结果
	extra  map[string]map[string]json.RawMessage // id → 本包不认识的键
	legacy []string                              // 从旧版文件迁进来的 id,落库成功后删文件
}

func (f *file) init() {
	if f.text == nil {
		f.text = map[string]string{}
	}
	if f.body == nil {
		f.body = map[string]storedSet{}
	}
	if f.extra == nil {
		f.extra = map[string]map[string]json.RawMessage{}
	}
}

// put 写入一份规则集的原文和结构化结果。重新分析过了,官方行里旧的「跳过」计数作废。
func (f *file) put(id, text string, st storedSet) {
	f.init()
	f.text[id] = text
	f.body[id] = st
	for _, k := range skippedKeys {
		delete(f.extra[id], k)
	}
}

// drop 删掉一份规则集的原文、结构化结果和带回去的未知键。
func (f *file) drop(id string) {
	delete(f.text, id)
	delete(f.body, id)
	delete(f.extra, id)
}

func (f *file) UnmarshalJSON(b []byte) error {
	var raw []json.RawMessage
	if t := bytes.TrimSpace(b); len(t) > 0 && t[0] == '[' {
		if err := json.Unmarshal(b, &raw); err != nil {
			return err
		}
	} else {
		var o struct {
			Sets []json.RawMessage `json:"sets"`
		}
		if err := json.Unmarshal(b, &o); err != nil {
			return err
		}
		raw = o.Sets
	}
	f.Sets, f.text, f.body, f.extra, f.legacy = nil, nil, nil, nil, nil
	f.init()
	for _, r := range raw {
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(r, &obj); err != nil {
			return err
		}
		var st struct {
			Set
			Text                   *string           `json:"text"`
			Rules                  []Rule            `json:"rules"`
			Scripts                map[string]string `json:"scripts"`
			SkippedScripts         int               `json:"skippedScripts"`
			SkippedUnsupported     int               `json:"skippedUnsupported"`
			SkippedRouting         int               `json:"skippedRouting"`
			SkippedUnrepresentable int               `json:"skippedUnrepresentable"`
		}
		if err := json.Unmarshal(r, &st); err != nil {
			return err
		}
		set := st.Set
		for _, k := range skippedKeys {
			if _, ok := obj[k]; ok {
				set.Skipped = st.SkippedScripts + st.SkippedUnsupported + st.SkippedRouting + st.SkippedUnrepresentable
				break
			}
		}
		if _, ok := obj["rules"]; ok {
			set.RuleCount = len(st.Rules)
			set.ScriptCount = 0
			for _, rule := range st.Rules {
				if rule.Action == "script" {
					set.ScriptCount++
				}
			}
			bs := storedSet{
				ID: set.ID, Name: set.Name, Dialect: set.Dialect, Hostnames: set.Hostnames,
				Rules: st.Rules, Scripts: st.Scripts, Skipped: set.Skipped, Incomplete: set.Incomplete,
			}
			if set.Arguments != nil {
				bs.Declared = set.Arguments.Declared
			}
			f.body[set.ID] = bs
		}
		if st.Text != nil {
			f.text[set.ID] = *st.Text
		}
		ex := map[string]json.RawMessage{}
		for k, v := range obj {
			if !knownKeys[k] {
				ex[k] = v
			}
		}
		if len(ex) > 0 {
			f.extra[set.ID] = ex
		}
		f.Sets = append(f.Sets, set)
	}
	return nil
}

func (f file) MarshalJSON() ([]byte, error) {
	out := make([]map[string]json.RawMessage, 0, len(f.Sets))
	var err error
	for _, set := range f.Sets {
		obj := map[string]json.RawMessage{}
		for k, v := range f.extra[set.ID] {
			obj[k] = v
		}
		put := func(k string, v any) {
			if err != nil {
				return
			}
			var b []byte
			if b, err = json.Marshal(v); err == nil {
				obj[k] = b
			}
		}
		put("id", set.ID)
		put("name", set.Name)
		put("dialect", set.Dialect)
		put("sourceUrl", set.SourceURL)
		put("enabled", set.Enabled)
		put("updatedAt", set.UpdatedAt)
		hostnames := set.Hostnames
		if hostnames == nil {
			hostnames = []string{}
		}
		put("hostnames", hostnames)
		if set.Arguments != nil {
			put("arguments", set.Arguments)
		}
		put("text", f.text[set.ID])
		if bs, ok := f.body[set.ID]; ok {
			rules, scripts := bs.Rules, bs.Scripts
			if rules == nil {
				rules = []Rule{}
			}
			if scripts == nil {
				scripts = map[string]string{}
			}
			put("rules", rules)
			put("scripts", scripts)
		} else {
			// 只有原文、没有结构化结果的旧数据:计数没法从 rules 重算,原样存下来
			put("ruleCount", set.RuleCount)
			put("scriptCount", set.ScriptCount)
		}
		hasSkip := false
		for _, k := range skippedKeys {
			if _, ok := obj[k]; ok {
				hasSkip = true
			}
		}
		if !hasSkip {
			put("skippedScripts", set.Skipped)
			put("skippedUnsupported", 0)
			put("skippedRouting", 0)
			put("skippedUnrepresentable", 0)
		} else {
			for _, k := range skippedKeys {
				if _, ok := obj[k]; !ok {
					if k == "skippedScripts" {
						put(k, set.Skipped)
					} else {
						put(k, 0)
					}
				}
			}
		}
		if set.Incomplete {
			put("incomplete", true)
		}
		if err != nil {
			return nil, err
		}
		out = append(out, obj)
	}
	var buf bytes.Buffer
	buf.WriteByte('[')
	for i, obj := range out {
		if i > 0 {
			buf.WriteByte(',')
		}
		if err := writeOrderedObject(&buf, obj); err != nil {
			return nil, err
		}
	}
	buf.WriteByte(']')
	return buf.Bytes(), nil
}

var contentFilterKeyOrder = []string{
	"id", "name", "dialect", "sourceUrl", "text", "rules", "hostnames", "arguments", "scripts",
	"enabled", "updatedAt", "skippedScripts", "skippedUnsupported", "skippedRouting", "skippedUnrepresentable",
	"ruleCount", "scriptCount", "incomplete",
}

func writeOrderedObject(buf *bytes.Buffer, obj map[string]json.RawMessage) error {
	seen := map[string]bool{}
	write := func(k string, v json.RawMessage) error {
		kb, err := json.Marshal(k)
		if err != nil {
			return err
		}
		buf.Write(kb)
		buf.WriteByte(':')
		buf.Write(v)
		seen[k] = true
		return nil
	}
	buf.WriteByte('{')
	first := true
	sep := func() {
		if !first {
			buf.WriteByte(',')
		}
		first = false
	}
	for _, k := range contentFilterKeyOrder {
		if v, ok := obj[k]; ok {
			sep()
			if err := write(k, v); err != nil {
				return err
			}
		}
	}
	rest := make([]string, 0)
	for k := range obj {
		if !seen[k] {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	for _, k := range rest {
		sep()
		if err := write(k, obj[k]); err != nil {
			return err
		}
	}
	buf.WriteByte('}')
	return nil
}

// importLegacy 把旧版遗留的 <Dir>/<id>.txt(原文)和 <id>.json(结构化结果)读进内存。
// 行里已经有的不覆盖;读不到的当作没有。真正落库后由 removeLegacy 删文件。
func (s *Service) importLegacy(f *file) {
	if s.Dir == "" {
		return
	}
	f.init()
	for _, set := range f.Sets {
		id := set.ID
		if !idRe.MatchString(id) {
			continue
		}
		_, hasText := f.text[id]
		_, hasBody := f.body[id]
		if hasText && hasBody {
			continue
		}
		touched := false
		if !hasText {
			if b, err := os.ReadFile(filepath.Join(s.Dir, id+".txt")); err == nil {
				f.text[id] = string(b)
				touched = true
			}
		}
		if !hasBody {
			if b, err := os.ReadFile(filepath.Join(s.Dir, id+".json")); err == nil {
				var st storedSet
				if json.Unmarshal(b, &st) == nil {
					f.body[id] = st
					touched = true
				}
			}
		}
		if touched {
			f.legacy = append(f.legacy, id)
		}
	}
}

// removeLegacy 删旧版遗留的文件(不存在不算错)。
func (s *Service) removeLegacy(ids []string) {
	if s.Dir == "" {
		return
	}
	for _, id := range ids {
		if !idRe.MatchString(id) {
			continue
		}
		_ = os.Remove(filepath.Join(s.Dir, id+".txt"))
		_ = os.Remove(filepath.Join(s.Dir, id+".json"))
	}
}
