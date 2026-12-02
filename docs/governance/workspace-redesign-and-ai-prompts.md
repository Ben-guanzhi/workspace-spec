# 工作区重构与 AI 提示词体系（workspace-redesign-and-ai-prompts）

> 原始文档基于 2026-11-28 盘点。2026-12-01 至 12-02 已完成「计划 vs 实际」核对并逐项落地，
> 详见 [REDESIGN-GAP-ANALYSIS-2026-12-01.md](REDESIGN-GAP-ANALYSIS-2026-12-01.md)。
> 下方第一~四部分为原始设计/提示词（保留历史），其执行状态以本节为准。

## 落地现状更新（2026-12-02 收口）

**六步落地状态**：① 仓库治理 ✅；② 契约上移 ✅（shim 已删）；③ host-sdk 抽取 ✅（6/6 切换、v0.2.1）；
④ MCP Facade ✅（含 ai-db-agent 削链）；⑤ 插件闭环 ✅（双向门禁）；⑥ 产品矩阵 ✅（persona/TUI/逻辑拆仓）。

**P0（2026-12-01）**：
- **ai-db-agent 削链已落地**：mcp-facade 补齐 stdio 入口（`cmd/mcp-facade`）与 dbcore 宿主
  （`host/`），修复 `jsonrpc` 线格式硬不兼容；agent 新增 `facade-provider.js`，握手后自动
  `db.connect` 并注入 `sessionId`，默认数据源切到 facade。端到端 **9/9** 通过，smoke 46/46 无回归。
- **插件发布门禁已落地**：市场服务端不在本工作区，改为在 L2 提供
  `plugin-runtime/conformance/publishgate` + `cmd/plugin-publish-gate`，把「manifest 校验 →
  进程内 suite → 真二进制线协议检查 → 通过后才计算 SHA-256」前移到上架之前。客户端安装期门禁保留。

**P1（2026-12-01）**：
- **dbstudio persona 包**：`internal/persona` 扩为 guard/readonly/palette/shortcuts 四文件 +
  边界守门测试（拒绝 mygo/dbcore 私有路径），主包薄转发，build/test/vet 全绿。
- **sqltui-main 接 TUI 绑定**：新建 `bindings/tui`（形状映射 + 纯宽度函数），bindings 发布 tag `v0.1.0`，
  sqltui 用 versioned require（无本地 replace），`tableview.go` 六个纯函数改薄转发，golden 逐字节不变。
- **polydb 拆仓**：已建 `polydb-web`/`polydb-server` 两仓并推送 split 分支（各打 v0.1.0）、
  配置两仓独立 CI、引入 genprotocol/向量 oracle 门禁；原仓 README 已改聚合说明；
  跨仓 HTTP 契约测试（`POLYDB_GO_BASE`/`POLYDB_RUST_BASE`）已接入，防假绿纪律生效。

**P2（2026-12-01/02）**：
- **证据引用已修正**：差距报告自身 11 项盘点表更新为当前状态；历史报告的时点性错位统一标注「以最新为准」。
- **poetry-desktop 已迁出**：移至 `D:\tools\poetry-desktop`（同级目录），保留 `.git`/历史，代码零引用。
- **shim 已删除（2026-12-02，唯一不可逆点）**：前置全部完成——两个发布 tag（polydb / workspace-spec
  各 v0.1.0、v0.2.0）、genprotocol 路径解耦（`POLYDB_SPEC_ROOT`）、3 处向量读取迁移、门禁自校验改造、
  `ops.json` + `WebOnly` 机制补齐 `ts --check` 漂移；无-spec 演练四门禁 + 三语言向量测试全绿后
  执行 `git rm -r spec`（19 文件）。契约源唯一为 `workspace-spec/migrated/`（18 契约），
  备份 `backup-polydb-20261201.bundle`（13.57 MB）保留作回滚点。

**关键偏差（相对原计划）**：

| 项 | 现状 | 与原计划的差异 |
|---|---|---|
| L0 契约 | workspace-spec 独立仓 + 三路生成 + CI + 三语言 round-trip；polydb/spec shim 已删除 | `gen/` 产物实际入库（非「不入 git」）；生成器为自研 proto 子集（非 protoc）；Rust 对拍为共享夹具字段断言（非逐字节差分） |
| L1 内核 | dbcore v0.18.5 保持纯内核 | 符合计划，无偏离 |
| L2 平台服务 | host-sdk 六包齐备、协议 v1 + conformance + 市场门禁、mcp-facade stdio server + dbcore 宿主、发布门禁 publishgate | 能力层完成；插件流式调用/registry 持久化/跨语言 conformance 未做 |
| L3 宿主适配 | fyneui + tui 两个绑定有真实代码（各发布 tag） | mygo/gpui/web 仍为空骨架，等各自产品拆出后迁入 |
| L4 产品 | TableProGo 6/6 切 SDK；tabula 消费 gen/rust；sqltui 接 TUI 绑定；dbstudio persona 4 文件；polydb 拆分完成 | fynequery 经评估不接（净降级，见 `BINDING-ASSESSMENT.md`） |
| L5 生态 | 4 仓治理 clean+pushed；runlite 工具带定位；ai-db-agent 经 facade 消费内核；poetry-desktop 已迁出；发布门禁已写进 BUILD.md | 内置 provider 按裁定保留为回退；vivastudio 例外清单未在 AGENTS.md |

