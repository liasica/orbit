# 飞书日报功能 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 每日在固定时间(`feishu.dailyReport.time`)查询云效当日状态变更为"已解决"或"待审查"的工作项,并以飞书卡片消息形式发送到日报群。

**Architecture:** 引入 `robfig/cron/v3` 替换现有 ticker,新增 `DailyReportService` 封装查询+组装+发送全链路。云效 `ListWorkitems` 作主数据源,`ent.Message` 作 review 段兜底。上次发送时间持久化在新 `ent` 表 `daily_report_state`,保证跨次触发的时间窗口连续。

**Tech Stack:** Go 1.25 / echo / ent + PostgreSQL / zerolog / alibabacloud-go/devops-20210625 SDK / larksuite/oapi-sdk-go / `github.com/robfig/cron/v3` (新增依赖)

**Spec:** [docs/superpowers/specs/2026-04-23-feishu-daily-report-design.md](../specs/2026-04-23-feishu-daily-report-design.md)

**全局约束:**
- 中文注释,结尾不加 `。` 或 `.`
- Git Conventional Commits 格式
- 提交前需通过 `/usr/local/bin/gclint run --config .golangci.yml --new-from-rev=HEAD~1 --timeout=10m`(本地如无该二进制则暂忽略,以 CI 为准)

---

## 文件结构

| 路径 | 类型 | 责任 |
|---|---|---|
| `go.mod` / `go.sum` | 修改 | 新增 `github.com/robfig/cron/v3` |
| `config/config.go` | 修改 | `Feishu` 增加 `DailyReport FeishuDailyReport` |
| `ent/schema/daily_report_state.go` | 新增 | 记录上次日报发送时间 |
| `ent/*` | 生成 | `go generate` 产物 |
| `integration/feishu/message.go` | 修改 | 新增 `DailyReportMessage` 模板变量 |
| `app/model/feishu.go` | 修改 | 新增 `FeishuSendDailyReportMessageRequest` |
| `app/service/feishu.go` | 修改 | 新增 `SendDailyReportMessage` |
| `integration/yunxiao/workitem.go` | 修改 | 新增 `ListChangedWorkitems` |
| `integration/yunxiao/workitem_test.go` | 修改 | 新增 `TestListChangedWorkitems` |
| `app/service/daily_report.go` | 新增 | 核心业务(state / query / render / Run) |
| `app/service/daily_report_test.go` | 新增 | 集成 + 纯函数测试 |
| `app/cron/cron.go` | 改造 | 改用 `robfig/cron/v3`,挂载 10 分钟任务与日报任务 |

---

## Task 1: 引入 `robfig/cron/v3` 依赖

**Files:**
- Modify: `go.mod`, `go.sum`

- [ ] **Step 1: 添加依赖**

Run:
```bash
cd /Users/liasica/projects/liasica/orbit && go get github.com/robfig/cron/v3@latest
```

Expected: `go.mod` / `go.sum` 更新,下载无报错。

- [ ] **Step 2: 确认依赖已添加**

Run:
```bash
grep "robfig/cron/v3" go.mod
```
Expected: 命中一行。

- [ ] **Step 3: 运行 go mod tidy**

```bash
cd /Users/liasica/projects/liasica/orbit && go mod tidy
```

Expected: 无错误输出。

- [ ] **Step 4: Commit**

```bash
git add go.mod go.sum
git commit -m "chore: 引入 robfig/cron/v3 作为定时任务调度器"
```

---

## Task 2: 扩展 `config.Feishu` 结构体

**Files:**
- Modify: `config/config.go`

- [ ] **Step 1: 在 `config.go` 里新增 `FeishuDailyReport` 结构体并挂到 `Feishu`**

在 [config/config.go](../../../config/config.go) `Feishu` 结构体定义后追加:

