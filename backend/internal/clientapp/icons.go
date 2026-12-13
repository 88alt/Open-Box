package clientapp

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"io"
	"strings"
	"sync"
)

//go:embed resources/icons.json.gz
var iconIndexGZ []byte

var iconIndex = sync.OnceValue(func() map[string]string {
	zr, err := gzip.NewReader(bytes.NewReader(iconIndexGZ))
	if err != nil {
		return map[string]string{}
	}
	defer zr.Close()
	raw, err := io.ReadAll(zr)
	if err != nil {
		return map[string]string{}
	}
	out := map[string]string{}
	if json.Unmarshal(raw, &out) != nil {
		return map[string]string{}
	}
	return out
})

// normalizeIconCode 与前端 helper/iconUrl.ts 一致:国家代码大写,globe:/misc:/brand: 前缀小写。
func normalizeIconCode(code string) string {
	code = strings.TrimSpace(code)
	if code == "" {
		return ""
	}
	if i := strings.IndexByte(code, ':'); i > 0 {
		p := strings.ToLower(code[:i])
		if p == "globe" || p == "misc" || p == "brand" {
			return p + ":" + strings.ToLower(code[i+1:])
		}
	}
	return strings.ToUpper(code)
}

func iconSVG(code string) string {
	return iconIndex()[normalizeIconCode(code)]
}

// iconsFor 返回这些代码对应的 SVG;没有的代码不出现。与 462 的 iconsFor 一致。
func iconsFor(codes []string) map[string]any {
	out := map[string]any{}
	for _, c := range codes {
		k := normalizeIconCode(c)
		if k == "" {
			continue
		}
		if svg := iconIndex()[k]; svg != "" {
			out[k] = svg
		}
	}
	return out
}
