package nodeunlock

import (
	"context"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/probe"
	"github.com/timeflysoon/Open-Box/backend/internal/singbox"
)

// ProbesVia 造出 Service.Probes:用完整配置摘出 tag 的出站,起一个临时 sing-box,一次把 12 个服务并行探完。
// 不碰运行中的内核、不联网配置、不落盘(与节点测速、出口查询同一套做法)。
// 每项最多取回 512 字节正文:状态码判可用 / 封禁 / 限流,正文只在 403 时用来认 Cloudflare 的人机验证页
// (netflix 的标题页也靠状态码,不解析正文)。
//
// 只按 GET 探。要带方法 / 浏览器 UA 的走 ProbesJobsVia —— 解锁检测现在用它(4gtv 的接口只认 POST)。
func ProbesVia(gen *singbox.Generator, runner *probe.Runner, perTry time.Duration) Probes {
	jobsVia := ProbesJobsVia(gen, runner, perTry)
	return func(ctx context.Context, tag string, urls []string) ([]probe.Result, error) {
		jobs := make([]probe.Job, len(urls))
		for i, u := range urls {
			jobs[i] = probe.Job{Tag: tag, URL: u, Capture: 512}
		}
		return jobsVia(ctx, tag, jobs)
	}
}

// ProbesJobsVia 造出 Service.ProbesJobs:调用方把每个任务的 URL / 方法 / 正文 / UA 都给定,
// 这里只负责「从完整配置里摘出这个节点的出站,起临时 sing-box 跑一遍」。
func ProbesJobsVia(gen *singbox.Generator, runner *probe.Runner, perTry time.Duration) ProbesJobs {
	return func(ctx context.Context, tag string, jobs []probe.Job) ([]probe.Result, error) {
		built, err := gen.Build(ctx)
		if err != nil {
			return nil, err
		}
		m := probe.Subset(built.Config, []string{tag})
		if !m.Has(tag) {
			return nil, ErrNoOutbound
		}
		// 调用方给的 Tag 统一改成本次要探的那个(其余字段原样)
		prepared := make([]probe.Job, len(jobs))
		for i, j := range jobs {
			j.Tag = tag
			prepared[i] = j
		}
		return runner.Run(ctx, m, prepared, probe.Options{Timeout: perTry})
	}
}