```go
// FeishuDailyReport 日报配置
type FeishuDailyReport struct {
	GroupId    string `json:"groupId,omitempty"`
	TemplateId string `json:"templateId,omitempty"`
	MsgType    string `json:"msgType,omitempty"`
	Time       string `json:"time,omitempty"` // HH:MM, Asia/Shanghai
}
```

同时在 `Feishu` 结构体里增加字段(跟在 `Message` 后面):

```go
type Feishu struct {
	// ... 原有字段保持不变 ...
	Message struct {
		ApkRelease  FeishuMessage `json:"apkRelease,omitempty"`
		UnderReview FeishuMessage `json:"underReview,omitempty"`
		Reviewed    FeishuMessage `json:"reviewed,omitempty"`
		Job         FeishuMessage `json:"job,omitempty"`
	} `json:"message,omitempty"`
	DailyReport FeishuDailyReport `json:"dailyReport,omitempty"`
}
```

- [ ] **Step 2: 编译校验**

Run:
```bash
cd /Users/liasica/projects/liasica/orbit && go build ./...
```
Expected: 无编译错误。

- [ ] **Step 3: 验证配置加载**

写临时验证代码不必要,直接在测试中用。先跑一下现有测试看看能否加载:

```bash
cd /Users/liasica/projects/liasica/orbit && go vet ./config/...
```
Expected: 无报错。

- [ ] **Step 4: Commit**

```bash
git add config/config.go
git commit -m "feat: 配置增加 feishu.dailyReport 字段"
```

---

## Task 3: 新增 `ent` schema `DailyReportState` 并生成代码

**Files:**
- Create: `ent/schema/daily_report_state.go`
- Generate: `ent/daily_report_state.go`, `ent/daily_report_state/*`, 等

- [ ] **Step 1: 创建 schema 文件**

新建 `ent/schema/daily_report_state.go`:

```go
package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// DailyReportState 日报状态表
// 永远只有 0 或 1 行, 用于记录上一次日报发送时间
type DailyReportState struct {
	ent.Schema
}

// Annotations of the DailyReportState.
func (DailyReportState) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "daily_report_state"},
		entsql.WithComments(true),
	}
}

// Fields of the DailyReportState.
func (DailyReportState) Fields() []ent.Field {
	return []ent.Field{
		field.Time("last_sent_at").Optional().Nillable().Comment("上一次日报发送时间"),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

// Edges of the DailyReportState.
func (DailyReportState) Edges() []ent.Edge {
	return nil
}
```

- [ ] **Step 2: 生成 ent 代码**

Run:
```bash
cd /Users/liasica/projects/liasica/orbit && go generate ./ent/...
```
Expected: 无错误,产生 `ent/daily_report_state.go` 等文件。

- [ ] **Step 3: 编译校验**

```bash
cd /Users/liasica/projects/liasica/orbit && go build ./...
```
Expected: 无编译错误。

- [ ] **Step 4: Commit**

```bash
git add ent/
git commit -m "feat: 新增 ent schema daily_report_state 用于记录日报发送时间"
```

---

## Task 4: 新增飞书日报模板变量结构 `DailyReportMessage`

**Files:**
- Modify: `integration/feishu/message.go`

- [ ] **Step 1: 添加类型定义**

在 [integration/feishu/message.go](../../../integration/feishu/message.go) 末尾追加:

```go
// DailyReportMessage 日报消息模板变量
// https://open.feishu.cn/cardkit/editor?cardId=AAqeX6f9pcDK8
type DailyReportMessage struct {
	Completed string `json:"completed,omitempty"` // markdown 列表, 已解决
	Review    string `json:"review,omitempty"`    // markdown 列表, 待审查
}
```

- [ ] **Step 2: 编译校验**

```bash
cd /Users/liasica/projects/liasica/orbit && go build ./integration/feishu/...
```
Expected: 无错误。

- [ ] **Step 3: Commit**

```bash
git add integration/feishu/message.go
git commit -m "feat: 新增飞书日报消息模板变量结构"
```

---

## Task 5: 新增服务层日报请求体

