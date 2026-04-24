# Orbit

极光出行内部协作工具, 打通 GitLab、云效、飞书三方, 以 Webhook 接收事件, 以飞书消息卡片触达人, 以定时任务同步基础数据与生成日报。

## 功能特性

- **GitLab Webhook**: 接收 MR / Push / Job 事件, 与云效工作项联动
- **云效 Webhook**: 接收工作项状态流转事件, 回写飞书卡片
- **飞书消息卡片**: APK 测试发包通知、待审查 / 已审查卡片、新工作通知、日报
- **日报**: 每日定时查询当日状态变更为"已解决"与"待审查"的工作项, 发送到日报群
- **定时同步**: 每 10 分钟同步 GitLab 仓库、云效字段、用户列表
- **CLI 指令**: 手动触发用户同步、云效配置更新等脚本化操作

## 技术栈

- Go 1.25
- [echo](https://github.com/labstack/echo) — HTTP 框架
- [ent](https://entgo.io/) — ORM, 数据库使用 PostgreSQL
- [robfig/cron/v3](https://github.com/robfig/cron) — 定时调度
- [larksuite/oapi-sdk-go](https://github.com/larksuite/oapi-sdk-go) — 飞书 OpenAPI
- [alibabacloud-go/devops](https://github.com/alibabacloud-go/devops-20210625) — 云效 OpenAPI
- [cobra](https://github.com/spf13/cobra) — CLI 框架
- [zerolog](https://github.com/rs/zerolog) — 结构化日志

## 目录结构

```
.
├── app/                # 业务层
│   ├── controller.go   # HTTP 路由
│   ├── cron/           # 定时任务
│   ├── model/          # 请求体定义
│   └── service/        # 服务编排层 (feishu / gitlab / yunxiao / daily_report / user)
├── boot/               # 启动引导
├── cmd/orbit/          # 入口与 CLI 子命令
├── config/             # 配置加载 (config.yaml + yunxiao.yaml)
├── configs/            # 配置示例 / 生产配置
├── docs/superpowers/   # 功能设计文档 (specs) 与实施计划 (plans)
├── ent/                # 数据库 schema 与自动生成代码
├── integration/        # 外部集成适配层
│   ├── codeup/
│   ├── feishu/
│   ├── gitlab/
│   └── yunxiao/
├── pkg/                # 通用工具
└── tests/              # 集成测试
```

## 快速开始

### 依赖准备

- Go 1.25+
- PostgreSQL, 并在 `configs/config.yaml` 配置 `database.postgres.dsn`
- 准备 GitLab、云效、飞书的 token / appSecret

### 配置

以 `configs/config.yaml` 为模板补齐字段。核心块:

```yaml
database:
  postgres:
    dsn: "host=... user=postgres dbname=orbit password=... TimeZone=Asia/Shanghai"

gitlab:
  baseUrl: https://gitlab.example.com
  token: <personal-access-token>
  webhookSecret: <webhook-secret>

yunxiao:
  accessKeyId: ...
  accessKeySecret: ...
  organizationId: ...
  projectId: ...
  token: ...

feishu:
  appId: ...
  appSecret: ...
  devopsGroupId: oc_xxx
  dailyReport:
    groupId: oc_xxx       # 日报群 id
    templateId: AAqeX6... # 飞书卡片模板 id
    msgType: interactive
    time: "20:00"         # 日报发送时间, Asia/Shanghai
```

### 构建

```bash
make build
# 产物: build/orbit
```

### 运行

```bash
# 启动 HTTP 服务 + 定时任务
./build/orbit server run --config ./configs/config.yaml --address 0.0.0.0:80

# 更新云效配置 (工作项类型、工作流状态 id 等)
./build/orbit yunxiao configure

# 更新云效字段配置
./build/orbit yunxiao field

# 同步飞书用户到本地
./build/orbit user sync
```

### Docker

```bash
docker build -t orbit:latest .
docker compose up -d
```

## 测试

```bash
# 单元测试 (纯函数)
go test ./app/cron/ ./app/service/ -run "TestJoinLines|TestFormatLine|TestIsSameDate|TestBuildDailyReportSpec" -v

# 集成测试 (需要真实配置 + 数据库 + 外部服务)
go test ./integration/yunxiao/ -run TestListChangedWorkitems -v
go test ./app/service/ -run TestDailyReportRunEndToEnd -v
```

## 代码规范

- 提交信息遵循 [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/)
- 注释默认使用中文, 结尾不加 `.` 或 `。`
- 根目录含 `.golangci.yml` 时提交前需运行 `gclint run --config .golangci.yml --new-from-rev=HEAD~1 --timeout=10m`
