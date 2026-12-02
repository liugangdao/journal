# `journal` 迭代修改提示词（复制到 `/home/lz/Workspace/journal` 使用）

下面这段提示词已完全对齐你仓库现有的架构约束（`schema_version` 迁移规范、兼容旧备份导入、零外部依赖、禁用 `innerHTML` 与 `alert/confirm/prompt`、完整单元测试要求），直接复制发给代码助手即可：

---

```markdown
请先阅读 `README.md`、`docs/superpowers/specs/2026-11-06-trade-journal-design.md`、`internal/stats/`、`internal/store/`、`internal/api/` 和 `web/` 现有代码，严格保持本项目的工程约束（纯 Go 标准库 + `modernc.org/sqlite`、无前端构建与外部资源、严禁使用 `innerHTML` / `alert` / `confirm` / `prompt`、保持极简录入体验不增加开仓必填项），完成以下 4 项迭代：

### 1. 版本详情新增“按品种（Symbol）拆分”统计 + 开仓品种快捷候选
- **存储与规范化**：开仓或修改 `symbol` 时去除首尾空白并统一转为大写（如 `xauusd` → `XAUUSD`）；历史数据在统计聚合时同样按 `strings.ToUpper(strings.TrimSpace(symbol))` 归并。
- **后端视图（`internal/api/views.go`）**：在 `versionDetail` 中仿照 `Phases` 新增 `Symbols []symbolView`（字段含 `symbol`、`n`、`win_rate`、`expectancy`、`total_r`、`quality_n`、`avg_mfe`、`avg_mae`），按笔数 `n` 降序、同笔数按 `symbol` 字典序排列。
- **前端展示**：
  - 在版本详情页“按趋势阶段”表旁（或下方）展示“按品种拆分”表；样本数不足 `min_sample` 的品种行与阶段表保持一致的变淡样式，仅作描述性参考。
  - 开仓表单的品种输入框绑定 `<datalist>`，提供默认常用候选（`XAUUSD`、`EURUSD`、`BTCUSD`）并合并历史已用过的品种去重列表（可通过 `GET /api/overview` 返回去重 `symbols` 数组），方便一键点选防手误。

### 2. “按规则执行（纯守规样本）”独立优势检验
- **背景**：混入偶发违规单（`followed_rules == false`）会掩盖策略真实优势或造成虚假优势。
- **统计层（`internal/stats/compute.go`）**：在 `RuleSplit` 中为 `FollowedRules == true` 的已平仓子集补充独立统计：`followed_ci_ok`、`followed_ci_low`、`followed_ci_high`（当 `followed_n >= 2` 时调用相同的固定种子 `Bootstrap` 2000 次），以及在不考虑停用条件下按 `min_sample` 判定的纯守规结论 `followed_verdict`（`insufficient` / `edge` / `promising` / `none`）。
- **前端展示**：在版本详情页的“按规则 / 违规”检验区域，清晰展示守规样本的 95% 置信区间与纯守规结论标签，便于区分“策略本身是否有优势”与“执行纪律是否拖后腿”。

### 3. 持仓“已推保本”标记 + 开仓弹层实时风控黄灯提醒（软提示，不禁用保存）
- **Schema 迁移（v2 → v3）**：
  - `trades` 表新增列 `breakeven INTEGER NOT NULL DEFAULT 0`（表示持仓止损是否已推至保本/锁利，即实际在途风险降为 0R）。
  - `store.Open` 支持从版本 1 → 2 → 3 平滑自动迁移；`Export` 导出 `schema_version: 3`；`validateDump` 与 `Import` 同时兼容版本 1、2、3 的备份文件（导入 v1/v2 备份时 `breakeven` 默认为 `false`）。
  - 持仓状态（`status == "open"`）的交易可通过现有 `PATCH /api/trades/{id}` 切换 `breakeven`；首页“持仓中”列表每行提供一个简洁的一键切换“已推保本”状态按钮，勾选后该行在途风险显示为 `0R（已保本）`。
- **开仓弹层顶部风控提醒条**：`GET /api/overview` 可附带最近 48 小时内开仓或平仓交易的摘要（含 `opened_at`、`closed_at`、`r`），由前端按浏览器本地时区精确界定“本地今日”；打开“＋ 记一笔”弹层时，在顶部展示醒目但不阻断提交的警示条（无触发项时不占位）：
  1. **在途敞口提醒**：若存在 `status == "open" && !breakeven` 的未保本持仓，列出当前未保本笔数与品种（例：`当前有 1 笔在途风险持仓（XAUUSD），注意同组品种不双开、总在途风险 ≤ 2R`）。
  2. **单日频率/连亏提醒**：若本地今日已开仓笔数 `>= 2`，或本地今日已平仓交易累计 R `<= -2.0`（或今日亏损笔数 `>= 2`），提示：`今日已开 X 笔 / 今日已实现 Y R，按计划建议停手休息`。

### 4. 两处文案校准
- 平仓与编辑弹层中的“资金费”表单标签及说明更新为：`持仓与交易成本（资金费 / 隔夜息 / 手续费，付出为正、收到为负）`（后端字段名 `funding` 保持不变）。
- 版本详情中 `TopRemoved`（去掉最好 5 笔后 `E <= 0`）的提示文案调整为中性客观表述：`右偏趋势分布：去掉最好 5 笔后均值 ≤ 0（顺势策略常见特征，注意避免过早止盈或漏单）`。

### 5. 验证与文档要求
- 在 `internal/stats`、`internal/store`、`internal/api` 补充对应的表驱动单元测试（覆盖：v1/v2/v3 数据库迁移与备份导入导出兼容、`symbol` 大写归并与拆分统计、纯守规样本 Bootstrap 区间与结论、`breakeven` 切换）。
- 依次运行并通过：`gofmt -l .`、`go vet ./...`、`go test ./...`、`node --check web/app.js`。
- 同步更新 `README.md` 中的计算口径与数据库版本说明（v2 → v3）。
```