**Files:**
- Modify: `app/model/feishu.go`

- [ ] **Step 1: 添加请求体结构**

在 [app/model/feishu.go](../../../app/model/feishu.go) 末尾追加:

```go
// FeishuSendDailyReportMessageRequest 飞书日报消息请求体
type FeishuSendDailyReportMessageRequest struct {
	Completed string `json:"completed,omitempty"`
	Review    string `json:"review,omitempty"`
}
```

- [ ] **Step 2: 编译校验**

```bash
cd /Users/liasica/projects/liasica/orbit && go build ./app/model/...
```
Expected: 无错误。

- [ ] **Step 3: Commit**

```bash
git add app/model/feishu.go
git commit -m "feat: 新增飞书日报请求体"
```

---

## Task 6: 服务层发送日报消息方法

**Files:**
- Modify: `app/service/feishu.go`

- [ ] **Step 1: 添加 `SendDailyReportMessage`**

在 [app/service/feishu.go](../../../app/service/feishu.go) 的 `SendJobMessage` 函数后追加:

```go
// SendDailyReportMessage 发送飞书日报消息
func (s *FeishuService) SendDailyReportMessage(req *model.FeishuSendDailyReportMessageRequest) error {
	msg := &feishu.DailyReportMessage{
		Completed: req.Completed,
		Review:    req.Review,
	}

	cfg := config.Get().Feishu.DailyReport
	data := feishu.CreateInteractiveMessageReq[feishu.DailyReportMessage](
		cfg.TemplateId,
		feishu.ReceiveIdTypeChatID,
		cfg.GroupId,
		msg,
	)

	_, err := feishu.SendMessage(context.Background(), data)
	if err != nil {
		log.Error().Err(err).Msg("发送飞书日报消息失败")
		return err
	}
	return nil
}
```

- [ ] **Step 2: 编译校验**

```bash
cd /Users/liasica/projects/liasica/orbit && go build ./app/service/...
```
Expected: 无错误。

- [ ] **Step 3: Commit**

```bash
git add app/service/feishu.go
git commit -m "feat: 新增飞书日报消息发送方法"
```

---

## Task 7: 云效 `ListChangedWorkitems` 封装

**Files:**
- Modify: `integration/yunxiao/workitem.go`
- Modify: `integration/yunxiao/workitem_test.go`

- [ ] **Step 1: 扩展 `workitem.go`**

在 [integration/yunxiao/workitem.go](../../../integration/yunxiao/workitem.go) 末尾追加:

