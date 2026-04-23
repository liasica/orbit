// Copyright (C) orbit. 2025-present.
//
// Created at 2026-04-23, by liasica

package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/liasica/orbit/ent"
	"github.com/liasica/orbit/integration/yunxiao/entity"
)

type DailyReportService struct{}

func NewDailyReport() *DailyReportService {
	return &DailyReportService{}
}

// loadOrInitState 读取日报状态, 若不存在则插入空行并返回
func (s *DailyReportService) loadOrInitState() (*ent.DailyReportState, error) {
	ctx := context.Background()

	state, err := ent.Database.DailyReportState.Query().First(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return nil, err
	}
	if state != nil {
		return state, nil
	}

	return ent.Database.DailyReportState.Create().Save(ctx)
}

// resolveFrom 计算本次查询起点
// 若 state.LastSentAt 为空, 取 Asia/Shanghai 今天 00:00
func (s *DailyReportService) resolveFrom(state *ent.DailyReportState, now time.Time, loc *time.Location) time.Time {
	if state != nil && state.LastSentAt != nil {
		return state.LastSentAt.In(loc)
	}
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
}

// saveLastSentAt 记录本次发送时间
func (s *DailyReportService) saveLastSentAt(t time.Time) error {
	ctx := context.Background()

	state, err := ent.Database.DailyReportState.Query().First(ctx)
	if err != nil {
		return err
	}
	_, err = ent.Database.DailyReportState.UpdateOne(state).SetLastSentAt(t).Save(ctx)
	return err
}

// formatLine 生成单行 markdown
// 格式: - [#编号 标题](devops链接)
func formatLine(w *entity.Workitem) string {
	url := fmt.Sprintf("https://devops.aliyun.com/projex/bug/%s", w.SerialNumber)
	return fmt.Sprintf("- [#%s %s](%s)", w.SerialNumber, w.Subject, url)
}

// joinLines 把多个工作项拼成 markdown 列表; 空则返回 "今日无"
func joinLines(items []*entity.Workitem) string {
	if len(items) == 0 {
		return "今日无"
	}
	lines := make([]string, 0, len(items))
	for _, w := range items {
		if w == nil {
			continue
		}
		lines = append(lines, formatLine(w))
	}
	if len(lines) == 0 {
		return "今日无"
	}
	return strings.Join(lines, "\n")
}

// renderCompleted 渲染已解决段
func (s *DailyReportService) renderCompleted(items []*entity.Workitem, err error) string {
	if err != nil {
		log.Error().Err(err).Msg("获取已解决工作项失败")
		return "已解决数据获取失败"
	}
	return joinLines(items)
}

// renderReview 渲染待审查段(兜底逻辑会在 Task 9 里补充)
func (s *DailyReportService) renderReview(items []*entity.Workitem, err error) string {
	if err != nil {
		log.Error().Err(err).Msg("获取待审查工作项失败")
		return "待审查数据获取失败"
	}
	return joinLines(items)
}

// 引用空占位, 待 Task 10 的 Run 使用
var _ = log.Info
