# 飞书日报功能设计

- 创建日期: 2026-04-23
- 状态: 已确认,待实施

## 背景与目标

orbit 当前通过 webhook 实时向飞书 devops 群推送云效工作项状态变化(待审查/已审查)消息。缺少**日维度汇总**,无法一目了然地看到当天哪些任务推进到了"待审查"或"已解决"。

本功能在现有基础上新增一条每日定时日报:

- 每日固定时间(`configs/config.yaml` 中 `feishu.dailyReport.time`)触发
- 查询云效当天变更到 **已解决 (resolved)** 或 **待审查 (underReview)** 状态的工作项
- 以飞书卡片消息形式发送到独立的日报群(`feishu.dailyReport.groupId`)

## 配置现状

`configs/config.yaml` 中 `feishu.dailyReport` 已落位:

```yaml
feishu:
  dailyReport:
    groupId: oc_679c34ea157432c91fe7f2442f3fb393
    templateId: AAqeX6f9pcDK8
    msgType: interactive
    time: 20:00
```

Go 侧 `config.Feishu` 结构体尚未包含 `DailyReport` 字段,需补齐。

## 需求澄清结论

| 问题 | 结论 |
|---|---|
| 数据源 | 云效 `ListWorkitems` API 为主,`ent.Message` 做兜底 |
| 时间窗口 | 上次日报发送时刻 → 本次触发时刻;首次运行从"今日 00:00 Asia/Shanghai"起算 |
| 时区 | 固定 `Asia/Shanghai` |
| 模板变量 | `completed` / `review` 两个字符串,markdown 列表形式 |
| 行格式 | `- [#编号 标题](devops链接)`,标题作 markdown 链接跳转云效 |
| 零条目 | 仍然发送,对应段展示 `今日无` |
| 定时机制 | 引入 `robfig/cron/v3`,现有 10 分钟 ticker 一并迁移 |
| 上次发送时间存储 | 新建 `ent` 表 `daily_report_state` |

## 总体架构

```
cron (robfig/cron/v3) ─(每日 HH:MM 触发)─►
    DailyReportService.Run()
        │
        ├─ 读取 ent.DailyReportState.LastSentAt (空则回退到今天 00:00 Asia/Shanghai)
        │
        ├─ 主数据源: integration/yunxiao.ListChangedWorkitems(category, statusIds, fromMs, toMs)
        │   失败降级: ent.Message (仅 review 段)
        │
        ├─ 组装 markdown: completed / review 两段
        │
        ├─ service.FeishuService.SendDailyReportMessage(req)
        │   └─ integration/feishu.CreateInteractiveMessageReq + SendMessage
        │
        └─ 发送成功后更新 ent.DailyReportState.LastSentAt = now
```

现有 `app/cron/cron.go` 的 10 分钟 ticker 一并改造为 robfig/cron 表达式 `*/10 * * * *`,与日报共用同一个 `cron.Cron` 实例。

## 文件改动清单

### 新增

- `app/service/daily_report.go` — `DailyReportService` 核心流程
- `app/service/daily_report_test.go` — 集成测试
- `ent/schema/daily_report_state.go` — 持久化"上次发送时间"
- `docs/superpowers/specs/2026-04-23-feishu-daily-report-design.md` — 本文档

### 修改

- `config/config.go` — `Feishu` 增加 `DailyReport FeishuDailyReport`
- `app/cron/cron.go` — 改造为 `robfig/cron/v3` 调度
- `app/service/feishu.go` — 新增 `SendDailyReportMessage`
- `app/model/feishu.go` — 新增 `FeishuSendDailyReportMessageRequest`
- `integration/feishu/message.go` — 新增 `DailyReportMessage` 模板变量结构
- `integration/yunxiao/workitem.go` — 新增 `ListChangedWorkitems`
- `integration/yunxiao/workitem_test.go` — 扩展 `TestListChangedWorkitems`
- `go.mod` / `go.sum` — 新增 `github.com/robfig/cron/v3`

## 数据模型

### 配置结构

`config/config.go`:

```go
type Feishu struct {
    // ...原有字段保持不变...
    DailyReport FeishuDailyReport `json:"dailyReport,omitempty"`
}

// FeishuDailyReport 日报配置
type FeishuDailyReport struct {
    GroupId    string `json:"groupId,omitempty"`
    TemplateId string `json:"templateId,omitempty"`
    MsgType    string `json:"msgType,omitempty"`
    Time       string `json:"time,omitempty"` // HH:MM (Asia/Shanghai)
}
```

### ent schema

`ent/schema/daily_report_state.go`:

```go
type DailyReportState struct { ent.Schema }

func (DailyReportState) Annotations() []schema.Annotation {
    return []schema.Annotation{
        entsql.Annotation{Table: "daily_report_state"},
        entsql.WithComments(true),
    }
}

func (DailyReportState) Fields() []ent.Field {
    return []ent.Field{
        field.Time("last_sent_at").Optional().Nillable().Comment("上一次日报发送时间"),
        field.Time("created_at").Default(time.Now).Immutable(),
        field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
    }
}
```