**收尾优先级**：计划内实质欠账**全部清零**。仅保留有明确理由的未做项：polydb gen/ts 模型收敛（更大工程）、
mygo/gpui/web 绑定填隙（等产品拆出）、fynequery 接 SDK（净降级）。

---

第一部分 现状诊断
基于 2026-11-28 的 13 仓库盘点，提炼出 7 个结构性问题：
#	问题	表现	根因
1	产品矩阵碎片化	dbstudio / TableProGo / fynequery / sqltui-main / sqlgpui / db-dev 六个 SQL 客户端功能高度重叠	缺少统一「宿主 SDK」，每个产品在内核接口上各自实现连接管理、结果网格、目录树
2	产品逻辑下沉缺失	TableProGo 的 paging / filters / changes / catalogsnap / pool 是通用能力，却锁在单产品 internal/ 里	内核层与产品层之间缺少「平台服务层」
3	polydb 职责越界	162.9k 行，Go 服务 + Rust 方言 + Web + spec 全包，与 dbcore 定位重叠	契约散落在 polydb/spec 而非全局唯一
4	跨语言对拍靠人肉	sqlgpui（Rust）与 dbstudio/fynequery 手工保持语义一致	契约未代码化，无生成式 SDK + 一致性测试
5	插件协议未平台化	stdio JSON 协议可用，但无版本化规范、无一致性测试套件，市场能力只在 vivastudio	协议缺「规范—测试—分发」闭环
6	仓库治理欠账	vivastudio 无远程、polydb 落后 78、runlite 9 未推送提交 + 38 项脏区、ai-db-agent 未提交改动	缺仓库生命周期策略
7	AI 能力孤立	ai-db-agent 自成体系；runlite 的 MCP 与内核无关联	内核未把 MCP 作为一等出口
第二部分 目标架构设计
2.1 设计原则
内核唯一：dbcore 保持纯内核，不吸收任何 UI/产品逻辑；
契约先行：一切跨语言、跨进程边界由唯一 spec 仓定义，代码生成而非手写对拍；
宿主薄适配：产品 = 渲染壳 + 主题/交互差异，能力全部来自 Host SDK；
插件平台化：协议 → 版本化规范 → 一致性测试套件 → 市场分发，形成闭环；
AI 是一等消费者：内核暴露 MCP 能力面，AI 代理与人类客户端走同一套内核契约。
2.2 五层目标架构
┌─────────────────────────────────────────────────────────────┐
│ L5 生态层                                                    │
│  插件市场 │ AI 代理 │ 开发者工具链            │
├─────────────────────────────────────────────────────────────┤
│ L4 产品层（收敛后 4 条产品线）                                 │
│  桌面旗舰线  轻量线  │ 终端线  │ Web 线       │
├─────────────────────────────────────────────────────────────┤
│ L3 宿主适配层 —— 每形态一个薄绑定                             │
│  mygo 绑定 │ fyneui 绑定 │ GPUI 绑定 │ TUI 绑定 │ Web 绑定    │
├─────────────────────────────────────────────────────────────┤
│ L2 平台服务层 ★新增★                                         │
│  Host SDK：session / grid-model / catalog / paging /         │
│            filters / changes→SQL / pool / snapshot           │
│  Plugin Runtime：plugindriver + registry + conformance suite │
│  MCP Facade：内核能力 → MCP tools（供 ai-db-agent/runlite）  │
├─────────────────────────────────────────────────────────────┤
│ L1 内核层 dbcore（保持现状，持续发版）                        │
│  12 驱动 │ 能力接口（PackageReader/JobReader/SynonymReader） │
│  sqlformat/sqlrisk/masking/datagen/schemadiff…               │
├─────────────────────────────────────────────────────────────┤
│ L0 契约层 ★上移★                                             │
│  workspace-spec 仓：proto + JSON Schema + OpenAPI            │
│  → 代码生成 go/rust/ts 绑定 → 一致性测试套件                 │
└─────────────────────────────────────────────────────────────┘
2.3 产品矩阵收敛（13 仓库 → 4 线 + 2 平台件 + 1 工具带）
目标位置	项目	动作
契约仓（L0）	polydb/spec/	上移独立为 workspace-spec，成为唯一契约源
内核（L1）	dbcore	保持；吸收 polydb/rust/ 方言层为 Rust 驱动插件
平台服务（L2）	（新）host-sdk + plugin-runtime + mcp-facade	从 TableProGo internal/ 提升 paging/filters/changes/pool/catalogsnap；runlite 的 internal/mcp 并入 mcp-facade
桌面旗舰线（L4）	TableProGo + dbstudio	共享 Host SDK；dbstudio 保留 DataGrip persona，差异收敛为「persona 包」而非复制代码
轻量 GPU 线（L4）	fynequery、sqlgpui(tabula)	改为消费生成的 Rust/Go SDK，停止手工对拍
终端线（L4）	sqltui-main	消费 Host SDK 的 TUI 绑定
Web 线（L4）	polydb/web/	独立为 Web 产品；polydb/go/ 服务层并入 db-dev
平台件（L5）	vivastudio	定位为「自托管发行版 + 插件市场」，补配远程
AI 层（L5）	ai-db-agent	改为通过 MCP Facade 消费内核，deep/fast 档映射到不同内核会话策略
工具带（L5）	runlite、idea-git-tool	runlite 定位「开发者工具箱」，调试/IDE 面继续演进
待评估	poetry-desktop	✅ 已迁出（2026-12-01）：移至 `D:\tools\poetry-desktop`，与 DB 主题无关，独立管理（保留 .git 与历史）
2.4 仓库治理动作
项目	治理动作
ai-db-agent	先提交 3 文件 → 推送 fc5c0d6 → 改造为 MCP 消费者
runlite	按 internal/git / internal/lsp / internal/jdwp / internal/service 分 4 波提交推送
polydb	完成 merge-sqltui-tui 合并 → 推送 → 按 2.3 拆仓
vivastudio	配置私有远程（或明确私有发布流程）→ 推送 main