```go
// ListChangedWorkitems 列出指定时间窗口内、状态在 statusIds 范围内的工作项
// fromMs, toMs 为毫秒时间戳
func ListChangedWorkitems(
	category yc.WorkitemCategory,
	statusIds []string,
	fromMs, toMs int64,
) (items []*entity.Workitem, err error) {
	if len(statusIds) == 0 {
		return
	}

	conditions, err := buildListWorkitemsConditions(statusIds, fromMs, toMs)
	if err != nil {
		return nil, fmt.Errorf("构造查询条件失败: %w", err)
	}

	var nextToken string
	for {
		req := (&devops.ListWorkitemsRequest{}).
			SetCategory(category.String()).
			SetSpaceType("Project").
			SetSpaceIdentifier(instance.projectId).
			SetConditions(conditions).
			SetMaxResults("50")
		if nextToken != "" {
			req.SetNextToken(nextToken)
		}

		resp, err := instance.sdk.ListWorkitems(&instance.organizationId, req)
		if err != nil {
			return nil, fmt.Errorf("调用云效 ListWorkitems 失败: %w", err)
		}
		if resp == nil || resp.Body == nil {
			return nil, errors.New("云效 ListWorkitems 响应为空")
		}
		if resp.Body.Success != nil && !*resp.Body.Success {
			return nil, fmt.Errorf("云效 ListWorkitems 返回错误: %s", tea.StringValue(resp.Body.ErrorMsg))
		}

		for _, w := range resp.Body.Workitems {
			items = append(items, mapListedWorkitem(w))
		}

		if resp.Body.NextToken == nil || *resp.Body.NextToken == "" {
			break
		}
		nextToken = *resp.Body.NextToken
	}

	return
}

// buildListWorkitemsConditions 构造 ListWorkitems 条件 JSON
// 格式参考云效 OpenAPI 文档, 详见 spec
func buildListWorkitemsConditions(statusIds []string, fromMs, toMs int64) (string, error) {
	conditions := map[string]any{
		"conditionGroups": [][]map[string]any{
			{
				{
					"fieldIdentifier": "status",
					"className":       "status",
					"format":          "list",
					"operator":        "CONTAINS",
					"value":           statusIds,
				},
				{
					"fieldIdentifier": "gmtModified",
					"className":       "dateTime",
					"format":          "input",
					"operator":        "BETWEEN",
					"value":           []int64{fromMs, toMs},
				},
			},
		},
	}
	b, err := sonic.Marshal(conditions)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// mapListedWorkitem 把 SDK 响应中的 Workitem 子结构映射到 entity.Workitem(仅填充本功能所需字段)
func mapListedWorkitem(w *devops.ListWorkitemsResponseBodyWorkitems) *entity.Workitem {
	if w == nil {
		return nil
	}
	result := &entity.Workitem{
		ID:             tea.StringValue(w.Identifier),
		SerialNumber:   tea.StringValue(w.SerialNumber),
		Subject:        tea.StringValue(w.Subject),
		CategoryID:     yc.WorkitemCategory(tea.StringValue(w.CategoryIdentifier)),
		LogicalStatus:  tea.StringValue(w.LogicalStatus),
		UpdateStatusAt: tea.Int64Value(w.UpdateStatusAt),
		GmtCreate:      tea.Int64Value(w.GmtCreate),
		GmtModified:    tea.Int64Value(w.GmtModified),
		Status: &entity.Status{
			ID:   tea.StringValue(w.StatusIdentifier),
			Name: tea.StringValue(w.Status),
		},
	}
	return result
}
```

在文件顶部 import 块内补齐所需包(若尚未存在):

```go
import (
	"errors"
	"fmt"
	"regexp"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/bytedance/sonic"

	devops "github.com/alibabacloud-go/devops-20210625/v5/client"

	"github.com/liasica/orbit/config/yc"
	"github.com/liasica/orbit/integration/yunxiao/entity"
)
```

> **说明**: `entity.Status` 已在 `integration/yunxiao/entity/common.go` 定义,包含 `ID` / `Name` 字段,无需扩展。

- [ ] **Step 2: 写测试**

在 [integration/yunxiao/workitem_test.go](../../../integration/yunxiao/workitem_test.go) 末尾追加:

```go
func TestListChangedWorkitems(t *testing.T) {
	testSetup()

	now := time.Now()
	from := now.Add(-7 * 24 * time.Hour).UnixMilli()
	to := now.UnixMilli()

	resolvedId := yc.GetWorkflowStatus(yc.WorkitemCategoryBug, yc.WorkflowStatusResolved).Id
	require.NotEmpty(t, resolvedId, "未加载到 Resolved 状态 id, 请确认 yunxiao.yaml 已加载")

	items, err := ListChangedWorkitems(yc.WorkitemCategoryBug, []string{resolvedId}, from, to)
	require.NoError(t, err)

	for _, w := range items {
		require.NotEmpty(t, w.SerialNumber)
		require.NotEmpty(t, w.Subject)
	}
}
```

如 `time` / `require` 等 import 缺失则一并补齐。

- [ ] **Step 3: 编译通过**

```bash
cd /Users/liasica/projects/liasica/orbit && go build ./integration/yunxiao/...
```
Expected: 无错误。

- [ ] **Step 4: 跑测试(依赖真实云效环境)**

