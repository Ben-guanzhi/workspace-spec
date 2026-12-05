# v5 #9 wasm 插件宿主评估报告

> 性质：评估项（非承诺）。v3 曾裁 WASM 沙箱「大概率不做」；v5 #4 落地 wasm
> **内核**后成本重估——本报告裁定浏览器内是否运行**插件**。
> 结论先行：**维持「不做」**，但该评估线从此正式归档关闭（作为 v6 #1 契约退役
> 流程的首个实战案例候选）。

## 背景：内核 wasm 与插件 wasm 是两件事

v5 #4 让 dbcore 纯能力面（sqlformat/sqlrisk/masking 等）以 wasm32 形态在浏览器内
直接运行（node 冒烟 9 用例全绿，见 `dbcore/embedded/wasm-smoke.cjs`）。这改变了
「浏览器内做 SQL 预检」的成本，但**不等于**「浏览器内可以跑插件」。本报告评的是后者。

## 三轴评估

### 1. 成本轴

| 维度 | 现状（进程外插件/sidecar） | wasm 插件宿主 |
|---|---|---|
| 沙箱 | publishgate v2 签名链 + OS 进程隔离 | 需自建 wasm 能力模型（wasi-preview1 子集 + 自定义 hostcall） |
| 传输 | 协议 v1/v2 newline-JSON，已 conformance | 需为 wasm 定义新的 hostcall ABI + 三路生成 |
| conformance | 真二进制门禁 `CheckPluginBinary` 已成熟 | 需重写一套 wasm 侧 conformance runner |
| 发布 | 市场 2.5/3.0 按平台分发 exe | 需新增 wasm 产物编排（ws-release v4 之后） |

结论：wasm 插件宿主 ≈ 重做一遍 v3→v4 的协议 + conformance + publishgate 全套，
但收益场景仅限浏览器内。

### 2. 场景轴

- 浏览器内的核心需求是 **SQL 预检**（format/risk/masking），v5 #4 wasm **内核**已覆盖，
  9 用例 node 冒烟通过，AI 辅助编辑无需远端往返；
- 浏览器内运行**数据库驱动插件**需要网络 IO 到真实数据库——这既受浏览器 CORS/
  WebSocket 约束，又与「驱动 IO 面不进 wasm」的宪法红线冲突（v5 #1 ABI 决策表）；
- 唯一可能场景：浏览器内运行「纯计算类第三方插件」（如自定义格式化器）。
  但这类插件可直接发布为 wasm 内核能力扩展，不必引入插件宿主层。

### 3. 安全轴

- wasm 沙箱的理论优势（无系统调用）在浏览器内由浏览器自身提供，无需工作区重复实现；
- 桌面宿主（TableProGo/dbstudio）用 OS 进程隔离 + 签名链已构成充分安全面，
  wasm 沙箱不提供更强的信任保证；
- 引入 wasm 插件宿主 = 新增一套攻击面（hostcall 越权、模块间数据隔离），
  收益为负。

## 裁定

**不做 wasm 插件宿主**。理由：进程外 conformance + publishgate 签名链已够用
（v3 结论在 v5 wasm 内核落地后重新验证，仍成立）；浏览器内的真实需求由 wasm
**内核**满足，插件宿主场景未证实，且引入新 ABI/conformance/安全面成本过高。

**这条评估线正式归档关闭**：v6 #1 契约退役流程可把它作为首个实战案例（归档一份
「评估产物」而非移除活代码——评估产物本就只有本报告）。

## 复用与回滚

- 已落地的 wasm **内核**（dbcore/embedded）不受本裁定影响，继续服务浏览器预检场景；
- 若未来出现经证实的浏览器插件场景（如第三方在浏览器内做纯计算扩展），
  走 RFC 重开评估，不经代际文档预设。
