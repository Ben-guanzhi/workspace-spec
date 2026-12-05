# 驱动插件 Profile v2（DRIVER-PROFILE-v2）

> 基线：`PROTOCOL-v2.md`（二进制帧 / 流式 / 背压 / 能力协商）
> 性质:**v2 定义域收窄**，不是新协议——不 bump 协议版本号，复用 v2 的全部帧形状与协商流程。
> 对应架构 v4 项 #1；依赖 L1 分派核心（#4）与 L2 driver host（#7）。

## 〇、为什么不 bump 协议版本

工作区宪法规则 3 要求「插件协议改动必须 bump 协议版本号」。
Profile **不是协议改动**：它只是从 v2 已有的方法集中选出一个子集，声明
「驱动插件只需实现这些方法」，不改变任何帧格式、字段语义、错误码或握手流程。
v1/v2 插件继续按原协议工作，profile 是**可选的能力声明**（banner 里的 `profile`
字段），没有该字段的插件路径与今天完全一致。

因此：
- `ProtocolVersion` 仍为 `2`；
- `plugin-manifest.schema.json` 的 `protocolVersion` 不变；
- conformance 用例进 **Gate 11**，与 Gate 7（协议 v2 conformance）并存，不互相替代。

## 一、方法集（最小集，扩面走 spec PR）

驱动插件按 profile 声明后，宿主只要求实现下列五个方法：

| 方法 | 语义 | v2 帧 |
|---|---|---|
| `connect` | 按连接参数拨库，返回会话句柄；后续请求自带参数或复用句柄 | 一问一答（`done=true`） |
| `execute` | 一次性执行 SQL，返回列定义 + 全量行 | 一问一答（v1/v2 共有） |
| `streamExecute` | 分块返回行，**必须**先协商 `supports.streaming` | chunk 帧（PROTOCOL-v2 §1.2） |
| `probe` | 能力探测：返回支持的 `Capability` 列表；不支持返回 `ERR_NOT_SUPPORTED` | 一问一答 |
| `close` | 关闭会话，幂等 | 一问一答 |

**不要求**实现完整插件协议里的 console/browse/action、sessions/transfer/kill 等方法；
未声明的方法被调用时，插件**必须**返回 `ERR_NOT_SUPPORTED`，不得返回空结果
（宪法规则 5：不支持要如实标注）。

`streamExecute` 是**可选**能力：声明了 `supports.streaming` 才要求实现；
未声明时宿主不得调用，调用即属宿主违约。

## 二、协商字段

Profile 通过 banner 的可选字段声明（对 v2 banner 是向后兼容的加法字段）：

```json
{
  "proto": "dbcore-plugin",
  "version": 2,
  "kind": "postgres",
  "code": "pg",
  "name": "acme-pg-driver",
  "pluginVersion": "1.0.0",
  "profile": {
    "name": "driver/v1",
    "methods": ["connect", "execute", "streamExecute", "probe", "close"],
    "supports": {"streaming": true, "binary": false, "backpressure": false}
  }
}
```

规则：

1. `profile.name` 目前只允许 `driver/v1`；未知 profile 名按「未声明 profile」处理（走完整 v2 协议路径），不得拒绝启动。
2. `profile.methods` 必须是上表五方法的子集；出现未知方法名时**拒绝**(banner 阶段)，因为那是插件与 profile 版本不匹配。
3. `profile.supports` 是 PROTOCOL-v2 §3 协商字段的子集；`streaming` 仍要求双方都声明才启用。
4. `probe` 返回的能力值取 `capability.proto` 的 `Capability` 枚举；不支持的能力返回
   `ERR_NOT_SUPPORTED`，与内核 `ErrNotSupported` 语义一致。
5. 协商结果在连接生命周期内固定（PROTOCOL-v2 §3 第 5 条），profile 不得中途变更。

## 三、树内驱动与 sidecar 驱动统一出口

Profile 是驱动能力的 **wire 形状**；内核侧始终是 `DatabaseKind + 能力接口`
（`driver-dispatch` 分派核心，架构 v4 #4）。产品侧按 `DatabaseKind` 路由到
树内驱动或 sidecar 驱动（`driver-registry`，架构 v4 #9），上层不感知驱动在进程内还是进程外。

驱动差异**不得**通过 profile 泄露：profile 只描述「有哪些方法」，不描述
「某个引擎特有的 SQL 方言」。引擎特有能力仍经 `probe` 的能力接口探测。

## 四、Conformance（Gate 11）

共享用例文件：`conformance/driver-profile.json`。
用例覆盖：最小方法集、未声明方法返回 `ERR_NOT_SUPPORTED`、profile 名兼容回退、
stream 协商、能力探测的诚实标注、banner 中未知方法拒绝。
`npm run check` / `npm run verify` 会加载并校验该文件；Go conformance runner 读取
同一份用例保证语言中立。Gate 7（完整 v2 协议）用例保持全绿，profile 用例不替代它。

## 五、回滚

删除 banner 的 `profile` 字段即回退到完整 v2 协议路径；
分派核心（#4）与 driver host（#7）在 profile 关闭时走树内驱动，零影响。
