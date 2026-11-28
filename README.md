# workspace-spec — L0 契约层（唯一契约源）

本仓是整个 SQL 客户端工作区**唯一的跨语言、跨进程契约源**。
任何跨语言或跨进程边界（Go ↔ Rust ↔ TypeScript、宿主 ↔ 插件、AI ↔ 内核）
必须先在这里定义契约，再生成绑定，**禁止手写对拍代码**。

## 目录结构

```
workspace-spec/
├── proto/             # protobuf 契约（连接/会话/结果网格/插件帧）
├── schema/            # JSON Schema（参数/结果/错误码/声明式 UI）
├── openapi/           # OpenAPI 3.1（HTTP/WS 出口，迁移自 polydb/spec）
├── plugin-protocol/   # 插件协议 v1 版本化规范（规范—测试—分发闭环）
├── gen/               # 生成产物（go/rust/ts），不入库，CI 生成
├── conformance/       # 跨语言一致性测试用例（同输入必须逐字节一致）
└── scripts/           # 代码生成与一致性校验脚本
```

## 契约所有权（来自 polydb/spec 盘点）

| 分类 | 来源 | 处置 |
| --- | --- | --- |
| a) 内核已有等价物 | polydb/spec/schemas/query.json 等 | 合并去重，以 dbcore 公开接口为准 |
| b) Rust 方言层私有契约 | polydb/rust/ dialect | 评估后升格通用契约，见 `proto/dialect.proto` |
| c) Web 专用契约 | polydb/spec/openapi.yaml、asyncapi.yaml | 保留并标注归属产品 `owner: polydb-web` |

## 已上移的契约（非破坏式）

`migrated/` 是 `polydb/spec/` 全部 17 份契约的权威副本（含 SHA-256 哈希锁定）。
`polydb/spec/README.md` 是指针 shim；`scripts/check-spec-sync.mjs` 保证两侧字节一致。
两个发布周期后删除 shim，并把 polydb 的 `genprotocol` 输入改到这里。
分类与归属见 `migrated/README.md`。

## 可运行的一致性门禁

- `conformance/go/`：Go 直连真实 dbcore 的 conformance runner，消费
  `conformance/sqlrisk-levels.json` 与 `conformance/keyset-cursors.json`，
  `GOWORK=off && go test ./...` 全绿；Rust 生成绑定须输出相同字节。
- `scripts/check-spec-sync.mjs`：迁移期契约同步门禁，17/17 一致。

## 生成链

```
proto/*.proto ──protoc──▶ gen/go/     (Go module, versioned require)
                      ├─▶ gen/rust/   (Rust crate)
                      └─▶ gen/ts/     (TypeScript package)
```

生成文件头必须写入 spec commit hash，绑定包版本与 spec commit 绑定：

```go
// Code generated from workspace-spec @ <commit>. DO NOT EDIT.
```

## 一致性测试

`conformance/` 存放与语言无关的 JSON 用例（输入 + 期望输出）。
Go 直连 dbcore 与 Rust 绑定读取同一份用例，输出必须逐字节一致。
CI 矩阵强制执行；任何不一致阻断合并。

## 迁移期策略

`polydb/spec/` 保留为 shim，README 指向本仓；两个发布周期后删除。