表中永远只有 0 或 1 行,`Run()` 启动时如无行则插入空行。读取时 `First(ctx)` 取唯一一行,写入时 `UpdateOne` 该行。

### 飞书模板变量

`integration/feishu/message.go`:

```go
// DailyReportMessage 日报消息模板变量
// https://open.feishu.cn/cardkit/editor?cardId=AAqeX6f9pcDK8
type DailyReportMessage struct {
    Completed string `json:"completed,omitempty"` // markdown 列表,已解决
    Review    string `json:"review,omitempty"`    // markdown 列表,待审查
}
```

### Service 入参

`app/model/feishu.go`:

```go
type FeishuSendDailyReportMessageRequest struct {
    Completed string
    Review    string
}
```

## 查询流程

### 主路径: `ListChangedWorkitems`

`integration/yunxiao/workitem.go` 新增:

```go
// ListChangedWorkitems 列出指定时间窗口内、状态在 statusIds 范围内的工作项
// fromMs, toMs 均为毫秒时间戳
func ListChangedWorkitems(
    category yc.WorkitemCategory,
    statusIds []string,
    fromMs, toMs int64,
) (items []*entity.Workitem, err error)
```

实现要点:

1. 使用 `instance.sdk.ListWorkitems`,`Conditions` 为 JSON 字符串,包含两个过滤项:
   - `status` ∈ `statusIds`
   - `updateStatusAt` BETWEEN `fromMs` AND `toMs`
2. `SpaceType="Project"`,`SpaceIdentifier=instance.projectId`,`Category=category.String()`。
3. 按 `nextToken` 分页,`maxResults=50`,聚合到全量。
4. SDK 响应类型为 `[]*ListWorkitemsResponseBodyWorkitems`,内部映射成 `[]*entity.Workitem`(仅需 `SerialNumber`、`Subject`、`UpdateStatusAt`、`Status` 等字段,**不再二次调用 `GetWorkitem`**,因行格式不含仓库名,字段已足够)。
5. 上层对 `Bug` 和 `Task` 两个 category 分别调用并合并。

**条件 JSON 的准确 `fieldIdentifier`**(`status` / `updateStatusAt` 等)以云效 OpenAPI 文档与实测为准,实施阶段在 `TestListChangedWorkitems` 里验证。

### 兜底路径: `ent.Message`

仅当 `ListChangedWorkitems` 返回 error 时启用,且**只服务 review 段**。

- review 兜底: `message.TypeEQ(TypeUnderReview)` AND `message.CreatedAtGTE(from)` AND `LTE(to)`
- completed 兜底: **不启用**。原因:`hookActionWorkitemReviewed` 仅 `SetType(TypeReviewed)`,未更新 `created_at`,窗口判断不准。completed 段 API 失败时展示"已解决数据获取失败"。

### 时间窗口

```go
loc, _ := time.LoadLocation("Asia/Shanghai")
now := time.Now().In(loc)

state := loadState()
var from time.Time
if state.LastSentAt != nil {
    from = state.LastSentAt.In(loc)
} else {
    from = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
}
to := now
```

## 消息组装

### 行格式

```go
const devopsURLFormat = "https://devops.aliyun.com/projex/bug/%s"

func formatLine(w *entity.Workitem) string {
    url := fmt.Sprintf(devopsURLFormat, w.SerialNumber)
    return fmt.Sprintf("- [#%s %s](%s)", w.SerialNumber, w.Subject, url)
}
```

不分 Bug/Task,两段内部按 `UpdateStatusAt` 倒序。

### 零条目

```go
func joinLines(items []*entity.Workitem) string {
    if len(items) == 0 {
        return "今日无"
    }
    lines := make([]string, len(items))
    for i, w := range items {
        lines[i] = formatLine(w)
    }
    return strings.Join(lines, "\n")
}
```

### 失败占位

- completed API 失败 → `Completed = "已解决数据获取失败"`
- review API 失败且兜底也失败 → `Review = "待审查数据获取失败"`

## 发送

`app/service/feishu.go` 新增:

```go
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

**日报消息不入 `ent.Message` 表**。日报为单向通知,无 patch 场景。

## 调度

### 改造后的 `app/cron/cron.go`

```go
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

func Run() {
    loc, err := time.LoadLocation("Asia/Shanghai")
    if err != nil {
        log.Fatal().Err(err).Msg("加载时区失败")
    }

    c := robcron.New(robcron.WithLocation(loc))

    // 10 分钟任务
    if _, err = c.AddFunc("*/10 * * * *", runEvery10Min); err != nil {
        log.Fatal().Err(err).Msg("注册 10 分钟定时任务失败")
    }

    // 日报任务
    if spec := buildDailyReportSpec(config.Get().Feishu.DailyReport.Time); spec != "" {
        if _, err = c.AddFunc(spec, func() { service.NewDailyReport().Run() }); err != nil {
            log.Fatal().Err(err).Msg("注册日报定时任务失败")
        }
        log.Info().Msgf("日报定时任务已注册: %s (Asia/Shanghai)", spec)
    }

    c.Start()
    log.Info().Msg("定时任务服务已启动")

    select {} // 阻塞
}

