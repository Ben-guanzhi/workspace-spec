# 契约退役流程（v6 #1）

> 性质：机制成文。五代积累只有「出生证明」，本文件给出「死亡证明」的
> 标准流程与门禁。适用于 **所有 L0 契约**（proto message / JSON schema /
> 协议版本）与**评估产物**（如 v5 #9 wasm 宿主评估）。
>
> 核心纪律：**退役同样 spec 先行**；**退役 ≠ 销毁**（git 历史可恢复）。

## 生命周期

```
active ──标注──▶ deprecated ──到期──▶ sunset ──移除──▶ retired
         (仍可用)       (警告期)          (门禁拦截)      (历史保留)
```

四个阶段与注册表字段一一对应（`schema/deprecations.json` +
`proto/deprecation.proto` 的 `RetirementPhase`）：

| 阶段 | 语义 | 行为 |
|---|---|---|
| `ACTIVE` | 正常 | 无标注即默认，旧契约不受影响 |
| `DEPRECATED` | 已标注，仍可用 | 警告期（至少**一个发布周期**）；文档与生成产物可标 `deprecated` |
| `SUNSET` | 到期，应移除 | **Gate 19 拦截**：`sunset_version` 已到而契约未迁移即红 |
| `RETIRED` | 已移除 | 注册表保留条目作为审计轨迹；代码从 git 历史可恢复 |

## 两周期流程（硬性）

1. **周期 N：标注**
   - 在 `schema/deprecations.json` 增加条目，`phase=DEPRECATED`，
     填 `deprecatedIn` / `sunsetVersion` / `reason` / `migration`。
   - `successor` 填替代契约；无替代则留空（退役即消失）。
   - **先跑消费方扫描**（`scripts/check-contract-lifecycle.mjs --scan`），
     仍被消费的契约不得进入退役——防「单方面裁撤」（v6 §九 1）。
   - 标注是零行为变化：字段全可选，不改任何既有消息/协议。

2. **周期 N+1：移除或续期**
   - 到达 `sunsetVersion` 后，必须在**该周期内**二选一：
     - **移除**：删除契约实现，条目改 `phase=RETIRED`；或
     - **续期**：改 `sunsetVersion` 到下一版本，并在 PR 说明续期理由。
   - Gate 19 在 `sunset_version <= 当前版本` 且 `phase != RETIRED` 时报错。

## 首个实战案例：v5 #9 wasm 插件宿主评估

按 v6 §一「v5 遗留吸收」：v5 #9 裁「不做 wasm 插件宿主」，
该**评估线**正式归档关闭。已在注册表登记：

- `contract`: `wasm-plugin-host-assessment.md#evaluation`
- `phase`: `RETIRED`（本身就是评估产物，归档即终结）
- `reason`: 裁定不做；浏览器内需求由 wasm 内核实满足
- `migration`: 需浏览器纯计算扩展 → wasm 内核能力扩展；需浏览器插件 → RFC 重开

> 注意：本案例退役的是**评估线**，不是活代码——`dbcore/embedded` 的
> wasm **内核**不受影响（它服务的是预检场景，正是该评估的结论依据）。

## 门禁（Gate 19）

`scripts/check-contract-lifecycle.mjs`：

| 检查 | 规则 |
|---|---|
| 注册表结构 | 每个条目必须有 `contract`/`phase`/`deprecatedIn`/`sunsetVersion`/`reason`/`migration` |
| sunset 到期 | `phase != RETIRED` 且 `sunsetVersion` ≤ 当前注册表版本 → 违规 |
| successor 合法性 | `successor` 非空时必须是注册表中已知契约（或显式豁免） |
| 阶段单调 | `RETIRED` 条目不可回退到 `DEPRECATED`（除 PR 显式恢复） |
| 消费方扫描 | `--scan` 模式交叉检查 `ARCH_REPOS` 的 import/引用 |

## 与 ws-release 的协同（v6 #14）

退役协调必须**原子**：契约退役 + 实现退役 + 门禁退役在同一 release 计划里，
防「契约死了实现还活着」。`ws-release` 的 `retire` 命令读取本注册表，
把同 `sunsetVersion` 的条目归并成一个退役批次。

## 回滚

- 标注阶段：删注册表条目即净（零行为变化）。
- 移除阶段：从 git 历史恢复契约实现 + 注册表条目改回 `DEPRECATED`。
- 每个阶段独立提交，可单独 revert。