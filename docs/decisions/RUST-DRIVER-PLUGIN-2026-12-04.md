# #5 评估：Rust 驱动插件是否吸收 polydb 方言层

## 结论

**本方案周期内不吸收；L1 dbcore 零改动。** 保留评估结论，作为后续 RFC 输入。

## 事实

- polydb 已物理拆仓，Rust 方言层在 `polydb/rust`，与 dbcore（Go）不是同一实现栈。
- 工作区硬规则：驱动差异不得泄露，对外只暴露 DatabaseKind + 能力接口。
  把 Rust 方言层收进 L1 会引入「Go 内核 + Rust 驱动」的跨语言 ABI 与构建矩阵，
  当前没有第二个 Rust 宿主需要它；tabula 已通过 polydb-server 的 Go 内核消费能力。
- Rust 侧只允许依赖 L0 生成产物；吸收方言层会迫使 L0 先定义更多引擎私有语义，
  与「契约只描述跨边界中性形状」冲突。

## 重启条件

1. 出现必须直连数据库、且不能经过 Go 内核的 Rust 产品；或
2. polydb/rust 方言层出现一项 dbcore 无法用能力接口表达的能力，且两个以上产品需要。

届时先出 RFC，明确 ABI、错误码映射、连接池归属与 conformance 跨语言对拍，
再决定是否升格到 L1。