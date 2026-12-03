package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// componentsFile 是上游发布的 <版本>-components.json 的结构(schema 2)。
//
// scripts/update.sh 在跨代升级、且本机已装 mihomo 时,会从新版 release 拉这个文件,
// 然后调 `openbox-panel component-update plan <json> <root> <arch> <ver>`,
// 按输出决定「沿用本机的 mihomo」还是「下载新包里的」。
type componentsFile struct {
	Schema     int                     `json:"schema"`
	Version    string                  `json:"version"`
	Arch       string                  `json:"arch"`
	Components map[string]componentRef `json:"components"`
}

// componentRef 是一个可独立更新的组件(app / kernel / kernel-mihomo / geo…)。
type componentRef struct {
	Version string            `json:"version"`
	Asset   string            `json:"asset"`
	SHA256  string            `json:"sha256"`
	Size    int64             `json:"size"`
	Files   map[string]string `json:"files"` // 相对路径 → sha256;据此判断本机那份是否已经是这个版本
}

// runComponentUpdate 实现 `openbox-panel component-update plan <json> <root> <arch> <ver>`。
//
// 输出契约(update.sh 用 awk '$1 == "kernel-mihomo"' 取行、再按空格拆 2~5 列):
//
//	<组件名> <动作> <资产名> <sha256> <大小>
//
// 动作只有两种:
//   - reuse    本机该组件的每个文件都与清单一致,不用下载
//   - download 本机没有、或内容不一致,需要下载清单里的 asset
//
// 只读:不下载、不写任何文件。真正的下载与替换由 update.sh 自己做。
func runComponentUpdate(args []string) int {
	if len(args) < 1 || args[0] != "plan" {
		fmt.Fprintln(os.Stderr, "用法: openbox-panel component-update plan <components.json> <安装根> <架构> <版本>")
		return 2
	}
	rest := args[1:]
	if len(rest) < 4 {
		fmt.Fprintln(os.Stderr, "用法: openbox-panel component-update plan <components.json> <安装根> <架构> <版本>")
		return 2
	}
	listPath, root, arch, ver := rest[0], rest[1], rest[2], rest[3]

	raw, err := os.ReadFile(listPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "读不到组件清单:", err)
		return 1
	}
	var cf componentsFile
	if err := json.Unmarshal(raw, &cf); err != nil {
		fmt.Fprintln(os.Stderr, "组件清单格式不对:", err)
		return 1
	}
	// 架构对不上就别往下算:上游 x64 / arm64 两种清单不通用
	if cf.Arch != "" && arch != "" && !archMatches(cf.Arch, arch) {
		fmt.Fprintf(os.Stderr, "组件清单是 %s 的,本机是 %s,不适用\n", cf.Arch, arch)
		return 1
	}

	names := make([]string, 0, len(cf.Components))
	for n := range cf.Components {
		names = append(names, n)
	}
	sort.Strings(names)

	// 版本号只用于日志,不参与判断;保留参数是为了与上游命令行一致
	_ = ver

	for _, name := range names {
		c := cf.Components[name]
		action := "download"
		if componentUpToDate(root, c) {
			action = "reuse"
		}
		fmt.Printf("%s %s %s %s %d\n", name, action, c.Asset, c.SHA256, c.Size)
	}
	return 0
}

// archMatches:上游清单里写 x64 / arm64,本程序内部用 amd64 / arm64。
func archMatches(manifestArch, hostArch string) bool {
	norm := func(s string) string {
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "x64", "x86_64", "amd64":
			return "amd64"
		case "arm64", "aarch64":
			return "arm64"
		}
		return strings.ToLower(strings.TrimSpace(s))
	}
	return norm(manifestArch) == norm(hostArch)
}

// componentUpToDate:清单里列的每个文件在本机都存在且 sha256 一致。
// 只比清单写了的文件——没写的不猜(比如 geo 组件列的是归档而非单文件)。
func componentUpToDate(root string, c componentRef) bool {
	if len(c.Files) == 0 {
		return false
	}
	for rel, want := range c.Files {
		// 清单里的路径是 Unix 写法,统一用 path 而不是 filepath 拼
		p := filepath.Join(root, filepath.FromSlash(path.Clean("/"+rel)))
		got, err := fileSHA256(p)
		if err != nil {
			return false
		}
		if !strings.EqualFold(got, want) {
			return false
		}
	}
	return true
}

// fileSHA256 算一个文件的 sha256(小写十六进制)。
func fileSHA256(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
