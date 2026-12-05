# 供应链信任契约（架构 v4 #2）

> 契约源：`proto/attestation.proto` + `schema/supply-chain-attestation.schema.json`
> 消费方：L2 publishgate v2（产出）、Gate 12（校验）、L5 vivastudio 市场 2.5（安装期验签）。
> 宪法：不自造密码学（v4 §八），只用 cosign / in-toto 现成形状。

## 一、信任链顺序（顺序不变量）

publishgate v2 的顺序**不可交换**：

```
检查(manifest + conformance + 真二进制)
  → 签名(在线子钥)
  → SBOM 生成
  → provenance attestation
  → 目录哈希(最后)
  → 产出 AttestationBundle
```

**哈希仍在最后**：它证明字节一致，不证明行为合规；签名/证明/SBOM 证明来源与内容。
二者缺一不可。未签名历史插件有一周期兼容期，期间 `status=UNSIGNED` 只允许
带兼容标记进入；兼容期后 `UNSIGNED`/`UNVERIFIED`/`INVALID` 一律拒装（fail-closed）。

## 二、密钥治理

- 根钥**离线**保存，不进 CI、不进工作区；只用于签发/吊销在线子钥。
- 在线子钥供 publishgate v2 日常签名，key_id 进 `SignatureEnvelope.key_id`，可吊销。
- 根钥离线治理流程须成文后才发第一枚签名（v4 §九 风险 2）。

## 三、字段语义

- `SignatureEnvelope.artifact_digest`：被签名的**单文件** SHA-256（`sha256:<hex>`），必须与目录内二进制一致。
- `SignatureEnvelope.signature`：对 payload（base64）的签名，算法由 `algorithm` 声明；验签失败即拒。
- `SBOMReference.digest`：SBOM 文档自身的 SHA-256，防止 SBOM 被调包。
- `ProvenanceAssertion`：builder/source/ref/invocation/material 五要素，回答「谁在何处从什么构建了它」。
- `directory_digest`：**最后**计算的目录哈希；若签名/证明/SBOM 任一失败，不计算、不发布 bundle。
- `status`：市场安装期判定；`UNVERIFIED`（未检查）不得当作通过。

## 四、三语言生成

`npm run gen` 走既有 proto 子集生成器，把 `attestation.proto` 的 message/enum 编入
Go / TS / Rust 三路 `gen/*`，与 18 契约同一条链；`schema/supply-chain-attestation.schema.json`
供 HTTP/market 侧按 JSON Schema 校验。Gate 0 golden 在 proto 内容变化后按审查流程更新。

## 五、回滚

关闭验签开关即回到「仅 SHA-256」路径（v3 行为），但**仅对兼容期内历史插件**；
新插件一律要求完整 bundle。撤销子钥后已签插件仍需能验签历史签名（key_id 可解析）。
