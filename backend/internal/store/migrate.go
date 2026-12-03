package store

// 老版本把业务数据存在 data/state/<name>.json。现在统一进 data/openbox.sqlite 的
// app_storage 表,那些 .json 已经不再被读取 —— 留着只会让人以为「改了没生效」,
// 也会让备份看起来有两份真相。
//
// 这里做一次性的收尾:
//  1. 库里还没有对应 key 的,把老内容搬进去(形状按官方归一,见 legacyValue);
//  2. 库里已经有该 key 的(典型:官方版写过的数据),一律不覆盖 —— 官方数据优先;
//  3. 搬完(或确认不用搬)就把 .json 删掉。
//
// 目录里不属于业务数据的东西一概不碰:非 .json、不合法的文件名、子目录。
// 内容坏掉的 .json 也不删(不静默销毁用户文件),只报出来。

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LegacyStateResult 是一次收尾的结果。
type LegacyStateResult struct {
	// Adopted 是搬进库的名字。
	Adopted []string
	// Removed 是删掉的 .json 个数。
	Removed int
}

// MigrateLegacyState 把 data/state/*.json 收尾进库并删除。
// 单个文件失败不影响其它文件,错误合并返回。
func (s *Store) MigrateLegacyState() (LegacyStateResult, error) {
	var res LegacyStateResult
	dir := filepath.Join(s.dir, "state")
	entries, rerr := os.ReadDir(dir)
	if rerr != nil {
		if os.IsNotExist(rerr) {
			return res, nil
		}
		return res, fmt.Errorf("store: 读 %s 失败: %w", dir, rerr)
	}
	var errs []error
	for _, e := range entries {
		fn := e.Name()
		if e.IsDir() || !strings.HasSuffix(fn, ".json") {
			continue
		}
		name := strings.TrimSuffix(fn, ".json")
		if ValidName(name) != nil {
			continue
		}
		path := filepath.Join(dir, fn)
		raw, rerr := os.ReadFile(path)
		if rerr != nil {
			errs = append(errs, fmt.Errorf("读 %s 失败: %w", fn, rerr))
			continue
		}
		var v any
		if jerr := json.Unmarshal(raw, &v); jerr != nil {
			errs = append(errs, fmt.Errorf("%s 不是合法 JSON,保留原文件: %w", fn, jerr))
			continue
		}
		if aerr := s.adoptLegacy(name, v, &res); aerr != nil {
			errs = append(errs, aerr)
			continue
		}
		if rmerr := os.Remove(path); rmerr != nil && !os.IsNotExist(rmerr) {
			errs = append(errs, fmt.Errorf("删除 %s 失败: %w", fn, rmerr))
			continue
		}
		res.Removed++
	}
	return res, errors.Join(errs...)
}

// adoptLegacy 把一个老文件搬进库(目标 key 已存在时跳过),形状按官方归一。
func (s *Store) adoptLegacy(name string, v any, res *LegacyStateResult) error {
	switch name {
	case "sub-nodes":
		// 老格式 {"nodes":{"<订阅id>":[...]}};官方是扁平数组,节点自带 subscriptionId。
		// 目标用官方的 key(nodes),不是 sub-nodes。
		const target = "nodes"
		if s.hasKey(target) {
			return nil
		}
		flat := flattenLegacyNodes(v)
		if flat == nil {
			return nil // 形状不认识,不搬也不报错
		}
		if err := sqlSave(s.dir, target, flat); err != nil {
			return fmt.Errorf("搬迁 sub-nodes 失败: %w", err)
		}
		res.Adopted = append(res.Adopted, target)
		return nil
	}
	if s.hasKey(name) {
		return nil
	}
	if err := sqlSave(s.dir, name, legacyValue(name, v)); err != nil {
		return fmt.Errorf("搬迁 %s 失败: %w", name, err)
	}
	res.Adopted = append(res.Adopted, name)
	return nil
}

// legacyValue 把 main 早期写下的包装格式转成官方格式。
// 只有 groups 这一处形状不同:老的是 {"groups":[...]},官方是裸数组。
func legacyValue(name string, v any) any {
	if name != "groups" {
		return v
	}
	if m, ok := v.(map[string]any); ok {
		if g, ok := m["groups"].([]any); ok {
			return g
		}
	}
	return v
}

// flattenLegacyNodes 把 {"nodes":{"<id>":[...]}} 摊平成官方那样的数组,
// 每个节点补上 subscriptionId。形状不认识返回 nil。
func flattenLegacyNodes(v any) []any {
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	bySub, ok := m["nodes"].(map[string]any)
	if !ok {
		return nil
	}
	ids := make([]string, 0, len(bySub))
	for id := range bySub {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]any, 0, len(bySub))
	for _, id := range ids {
		list, ok := bySub[id].([]any)
		if !ok {
			continue
		}
		for _, n := range list {
			nm, ok := n.(map[string]any)
			if !ok {
				continue
			}
			nm["subscriptionId"] = id
			out = append(out, nm)
		}
	}
	return out
}

// hasKey 判断库里有没有这个业务 key。
func (s *Store) hasKey(name string) bool {
	found := false
	_ = withDB(s.dir, func(db *sql.DB) error {
		var one int
		if err := db.QueryRow(`SELECT 1 FROM app_storage WHERE key = ?`, storageKey(name)).Scan(&one); err == nil {
			found = true
		}
		return nil
	})
	return found
}
