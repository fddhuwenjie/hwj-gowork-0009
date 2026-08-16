# 无损检测探头校准服务

一个基于 Go 标准库实现的 HTTP JSON 服务，用于管理无损检测探头的登记、校准、检测任务分配与完成。服务使用内存存储，支持可注入时钟，便于测试。

## 功能特性

- 探头登记与查询
- 校准记录登记
- 检测任务登记
- 探头自动分配（仅分配最近一次校准合格且在有效期内的空闲探头）
- 任务完成并释放探头
- 按型号查询可用探头
- 标准库 HTTP 接口，无外部依赖
- 可注入时钟，便于单元测试

## 快速开始

### 构建与运行

```bash
go build ./...
./probe-calibration
```

默认服务监听在 `:8080`。

### 接口示例

#### 登记探头

```bash
curl -X POST http://localhost:8080/probes \
  -H "Content-Type: application/json" \
  -d '{"id":"probe-1","model":"A123"}'
```

#### 登记校准记录

```bash
curl -X POST http://localhost:8080/calibrations \
  -H "Content-Type: application/json" \
  -d '{"id":"cal-1","probe_id":"probe-1","qualified":true,"valid_until":"2025-12-31T00:00:00Z"}'
```

#### 登记检测任务

```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"id":"task-1","probe_model":"A123"}'
```

#### 分配探头给任务

```bash
curl -X POST http://localhost:8080/tasks/task-1/assign
```

#### 完成任务

```bash
curl -X POST http://localhost:8080/tasks/task-1/complete
```

#### 按型号查询可用探头

```bash
curl "http://localhost:8080/probes?model=A123"
```

## 目录结构

```
.
├── cmd/server/          # 服务入口
├── internal/model/      # 领域模型
├── internal/storage/    # 内存存储
├── internal/service/    # 业务逻辑
├── internal/httpapi/    # HTTP 接口
├── docs/                # 文档
├── go.mod
└── README.md
```

## 测试与验证

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## 容器部署

请参考 `docs/deploy.md` 了解使用 Docker 和 BENZHI 容器部署的详细信息。
