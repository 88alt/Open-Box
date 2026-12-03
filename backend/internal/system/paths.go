// Package system 集中放「和这台机器有关」的东西:路径、参数、环境变量,
// 以及之后所有会改动系统的操作(DNS 接管、防火墙、服务控制等)。
package system

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// DefaultListen 是默认监听地址(与现有联调使用的端口一致)。
const DefaultListen = "0.0.0.0:3036"

// 环境变量名。命令行参数优先于环境变量,环境变量优先于默认值。
const (
	EnvListen    = "OPENBOX_LISTEN"
	EnvLogLevel  = "OPENBOX_LOG_LEVEL"
	EnvDataDir   = "OPENBOX_DATA_DIR"
	EnvConfigDir = "OPENBOX_CONFIG_DIR"
	EnvWebDir    = "OPENBOX_WEB_DIR"
	EnvGeoDir    = "OPENBOX_GEO_DIR"
	EnvSingBox   = "OPENBOX_SINGBOX"
	EnvMihomo    = "OPENBOX_MIHOMO"
	EnvCore      = "OPENBOX_CORE"
	// EnvDNSQueryLog 是 dnsmasq 查询日志文件的路径,默认 DefaultDNSQueryLog;写 off 就既不让 dnsmasq 写、后端也不读
	// (DNS 过滤的「查询记录」没有数据)。
	EnvDNSQueryLog = "OPENBOX_DNS_QUERY_LOG"
	// EnvUpdateMirror 是在线更新用的镜像加速前缀;不设就只走 GitHub 直连。
	EnvUpdateMirror = "OPENBOX_UPDATE_MIRROR"
	// EnvInstallRoot 是安装根(如 /opt/open-box)。给了才允许在线升级去换文件;不给就只检查、只下载。
	EnvInstallRoot = "OPENBOX_INSTALL_ROOT"

	// EnvUpdateAPI 是发布信息的 API 根地址,默认 GitHub 的 https://api.github.com。
	// 只在自建镜像 / 局域网验收时用:把它指到自己的源,就能在没有外网的机器上走完整的检查与升级。
	EnvUpdateAPI = "OPENBOX_UPDATE_API"

	// 服务名:交给系统服务管理器(OpenWrt init.d / systemd)的名字
	EnvCoreService  = "OPENBOX_CORE_SERVICE"
	EnvPanelService = "OPENBOX_PANEL_SERVICE"
)

// DefaultDNSQueryLog 是 dnsmasq 查询日志的默认位置:/var/run 在 OpenWrt(指向 /tmp)和 Debian(指向 /run)上都是内存盘,
// 查询日志写得频繁,不能落在路由器的闪存或 SD 卡上。位置依据 OpenWrt 和 Debian 的目录约定,没有在真机上见过,需真机确认(见 STATUS.md)。
const DefaultDNSQueryLog = "/var/run/openbox-dnsmasq.log"

// 服务名默认值。与上游同步来的服务脚本对齐(scripts/install.sh 第 338~339 行):
// 内核是 openbox(OpenWrt 的 /etc/init.d/openbox、Debian 的 openbox.service),
// 面板是 openbox-panel(bin/openbox-panel + /etc/init.d/openbox-panel)。
//
// 面板本体的可执行文件与 init 脚本都叫 openbox-panel,和上游同一套命名。早先 main 自己叫
// openbox-backend,于是包里同时存在两份面板服务脚本:随包来的官方 openwrt/initd/openbox-panel
// 指向 bin/openbox-panel(当时不存在),enable / start 时报 "Command failed: Not found";
// 官方 install.sh / update.sh / debian/bin/openbox-panel-ctl 里也硬编码了 bin/openbox-panel。
// 用同一个名字之后这些关联全部自然对上,不需要逐个打补丁。
const (
	DefaultCoreService  = "openbox"
	DefaultPanelService = "openbox-panel"
)