```bash
cd /Users/liasica/projects/liasica/orbit && go test ./integration/yunxiao/ -run TestListChangedWorkitems -v
```
Expected: PASS。若 `conditions` 的 `fieldIdentifier` 名称和实际云效 OpenAPI 不一致会报错,此时依据错误信息修正 `buildListWorkitemsConditions`(常见字段: `gmtModified` 或 `updateStatusAt`,实测为准)。

- [ ] **Step 5: Commit**

```bash
git add integration/yunxiao/workitem.go integration/yunxiao/workitem_test.go
git commit -m "feat: 新增云效 ListChangedWorkitems 查询封装"
```

---

## Task 8: `DailyReportService` — 状态管理 + render 辅助函数(含测试)

**Files:**
- Create: `app/service/daily_report.go`
- Create: `app/service/daily_report_test.go`

- [ ] **Step 1: 新建 `daily_report.go`,先落地骨架与纯函数**

```go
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
	"github.com/liasica/orbit/ent/dailyreportstate"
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
```

> **注意**: 导入路径 `github.com/liasica/orbit/ent/dailyreportstate` 是 ent 生成的 predicate 包,实际生成路径看 `ent/daily_report_state/*`。若生成目录是 `dailyreportstate`(ent 默认蛇形转驼峰),按该路径 import。

- [ ] **Step 2: 编译校验**

```bash
cd /Users/liasica/projects/liasica/orbit && go build ./app/service/...
```
Expected: 无错误。如果 `dailyreportstate` 包路径与实际生成不符,改成实际路径(可通过 `ls /Users/liasica/projects/liasica/orbit/ent | grep -i daily` 确认)。

- [ ] **Step 3: 写纯函数测试**

新建 `app/service/daily_report_test.go`:

```go
// Copyright (C) orbit. 2025-present.
//
// Created at 2026-04-23, by liasica

package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/liasica/orbit/integration/yunxiao/entity"
)

func TestJoinLinesEmpty(t *testing.T) {
	require.Equal(t, "今日无", joinLines(nil))
	require.Equal(t, "今日无", joinLines([]*entity.Workitem{}))
	require.Equal(t, "今日无", joinLines([]*entity.Workitem{nil}))
}

func TestFormatLine(t *testing.T) {
	w := &entity.Workitem{
		SerialNumber: "AUR-123",
		Subject:      "修复订单状态",
	}
	got := formatLine(w)
	want := "- [#AUR-123 修复订单状态](https://devops.aliyun.com/projex/bug/AUR-123)"
	require.Equal(t, want, got)
}

func TestJoinLinesMulti(t *testing.T) {
	items := []*entity.Workitem{
		{SerialNumber: "A-1", Subject: "甲"},
		{SerialNumber: "B-2", Subject: "乙"},
	}
	got := joinLines(items)
	want := "- [#A-1 甲](https://devops.aliyun.com/projex/bug/A-1)\n" +
		"- [#B-2 乙](https://devops.aliyun.com/projex/bug/B-2)"
	require.Equal(t, want, got)
}
```

- [ ] **Step 4: 跑纯函数测试**

```bash
cd /Users/liasica/projects/liasica/orbit && go test ./app/service/ -run "TestJoinLines|TestFormatLine" -v
```
Expected: 3 PASS。

- [ ] **Step 5: Commit**

```bash
git add app/service/daily_report.go app/service/daily_report_test.go
git commit -m "feat: 新增日报服务骨架与 markdown 渲染纯函数"
```

---

## Task 9: `DailyReportService` — 查询逻辑(主路径 + review 段兜底)

**Files:**
- Modify: `app/service/daily_report.go`

- [ ] **Step 1: 在 `daily_report.go` 追加查询方法**

