package release

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// MetaName 是安装根下记录「这台装的是哪一版」的文件名,与官方发布包一致。
const MetaName = "meta.json"

// Meta 是安装根目录 meta.json 的内容(build-package.sh 写、安装脚本和 LuCI 读)。
// 上游 v0.1.509 把它当作「这台机器上装的是哪一版」的唯一来源:面板顶栏、后端设置的
// 标识行、组件更新页显示的版本号与构建时间,都来自这个文件,而不是编进二进制里。
type Meta struct {
	Version        string `json:"version"`
	SingboxVersion string `json:"singboxVersion"`
	MihomoVersion  string `json:"mihomoVersion"`
	PanelRuntime   string `json:"panelRuntime"`
	Arch           string `json:"arch"`
	BuiltAt        string `json:"builtAt"`
	GeoVersion     string `json:"geoVersion"`
}

// ReadMeta 读 <installRoot>/meta.json。
// 没给安装根(源码直接跑、开发机)、文件不存在、读不出来、版本号是空的,一律 ok = false,
// 由调用方回落到编译时注入的版本。
func ReadMeta(installRoot string) (Meta, bool) {
	if strings.TrimSpace(installRoot) == "" {
		return Meta{}, false
	}
	raw, err := os.ReadFile(filepath.Join(installRoot, MetaName))
	if err != nil {
		return Meta{}, false
	}
	var m Meta
	if err := json.Unmarshal(raw, &m); err != nil {
		return Meta{}, false
	}
	m.Version = strings.TrimSpace(m.Version)
	m.BuiltAt = strings.TrimSpace(m.BuiltAt)
	if m.Version == "" {
		return Meta{}, false
	}
	return m, true
}
