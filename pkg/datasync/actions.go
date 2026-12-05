package datasync

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"aiguling/pkg/model"
	"aiguling/pkg/store"
)

// SyncActions 从东方财富分红送配数据中心抓取候选池公司行为并落库。
// PRETAX_BONUS_RMB 为每 10 股派息（税前），BONUS_IT_RATIO 为每 10 股送转合计。
func SyncActions(db *store.DB, codes []string) (int, int) {
	total, failed := 0, 0
	cli := &http.Client{Timeout: 15 * time.Second}
	for _, code := range codes {
		acts, err := fetchActions(cli, code)
		if err != nil {
			failed++
			continue
		}
		for _, a := range acts {
			if err := db.AddCorporateAction(a); err != nil {
				failed++
				continue
			}
			total++
		}
		time.Sleep(120 * time.Millisecond)
	}
	return total, failed
}

func fetchActions(cli *http.Client, code string) ([]model.CorporateAction, error) {
	num := strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(code, "sh"), "sz"), "bj")
	q := url.Values{}
	q.Set("reportName", "RPT_SHAREBONUS_DET")
	q.Set("columns", "ALL")
	q.Set("filter", fmt.Sprintf(`(SECURITY_CODE="%s")`, num))
	q.Set("pageNumber", "1")
	q.Set("pageSize", "50")
	q.Set("sortColumns", "REPORT_DATE")
	q.Set("sortTypes", "-1")
	u := "https://datacenter-web.eastmoney.com/api/data/v1/get?" + q.Encode()
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
	req.Header.Set("Referer", "https://data.eastmoney.com/")
	resp, err := cli.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("eastmoney %d", resp.StatusCode)
	}
	var body struct {
		Result *struct {
			Data []struct {
				SecurityCode string  `json:"SECURITY_CODE"`
				SecuCode     string  `json:"SECUCODE"`
				ExDate       string  `json:"EX_DIVIDEND_DATE"`
				Bonus10      float64 `json:"PRETAX_BONUS_RMB"`
				BonusIT10    float64 `json:"BONUS_IT_RATIO"`
			} `json:"data"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, err
	}
	if body.Result == nil {
		return nil, nil
	}
	var out []model.CorporateAction
	for _, r := range body.Result.Data {
		if len(r.ExDate) < 10 {
			continue // 未实施 / 无除权日
		}
		ex := r.ExDate[:10]
		if _, err := time.Parse("2006-01-02", ex); err != nil {
			continue
		}
		cash := r.Bonus10 / 10.0
		ratio := r.BonusIT10 / 10.0
		if cash <= 0 && ratio <= 0 {
			continue
		}
		if cash > 0 {
			out = append(out, model.CorporateAction{Code: code, ExDate: ex, Type: "dividend", CashPerShare: cash})
		}
		if ratio > 0 {
			out = append(out, model.CorporateAction{Code: code, ExDate: ex, Type: "split", ShareRatio: ratio})
		}
	}
	// 只保留近 400 天与未来 60 天，避免历史噪声
	now := time.Now()
	from := now.AddDate(-1, -1, 0).Format("2006-01-02")
	to := now.AddDate(0, 2, 0).Format("2006-01-02")
	kept := out[:0]
	for _, a := range out {
		if a.ExDate >= from && a.ExDate <= to {
			kept = append(kept, a)
		}
	}
	return kept, nil
}
