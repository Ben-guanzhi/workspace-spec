# 插件协议规范 v3（dbcore-plugin）

> **状态**：草案（ADR-001 / 路线图 P1 T1.3）。加法演进，v1、v2 的条文一字不改。
> **依据**：`PROTOCOL-v2.md`（传输帧、错误码、协商）、`schema/extension-manifest.schema.json`
> 与 `proto/extension/v1/extension.proto`（可选件 manifest）。
> **范围**：`kind=plugin`（进程外 sidecar）与 `kind=tool`（外部进程）中走
> `plugin/v3` 协议的组件。`kind=extension` 是进程内编译，不走线上协议。

## 0. 与 v1 / v2 的关系

| 对象 | v3 中的状态 |
|---|---|
| v1 的 Banner / Request / Response、`ping` / `close` / `execute` | 不变 |
| v2 的 chunk 帧、二进制帧、`flow` 帧、`streamExecute`、能力协商 | 不变 |
| v3 新增 | lifecycle 方法、`cancel` 帧、manifest 协商、两个新能力位、三个新错误码 |

兼容承诺（硬性，Gate 7 强制）：

- **v1 / v2 插件在 v3 宿主上零改动继续工作**：宿主按插件 Banner 的 `version` 协商，
  未声明 v3 能力位即按 v2（或 v1）语义通信；
- **协商失败回退 v2**：任何 v3 新能力未获双方声明时，宿主必须按 v2 语义执行，
  不得直接向用户报错；
- v2 宿主拒绝 Banner `version: 3` 的插件是 v2 §1.1 的既有行为，v3 不改变它。
  需要在 v2 宿主上运行的 v3 插件应通过 `supports` 声明 v3 能力位，由 v3 宿主
  识别——宿主只启用双方都声明的能力；v2 宿主看不到这些能力位，按 v2 语义工作。

## 1. manifest 协商（v3 新增）

v3 组件随包携带 manifest（`apiVersion: extension/v1alpha1`）。宿主在**安装期**做四项
检查，任一失败即拒绝安装并给出明确错误码：

| 检查 | 输入 | 失败错误码 |
|---|---|---|
| manifest 结构合法 | manifest 对 schema | `ERR_MANIFEST_INVALID` |
| 版本窗口 | `spec.host`（如 `>=3.2.0 <5.0.0`）对比宿主版本 | `ERR_HOST_INCOMPATIBLE` |
| 权限不越界 | `spec.permissions` ⊆ 宿主授予集合；词表之外一律拒绝 | `ERR_NOT_PERMITTED` |
| 依赖无环 | `spec.requires` 构成的有向图 | `ERR_DEPENDENCY_CYCLE` |

`spec.requires` 只允许软依赖（`optional: true`）。缺失的软依赖使对应功能降级，
**不阻塞安装**（§1.1）。

### 1.1 软依赖缺失降级

宿主解析依赖图后，对每个缺失的可选依赖：禁用依赖它的入口点（entrypoint），
其余入口点照常启用，并在扩展管理界面标出「因缺少 X 而不可用」。入口点全部
被禁用时组件状态为 `installed`（已装未启用），而不是安装失败。

### 1.2 版本窗口协商

`spec.host` 是比较器 + semver 的空格分隔列表。宿主版本满足全部比较器即通过。
API 版本 `extension/v1alpha1` 阶段不承诺兼容；P5 之前冻结为 `extension/v1`。

## 2. 能力协商握手（v3）

在 v2 §3 的流程之后追加一步——**只有** Banner `version >= 3` 的插件才会被追问：

```json
{"id":2,"method":"hello","params":{"hostVersion":"3.2.1","manifest":{"id":"com.bengz.plugin.export"}}}
{"id":2,"result":{"protocol":"plugin/v3","supports":{"lifecycle":true,"cancel":true,"backpressure":true}}}
```

- 插件不实现 `hello` → 回 `ERR_NOT_SUPPORTED` → 宿主按 v2 语义继续（回退）。
- `supports` 中的新能力位：

| 能力位 | 含义 | 未声明时的回退 |
|---|---|---|
| `supports.lifecycle` | 实现第 3 节的 lifecycle 方法 | 宿主用默认语义（停进程 + 清注册表） |
| `supports.cancel` | 遵守第 4 节的 `cancel` 帧 | 宿主终止进程来中止调用（v2 行为） |
| `supports.backpressure` | **强制**遵守 `flow.credit`（v2 中为建议） | 宿主无限缓冲兜底（v2 行为） |

协商结果在连接生命周期内固定（同 v2 §3 第 5 条）。

## 3. lifecycle 方法（v3 新增，可选）

宿主只在 `supports.lifecycle` 协商成功后调用；插件对任一方法回 `ERR_NOT_SUPPORTED`
即表示「该阶段无钩子」，宿主按默认语义继续，**不视为错误**。

| 方法 | 请求 params | 响应 result |
|---|---|---|
| `lifecycle.install` | `{"manifest": <完整 manifest>}` | `{"accepted": true}` |
| `lifecycle.enable` | `{}` | `{"ok": true}` |
| `lifecycle.disable` | `{"export": true}` | `{"ok": true, "exportedRef": "catalog://…"}` |
| `lifecycle.uninstall` | `{"dataPolicy": "export-then-preserve"}` | `{"ok": true, "exportedRef": "…"}` |

规则：

- `lifecycle.disable` 与 `lifecycle.uninstall` 在 `spec.uninstall.requiresNoActiveConnection`
  为 `true` 时，宿主必须先确认没有活动连接再调用；有活动连接则拒绝操作并保持原状态。
