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
├── golden/             # Gate 0 生成器黄金快照（按 proto 内容寻址）
├── gen/               # 生成产物（go/rust/ts），入库并受 drift/golden 门禁约束
├── conformance/       # 跨语言一致性测试用例（同输入必须逐字节一致）
└── scripts/           # 代码生成与一致性校验脚本
```

## 契约所有权（历史盘点）

`migrated/` 保留了 polydb 拆仓前契约的分类与 SHA-256 归属记录；polydb 的运行时
输入已通过 vendored `contracts/spec` 或 `POLYDB_SPEC_ROOT` 指向本仓。本仓是唯一
契约源，`polydb/spec/` 已删除。

## 可运行的一致性门禁

- `conformance/go/`：Go 直连真实 dbcore 的 conformance runner，消费
  `conformance/sqlrisk-levels.json` 与 `conformance/keyset-cursors.json`，
  `GOWORK=off && go test ./...` 全绿；Rust 生成绑定须输出相同字节。
- `scripts/check-spec-sync.mjs`：migrated 18 契约自校验（LF 规范化 SHA-256）。
- `scripts/check-bindings-golden.mjs`：Gate 0 生成器黄金快照，regen diff 非空即红。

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

## 可选件契约（ADR-001 / P1）

extension / plugin / tool 三类可选件共用一份 manifest 契约，两份定义必须一起改：

| 文件 | 内容 |
|---|---|
| `schema/extension-manifest.schema.json` | JSON Schema 2020-12；样例在 `schema/fixtures/extension-manifest/{valid,invalid}/` |
| `proto/extension/v1/extension.proto` | 与 schema 语义等价的 protobuf（生成器支持 `proto/` 子目录） |
| `plugin-protocol/PROTOCOL-v3.md` | 协议 v3 草案：加法演进，v1/v2 零改动，协商失败回退 v2 |
| `conformance/extension-lifecycle.json` | 生命周期用例；`runner` 字段标明由谁执行，`pending` 的在 P2 / P5 落地前不计入通过数 |

`node scripts/roundtrip-manifest.mjs`（`npm run manifest`）是这三者之间的门禁：
合法样例全过、非法样例全拒、schema 与 proto 的叶子字段和枚举集合一致、
每个合法样例 schema-JSON → proto-JSON → schema-JSON 逐字节一致。

约束（2026-12-05 复议）：不做 WASM 插件宿主，维持
`docs/wasm-plugin-host-assessment.md` 的裁定；manifest 的 `runtime=wasm`
是保留值，宿主必须拒绝。

## 版本策略

- Tag 格式：`vMAJOR.MINOR.PATCH`；Go 子模块发布另打 `gen/go/spec/vX.Y.Z`。
- semver：删除/重命名/类型变化/字段必选化为 major；新增可选字段、message、
  enum、工具或 conformance 用例为 minor；文档、生成器修复、MANIFEST 元数据为
  patch。生成器无法可靠判类时 fail-closed，由 `ws-release plan --bump` 人工裁定。
- 生成产物入库是正式策略：CI 用 golden/drift 门禁保证 regen 与 HEAD 一致。

## 发布编排

`cmd/ws-release` 提供 diff / plan / doctor / gate / report 只读命令，以及显式
`regen` 和本地 annotated `tag`（远端推送仍需显式 `git push --tags`）。凭据矩阵
与外部 blockers 见 `docs/release/CREDENTIALS.md`。
