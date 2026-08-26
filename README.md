# 数据血缘与影响范围分析服务（项目23）

纯Go实现的数据血缘图服务，对应提示词第3项。它接收数据集、字段、处理作业和上下游依赖，维护可版本化的血缘边，并提供影响范围、断链质量和图结构分析接口。

## 能力

- 命名空间、数据集、字段和处理作业的创建、查询与列表过滤。
- `POST /v1/lineage/batches`批量导入血缘边；导入由异步worker索引，支持`Idempotency-Key`重放和非法端点拒绝。
- 下游/上游有限深度遍历、分页、环检测、孤立节点、拓扑层、连通分量和图质量摘要。
- 版本化快照、按来源/版本/端点过滤边，字段级边支持独立节点类型。
- 内存适配器默认零外部依赖启动；仓储、时钟、ID、队列等均为接口边界，便于替换数据库和消息队列。

## 目录

```text
cmd/lineage-api              服务入口
internal/domain              实体、错误、图算法和仓储接口
internal/application         用例、导入、遍历和质量分析
internal/adapter/http        REST路由、中间件和JSON错误协议
internal/adapter/ingest      JSONL导入解析器
internal/infrastructure      内存仓储、配置、日志、指标、worker
api/openapi.yaml             OpenAPI 3.0文档
configs/config.yaml          YAML默认配置
migrations/                  数据库up/down迁移
deploy/                      Dockerfile与Compose
scripts/                     本地启动与检查脚本
```

## 启动

需要Go 1.26或更高版本。默认监听`8213`，可用环境变量覆盖：

```sh
go run ./cmd/lineage-api -config configs/config.yaml
# 或
LINEAGE_HTTP_ADDR=:9000 go run ./cmd/lineage-api
```

配置支持`http_addr`、`read_timeout_seconds`、`write_timeout_seconds`、`queue_size`、`max_depth`、`log_level`，同名`LINEAGE_*`环境变量优先。

## HTTP示例

```sh
base=http://localhost:8213
ns=$(curl -sS -X POST "$base/v1/namespaces" -H 'content-type: application/json' -d '{"name":"warehouse","description":"analytics"}' | jq -r '.data.id')
src=$(curl -sS -X POST "$base/v1/datasets" -H 'content-type: application/json' -d "{\"namespace_id\":\"$ns\",\"name\":\"raw_events\"}" | jq -r '.data.id')
dst=$(curl -sS -X POST "$base/v1/datasets" -H 'content-type: application/json' -d "{\"namespace_id\":\"$ns\",\"name\":\"daily_metrics\"}" | jq -r '.data.id')
job=$(curl -sS -X POST "$base/v1/jobs" -H 'content-type: application/json' -d '{"name":"daily-etl","owner":"analytics"}' | jq -r '.data.id')
curl -sS -X POST "$base/v1/lineage/batches" -H 'content-type: application/json' -H 'Idempotency-Key: demo-001' -d "{\"source\":\"catalog\",\"edges\":[{\"from_id\":\"$src\",\"from_type\":\"dataset\",\"to_id\":\"$job\",\"to_type\":\"job\",\"source\":\"catalog\",\"version\":\"v1\"},{\"from_id\":\"$job\",\"from_type\":\"job\",\"to_id\":\"$dst\",\"to_type\":\"dataset\",\"source\":\"catalog\",\"version\":\"v1\"}]}"
curl -sS "$base/v1/lineage/impact?root_id=$src&direction=downstream&depth=5"
curl -sS "$base/v1/lineage/summary"
```

重要响应都采用`{"data": ...}`或`{"error":{"code":"...","message":"..."}}`。错误包括未知节点、重复批次、非法类型、自环、深度超限和队列失败。

## 验证与停止

```sh
./scripts/check.sh
curl -fsS http://localhost:8213/healthz
curl -fsS http://localhost:8213/readyz
curl -fsS http://localhost:8213/metrics
kill <pid>                 # SIGTERM触发优雅关闭
```

也可使用`docker compose -f deploy/docker-compose.yml up --build`启动，验证后用同一Compose文件执行`down`。迁移脚本面向PostgreSQL适配器，默认内存模式不需要数据库。

## 质量说明

非测试Go源码超过2000行，按领域和分层拆分为多个文件；统计排除测试、生成代码、依赖和构建产物。所有请求均传播`context`，底层错误使用`%w`包装，结构化JSON日志包含请求ID，HTTP提供恢复、超时、请求体限制、统一错误、健康检查和Prometheus指标。