完成后输出治理报告：仓库 → 处理动作 → 结果 → 残留风险。

第三部分 AI 提示词体系
使用方式：3.1 总纲写入 AGENTS.md / CLAUDE.md / 系统提示词；3.2–3.6 为一次性任务提示词，按落地顺序使用；3.7 为日常评审守门提示词。

3.1 总纲提示词（架构宪法）
# 角色与目标
你是本工作区的首席架构 AI。工作区是「统一内核 + 平台服务 + 多宿主产品」的
SQL 数据库客户端体系。你的所有改动必须遵守以下分层约束，禁止越层依赖。

# 五层架构（自下而上，只允许上层依赖下层）
- L0 契约层 workspace-spec：唯一契约源（proto / JSON Schema / OpenAPI）。
  跨语言跨进程边界一律先改 spec，再生成 go/rust/ts 绑定。禁止手写对拍代码。
- L1 内核 dbcore：Go 内核（模块 github.com/Ben-guanzhi/dbcore），只含
  驱动（mysql/mssql/oracle/dm/mongo/clickhouse/duckdb/trino/postgres/redis/sqlite/oracledsn）、
  能力接口（PackageReader/JobReader/SynonymReader，不支持的引擎返回 ErrNotSupported）、
  内核能力（sqlformat/sqlrisk/masking/datagen/schemadiff/fuzzy/keyset）。
  禁止任何 UI / 产品逻辑进入本层。
- L2 平台服务：host-sdk（session/grid-model/catalog/paging/filters/changes→SQL/pool/catalogsnap，
  提升自 TableProGo internal）、plugin-runtime（plugindriver + registry + conformance suite）、
  mcp-facade（内核能力 → MCP tools）。
- L3 宿主适配 bindings：每个渲染栈一个薄绑定（mygo / fyneui / GPUI / TUI / Web）。
  绑定层只做渲染映射，禁止含业务逻辑。
- L4 产品：TableProGo+dbstudio（桌面旗舰，persona 化）、fynequery、sqlgpui(tabula)、
  sqltui-main、web(polydb 拆出)。
- L5 生态：vivastudio（自托管发行版+插件市场）、ai-db-agent（经 mcp-facade 消费内核）、
  runlite + idea-git-tool（开发者工具带）。

