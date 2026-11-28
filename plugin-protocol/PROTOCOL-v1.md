# 插件协议规范 v1（dbcore-plugin）

规范—测试—分发闭环的唯一权威定义。任何声称实现 v1 的插件或宿主必须通过
`conformance/` 标准测试套件才能进入 vivastudio 插件市场。

## 1. 传输帧格式

换行分隔 JSON（NDJSON）。插件启动后先写一行 Banner，之后Host 每发一行
Request，插件回一行 Response；`done=true` 表示流式回复结束。

Banner:
```json
{"proto":"dbcore-plugin","version":1,"kind":"postgres","code":"pg","name":"...","pluginVersion":"..."}
```
- `proto` 必须为 `dbcore-plugin`；`fynequery-plugin` 作为 legacy 名接受。
- `version` 必须为 `1`；不匹配时宿主在启动阶段拒绝，而不是首个查询时报错。

Request / Response:
```json
{"id":1,"method":"ping","params":{}}
{"id":1,"result":{},"done":false}
```
- `id` 为 int64，一一对应。
- 错误通过 `error`（字符串）与 `code`（dbcore 错误码，如 `ERR_NOT_SUPPORTED`）表达。

## 2. 错误码表

| code | 含义 | 宿主行为 |
| --- | --- | --- |
| `ERR_NOT_SUPPORTED` | 插件不支持该方法 | 降级到已有能力，提示用户 |
| `ERR_INVALID_ARGUMENT` | 参数不合法 | 拒绝本次调用 |
| `ERR_CONNECTION` | 连接失败 | 重试一次后报错 |
| `ERR_INTERNAL` | 插件内部错误 | 记录日志并报错 |

## 3. 能力协商握手

1. 宿主启动子进程，读取 Banner 校验 `proto`/`version`/`kind`。
2. 宿主发送 `ping`，插件回 `pong` 与其支持的方法列表。
3. 宿主按方法列表裁剪可用能力；调用未声明的方法时插件须返回
   `ERR_NOT_SUPPORTED`。

## 4. 版本号规则

- v1 内**只加不改**：新增方法/字段必须向后兼容，旧插件忽略未知字段。
- 破坏性变更必须 bump 到 v2，并保留 v1 兼容层至少一个发布周期。
- 插件元数据必须声明：`protocol-version` / `dbcore-min-version` / 支持引擎列表。

## 5. 声明式表单与动作 schema

见 `schema/plugin-manifest.schema.json` 与 `schema/plugin-actions.schema.json`。
manifest 在 marketplace 上架时校验。

## 6. 向后兼容承诺

v1 永不移除 `MethodPing`/`MethodClose`/`MethodExecute` 及 Banner 现有字段。
新增方法一律 optional，旧插件返回 `ERR_NOT_SUPPORTED` 即为合规。
