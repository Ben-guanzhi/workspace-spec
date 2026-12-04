# 插件协议规范 v2（dbcore-plugin）

规范—测试—分发闭环的唯一权威定义。任何声称实现 v2 的插件或宿主必须通过
`conformance/` 标准测试套件才能进入 vivastudio 插件市场。

> **与 v1 的关系**：v2 是**加法式演进**，不是重写。v1 的全部帧格式、方法、
> 错误码、Banner 字段在 v2 中语义不变。v2 只在**双方都声明支持**时才启用新
> 能力（见 §3 能力协商），因此：
>
> - v1 插件在 v2 宿主上**零改动继续工作**（宿主按 v1 语义通信）；
> - v2 插件在 v1 宿主上按 v1 语义通信（未协商即不启用流式）；
> - 兼容用例是 conformance 门禁的**强制项**（Gate 7）。
>
> v1 规范见 `PROTOCOL-v1.md`，两者在过渡期内并存。

## 1. 传输帧格式（v1 兼容 + v2 新增）

### 1.1 基础帧（与 v1 相同）

换行分隔 JSON（NDJSON）。插件启动后先写一行 Banner，之后宿主每发一行
Request，插件回一行 Response。

Banner:
```json
{"proto":"dbcore-plugin","version":2,"kind":"postgres","code":"pg","name":"...","pluginVersion":"..."}
```
- `proto` 必须为 `dbcore-plugin`；`fynequery-plugin` 作为 legacy 名接受。
- `version` 为插件**实现的最高协议版本**（`1` 或 `2`）。宿主据此决定协商上限。
- 宿主拒绝 `version` 高于自身支持的插件（启动阶段拒绝，而非首个查询时）。

Request / Response（v1 形态，v2 中继续有效）:
```json
{"id":1,"method":"ping","params":{}}
{"id":1,"result":{},"done":true}
```

### 1.2 流式 chunk 帧（v2 新增）

流式方法（声明了 `supports.streaming` 且方法本身标记为 streamable）的响应
被拆成**多帧**，共用同一 `id`：

```json
{"id":7,"chunk":{"seq":0,"columns":[{"name":"id","type":"INT4"}]}}
{"id":7,"chunk":{"seq":1,"rows":[[1,"alice"],[2,"bob"]]}}
{"id":7,"chunk":{"seq":2,"rows":[[3,"carol"]]},"done":true}
```

规则：

- **`seq` 单调递增且从 0 开始**，同一 `id` 内不得重复、不得跳号。宿主按 `seq`
  校验；乱序或跳号即判协议违规并终止该调用。
- 首个 chunk **必须**携带 `columns`（列形状），后续 chunk 可省略；宿主一旦
  收到 `columns` 即固定列形状，后续 chunk 再带 `columns` 视为违规。
- 数据行通过 `rows` 增量下发，每帧行数由插件决定（建议 256–4096 行，见 §1.4）。
- **`done=true` 是结束信号**，只能出现在最后一个 chunk 上。宿主在收到
  `done=true` 前必须持续读取；未收到即连接断开视为**调用失败**（不得当作
  空结果集——这会静默丢数据）。
- 空结果集仍须发送至少一帧（携带 `columns` 与空 `rows`）并置 `done=true`。

### 1.3 二进制载荷帧（v2 新增）

大字段（BLOB）默认走 base64 内联（v1 行为）。声明 `supports.binary` 后，
插件可改用**二进制帧**避免 base64 的 33% 膨胀：

```json
{"id":7,"bin":{"seq":2,"ref":"$bin:7:2","bytes":1048576}}
```

随后紧跟一行**原始字节**（非 JSON），长度为 `bytes`，以单个 `\n` 结尾。
`ref` 是该二进制块在同一次调用内的稳定标识，宿主按 `ref` 与 chunk 中的
占位符 `{"$bin":"$bin:7:2"}` 关联。

规则：

- 二进制帧**只在协商成功且 chunk 中出现 `$bin` 占位符时**才可出现；否则
  宿主按协议违规终止。