// Paths 是后端用到的全部外部路径。M6 打包时再和安装脚本对齐默认值。
type Paths struct {
	DataDir   string // 后端自己的数据(密码哈希、订阅、设置……)
	ConfigDir string // 生成给 sing-box 的配置
	WebDir    string // 前端构建产物(panel/dist)
	GeoDir    string // 随包规则库(只读):<分类名>.srs,如 geosite-cn.srs、geoip-cn.srs
	SingBox   string // sing-box 可执行文件(可以只写名字,从 PATH 找)
	Mihomo    string // Mihomo 可执行文件(同上;找不到 = 安装包没带 Mihomo,内核切换框会提示)
	Core      string // openbox-core 可执行文件
	// DNSQueryLog 是 dnsmasq 查询日志(log-queries 的输出)的文件路径:DNS 接管时让 dnsmasq 写到这里(system.DNSTakeover.QueryLog),
	// 后端跟读它;空表示不开、不读。
	DNSQueryLog string
	// UpdateMirror 是在线更新的镜像加速前缀(请求 <前缀><原地址>);空 = 不用镜像。
	UpdateMirror string
	// UpdateAPI 是发布信息的 API 根地址;空 = 用 GitHub 默认值。
	UpdateAPI string
}

// DefaultPaths 返回通用位置的默认值。
func DefaultPaths() Paths {
	return Paths{
		DataDir:     "/var/lib/openbox-backend",
		ConfigDir:   "/etc/openbox-backend",
		WebDir:      "/usr/share/openbox-backend/panel",
		GeoDir:      "/usr/share/openbox-backend/geodata",
		SingBox:     "sing-box",
		Mihomo:      "mihomo",
		Core:        "openbox-core",
		DNSQueryLog: DefaultDNSQueryLog,
	}
}

// StateDir 是持久化存储(internal/store)使用的目录。
func (p Paths) StateDir() string { return filepath.Join(p.DataDir, "state") }

// Ensure 创建需要写入的目录,权限仅 root 可访问(里面有密码哈希、订阅地址)。
func (p Paths) Ensure() error {
	for _, dir := range []string{p.DataDir, p.StateDir(), p.ConfigDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("创建目录 %s 失败: %w", dir, err)
		}
	}
	return nil
}

// Config 是进程的完整启动配置。
type Config struct {
	Listen   string
	LogLevel slog.Level
	Paths
	CoreService  string // sing-box 的服务名
	PanelService string // 后端自己的服务名(只用来查开机自启)
	// InstallRoot 是安装根(/opt/open-box)。空 = 不做在线升级的「提交」那一步:
	// 换了文件却不重启会留下「文件是新的、进程是旧的」,比不升级更糟。
	InstallRoot string
}

