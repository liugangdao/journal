package rules

// version2 只保留一种 Setup：1H 趋势早中期，推动浪之后的窄幅区间顺势突破，measured move 出场。
var version2 = Version{
	No: 2,
	Rules: `Vegas 顺势 v2：1H 趋势早中期 · 窄幅区间突破（单一模式）

一、核心原则
只做顺势动量释放：1H 趋势前中期，推动浪之后出现窄幅区间，
用 stop order 顺势突破入场，measured move 出场。
品种：XAUUSD、EURUSD、BTCUSD。

二、背景过滤（任一不满足即放弃）
1. 方向：只顺 1H Vegas 方向；K 线反复穿越 Vegas、来回拉锯时空仓。
2. 阶段：只做本轮趋势的第 1～2 次蓄势；第 3 次及以后，或看不清阶段，放弃。
3. 空间：measured move 目标价之前，不能有 4H Vegas 或 4H 强前高/前低挡住，
   且目标距离入场价至少 2R。

三、唯一 Setup：推动浪 + 窄幅区间
1. 推动浪：连续同向大实体 K 线，影线短、重叠少，脱离或顺沿 1H Vegas 推进。
2. 窄幅区间：推动浪后 K 线变小、互相重叠，横盘或小旗形；
   回撤不破推动浪中点；区间内没有双向大 K 线乱扫。
3. 宽幅区间（高度接近推动浪，或有双向大 K 线）：不做；
   等区间内靠顺势一侧边缘出现窄幅区间，再按本 Setup 执行。
4. 高潮大 K 线：
   - 从窄幅区间顺势突破出来的大 K 线 = 正常突破，由已挂的 stop order 成交；
   - 错过挂单或没有前置窄幅区间的大 K 线：不市价追，等它后面形成新的窄幅区间。
5. 画线：1H Vegas、窄幅区间上下沿、推动浪起止点、4H 关键阻力/支撑。

四、入场与止损
1. 入场：在窄幅区间顺势一侧边缘外挂 stop order（边缘 + 点差 + 几个点缓冲）；
   没触发就不进场，绝不市价抢跑。
2. 撤单：价格先突破区间另一侧，立即撤单。
3. 止损：窄幅区间另一侧外沿，即本次回调形成的最近一个低点（做空为高点），
   留出点差缓冲；不放到推动浪起点。
4. 区间太宽导致止损过大、2R 空间不够：说明不是窄幅区间，放弃。

五、出场：measured move
1. 目标价 = 突破点 + 推动浪高度（推动浪起点到终点的距离，从突破点顺势投射）。
2. 开仓时同时挂好止损和目标价限价单，确认能平静接受这 1R 亏损。
3. 保护止损：突破后走出新一段 1H 顺势推进、形成新的次级波段高低点，
   可把止损推到该波段点外侧。只能往有利方向推，不能放宽。

六、死手纪律
1. 突破后回踩测试突破口属于正常洗盘。
2. 挂好单后关盘，或只在整点收线时查看。
3. 只在三种情况离场：碰到止损、到达目标、保护止损被触发。
4. 例外（仅此两条）：重大数据发布前、XAU/EUR 周五收盘前，可以手动平仓。`,
	Guide: []GuideSection{
		{Title: "背景过滤：任一不满足即放弃", Points: []string{
			"只顺 1H Vegas 方向",
			"只做本轮趋势的第 1～2 次蓄势；第 3 次及以后，或看不清阶段，放弃",
			"measured move 目标价之前没有 4H Vegas 或 4H 强前高/前低挡住，且目标距离入场价至少 2R",
		}},
		{Title: "这些情况不做", Tone: "warn", Points: []string{
			"K 线反复穿越 Vegas、来回拉锯：空仓",
			"宽幅区间（高度接近推动浪，或有双向大 K 线）：等区间内靠顺势一侧边缘出现窄幅区间",
			"错过挂单或没有前置窄幅区间的高潮大 K 线：不市价追，等它后面形成新的窄幅区间",
		}},
		{Title: "Setup · 推动浪 + 窄幅区间", Points: []string{
			"推动浪：连续同向大实体 K 线，影线短、重叠少，脱离或顺沿 1H Vegas 推进",
			"窄幅区间：K 线变小、互相重叠，横盘或小旗形",
			"回撤不破推动浪中点；区间内没有双向大 K 线乱扫",
			"从窄幅区间顺势突破出来的大 K 线是正常突破，由已挂的 stop order 成交",
		}},
		{Title: "入场", Points: []string{
			"在窄幅区间顺势一侧边缘外挂 stop order（边缘 + 点差 + 几个点缓冲）",
			"没触发就不进场，绝不市价抢跑",
			"价格先突破区间另一侧，立即撤单",
		}},
		{Title: "止损", Points: []string{
			"窄幅区间另一侧外沿，即本次回调形成的最近一个低点（做空为高点），留出点差缓冲",
			"不放到推动浪起点：那样 1R 比推动浪还大，measured move 到不了 2R",
			"区间太宽导致止损过大、2R 空间不够：说明不是窄幅区间，放弃",
		}},
		{Title: "出场：measured move", Points: []string{
			"目标价 = 突破点 + 推动浪高度（推动浪起点到终点的距离）",
			"开仓时同时挂好止损和目标价限价单，确认能平静接受这 1R 亏损",
			"突破后形成新的 1H 次级波段高低点，可把止损推到该波段点外侧；只能往有利方向推",
		}},
		{Title: "死手纪律", Points: []string{
			"突破后回踩测试突破口属于正常洗盘",
			"挂好单后关盘，或只在整点收线时查看",
			"只在碰到止损、到达目标、保护止损被触发时离场",
			"例外仅两条：重大数据发布前、XAU/EUR 周五收盘前，可以手动平仓",
		}},
		{Title: "要画的线", Points: []string{"1H Vegas", "窄幅区间上下沿", "推动浪起止点", "4H 关键阻力/支撑"}},
	},
	KeyLevel:       "回调",
	Setups:         []string{RangeBreakout},
	ExitPlans:      []string{MeasuredMove},
	TargetRequired: true,
	Items: []Item{
		{Key: "no_chop", Section: "背景", Label: "K 线没有反复穿越 1H Vegas，不在来回拉锯", Kind: Rule},
		{Key: "early_stage", Section: "背景", Label: "本轮趋势的第 1～2 次蓄势，阶段看得清", Kind: Rule},
		{Key: "room_2r", Section: "背景", Label: "目标价前没有 4H Vegas 或 4H 强前高/前低挡住，且目标 ≥ 2R", Kind: Rule},
		{Key: "impulse", Section: "Setup", Label: "推动浪：连续同向大实体 K 线，影线短、重叠少", Kind: Rule},
		{Key: "narrow_range", Section: "Setup", Label: "窄幅区间：K 线变小、互相重叠，回撤不破推动浪中点，没有双向大 K 线", Kind: Rule},
		{Key: "lines_drawn", Section: "画线", Label: "已画 1H Vegas、窄幅区间上下沿、推动浪起止点、4H 关键位", Kind: Rule},
		{Key: "stop_order", Section: "入场", Label: "在窄幅区间边缘外挂 stop order 成交，没有市价追", Kind: Rule},
		{Key: "stop_placed", Section: "止损", Label: "止损在窄幅区间另一侧外沿（本次回调的最近低点 / 高点），留出点差缓冲", Kind: Rule},
		{Key: "accept_loss", Section: "心态", Label: "止损和目标价都已挂好，这笔 1R 亏损我能接受", Kind: Rule},
	},
	Deviations: []Deviation{
		{Key: "moved_stop", Label: "持仓中放宽止损，或不是在新的次级波段形成后推保护止损"},
		{Key: "early_exit", Label: "提前离场（没碰止损、目标或保护止损；重大数据前、XAU/EUR 周五收盘前的手动平仓不算）"},
		{Key: "unplanned_add", Label: "加仓或其他计划外操作"},
	},
}