- `bytes` 必须与实际字节数一致；不符即违规。
- 单块上限 16 MiB；超出须分多块（各自独立 `ref`）。
- 宿主未声明 `supports.binary` 时，插件**必须**回退 base64 内联。

### 1.4 背压提示（v2 新增）

流式响应中，宿主可通过 `flow` 帧控制节奏（不参与 `id` 配对）：

```json
{"flow":{"id":7,"credit":512}}
```

- `credit` 是宿主当前可再接收的**行数**配额。插件在累计发送超过配额后应
  暂停发送，直到收到新的 `flow` 帧。
- 插件**可以不理会** `flow`（视为建议而非强制）：宿主侧必须有兜底缓冲，
  不得依赖插件遵守背压——否则不守规矩的插件会撑爆宿主内存。
- 未发送 `flow` 帧时视为**无限制**（v1 插件永远属于这种情况）。

## 2. 错误码表

v1 的四个码在 v2 中不变：

| code | 含义 | 宿主行为 |
| --- | --- | --- |
| `ERR_NOT_SUPPORTED` | 插件不支持该方法 | 降级到已有能力，提示用户 |
| `ERR_INVALID_ARGUMENT` | 参数不合法 | 拒绝本次调用 |
| `ERR_CONNECTION` | 连接失败 | 重试一次后报错 |
| `ERR_INTERNAL` | 插件内部错误 | 记录日志并报错 |

v2 新增：

| code | 含义 | 宿主行为 |
| --- | --- | --- |
| `ERR_STREAM_ABORTED` | 流式调用被插件主动中止（可发生在 `done` 之前） | 保留已收到的行，标记结果不完整，**不重试**（避免重复副作用） |
| `ERR_BACKPRESSURE` | 插件无法在配额内继续（极少用，通常应改为暂停等待） | 同 `ERR_STREAM_ABORTED` |

**流式中途出错**：插件在任意 chunk 之后可发错误帧
`{"id":7,"error":"...","code":"ERR_..."}`（不带 `done`）。宿主保留已收到的
行并标记不完整——这是流式与 v1 一问一答的关键差异，不得把已收到的数据丢弃。

## 3. 能力协商握手（v2）

1. 宿主启动子进程，读取 Banner 校验 `proto`/`version`/`kind`。
2. 宿主发送 `ping`，插件回 `pong` 与其支持的方法列表及**能力声明**：

```json
{"id":1,"result":{"methods":["ping","close","execute","streamExecute"],
                  "supports":{"streaming":true,"binary":true,"backpressure":true}}}
```

3. 宿主按方法列表裁剪可用能力；调用未声明的方法时插件须返回
   `ERR_NOT_SUPPORTED`。
4. **v2 能力只在双方都声明时启用**：
   - 插件 Banner `version >= 2` **且** `supports.streaming` 为 `true`，宿主
     自身也支持 v2 → 启用流式；
   - 否则一律按 v1 语义通信（`execute` 一问一答，无 chunk、无 flow）。
5. 协商结果在连接生命周期内**固定**，不得中途改变。

### 3.1 能力位定义

| 能力位 | 含义 | 未声明时的回退 |
| --- | --- | --- |
| `supports.streaming` | 支持 chunk 帧与 `streamExecute` 方法 | 走 `execute`，整页返回 |
| `supports.binary` | 支持二进制载荷帧 | base64 内联 |
| `supports.backpressure` | 会遵守 `flow` 帧的 `credit` | 宿主必须自带无限缓冲 |

## 4. 版本号规则

- **v1 内只加不改**（维持）：新增方法/字段必须向后兼容。
- **v2 同样只加不改**：v2 内的演进不得改变已定义帧的语义。
- 破坏性变更必须 bump 到 v3，并保留 v2 与 v1 兼容层至少一个发布周期。
- 插件元数据必须声明：`protocol-version` / `dbcore-min-version` / 支持引擎列表。
- **`protocol-version` 是插件实现的最高版本**；宿主按自身能力协商到较低版本
  是正常路径，不是降级错误。

## 5. 声明式表单与动作 schema

见 `schema/plugin-manifest.schema.json` 与 `schema/plugin-actions.schema.json`。
manifest 在 marketplace 上架时校验。