```go
import (
	// ... 既有 imports ...
	"github.com/liasica/orbit/config/yc"
	"github.com/liasica/orbit/ent/message"
	"github.com/liasica/orbit/integration/yunxiao"
)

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

	fallback, fbErr := s.queryReviewFromMessage(from, to)
	if fbErr != nil {
		return nil, fmt.Errorf("主查询与兜底均失败: %w", err)
	}
	return fallback, nil
}

// queryByStatus 对 Bug 和 Task 分别调用 ListChangedWorkitems 并聚合
func (s *DailyReportService) queryByStatus(status yc.WorkflowStatus, from, to time.Time) ([]*entity.Workitem, error) {
	fromMs := from.UnixMilli()
	toMs := to.UnixMilli()

	var items []*entity.Workitem
	for _, category := range []yc.WorkitemCategory{yc.WorkitemCategoryBug, yc.WorkitemCategoryTask} {
		statusId := yc.GetWorkflowStatus(category, status).Id
		if statusId == "" {
			continue
		}

		sub, err := yunxiao.ListChangedWorkitems(category, []string{statusId}, fromMs, toMs)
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
```

同时在 import 块补上 `"github.com/bytedance/sonic"`。

- [ ] **Step 2: 编译校验**

```bash
cd /Users/liasica/projects/liasica/orbit && go build ./app/service/...
```
Expected: 无错误。若 `message.TypeUnderReview` 常量名不同,改用 `message.TypeUnderReview`(查看 `ent/message/message.go` 确认)。

- [ ] **Step 3: Commit**

```bash
git add app/service/daily_report.go
git commit -m "feat: 日报服务新增云效查询与本地兜底逻辑"
```

---

## Task 10: `DailyReportService.Run` 入口

**Files:**
- Modify: `app/service/daily_report.go`

- [ ] **Step 1: 在 `daily_report.go` 追加 `Run`**

```go
// Run 执行一次日报: 查询 -> 渲染 -> 发送 -> 更新状态
func (s *DailyReportService) Run() {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		log.Error().Err(err).Msg("日报加载时区失败, 跳过本次运行")
		return
	}
	now := time.Now().In(loc)

	state, err := s.loadOrInitState()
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

	completed, completedErr := s.queryCompleted(from, to)
	review, reviewErr := s.queryReview(from, to)

	log.Info().
		Int("completed", len(completed)).
		Int("review", len(review)).
		Msg("日报查询完成")

	completedText := s.renderCompleted(completed, completedErr)
	reviewText := s.renderReview(review, reviewErr)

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
```

在 import 块补上 `"github.com/liasica/orbit/app/model"`。

- [ ] **Step 2: 编译校验**

```bash
cd /Users/liasica/projects/liasica/orbit && go build ./app/service/...
```
Expected: 无错误。

- [ ] **Step 3: 写 isSameDate 单测**

在 `app/service/daily_report_test.go` 末尾追加:

```go
func TestIsSameDate(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Shanghai")
	a := time.Date(2026, 4, 23, 23, 59, 0, 0, loc)
	b := time.Date(2026, 4, 23, 0, 0, 0, 0, loc)
	c := time.Date(2026, 4, 24, 0, 0, 0, 0, loc)
	require.True(t, isSameDate(a, b))
	require.False(t, isSameDate(a, c))
}
```

补充 import: `"time"`。

- [ ] **Step 4: 跑测试**

```bash
cd /Users/liasica/projects/liasica/orbit && go test ./app/service/ -run TestIsSameDate -v
```
Expected: PASS。

- [ ] **Step 5: Commit**

```bash
git add app/service/daily_report.go app/service/daily_report_test.go
git commit -m "feat: 实现日报 Run 主流程与幂等校验"
```

---

## Task 11: 改造 `app/cron/cron.go` 为 `robfig/cron/v3`

**Files:**
- Modify: `app/cron/cron.go`
- Modify(测试): `app/cron/cron_test.go`(新建)

- [ ] **Step 1: 全量重写 `cron.go`**

```go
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
```

- [ ] **Step 2: 编译校验**

```bash
cd /Users/liasica/projects/liasica/orbit && go build ./...
```
Expected: 无错误。

- [ ] **Step 3: 写 `buildDailyReportSpec` 单测**

