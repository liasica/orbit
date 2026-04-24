// Copyright (C) orbit. 2025-present.
//
// Created at 2026-04-23, by liasica

package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bytedance/sonic"
	"github.com/rs/zerolog/log"

	"github.com/liasica/orbit/app/model"
	"github.com/liasica/orbit/config/yc"
	"github.com/liasica/orbit/ent"
	"github.com/liasica/orbit/ent/message"
	"github.com/liasica/orbit/integration/yunxiao"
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

// queryCompleted 查询指定时间窗口内状态为"已解决"的工作项
// 对 Bug 和 Task 两个 category 分别调用并合并
func (s *DailyReportService) queryCompleted(from, to time.Time) ([]*entity.Workitem, error) {
	return s.queryByStatus(yc.WorkflowStatusResolved, from, to)
}

// queryReview 查询指定时间窗口内状态为"待审查"的工作项
// 主路径失败时降级从 ent.Message 取
func (s *DailyReportService) queryReview(from, to time.Time) ([]*entity.Workitem, error) {
	items, err := s.queryByStatus(yc.WorkflowStatusUnderReview, from, to)
	if err == nil {
		return items, nil
	}
	log.Warn().Err(err).Msg("云效查询待审查失败, 尝试从本地消息表兜底")

	fallback, snagErr := s.queryReviewFromMessage(from, to)
	if snagErr != nil {
		return nil, fmt.Errorf("主查询与兜底均失败: %w", err)
	}

	return fallback, nil
}

// queryByStatus 对 Bug 和 Task 分别调用 ListChangedWorkitems 并聚合
func (s *DailyReportService) queryByStatus(status yc.WorkflowStatus, from, to time.Time) ([]*entity.Workitem, error) {
	var items []*entity.Workitem

	for _, category := range []yc.WorkitemCategory{yc.WorkitemCategoryBug, yc.WorkitemCategoryTask} {
		statusID := yc.GetWorkflowStatus(category, status).ID
		if statusID == "" {
			continue
		}

		sub, err := yunxiao.ListChangedWorkitems(category, []string{statusID}, from, to)
		if err != nil {
			return nil, err
		}

		items = append(items, sub...)
	}

	// 按 UpdateStatusAt 倒序
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].UpdateStatusAt > items[i].UpdateStatusAt {
				items[i], items[j] = items[j], items[i]
			}
		}
	}

	return items, nil
}

// queryReviewFromMessage 从 ent.Message 取兜底待审查数据
// 字段来源: Message.Varaibales 里存的 UnderReview 入参(JSON), 反序列化取 ID/Title
func (s *DailyReportService) queryReviewFromMessage(from, to time.Time) ([]*entity.Workitem, error) {
	ctx := context.Background()

	records, err := ent.Database.Message.Query().
		Where(
			message.TypeEQ(message.TypeUnderReview),
			message.CreatedAtGTE(from),
			message.CreatedAtLTE(to),
		).
		Order(ent.Desc(message.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]*entity.Workitem, 0, len(records))
	for _, r := range records {
		var payload struct {
			ID    string `json:"ID"`
			Title string `json:"Title"`
		}

		if len(r.Varaibales) > 0 {
			_ = sonic.Unmarshal(r.Varaibales, &payload)
		}

		sn := payload.ID
		if sn == "" && r.WorkitemID != nil {
			sn = *r.WorkitemID
		}

		items = append(items, &entity.Workitem{
			SerialNumber: sn,
			Subject:      payload.Title,
		})
	}

	return items, nil
}

// Run 执行一次日报: 查询 -> 渲染 -> 发送 -> 更新状态
func (s *DailyReportService) Run() {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		log.Error().Err(err).Msg("日报加载时区失败, 跳过本次运行")
		return
	}

	now := time.Now().In(loc)

	var state *ent.DailyReportState

	state, err = s.loadOrInitState()
	if err != nil {
		log.Error().Err(err).Msg("加载日报状态失败, 跳过本次运行")
		return
	}

	// 入口保险: 若 LastSentAt 是今天且已过配置时间, 视为已发, 跳过
	if state.LastSentAt != nil {
		last := state.LastSentAt.In(loc)
		if isSameDate(last, now) {
			log.Info().Time("last_sent_at", last).Msg("今日日报已发送, 跳过")
			return
		}
	}

	from := s.resolveFrom(state, now, loc)
	to := now
	log.Info().Time("from", from).Time("to", to).Msg("日报 Run 开始")

	var completed []*entity.Workitem

	completed, err = s.queryCompleted(from, to)

	completedText := s.renderCompleted(completed, err)

	review, snagErr := s.queryReview(from, to)
	reviewText := s.renderReview(review, snagErr)

	log.Info().
		Int("completed", len(completed)).
		Int("review", len(review)).
		Msg("日报查询完成")

	err = NewFeishu().SendDailyReportMessage(&model.FeishuSendDailyReportMessageRequest{
		Completed: completedText,
		Review:    reviewText,
	})
	if err != nil {
		log.Error().Err(err).Msg("发送日报失败, 本次不更新 LastSentAt 以便下次补发")
		return
	}

	if err = s.saveLastSentAt(to); err != nil {
		log.Error().Err(err).Msg("保存日报发送时间失败")
		return
	}

	log.Info().Msg("日报发送成功")
}

// isSameDate 判断两个时间(同一 loc)是否在同一日历日
func isSameDate(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()

	return ay == by && am == bm && ad == bd
}