- 数据导出（ADR-001 R10）：`dataPolicy` 为 `export-then-preserve` / `export-then-delete`
  时，插件把用户数据写到宿主提供的导出位置并在 `exportedRef` 回传引用；
  `no-user-data` 时 `exportedRef` 省略。
- 插件进程在 `lifecycle.uninstall` 返回后必须自行退出；宿主在超时后强制结束进程。

## 4. 中止传播（v3 新增）

宿主 → 插件的新帧，用于中止在途的流式调用：

```json
{"cancel":{"id":7}}
```

- 仅在 `supports.cancel` 协商成功后发送。插件收到后必须停止生产，并对 `id` 回
  `{"id":7,"error":"...","code":"ERR_STREAM_ABORTED"}`（不带 `done`）。
- 宿主保留已收到的行并标记结果不完整（同 v2 §2 的流式中止语义）。
- 未协商 `supports.cancel` 时宿主只能终止进程，效果等同但代价更高。

## 5. 背压（v3 把建议升级为强制）

v2 §1.4 的 `flow.credit` 在 v2 中是建议。v3 中，声明了 `supports.backpressure`
的插件**必须**在累计发送行数超过当前 `credit` 后暂停，直到收到新的 `flow` 帧。
超发超过 `credit + 1024` 行即判协议违规，宿主以 `ERR_BACKPRESSURE` 终止该调用。
未声明该能力位的插件仍按 v2 处理（宿主无限缓冲兜底）。

## 6. 并发启停（v3 新增约束）

宿主可并发启停多个组件，但单个组件的生命周期迁移必须串行化：同一组件的
`lifecycle.*` 调用在连接上按序执行，前一个未返回前不得发起下一个。状态机
（absent → installed → enabled ⇄ disabled → absent）的非法迁移一律拒绝，
且拒绝不改变当前状态。

## 7. 错误码（v3 新增）

v1、v2 的全部错误码不变。新增：

| code | 含义 | 宿主行为 |
|---|---|---|
| `ERR_MANIFEST_INVALID` | manifest 不符合 schema | 拒绝安装 |
| `ERR_HOST_INCOMPATIBLE` | 宿主版本不在 `spec.host` 窗口内 | 拒绝安装，提示支持的版本范围 |
| `ERR_NOT_PERMITTED` | 申请了未声明或词表外的权限 | 拒绝该调用并写审计日志（含能力名，不含内容） |
| `ERR_DEPENDENCY_CYCLE` | `spec.requires` 存在环 | 拒绝安装 |
| `ERR_BUSY` | 组件正在迁移中，无法接受新操作 | 保持状态，稍后重试 |
| `ERR_INVALID_STATE` | 宿主侧的状态机拒绝了非法迁移（仅宿主内部使用，不跨进程返回） | 保持状态，提示用户当前状态 |

## 8. 向后兼容承诺

v1、v2 的全部内容在 v3 中永不移除。v3 新增的方法一律 optional，旧插件回
`ERR_NOT_SUPPORTED` 即为合规；新增帧只在对应能力位协商成功后出现。

## 9. conformance 用例索引（Gate 7）

用例文件：`conformance/extension-lifecycle.json`。每条给出输入与期望判定，
判据全部来自本文条文。P1 只定义用例；每条的 `runner` 字段标明由谁执行——
`schema` 的两条已由 `scripts/roundtrip-manifest.mjs` 执行；其余为 `pending`，
等待 P2（`host-sdk/extension`）、P5（分发链）的 runner 落地，落地前不计入
Gate 7 的通过数。「签名校验」「升级回滚」的执行方是 P5 的事务化安装，
签名算法由 `supply-chain-attestation.schema.json` / publishgate v2 定义，本文不预设。

| 用例 | 条文 | 期望 | runner |
|---|---|---|---|
| `manifest-valid` | §1 | accept | schema |
| `manifest-invalid` | §1、§7 | reject：`ERR_MANIFEST_INVALID` | schema |
| `permission-out-of-scope` | §1、§7 | reject：`ERR_NOT_PERMITTED` + 审计 | pending（P2） |
| `dependency-cycle` | §1、§7 | reject：`ERR_DEPENDENCY_CYCLE` | pending（P2） |
| `host-window-out-of-range` | §1.2 | reject：`ERR_HOST_INCOMPATIBLE` | pending（P2） |
| `host-window-in-range` | §1.2 | accept | pending（P2） |
| `signature-verify` | 分发链 | reject：签名后字节被改动 | pending（P5） |
| `upgrade-rollback` | 分发链 | 回滚到上一版本且状态一致 | pending（P5） |
| `uninstall-residue` | §3、ADR-001 R10 | 残留 = 0 | pending（P2） |
| `soft-dependency-missing` | §1.1 | 仅依赖它的入口点被禁用 | pending（P2） |
| `data-export` | §3 | 回传 `exportedRef` | pending（P2） |
| `concurrent-lifecycle` | §6 | `ERR_BUSY`，状态不变 | pending（P2） |
| `cancel-propagation` | §4 | 保留已收行并标记不完整 | pending（P2） |
| `backpressure-credit` | §5 | 超发即 `ERR_BACKPRESSURE` | pending（P2） |

路线图列出的「签名校验」「升级回滚」两条属于 P5 的分发链
（`supply-chain-attestation.schema.json` 与事务化安装），其用例在 P5 落地时追加，
本文不预设签名算法。