新建 `app/cron/cron_test.go`:

```go
// Copyright (C) orbit. 2025-present.
//
// Created at 2026-04-23, by liasica

package cron

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuildDailyReportSpec(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"20:00", "0 20 * * *"},
		{"09:05", "5 9 * * *"},
		{"00:00", "0 0 * * *"},
		{"", ""},
		{"not-a-time", ""},
		{"20:00:00", ""},
	}
	for _, c := range cases {
		got := buildDailyReportSpec(c.in)
		require.Equal(t, c.want, got, "input=%q", c.in)
	}
}
```

- [ ] **Step 4: 跑测试**

```bash
cd /Users/liasica/projects/liasica/orbit && go test ./app/cron/ -v
```
Expected: PASS。

- [ ] **Step 5: Commit**

```bash
git add app/cron/cron.go app/cron/cron_test.go
git commit -m "refactor: 定时任务改用 robfig/cron 并挂载日报任务"
```

---

## Task 12: 集成测试 — 端到端触发一次日报

**Files:**
- Modify: `app/service/daily_report_test.go`

- [ ] **Step 1: 追加端到端测试**

在 `daily_report_test.go` 末尾追加:

```go
// 需要真实配置 + 真实数据库 + 真实云效 + 真实飞书群
// 执行: go test ./app/service/ -run TestDailyReportRunEndToEnd -v
func TestDailyReportRunEndToEnd(t *testing.T) {
	testSetup()

	NewDailyReport().Run()
}
```

- [ ] **Step 2: 跑端到端测试(手动观察飞书群)**

```bash
cd /Users/liasica/projects/liasica/orbit && go test ./app/service/ -run TestDailyReportRunEndToEnd -v
```

Expected:
- 测试通过
- 日报群有新卡片
- `daily_report_state` 表出现 1 行,`last_sent_at` 被填充
- 日志含 `日报发送成功`

如果失败,按日志定位:云效条件字段名错 → 回到 Task 7 Step 5 调整;飞书模板参数错 → 查看 feishu 返回 error 消息。

- [ ] **Step 3: Commit**

```bash
git add app/service/daily_report_test.go
git commit -m "test: 新增日报端到端集成测试"
```

---

## Task 13: 最终联调与 gclint 检查

**Files:**
- 无文件修改,仅校验

- [ ] **Step 1: 全量编译**

```bash
cd /Users/liasica/projects/liasica/orbit && go build ./...
```
Expected: 无错误。

- [ ] **Step 2: 跑非端到端测试**

```bash
cd /Users/liasica/projects/liasica/orbit && go test ./app/cron/ ./app/service/ -run "TestJoinLines|TestFormatLine|TestIsSameDate|TestBuildDailyReportSpec" -v
```
Expected: 全部 PASS。

- [ ] **Step 3: gclint(若本地可用)**

```bash
/usr/local/bin/gclint run --config .golangci.yml --new-from-rev=HEAD~1 --timeout=10m
```
Expected: 无新增 issue。如本地无此二进制,跳过,以 CI 为准。

- [ ] **Step 4: 审视配置**

确认 `configs/config.yaml` 的 `feishu.dailyReport` 字段齐全(`groupId`/`templateId`/`msgType`/`time`),且 `time` 为 `HH:MM` 格式。

---

## 验收标准

- [x] `go build ./...` 无错
- [x] `go test` 所有非端到端用例通过
- [x] 端到端 `TestDailyReportRunEndToEnd` 在真实环境触发一次日报消息,飞书日报群收到卡片
- [x] `daily_report_state` 表记录 `last_sent_at`
- [x] `cron.go` 不再使用 `time.NewTicker`,改为 `robfig/cron/v3`

## 不在本计划范围

- HTTP/CLI 手动触发日报接口
- 日报消息入 `ent.Message` 表
- 并发拉取 `GetWorkitem`
- 仓库名展示 / Bug-Task 分段
- 跨进程重启补发