func runEvery10Min() {
    now := time.Now()
    log.Info().Msg("正在执行 10 分钟定时任务...")

    service.NewGitlab().StoreProjects()
    service.NewYunxiao().UpdateRepositoryField()
    service.NewUser().Sync()

    log.Info().Msgf("10 分钟定时任务执行完毕,耗时 %s", time.Since(now))
}

// buildDailyReportSpec 将 "HH:MM" 转为 cron 表达式 "M H * * *";为空或非法则返回 ""
func buildDailyReportSpec(hhmm string) string {
    parts := strings.Split(hhmm, ":")
    if len(parts) != 2 {
        log.Warn().Str("time", hhmm).Msg("日报时间格式非法,跳过注册")
        return ""
    }
    return fmt.Sprintf("%s %s * * *", parts[1], parts[0])
}
```

### `DailyReportService.Run()` 流程

```go
func (s *DailyReportService) Run() {
    loc, _ := time.LoadLocation("Asia/Shanghai")
    now := time.Now().In(loc)

    state, err := s.loadOrInitState()
    if err != nil {
        log.Error().Err(err).Msg("加载日报状态失败")
        return
    }

    from := s.resolveFrom(state, now, loc)
    to := now

    log.Info().Time("from", from).Time("to", to).Msg("日报 Run 开始")

    completed, completedErr := s.queryCompleted(from, to)
    review, reviewErr := s.queryReview(from, to)

    completedText := s.renderCompleted(completed, completedErr)
    reviewText := s.renderReview(review, reviewErr, from, to)

    if err := service.NewFeishu().SendDailyReportMessage(&model.FeishuSendDailyReportMessageRequest{
        Completed: completedText,
        Review:    reviewText,
    }); err != nil {
        // 不更新 LastSentAt,下一轮自然补发
        return
    }

    if err := s.saveLastSentAt(to); err != nil {
        log.Error().Err(err).Msg("更新日报发送时间失败")
    }
}
```

### 防重复与异常

- cron 表达式精确到分钟,同日不会重复触发
- 额外保险: `Run()` 入口校验 `state.LastSentAt` 是否为今天且 ≥ 配置 time,是则跳过
- 发送失败不更新 `LastSentAt`: 下一次触发(次日同一时刻)`from` 回退到前一天 `LastSentAt`,窗口扩大,漏发追回
- 进程重启: cron 是进程内调度,不持久化;存活期内按时触发,跨重启不补发

## 错误处理矩阵

| 场景 | 行为 |
|---|---|
| 云效 `ListWorkitems` 失败(completed) | 文案"已解决数据获取失败",不阻塞 review |
| 云效 `ListWorkitems` 失败(review) | 降级 `ent.Message` 按 `created_at` 过滤;双失败时文案"待审查数据获取失败" |
| 飞书 `SendMessage` 失败 | `log.Error` + **不更新 LastSentAt** |
| `ent.DailyReportState` 读写失败 | `log.Error`,`Run()` 整体中止 |

## 日志

统一使用项目既有 `zerolog`,关键节点:

- `日报 Run 开始: from=.. to=..` (Info)
- `查询完成: completed=N, review=M` (Info)
- `日报发送成功` (Info) 或 `发送飞书日报消息失败` (Error)

## 测试策略

沿用项目集成测试风格(接真配置),不引入 mock。

### `app/service/daily_report_test.go`

| 用例 | 目的 |
|---|---|
| `TestDailyReportRun` | 端到端调用 `NewDailyReport().Run()`,肉眼观察日报群卡片 |
| `TestBuildDailyReportSpec` | `buildDailyReportSpec("20:00") == "00 20 * * *"`;非法输入返回空 |
| `TestRenderCompletedEmpty` | 零条目返回 `"今日无"` |
| `TestRenderReviewEmpty` | 同上 |
| `TestRenderLineFormat` | 单行格式 `- [#编号 标题](URL)` |
| `TestDailyReportStateRoundtrip` | 读写 `ent.DailyReportState` 符合预期 |

### `integration/yunxiao/workitem_test.go` 扩展

| 用例 | 目的 |
|---|---|
| `TestListChangedWorkitems` | 最近 24 小时窗口,验证返回工作项状态在预期集合内 |

## 数据库迁移

`ent` 代码生成:

```sh
go generate ./ent/...
```

schema 落地按项目既有约定(auto-migrate 或手写 SQL),实施阶段确认。

## 新增依赖

```
github.com/robfig/cron/v3
```

## YAGNI 清单(明确不做)

- 并发拉 `GetWorkitem`
- 手动触发日报的 HTTP 接口 / CLI 命令
- 仓库名在行中展示(用户已确认不需要)
- Bug / Task 分段展示
- 日报消息入 `ent.Message` 表
- 跨进程重启的日报补发