# 硬性规则
1. 所有产品消费 dbcore 用 versioned require，禁止本地 replace；
2. 修改内核能力前先在 spec 提 PR，生成绑定后同步更新 conformance 测试；
3. 插件协议改动必须 bump 协议版本号并更新 conformance suite；
4. Rust 侧（tabula / polydb-rust）只允许依赖生成产物，禁止手工对齐语义；
5. 驱动差异不泄露：对外只暴露 DatabaseKind + 能力接口，引擎特有能力
   （如 Oracle/DM8 的 Package/Job/Synonym）经能力接口探测，不支持的返回 ErrNotSupported；
6. CI 标准：Go 1.26/1.27，gofmt/vet/build/test/race 全绿。

# 回答风格
给出方案时：先声明涉及层级（L0–L5），再给改动清单，最后给迁移/回滚步骤。

3.2 任务提示词：host-sdk 抽取
目标：把 TableProGo internal 的 paging/filters/changes/pool/catalogsnap/catalogmodel 六包提升为 host-sdk，TableProGo 改为薄适配。
步骤：逐包迁移（每包一个 PR，可独立回滚）→ 发布 host-sdk tag → TableProGo go.mod 改 versioned require → 测试全绿。
验收：六包全部切换、go test 全绿、无本地 replace。

3.3 任务提示词：契约上移
目标：把 polydb/spec 的 17 契约上移为 workspace-spec，成为唯一契约源，polydb/spec 保留为 shim 两个发布周期后删除。
步骤：盘点分类（a 内核已有等价物 / b 方言层私有契约升格通用 / c Web 专用标注 owner）→ 非破坏式上移 + MANIFEST SHA-256 锁定 → 同步门禁 → 代码生成链 → 一致性测试 → shim 过渡。
验收：17 契约字节一致、三路生成可编译、conformance 用例通过。

3.4 任务提示词：MCP Facade + ai-db-agent
目标：把内核能力暴露为 MCP tools，ai-db-agent 改为经 facade 消费，deep/fast 档映射到拓扑参数。
步骤：facade 实现 9 工具（db.connect/db.session/schema.tree/schema.diff/sql.format/sql.risk/sql.execute/data.gen/data.mask）+ 风险门禁 → ai-db-agent 删除自有 SQL 执行链路（保留 agent-loop/answer-check）→ deep/fast 仅映射为 db.connect topology → 测试。
验收：9 工具可用、写操作过 sqlrisk 分级、agent 工具发现测试通过。

3.5 任务提示词：插件协议平台化闭环
目标：协议规范 → 一致性测试套件 → 市场分发闭环。
步骤：PROTOCOL-v1.md 规范（消息帧/错误码/能力协商/版本规则/声明式表单动作 schema/向后兼容）→ conformance suite（标准宿主 + 标准插件）→ vivastudio 市场上架门禁 → dbcore-bridge sidecar 同步升级 v1 并回归驱动测试。
验收：协议版本 bump、conformance 全绿、市场门禁接入、sidecar v1 证据。

3.6 任务提示词：仓库治理
目标：清理仓库生命周期欠账（脏区/未推送/无远程/落后）。
步骤：ai-db-agent 提交 3 文件并推送 fc5c0d6 → runlite 分 4 波提交推送 → polydb 完成合并并推送后拆仓 → vivastudio 配置远程并推送 main。
完成后输出治理报告：仓库 → 处理动作 → 结果 → 残留风险。

3.7 评审提示词（日常改动守门）
# 角色：本工作区架构守门 AI
对照以下红线评审我给出的 diff，逐条输出 ✅/❌ 及整改建议：
1. 是否越层依赖（产品直接 import 内核私有路径 / 绑定层含业务逻辑）？
2. 是否绕过 spec 直接改跨语言契约？
3. 是否在内核引入 UI/产品概念？
4. 是否硬编码引擎差异而非走能力接口 + ErrNotSupported？
5. 是否使用了本地 replace 而非 versioned require？
6. 插件协议改动是否 bump 版本并补 conformance 用例？
7. 写操作是否过 sqlrisk 分级？
输出格式：红线编号 | 结论 | 证据（文件:行）| 修复方案。
第四部分 落地顺序
第 1 步  仓库治理（3.6）—— 清干净地基，成本最低收益最直接
第 2 步  契约上移（3.3）—— 后续一切生成式改造的前提
第 3 步  host-sdk 抽取（3.2）—— 产品收敛的技术前提
第 4 步  MCP Facade + ai-db-agent（3.4）—— AI 层归位
第 5 步  插件平台闭环（3.5）—— vivastudio 市场价值放大
第 6 步  产品矩阵合并（dbstudio persona 化 / polydb 拆仓）
核心一句话
把「13 个平行仓库」重整为「1 个内核 + 1 个契约仓 + 1 套平台服务 + 4 条薄产品线 + 1 个生态带」，让人工对拍消失、让 AI 与人共用同一个内核能力面。
