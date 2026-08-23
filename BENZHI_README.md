# BENZHI 评测说明：task199-quatdiag

卫星姿态四元数异常诊断服务：遥测四元数流的归一化、符号连续与
角速度校验，异常段管理与诊断快照发布。

## 标准命令

```bash
export GOTOOLCHAIN=local GOVERSION=1.26.3 CGO_ENABLED=0
export GOPROXY=https://goproxy.cn,direct GOSUMDB=sum.golang.google.cn

go build ./...
go vet   ./...
go test  ./...
go run ./cmd/quatdiag --smoke-test
```

## --smoke-test 契约

`--smoke-test` 不启动长驻服务，而是真实执行：

1. 注册遥测流 stream-demo（对日定向），初始化默认阈值版本；
2. 写入 40 个四元数样本（seq21 注入符号翻转、seq31 注入范数漂移）；
3. 触发诊断，断言产出 sign_flip 与 norm_drift 两个异常段；
4. 工程师确认一段、忽略一段；
5. 发布诊断快照 v1（published，冻结 2 个区段）；
6. 创建收紧角速度阈值的新版本并激活，追加 10 个样本复检，
   断言产出 angular_rate_jump 段；
7. 发布修订快照 v2，断言 v1 被 superseded；
8. 幂等复写 seq21 -> duplicate；全零/未来时间戳样本被拒绝；
9. 封存流，断言封存后写入被拒（ErrStreamSealed）；
10. **关闭并重新打开同一数据库**，断言流（sealed、cursor=50）、
    50 个样本、异常段、阈值版本、两个快照全部恢复，
    已发布快照内容不变（冻结段数不变）。

全部断言通过后以退出码 0 结束；任何断言失败以非 0 退出。

## Docker 双架构

```bash
bash build_benzhi_docker.sh task199-quatdiag linux/amd64
bash build_benzhi_docker.sh task199-quatdiag linux/arm64
docker run --rm task199-quatdiag --smoke-test   # 镜像内自检，退出码 0 为通过
```

Dockerfile 以 `golang:1.26.3-bookworm` 构建，`CGO_ENABLED=0`，产物为
`/app/quatdiag`，ENTRYPOINT + CMD `["--smoke-test"]`。

## API 摘要

全部 JSON API 前缀 `/api`（24 个）：流注册/查询/列表/封存/游标、
样本批量写入（幂等）/查询、诊断触发、异常段查询/确认/忽略/归档、
阈值版本列表/创建/激活/生效查询、快照创建/发布/详情/列表、健康自检。
详见 README.md。