v2 在 manifest 中新增可选字段 `protocolVersion`（缺省 1），语义同 Banner 的
`version`。上架校验：声明 `protocolVersion: 2` 的插件必须通过 Gate 7 的
v2 conformance 用例。

### 5.1 声明式动作方法（v1 起，v2 不变）

`dbcore-bridge` 是内核能力 sidecar：无状态、每个请求自带连接参数、现场拨号后关闭。
除永久方法外，它额外提供两个**可选方法**：

| 方法 | 请求 | 响应 |
| --- | --- | --- |
| `connListActions` | `{"id":n,"method":"connListActions","params":{"connId":"..."}}` | `{"id":n,"result":[...actions]}` |
| `connRunAction` | `{"id":n,"method":"connRunAction","params":{"connId":"...","action":"datagen","args":{...}}}` | `{"id":n,"result":{"columns":[...],"rows":[...]}}` |
| `execute` | `{"id":n,"method":"execute","params":{"kind":"sqlite","database":"...","sql":"..."}}` | `{"id":n,"result":{"columns":[...],"rows":[...]}}` |

- 不实现这些方法的插件回 `ERR_NOT_SUPPORTED` 即为合规；宿主据此裁剪能力面。
- `connQueryResult` 形状：`{"columns":[{"name":"..."}],"rows":[[...]]}`。
- 旧 Rust 宿主硬编码了 action 名与参数形状（`connRunAction` + `datagen_args`），
  这两个方法及其参数名在 v1/v2 内**永不移除**。

### 5.2 `streamExecute`（v2 新增）

流式执行入口。与 `execute` 参数相同，但响应为 chunk 流（§1.2）：

```json
{"id":7,"method":"streamExecute","params":{"kind":"postgres","sql":"SELECT * FROM big"}}
{"id":7,"chunk":{"seq":0,"columns":[{"name":"id","type":"INT8"}]}}
{"id":7,"chunk":{"seq":1,"rows":[[1],[2]]}}
{"id":7,"chunk":{"seq":2,"rows":[[3]]},"done":true}
```

- 仅在 `supports.streaming` 协商成功后可用；否则插件回 `ERR_NOT_SUPPORTED`。
- 宿主在协商失败时**必须**回退到 `execute`，不得直接报错给用户。

## 6. 向后兼容承诺

**v1 永不移除** `MethodPing`/`MethodClose`/`MethodExecute` 及 Banner 现有字段。
**v2 永不移除** v1 的全部内容，外加 `streamExecute`、chunk 帧、二进制帧、
`flow` 帧。新增方法一律 optional，旧插件返回 `ERR_NOT_SUPPORTED` 即为合规。

## 7. conformance 用例索引（Gate 7）

| 用例 | 验证点 | 强制 |
| --- | --- | --- |
| `v1-compat-banner` | v1 插件在 v2 宿主上按 v1 语义跑通 | ✅ |
| `v1-compat-execute` | 未协商时 `execute` 行为与 v1 逐字节一致 | ✅ |
| `v2-negotiate-streaming` | 双方声明 streaming 后启用 chunk 流 | ✅ |
| `v2-negotiate-fallback` | 任一方未声明时回退 `execute` | ✅ |
| `v2-chunk-seq` | `seq` 从 0 单调、跳号/重复即违规 | ✅ |
| `v2-chunk-columns` | 首帧必须带 `columns`，后续重复即违规 | ✅ |
| `v2-chunk-done` | 缺 `done` 的断流判失败，不得当空结果 | ✅ |
| `v2-chunk-empty` | 空结果集仍发一帧带 `columns` + `done` | ✅ |
| `v2-stream-abort` | 中途错误帧保留已收行并标记不完整 | ✅ |
| `v2-binary-frame` | 二进制帧与 `$bin` 占位符关联、长度校验 | 声明 binary 时 |
| `v2-binary-fallback` | 未声明 binary 时回退 base64 | ✅ |
| `v2-backpressure` | `flow` 配额生效；插件不理会时宿主不崩 | 声明 backpressure 时 |
