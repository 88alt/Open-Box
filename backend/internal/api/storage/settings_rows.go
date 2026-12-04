package storage

// 面板设置的读写:与官方同一做法,一键一行存在 openbox.sqlite 的 app_storage 里,
// key 就是 config/xxx(不带 openbox/ 前缀),value 是字符串。官方版和自研版读写同一批行。
//
// main 早期把设置合并存成一行 openbox/web-settings(官方没有这个 key);读到它就一次性并进
// config/* 行并删掉,之后库里不再有它。

import (
	"encoding/json"
	"strings"

	"github.com/timeflysoon/Open-Box/backend/internal/store"
)

// legacySettingsName 是 main 早期的聚合行,只用于一次性迁移。
const legacySettingsName = "web-settings"

type settingsFile struct {
	Entries map[string]string `json:"entries"`
}

// loadSettings 读面板设置。库里若还有 main 早期的聚合行,先把它里面的设置并进 config/* 行(同名的以 config/* 行为准)
// 再删掉聚合行。
func loadSettings(st *store.Store) (map[string]string, error) {
	rows, err := st.RawList(managedPrefix)
	if err != nil {
		return nil, err
	}
	f := settingsFile{}
	found, err := st.Load(legacySettingsName, &f)
	if err != nil {
		return nil, err
	}
	if found {
		merged := make(map[string]string, len(rows)+len(f.Entries))
		for k, v := range rows {
			merged[k] = v
		}
		for k, v := range f.Entries {
			if _, ok := merged[k]; ok {
				continue
			}
			if s, ok := cleanEntry(k, v); ok {
				merged[k] = s
			}
		}
		if err := st.ReplaceRawPrefix(managedPrefix, merged, nil); err != nil {
			return nil, err
		}
		if err := st.Delete(legacySettingsName); err != nil {
			return nil, err
		}
		rows = merged
	}
	out := make(map[string]string, len(rows))
	for k, v := range rows {
		// 值若恰好是 JSON 字符串字面量("...")就脱一层引号,其余原样
		if t := strings.TrimSpace(v); strings.HasPrefix(t, `"`) {
			var str string
			if json.Unmarshal([]byte(t), &str) == nil {
				v = str
			}
		}
		if s, ok := cleanEntry(k, v); ok {
			out[k] = s
		}
	}
	return out, nil
}

// saveSettings 用 entries 整体替换面板设置行(前端每次发完整快照)。名字带 password 的已有行不动。
func saveSettings(st *store.Store, entries map[string]string) error {
	if err := st.ReplaceRawPrefix(managedPrefix, entries, hasPassword); err != nil {
		return err
	}
	return st.Delete(legacySettingsName)
}
