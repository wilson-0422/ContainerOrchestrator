# ContainerOrchestrator - 容器编排管理平台

## 项目简介

ContainerOrchestrator 是一个基于 Go 语言开发的容器编排管理仪表盘，提供集群管理、节点监控、服务部署、弹性伸缩策略和资源使用追踪等核心功能。

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端框架 | Go + Gin |
| 前端模板 | Go html/template + Bootstrap 5 CDN |
| 图表 | Chart.js |
| 数据库 | SQLite (modernc.org/sqlite - 纯 Go) |
| 认证 | Session 基于 Cookie |

## 功能特性

- **仪表盘**：展示集群、节点、服务、部署等核心指标概览，CPU/内存使用趋势图表
- **集群管理**：创建集群、查看集群详情、资源统计
- **节点管理**：节点列表、节点详情、角色与状态管理
- **服务管理**：服务创建、服务列表、镜像与端口配置
- **部署管理**：部署版本管理、副本控制、RollingUpdate/Recreate 策略
- **弹性伸缩**：基于 CPU/内存/请求量的自动伸缩策略配置
- **资源监控**：CPU、内存、磁盘、网络使用率历史趋势

## 快速开始

### 环境要求

- Go 1.22+
- 无需额外数据库（使用 SQLite 嵌入式数据库）

### 本地运行

```bash
cd repo
go mod tidy
go run main.go
```

访问 http://localhost:8080

### 默认账号

- **用户名**：admin
- **密码**：admin123

### Docker 部署

```bash
docker build -t container-orchestrator -f ../Dockerfile .
docker run -p 8080:8080 container-orchestrator
```

## 项目结构

```
repo/
├── main.go                 # 应用入口
├── go.mod                  # Go 模块定义
├── config/
│   └── config.go           # 配置管理
├── database/
│   └── database.go         # 数据库初始化与迁移
├── models/
│   ├── user.go             # 用户模型
│   ├── cluster.go          # 集群模型
│   ├── node.go             # 节点模型
│   ├── service.go          # 服务模型
│   ├── deployment.go       # 部署模型
│   ├── scaling_policy.go   # 弹性伸缩策略模型
│   └── resource_metric.go  # 资源指标模型
├── handlers/
│   ├── auth_handler.go     # 认证处理器
│   ├── cluster_handler.go  # 集群处理器
│   ├── node_handler.go     # 节点处理器
│   ├── service_handler.go  # 服务处理器
│   ├── deployment_handler.go # 部署处理器
│   ├── scaling_handler.go  # 弹性伸缩处理器
│   ├── metric_handler.go   # 指标处理器
│   └── dashboard_handler.go # 仪表盘处理器
├── services/
│   ├── auth_service.go     # 认证服务
│   ├── cluster_service.go  # 集群服务
│   ├── node_service.go     # 节点服务
│   ├── service_service.go  # 服务服务
│   ├── deployment_service.go # 部署服务
│   ├── scaling_service.go  # 弹性伸缩服务
│   └── metric_service.go   # 指标服务
├── middleware/
│   ├── auth.go             # 认证中间件
│   └── logger.go           # 日志中间件
├── seed/
│   └── seed.go             # 种子数据
├── templates/              # HTML 模板
│   ├── layout.html         # 布局模板
│   ├── login.html          # 登录页
│   ├── dashboard.html      # 仪表盘
│   ├── error.html          # 错误页
│   ├── clusters/           # 集群页面
│   ├── nodes/              # 节点页面
│   ├── services/           # 服务页面
│   ├── deployments/        # 部署页面
│   ├── scaling/            # 弹性伸缩页面
│   └── metrics/            # 监控页面
└── static/
    ├── css/style.css       # 自定义样式
    └── js/
        ├── main.js         # 通用 JS
        └── charts.js       # 图表 JS
```

## 环境变量

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| SERVER_PORT | 服务端口 | 8080 |
| DB_PATH | 数据库文件路径 | ./data/orchestrator.db |
| SESSION_KEY | Session 密钥 | 内置默认值 |

## License

MIT