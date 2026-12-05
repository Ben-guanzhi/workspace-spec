# Embedded ABI 契约细则（v5 #1）

> 契约源：`proto/embedded.proto`；conformance：`conformance/embedded-abi.json`。
> 本文只定义「库形态导出面」，不改内核能力面本身。

## 三形态决策表（v5 附决策表，随本契约交付）

| 场景 | 推荐形态 | 理由 |
|---|---|---|
| Go 桌面产品、批量纯能力调用（脱敏/风险批量检查） | 嵌入库（cgo） | 消灭 IPC，延迟最优 |
| 跨语言宿主（Rust tabula 等） | sidecar（v4） | 语言边界天然进程化，已验证 |
| AI agent（stdio/HTTP） | facade 2.6（嵌入网关优先，协商回退 sidecar） | 语义感知 + 会话风控在 facade |
| 浏览器内前端辅助（format/risk 预检） | wasm 嵌入 | 无服务端往返，离线可用 |
| 新引擎驱动接入 | driver plugin profile + sidecar | 扩展点形态，不碰内核 |
| 树内既有驱动 | 树内（不迁移） | 稳定基座，零迁移风险 |

## 版本握手

宿主调用 `dbcore_abi_handshake(header_json_ptr, len)`，库返回 `EmbeddedAbiDescriptor`。
- 宿主 `abi_version` 必须落在 `[libMinAbi, libAbi]` 区间，否则返回 `EMBEDDED_ERR_ABI_MISMATCH`，**不静默降级**；
- `capability_revision` 是 conformance fixture 内容 digest，宿主可据此校验「链接的库与契约同源」；
- 每次破坏性 ABI 变更 bump `abi_version`，走 spec PR。

## 内存约定

- **所有权**：调用方分配、调用方释放；库不得持有跨调用指针；
- **编码**：UTF-8 JSON，与 `conformance/` fixture 同构；
- **上限**：请求/响应分别受 `max_request_bytes` / `max_response_bytes` 约束，超限返回 `EMBEDDED_ERR_TOO_LARGE`，**不截断**；
- wasm 目标：线性内存中传递 `(ptr, len)`，宿主按同一约定读写，返回缓冲由宿主释放。

## 导出函数签名（规范化）

| 符号 | 能力 | 签名 | pure |
|---|---|---|---|
| `dbcore_sqlformat` | sqlformat | `(ptr,len)->ptr` | ✅ |
| `dbcore_sqlrisk_check` | sqlrisk | `(ptr,len)->ptr` | ✅ |
| `dbcore_mask` | masking | `(ptr,len)->ptr` | ✅ |
| `dbcore_datagen` | datagen | `(ptr,len)->ptr` | ✅ |
| `dbcore_schemadiff` | schemadiff | `(ptr,len)->ptr` | ✅ |
| `dbcore_fuzzy` | fuzzy | `(ptr,len)->ptr` | ✅ |
| `dbcore_keyset` | keyset | `(ptr,len)->ptr` | ✅ |

`ptr` 指向 UTF-8 JSON 请求，`len` 为字节长度；返回值指向新分配的 UTF-8 JSON 响应，调用方释放。
驱动 IO 面（connect/execute）**不在**导出清单——wasm 目标只覆盖 pure 能力。

## ABI 一致性测试（Gate 17）

三路生成产物 + 本 conformance fixture 共同守护：
- cgo（`c-shared` / `c-archive`）：签名/版本协商逐项核对；
- wasm32（`GOOS=js`）：导出符号与 pure 标记逐项核对 + node 冒烟；
- 任一形态导出面与契约不符即红。
