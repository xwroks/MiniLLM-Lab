package f10

// FinancialReport 是一只股票的财务主要指标（东财 F10「主要指标」）。
// 金额单位统一为元，比例字段为百分数（例如 ROE=24.47 表示 24.47%）。
type FinancialReport struct {
	ReportDate   string  `json:"report_date"`    // 报告期，如 2026-09-30
	ReportName   string  `json:"report_name"`    // 报告名，如 2026三季报
	EPS          float64 `json:"eps"`            // 基本每股收益
	BPS          float64 `json:"bps"`            // 每股净资产
	Revenue      float64 `json:"revenue"`        // 营业总收入
	RevenueYoY   float64 `json:"revenue_yoy"`    // 营业总收入同比 %
	NetProfit    float64 `json:"net_profit"`     // 归母净利润
	NetProfitYoY float64 `json:"net_profit_yoy"` // 归母净利润同比 %
	DeductProfit float64 `json:"deduct_profit"`  // 扣非归母净利润
	ROE          float64 `json:"roe"`            // 加权净资产收益率 %
	GrossMargin  float64 `json:"gross_margin"`   // 销售毛利率 %
	NetMargin    float64 `json:"net_margin"`     // 销售净利率 %
	DebtRatio    float64 `json:"debt_ratio"`     // 资产负债率 %
	CashPerShare float64 `json:"cash_per_share"` // 每股经营现金流
	TotalAssets  float64 `json:"total_assets"`   // 总资产
	TotalEquity  float64 `json:"total_equity"`   // 归母权益
	TotalShare   float64 `json:"total_share"`    // 总股本（股）
}

// Holder 是一期十大（流通）股东里的一个席位。
type Holder struct {
	EndDate   string  `json:"end_date"`
	Rank      int     `json:"rank"`
	Name      string  `json:"name"`
	HoldNum   float64 `json:"hold_num"`   // 持股数（股）
	HoldRatio float64 `json:"hold_ratio"` // 占总股本或流通股比例 %
	Change    string  `json:"change"`     // 较上期变动，如「不变」「-18040」
	Type      string  `json:"type"`       // 股东性质
	MarketCap float64 `json:"market_cap"` // 持仓市值
}

// HolderCount 是股东户数与户均持股，用来观察筹码集中度。
type HolderCount struct {
	EndDate      string  `json:"end_date"`
	HolderNum    int64   `json:"holder_num"`
	PrevNum      int64   `json:"prev_num"`
	Change       int64   `json:"change"`
	ChangeRatio  float64 `json:"change_ratio"`   // 户数变动 %
	AvgMarketCap float64 `json:"avg_market_cap"` // 户均市值
	AvgHoldNum   float64 `json:"avg_hold_num"`   // 户均持股
	ClosePrice   float64 `json:"close_price"`    // 报告期收盘价
}

// OrgInfo 是公司概况。
type OrgInfo struct {
	Name         string `json:"name"`
	NameEn       string `json:"name_en"`
	FormerName   string `json:"former_name"`
	Industry     string `json:"industry"`      // 东财行业分类
	CSRCIndustry string `json:"csrc_industry"` // 证监会行业
	Chairman     string `json:"chairman"`
	LegalPerson  string `json:"legal_person"`
	Secretary    string `json:"secretary"`
	Tel          string `json:"tel"`
	Email        string `json:"email"`
	Website      string `json:"website"`
	Address      string `json:"address"`
	RegAddress   string `json:"reg_address"`
}

// MainOp 是一条主营构成（按产品/地区/行业拆分）。
type MainOp struct {
	ReportDate  string  `json:"report_date"`
	ItemType    string  `json:"item_type"` // 上游口径：1/2/3 对应 产品/地区/行业
	ItemName    string  `json:"item_name"`
	Income      float64 `json:"income"`       // 主营收入
	IncomeRatio float64 `json:"income_ratio"` // 占总营收 %
	GrossRatio  float64 `json:"gross_ratio"`  // 毛利率 %
}

// BoardMember 是板块成分股的一只标的。
type BoardMember struct {
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	ChangePct float64 `json:"change_pct"`
	TotalCap  float64 `json:"total_cap"`
	PE        float64 `json:"pe"`
	PB        float64 `json:"pb"`
}

// BoardPage 是一页板块成分。
type BoardPage struct {
	Board   string        `json:"board"`
	Total   int           `json:"total"`
	Members []BoardMember `json:"members"`
}
