package main

// 个股分档资金流兜底数据源（新浪）。
//
// 背景：东财 push2 全系主机在部分网络环境下会被直接断连（RemoteDisconnected），
// 全市场快照与 StockFlow 都拿不到逐票分档数据，/api/moneyflow 只能返回
// available=false。新浪的资金流接口返回 r0/r1/r2/r3 四档主动买卖额，
// 与东财口径（超大单/大单/中单/小单）一致，可无损映射到 marketboard.FundFlow。

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"aiguling/pkg/marketboard"
)

const (
	sinaFlowURL   = "https://vip.stock.finance.sina.com.cn/quotes_service/api/json_v2.php/MoneyFlow.ssi_ssfx_flzjtj?daima="
	sinaFlowTTL   = 60 * time.Second
	sinaFlowLimit = 512
)

// sinaFlowPayload 只声明需要的数值字段，其余（name 等，含 GBK 字节）忽略。
type sinaFlowPayload struct {
	R0In  string `json:"r0_in"`
	R0Out string `json:"r0_out"`
	R0    string `json:"r0"`
	R1In  string `json:"r1_in"`
	R1Out string `json:"r1_out"`
	R1    string `json:"r1"`
	R2In  string `json:"r2_in"`
	R2Out string `json:"r2_out"`
	R2    string `json:"r2"`
	R3In  string `json:"r3_in"`
	R3Out string `json:"r3_out"`
	R3    string `json:"r3"`
}

var (
	sinaHTTP = &http.Client{Timeout: 6 * time.Second}
	sinaMu   sync.Mutex
	sinaMemo = map[string]sinaEntry{}
)

type sinaEntry struct {
	flow  *marketboard.FundFlow
	until time.Time
}

func sinaNum(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// parseSinaFlow 把四档主动买卖额换算成净流向，全零或关键字段缺失时返回 nil（不伪造 0）。
func parseSinaFlow(raw []byte) *marketboard.FundFlow {
	var p sinaFlowPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil
	}
	sum := func(in, out string) (float64, bool) {
		vi, ok1 := sinaNum(in)
		vo, ok2 := sinaNum(out)
		if !ok1 || !ok2 {
			return 0, false
		}
		return vi - vo, true
	}
	super, ok0 := sum(p.R0In, p.R0Out)
	big, ok1 := sum(p.R1In, p.R1Out)
	mid, ok2 := sum(p.R2In, p.R2Out)
	small, ok3 := sum(p.R3In, p.R3Out)
	if !ok0 || !ok1 || !ok2 || !ok3 {
		return nil
	}
	amount := 0.0
	for _, s := range []string{p.R0, p.R1, p.R2, p.R3} {
		if v, ok := sinaNum(s); ok {
			amount += v
		}
	}
	if amount <= 0 && super == 0 && big == 0 && mid == 0 && small == 0 {
		return nil
	}
	return &marketboard.FundFlow{
		Super:  super,
		Big:    big,
		Mid:    mid,
		Small:  small,
		Main:   super + big,
		Amount: amount,
	}
}

func sinaCacheGet(code string) *marketboard.FundFlow {
	sinaMu.Lock()
	defer sinaMu.Unlock()
	e, ok := sinaMemo[code]
	if !ok || time.Now().After(e.until) {
		if ok {
			delete(sinaMemo, code)
		}
		return nil
	}
	cp := *e.flow
	return &cp
}

func sinaCachePut(code string, f *marketboard.FundFlow) {
	if f == nil {
		return
	}
	sinaMu.Lock()
	defer sinaMu.Unlock()
	if len(sinaMemo) >= sinaFlowLimit {
		now := time.Now()
		for k, v := range sinaMemo {
			if now.After(v.until) {
				delete(sinaMemo, k)
			}
		}
		if len(sinaMemo) >= sinaFlowLimit {
			sinaMemo = map[string]sinaEntry{}
		}
	}
	cp := *f
	sinaMemo[code] = sinaEntry{flow: &cp, until: time.Now().Add(sinaFlowTTL)}
}

// fetchSinaFundFlow 拉取单票四档资金流；失败返回 nil，由上层决定降级提示。
func fetchSinaFundFlow(ctx context.Context, code string) *marketboard.FundFlow {
	if code == "" {
		return nil
	}
	if f := sinaCacheGet(code); f != nil {
		return f
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, sinaFlowURL+code, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
	req.Header.Set("Referer", "https://finance.sina.com.cn")
	resp, err := sinaHTTP.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return nil
	}
	f := parseSinaFlow(body)
	if f != nil {
		sinaCachePut(code, f)
	}
	return f
}
