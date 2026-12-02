# `journal` 迭代修改提示词（对齐最新 `main` 分支 `schema_version = 4`）

> 注：拉取远端最新 `origin/main` 后确认，**“策略优势只统计按规则执行的单子（剥离违规单干扰）”已经在最新代码中实现**，因此本提示词已自动剔除重复项，精准对齐当前 `schema_version = 4`、单一策略 `internal/rules` 以及 `统计 / 交易 / 规则` 三分页架构。

下面这段提示词可直接复制进 `/home/lz/Workspace/journal` 使用：

---

```markdown
请先阅读 `README.md`、`internal/rules/`、`internal/stats/`、`internal/store/`、`internal/api/` 和 `web/` 现有最新代码，严格保持本项目的工程约束（纯 Go 标准库 + `modernc.org/sqlite`、无前端构建与外部资源、严禁使用 `innerHTML` / `alert` / `confirm` / `prompt`、保持极简录入体验不增加开仓必填项），完成以下 3 项迭代：

### 1. 统计页新增“按品种（Symbol）拆分” + 开仓品种快捷候选
- **存储与规范化**：开仓或修改 `symbol` 时去除首尾空白并统一转为大写（如 `xauusd` → `XAUUSD`）；历史数据在统计聚合时同样按 `strings.ToUpper(strings.TrimSpace(symbol))` 归并。
- **后端视图（`internal/api/`）**：在统计页数据中仿照现有的“按 Setup”、“按趋势阶段”（同样**只使用按规则执行的已平仓单**）新增 `Symbols` 拆分统计（含 `symbol`、`n`、`win_rate`、`expectancy`、`total_r`、`quality_n`、`avg_mfe`、`avg_mae`），按笔数 `n` 降序、同笔数按 `symbol` 字典序排列。
- **前端展示**：
  - 在统计页与“按 Setup / 按趋势阶段”并列展示“按品种拆分”表；不足 `min_sample` 的品种行保持一致的变淡样式，只给描述性数字。
  - 记一笔弹窗的品种输入框绑定 `<datalist>`，提供默认常用候选（`XAUUSD`、`EURUSD`、`BTCUSD`）并合并历史已用过的去重大写品种列表，方便一键点选防手误。

### 2. 持仓“已推保本”标记 + 记一笔弹窗实时风控黄灯提醒（软提示，不禁用保存）
- **Schema 迁移（v4 → v5）**：
  - `trades` 表新增列 `breakeven INTEGER NOT NULL DEFAULT 0`（表示持仓止损是否已推至保本/锁利，即实际在途风险降为 0R）。
  - `store.Open` 支持从旧版本平滑迁移至版本 `5`（新建库初始版本同步更新为 `5`）；`Export` 导出 `schema_version: 5`；`validateDump` 与 `Import` 同时兼容版本 `1 ~ 5` 的备份文件（导入旧版备份时 `breakeven` 默认为 `false`）。
  - 持仓中（`status == "open"`）的交易可通过 `PATCH /api/trades/{id}` 切换 `breakeven`；首页与交易页的“持仓中”行提供一个轻量的一键切换“已推保本”按钮，开启后该笔在途风险显示为 `0R（已保本）`。
- **记一笔弹窗风控提醒条**：`GET /api/overview` 附带最近 48 小时内开仓或平仓交易的轻量时间与 R 摘要，由前端按浏览器本地时区精确界定“本地今日”；打开“记一笔”弹窗时，在显著位置展示醒目但不阻断提交的黄字提醒（无触发项时不占位）：
  1. **在途敞口提醒**：若存在 `status == "open" && !breakeven` 的未保本持仓，列出未保本笔数与品种（例：`当前有 1 笔在途风险持仓（XAUUSD），注意福汇品种不双开、总在途风险 ≤ 2R`）。
  2. **单日频率/连亏提醒**：若本地今日已开仓笔数 `>= 2`，或本地今日已平仓累计 R `<= -2.0`（或今日亏损笔数 `>= 2`），提示：`今日已开 X 笔 / 今日已实现 Y R，按计划建议停手休息`。

### 3. 两处文案校准
- 平仓与编辑弹窗中的“资金费”表单标签及说明补充为：`资金费 / 隔夜息 / 手续费（付出为正，收到为负）`（后端字段名 `funding` 及当前权益计算逻辑保持不变）。
- 统计页中 `TopRemoved`（去掉最好 5 笔后 `E <= 0`）的警示文案调整为中性客观表述：`右偏趋势分布：去掉最好 5 笔后均值 ≤ 0（顺势策略常见特征，注意避免过早止盈或漏单）`。

### 4. 验证与文档要求
- 在 `internal/store`、`internal/api`（及涉及的 `internal/stats`）补充表驱动单元测试，覆盖：旧版至 v5 数据库自动迁移、v1~v5 备份导入导出兼容、`symbol` 大写归并与按守规单拆分统计、`breakeven` 状态切换。
- 依次运行并通过：`gofmt -l .`、`go vet ./...`、`go test ./...`、`node --check web/app.js`。
- 同步更新 `README.md` 中的计算口径与版本说明。
```
