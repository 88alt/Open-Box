package main

import (
	"context"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/corewatch"
	"github.com/timeflysoon/Open-Box/backend/internal/system"
)

// coreWatchController 把服务管理器适配成看门狗要的「内核此刻在不在跑、跑了多久」。
// 读不到时长(uptimeSeconds 为 nil)时返回 nil,让看门狗不把「不知道」当成「稳定运行」。
type coreWatchController struct {
	svc  *system.Services
	name string
}

func (c coreWatchController) Running(ctx context.Context) (bool, *time.Duration, error) {
	info, err := c.svc.Status(ctx, c.name)
	if err != nil {
		return false, nil, err
	}
	if info.UptimeSeconds == nil {
		return info.Running, nil, nil
	}
	d := time.Duration(*info.UptimeSeconds) * time.Second
	return info.Running, &d, nil
}

var _ corewatch.Controller = coreWatchController{}
