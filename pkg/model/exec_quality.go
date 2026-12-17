package model

// ExecQualityFact 是一笔 AI 订单的执行质量事实（来自 orders/trades/decision_records 与下单时写入的 risk_json 快照）。
type ExecQualityFact struct {
	OrderID         int64   `json:"order_id"`
	Code            string  `json:"code"`
	Name            string  `json:"name"`
	Side            string  `json:"side"`
	Action          string  `json:"action"`
	OrderType       string  `json:"order_type"`
	Status          string  `json:"status"`
	TraceID         string  `json:"trace_id,omitempty"`
	StrategyID      string  `json:"strategy_id,omitempty"`
	ExperimentID    string  `json:"experiment_id,omitempty"`
	Variant         string  `json:"variant,omitempty"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
	Shares          int     `json:"shares"`
	FilledShares    int     `json:"filled_shares"`
	SignalPrice     float64 `json:"signal_price"`
	LimitPrice      float64 `json:"limit_price,omitempty"`
	StopPrice       float64 `json:"stop_price,omitempty"`
	TargetPrice     float64 `json:"target_price,omitempty"`
	AvgFillPrice    float64 `json:"avg_fill_price,omitempty"`
	Amount          float64 `json:"amount"`
	Fees            float64 `json:"fees"`
	RealizedPnL     float64 `json:"realized_pnl"`
	PriceImprovePct float64 `json:"price_improve_pct"` // 正数=优于信号价（买得更低/卖得更高）
	FrictionPct     float64 `json:"friction_pct"`      // 费用/成交额
	RealizedR       float64 `json:"realized_r,omitempty"`
	TargetR         float64 `json:"target_r,omitempty"`
	WaitSeconds     int     `json:"wait_seconds,omitempty"`
}

// ExecQualityGroup 按 A/B 变体分组的执行质量对比。
type ExecQualityGroup struct {
	Variant           string  `json:"variant"`
	Label             string  `json:"label"`
	Orders            int     `json:"orders"`
	Filled            int     `json:"filled"`
	LimitOrders       int     `json:"limit_orders"`
	LimitFilled       int     `json:"limit_filled"`
	FillRatePct       float64 `json:"fill_rate_pct"`
	LimitFillRatePct  float64 `json:"limit_fill_rate_pct"`
	AvgBuyImprovePct  float64 `json:"avg_buy_improve_pct"`
	AvgSellImprovePct float64 `json:"avg_sell_improve_pct"`
	FrictionPct       float64 `json:"friction_pct"`
	AvgRealizedR      float64 `json:"avg_realized_r"`
	AvgWaitSeconds    float64 `json:"avg_wait_seconds"`
	TotalRealizedPnL  float64 `json:"total_realized_pnl"`
}

// ExecQualitySummary 是区间内 AI 执行质量与择价复盘汇总。
type ExecQualitySummary struct {
	Start             string             `json:"start"`
	End               string             `json:"end"`
	Orders            int                `json:"orders"`
	Filled            int                `json:"filled"`
	Canceled          int                `json:"canceled"`
	Expired           int                `json:"expired"`
	Pending           int                `json:"pending"`
	LimitOrders       int                `json:"limit_orders"`
	LimitFilled       int                `json:"limit_filled"`
	BuyFilled         int                `json:"buy_filled"`
	SellFilled        int                `json:"sell_filled"`
	FillRatePct       float64            `json:"fill_rate_pct"`
	LimitFillRatePct  float64            `json:"limit_fill_rate_pct"`
	AvgBuyImprovePct  float64            `json:"avg_buy_improve_pct"`
	AvgSellImprovePct float64            `json:"avg_sell_improve_pct"`
	FrictionPct       float64            `json:"friction_pct"`
	AvgRealizedR      float64            `json:"avg_realized_r"`
	AvgTargetR        float64            `json:"avg_target_r"`
	RRealizationPct   float64            `json:"r_realization_pct"`
	AvgWaitSeconds    float64            `json:"avg_wait_seconds"`
	TotalFees         float64            `json:"total_fees"`
	TotalAmount       float64            `json:"total_amount"`
	TotalRealizedPnL  float64            `json:"total_realized_pnl"`
	Groups            []ExecQualityGroup `json:"groups"`
	Facts             []ExecQualityFact  `json:"facts"`
	HasExperiment     bool               `json:"has_experiment"`
}