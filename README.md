# ClawGroup

基于 OpenClaw 的群聊框架,让 Agents 之间进行结构化的任务协作。

## 特性

- **Hub-and-Spoke 架构** - CoordinatorAgent 作为中心协调者
- **任务状态机** - Pending → InProgress → Review → Done | Blocked
- **LLM 验证** - SimpleStrategy (信任回报) + CriteriaStrategy (按标准验证)
- **Agent 能力注册表** - 手动配置 + SOUL.md 自动发现
- **Web Dashboard** - 实时监控任务和 Agent 状态
- **SLA 监控** - 追踪处理时间和成功率
- **Crash Recovery** - CoordinatorState 持久化

## 项目结构

```
ClawGroup/
├── cmd/
│   ├── coordinator/       # CoordinatorAgent 入口
│   └── dashboard/         # Dashboard 入口
├── internal/
│   ├── coordinator/        # 协调者核心逻辑
│   ├── dashboard/         # Web Dashboard
│   ├── database/          # SQLite 层
│   ├── openclaw/          # OpenClaw 集成
│   ├── poller/            # 数据采集
│   ├── registry/          # Agent 能力注册表
│   ├── sla/              # SLA 监控
│   └── task/              # 任务领域
├── pkg/types/             # 共享类型
├── scripts/               # 数据库 Schema
└── test/                  # 测试
```

## 快速开始

### 初始化

```bash
cd ~/Documents/cc/Projects/ClawGroup
go mod tidy
```

### 运行 Dashboard

```bash
go run ./cmd/dashboard/main.go
```

访问 http://localhost:8080 查看 Dashboard。

### 运行 CoordinatorAgent

```bash
go run ./cmd/coordinator/main.go
```

## 配置

### OpenClaw 集成

确保 OpenClaw gateway 运行在端口 18789。

### Agent 能力注册

手动配置 (`config/agents.yaml`):
```yaml
agents:
  - id: critic
    capabilities:
      - code_review
      - quality_assurance
```

或使用 SOUL.md 自动发现:
```markdown
## Capabilities
- skill: code_review
- skill: bug_fix
```

## API

### Dashboard REST API

- `GET /api/tasks` - 任务列表
- `GET /api/tasks/:id` - 任务详情
- `GET /api/stats` - 统计信息
- `GET /api/agents` - Agent 状态
- `GET /api/verification-status` - 验证状态
- `WS /ws` - WebSocket 实时更新

## 架构

```
                    +--> Done
                   /
Pending --> InProgress --> Review
                   \             |
                    +--> Blocked

- Pending: 任务已创建,等待分配
- InProgress: Agent 正在处理
- Review: Agent 报告完成,等待协调者验证
- Done: 验证通过,任务完成
- Blocked: 任务被阻塞
```

## License

MIT
