// Copyright (C) orbit. 2025-present.
//
// Created at 2025-11-12, by liasica

package cron

import (
	"fmt"
	"strings"
	"time"

	robcron "github.com/robfig/cron/v3"
	"github.com/rs/zerolog/log"

	"github.com/liasica/orbit/app/service"
	"github.com/liasica/orbit/config"
)

// Run 启动定时任务调度
func Run() {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		log.Fatal().Err(err).Msg("加载时区失败")
	}

	c := robcron.New(robcron.WithLocation(loc))

	// 10 分钟任务: 仓库/云效字段/用户同步
	if _, err = c.AddFunc("*/10 * * * *", runEvery10Min); err != nil {
		log.Fatal().Err(err).Msg("注册 10 分钟定时任务失败")
	}
	log.Info().Msg("10 分钟定时任务已注册")

	// 日报任务
	if spec := buildDailyReportSpec(config.Get().Feishu.DailyReport.Time); spec != "" {
		if _, err = c.AddFunc(spec, func() {
			service.NewDailyReport().Run()
		}); err != nil {
			log.Fatal().Err(err).Msg("注册日报定时任务失败")
		}
		log.Info().Str("spec", spec).Msg("日报定时任务已注册")
	}

	c.Start()
	log.Info().Msg("定时任务服务已启动")

	select {} // 阻塞主协程, 保持调度
}

// runEvery10Min 10 分钟周期任务集合
func runEvery10Min() {
	now := time.Now()
	log.Info().Msg("正在执行 10 分钟定时任务")

	service.NewGitlab().StoreProjects()
	service.NewYunxiao().UpdateRepositoryField()
	service.NewUser().Sync()

	log.Info().Dur("elapsed", time.Since(now)).Msg("10 分钟定时任务执行完毕")
}

// buildDailyReportSpec 把 "HH:MM" 转成 5 字段 cron 表达式 "M H * * *"
// 空串或非法格式返回 ""
func buildDailyReportSpec(hhmm string) string {
	if hhmm == "" {
		return ""
	}

	parts := strings.Split(hhmm, ":")
	if len(parts) != 2 {
		log.Warn().Str("time", hhmm).Msg("日报时间格式非法, 跳过注册")
		return ""
	}

	hour := strings.TrimLeft(parts[0], "0")
	if hour == "" {
		hour = "0"
	}

	minute := strings.TrimLeft(parts[1], "0")
	if minute == "" {
		minute = "0"
	}

	return fmt.Sprintf("%s %s * * *", minute, hour)
}
