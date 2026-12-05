# Semantic Profile RFC 评审结论（架构 v4 #3）

> 项 #3 要求：业务语义层契约先出 RFC，再裁定「做 / 裁不做」。
> 过度设计则裁不做。RFC 结论成文；若做则走规则 2 全流程（spec PR → 生成 → conformance）。

## 一、问题陈述

张力：表/列业务名、敏感性分级、脱敏策略散落在 dbstudio persona、各产品配置、
agent 提示词里各说各话；agent 拿到的是物理 schema 而非业务语义。
v5 规划了一个 `semantic.proto`，但明确为**双轨**：
- 全量轨：业务名/描述/敏感性分级/脱敏策略引用/同义词；
- 最小轨：只含敏感性分级 + 脱敏策略引用，产品 persona 保留业务名私有。

## 二、候选方案

### 方案 A：全量语义契约（业务名 + 描述 + 分级 + 策略引用 + 同义词）进 L0
- 优点：agent 与产品看到同一套业务语义；跨产品共享。
- 代价：
  1. **业务名是产品人格的一部分**（dbstudio persona / 各产品术语表），把它们提升到 L0
     会让内核契约承担产品语义的变更频率，违反「内核保持纯内核」；
  2. 同义词/描述是自然语言，版本化与跨语言生成的收益低，冲突高；
  3. v4 的其它项（#1 driver profile、#2 attestation）都是**结构性**契约，语义层是**解释性**契约，混在一起会稀释契约源的纪律。

### 方案 B：裁不做——产品各自持有语义
- 优点：零契约成本。
- 代价：v5 的语义支柱失去契约载体，agent 降为「物理 schema + 提示词注入」，
  敏感性分级与脱敏策略之间无机械一致性检查（v5 #3 验收要求「semantic 分级不得与
  masking 规则冲突」无法落地）。

### 方案 C（推荐）：双轨中的**最小集**——L0 只契约敏感性分级 + 脱敏策略引用
- 业务名/描述/同义词**留在产品 persona 私有**，不进 L0；
- L0 新增最小 `semantic.proto`：
  - `SensitivityLevel`（PUBLIC/INTERNAL/CONFIDENTIAL/RESTRICTED）
  - `SemanticField { column, sensitivity, maskingPolicyRef }`
  - `SemanticProfile { kind, schema, fields[], version }`
- 与内核 masking 的一致性用例：分级为 RESTRICTED 的列必须能解析到一个内核
  masking 策略引用；否则 conformance 红。这是 v5 #3 验收的核心，且只约束
  「分级 → 策略」的机械关系，不碰业务名。

## 三、裁定

**采纳方案 C（最小集）**。理由：
1. 尊重 v4「过度设计则裁不做」——全量轨的业务名/同义词确属过度设计，裁掉；
2. 但完全裁不做（方案 B）会让 v5 的语义一致性验收无契约载体，代价过高；
3. 最小集只契约**可机械验证**的部分（分级 → masking 策略引用），符合 L0 作为
   「唯一契约源」的定位，且不与产品人格争所有权。

## 四、落地边界（留给 v5 #3）

- 本 RFC **不**在本轮 v4 落地 `semantic.proto`（v4 P2 按需项，且 v5 #3 才承接）；
- v5 #3 按本 RFC 的最小集设计，禁止擅自扩展业务名/同义词字段；
- 产品 persona（dbstudio 等）继续私有持有业务名，通过 `maskingPolicyRef` 与
  L0 语义层对接，不做全量语义迁移；
- v5 #3 的一致性用例必须验证「semantic 分级不得与 masking 规则冲突」。

## 五、回滚 / 复核

若 v5 实施中发现最小集仍不足以支撑 agent 语义理解，允许经新 RFC 扩面到全量轨，
但必须逐字段评审并说明为何产品人格字段需要提升到 L0——不得默认扩面。