// LoadConfig 解析命令行参数和环境变量。getenv 传入 os.Getenv;usage 输出写到 out。
func LoadConfig(args []string, getenv func(string) string, out io.Writer) (Config, error) {
	def := DefaultPaths()
	env := func(key, fallback string) string {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			return v
		}
		return fallback
	}

	fs := flag.NewFlagSet("openbox-backend", flag.ContinueOnError)
	fs.SetOutput(out)
	listen := fs.String("listen", env(EnvListen, DefaultListen), "监听地址 host:port(环境变量 "+EnvListen+")")
	logLevel := fs.String("log-level", env(EnvLogLevel, "info"), "日志级别 debug|info|warn|error(环境变量 "+EnvLogLevel+")")
	dataDir := fs.String("data-dir", env(EnvDataDir, def.DataDir), "数据目录(环境变量 "+EnvDataDir+")")
	configDir := fs.String("config-dir", env(EnvConfigDir, def.ConfigDir), "sing-box 配置目录(环境变量 "+EnvConfigDir+")")
	webDir := fs.String("web-dir", env(EnvWebDir, def.WebDir), "前端文件目录,即 panel/dist(环境变量 "+EnvWebDir+")")
	geoDir := fs.String("geo-dir", env(EnvGeoDir, def.GeoDir), "随包规则库目录,里面是 geosite-*.srs / geoip-*.srs(环境变量 "+EnvGeoDir+")")
	singBox := fs.String("sing-box", env(EnvSingBox, def.SingBox), "sing-box 可执行文件(环境变量 "+EnvSingBox+")")
	mihomo := fs.String("mihomo", env(EnvMihomo, def.Mihomo), "Mihomo 可执行文件(环境变量 "+EnvMihomo+")")
	core := fs.String("core", env(EnvCore, def.Core), "openbox-core 可执行文件(环境变量 "+EnvCore+")")
	dnsQueryLog := fs.String("dns-query-log", env(EnvDNSQueryLog, def.DNSQueryLog), "dnsmasq 查询日志文件:DNS 接管时让 dnsmasq 写到这里,后端跟读;off = 不开不读(环境变量 "+EnvDNSQueryLog+")")
	updateMirror := fs.String("update-mirror", env(EnvUpdateMirror, ""), "在线更新的镜像加速前缀(空 = 只走 GitHub 直连)(环境变量 "+EnvUpdateMirror+")")
	updateAPI := fs.String("update-api", env(EnvUpdateAPI, ""), "发布信息的 API 根地址(空 = GitHub 的 api.github.com);自建镜像或局域网验收时用(环境变量 "+EnvUpdateAPI+")")
	installRoot := fs.String("install-root", env(EnvInstallRoot, ""), "安装根,如 /opt/open-box;空 = 不做在线升级的提交(环境变量 "+EnvInstallRoot+")")
	coreSvc := fs.String("core-service", env(EnvCoreService, DefaultCoreService), "内核服务的服务名,OpenWrt / Debian 上都是 openbox(环境变量 "+EnvCoreService+")")
	panelSvc := fs.String("panel-service", env(EnvPanelService, DefaultPanelService), "后端自己的服务名(环境变量 "+EnvPanelService+")")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if fs.NArg() > 0 {
		return Config{}, fmt.Errorf("多余的参数: %s", strings.Join(fs.Args(), " "))
	}

	var level slog.Level
	if err := level.UnmarshalText([]byte(strings.TrimSpace(*logLevel))); err != nil {
		return Config{}, fmt.Errorf("日志级别 %q 无效,可选 debug|info|warn|error", *logLevel)
	}
	if err := validateListen(*listen); err != nil {
		return Config{}, err
	}
	for name, v := range map[string]string{"core-service": *coreSvc, "panel-service": *panelSvc} {
		if err := ValidServiceName(strings.TrimSpace(v)); err != nil {
			return Config{}, fmt.Errorf("参数 %s 无效: %w", name, err)
		}
	}
	cfg := Config{
		Listen:       strings.TrimSpace(*listen),
		LogLevel:     level,
		CoreService:  strings.TrimSpace(*coreSvc),
		PanelService: strings.TrimSpace(*panelSvc),
		Paths: Paths{
			DataDir:   filepath.Clean(strings.TrimSpace(*dataDir)),
			ConfigDir: filepath.Clean(strings.TrimSpace(*configDir)),
			WebDir:    filepath.Clean(strings.TrimSpace(*webDir)),
			GeoDir:    filepath.Clean(strings.TrimSpace(*geoDir)),
			SingBox:   strings.TrimSpace(*singBox),
			Mihomo:    strings.TrimSpace(*mihomo),
			Core:      strings.TrimSpace(*core),
		},
	}
	if v := strings.TrimSpace(*updateMirror); v != "" {
		if u, err := url.Parse(v); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return Config{}, fmt.Errorf("-update-mirror 要是 http(s) 地址: %q", v)
		}
		cfg.UpdateMirror = v
	}
	if v := strings.TrimSpace(*updateAPI); v != "" {
		if u, err := url.Parse(v); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return Config{}, fmt.Errorf("-update-api 要是 http(s) 地址: %q", v)
		}
		cfg.UpdateAPI = strings.TrimRight(v, "/")
	}
	if v := strings.TrimSpace(*dnsQueryLog); v != "" && !strings.EqualFold(v, "off") {
		cfg.DNSQueryLog = filepath.Clean(v)
	}
	if v := strings.TrimSpace(*installRoot); v != "" {
		cfg.InstallRoot = filepath.Clean(v)
	}
	for name, v := range map[string]string{"data-dir": *dataDir, "config-dir": *configDir, "web-dir": *webDir, "geo-dir": *geoDir, "sing-box": *singBox, "mihomo": *mihomo, "core": *core} {
		if strings.TrimSpace(v) == "" {
			return Config{}, errors.New("参数 " + name + " 不能为空")
		}
	}
	return cfg, nil
}

func validateListen(addr string) error {
	_, port, err := net.SplitHostPort(strings.TrimSpace(addr))
	if err != nil {
		return fmt.Errorf("监听地址 %q 无效,格式应为 host:port: %w", addr, err)
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 0 || n > 65535 {
		return fmt.Errorf("监听地址 %q 的端口无效", addr)
	}
	return nil
}
