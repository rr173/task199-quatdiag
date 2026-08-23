# task199-quatdiag 卫星姿态四元数异常诊断服务

纯后端 Go 服务：接收带源序号的四元数遥测样本流，按姿态模式执行
单位范数、符号连续（四元数双覆盖）与角速度上限校验，输出可解释的
异常段；工程师可确认/忽略/归档异常段并发布诊断快照。SQLite 持久化，
重启后从游标继续诊断，已发布快照不被后到样本覆盖。

## 标准命令

```bash
export GOTOOLCHAIN=local GOVERSION=1.26.3 CGO_ENABLED=0
export GOPROXY=https://goproxy.cn,direct GOSUMDB=sum.golang.google.cn

go build ./...
go vet   ./...
go test  ./...
go run ./cmd/quatdiag --smoke-test   # 端到端自检，退出码 0 为通过
go run ./cmd/quatdiag --addr :8080 --db quatdiag.db   # 启动服务
```

## 业务闭环

1. 注册遥测流（姿态模式决定默认阈值）并激活默认阈值版本；
2. 批量写入四元数样本（幂等、同源序号冲突拒绝、全零/未来时间戳拒绝）；
3. 触发诊断：按源序号排序 -> 范数校验 -> 符号连续校验 -> 角速度估计 ->
   异常样本聚合成异常段（归一化漂移/符号翻转/角速度跳变/时间戳错序）；
4. 工程师复核：确认 / 忽略 / 归档异常段；
5. 发布诊断快照（草稿 -> 发布 -> 替代），已发布快照不可变。

## 持久化与重启恢复

- SQLite（纯 Go 驱动 modernc.org/sqlite，CGO 无关）单文件持久化：
  `streams`（含排序游标）、`samples`、`anomaly_segments`、
  `threshold_versions`（唯一 active）、`snapshots`（冻结区段 JSON）。
- 诊断游标存于 `streams.cursor_seq`：重启后从游标继续处理未诊断样本；
  同源序号幂等；已发布快照不被后到样本覆盖，新结论通过修订快照表达。

## API 摘要（24 个，前缀 /api）

| 能力 | 入口 | 实现链 |
| --- | --- | --- |
| 自检 | GET /api/health | httpapi/health_handler.go -> store ping |
| 流注册 | POST /api/streams | httpapi/stream_handler.go -> service.RegisterStream -> threshold 初始化 |
| 流查询/列表 | GET /api/streams[/{id}] | stream_handler -> service -> store/stream_store |
| 流封存 | POST /api/streams/{id}/seal | stream_handler -> service.SealStream |
| 样本写入 | POST /api/streams/{id}/samples | sample_handler -> service.IngestSamples -> ingest/receiver |
| 样本查询 | GET /api/streams/{id}/samples[/{seq}] | sample_handler -> service -> store/sample_store |
| 诊断游标 | GET /api/streams/{id}/cursor | sample_handler -> service.GetCursor |
| 触发诊断 | POST /api/streams/{id}/diagnose | sample_handler -> service.Diagnose -> attitude/anomaly |
| 异常查询 | GET /api/anomalies[/{id}] | anomaly_handler -> service -> store/anomaly_store |
| 异常复核 | POST /api/anomalies/{id}/{confirm,ignore,archive} | anomaly_handler -> anomaly/lifecycle |
| 阈值列表 | GET /api/thresholds[/active] | threshold_handler -> threshold/version |
| 阈值创建 | POST /api/thresholds | threshold_handler -> service.CreateThreshold |
| 阈值激活 | POST /api/thresholds/{id}/activate | threshold_handler -> store.ActivateThreshold |
| 快照列表 | GET /api/snapshots | snapshot_handler -> snapshot/publish |
| 快照创建 | POST /api/snapshots | snapshot_handler -> snapshot/snapshotter |
| 快照详情 | GET /api/snapshots/{id} | snapshot_handler -> store/snapshot_store |
| 快照发布 | POST /api/snapshots/{id}/publish | snapshot_handler -> snapshot/publish |

## 目录结构

```
env/
├── cmd/quatdiag/main.go            入口（--addr/--db/--smoke-test）
├── internal/model/                 领域实体与状态机
├── internal/store/                 SQLite 建表迁移与 CRUD
├── internal/quaternion/            四元数数学原语（范数/符号/角速度）
├── internal/ingest/                接收模块（幂等、游标、缺口、按流锁）
├── internal/attitude/              姿态校验（三段校验）
├── internal/anomaly/               异常区段聚合与生命周期
├── internal/threshold/             阈值版本与策略派生
├── internal/snapshot/              诊断快照冻结/发布/替代
├── internal/service/               编排层
├── internal/httpapi/               HTTP 层（24 API）
└── component-versions.json         组件版本锁（go 1.26.3 / sqlite 3.46.1）
```

## 组件版本

- Go 1.26.3（GOTOOLCHAIN=local，不下载切换版本）
- modernc.org/sqlite v1.52.0（SQLite 3.46.1，纯 Go 驱动，CGO_ENABLED=0）
- 详见 `component-versions.json`
