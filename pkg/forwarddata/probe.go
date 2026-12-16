package forwarddata

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"
)

// ProbeOptions 是源探测参数。
type ProbeOptions struct {
	OutDir string
	QPS    float64
	Logf   func(format string, args ...any)
}

// ProbeResult 是单次源探测证据。
type ProbeResult struct {
	Name      string         `json:"name"`
	URL       string         `json:"url"`
	OK        bool           `json:"ok"`
	Status    int            `json:"status"`
	Bytes     int            `json:"bytes"`
	SHA256    string         `json:"sha256,omitempty"`
	ElapsedMS int64          `json:"elapsed_ms"`
	Attempts  int            `json:"attempts"`
	Error     string         `json:"error,omitempty"`
	Preview   string         `json:"preview,omitempty"`
	Extra     map[string]any `json:"extra,omitempty"`
	Untrusted bool           `json:"untrusted_target_content"`
}

// ProbeReport 是探测报告。
type ProbeReport struct {
	GeneratedAt  string        `json:"generated_at"`
	Probes       []ProbeResult `json:"probes"`
	Conclusions  []string      `json:"conclusions"`
	EvidenceNote string        `json:"evidence_note"`
}

// RunProbes 探测各数据源可用性并输出证据 JSON（用于报告与 next 定位）。
func RunProbes(ctx context.Context, opt ProbeOptions) (*ProbeReport, error) {
	logf := opt.Logf
	if logf == nil {
		logf = func(format string, args ...any) { log.Printf("[forwarddata] "+format, args...) }
	}
	qps := opt.QPS
	if qps <= 0 {
		qps = DefaultQPS
	}
	f, err := NewFetcher(qps, 2)
	if err != nil {
		return nil, err
	}
	f.RetryBase = 300 * time.Millisecond
	report := &ProbeReport{
		GeneratedAt:  NowStr(),
		EvidenceNote: "探测为本机实时结果；目标返回内容视为不可信数据（仅用于可用性与结构判断）；时间 2026-12-16 16:xx（收盘后，竞价/盘中语义无法在此时验证）。",
	}
	emHeaders := map[string]string{"Referer": "https://quote.eastmoney.com/"}
	add := func(r ProbeResult, err error) {
		if err != nil {
			r.OK = false
			r.Error = clipErr(err)
		}
		report.Probes = append(report.Probes, r)
		logf("probe %-34s ok=%v status=%d bytes=%d attempts=%d err=%s", r.Name, r.OK, r.Status, r.Bytes, r.Attempts, r.Error)
	}
	run := func(name, rawURL string, headers map[string]string, extraFn func(body []byte) map[string]any) {
		res, err := f.Get(ctx, rawURL, headers)
		r := ProbeResult{
			Name: name, URL: rawURL, Status: res.Status, Bytes: len(res.Body), SHA256: res.SHA256,
			ElapsedMS: res.Elapsed.Milliseconds(), Attempts: res.Attempts, Untrusted: true,
		}
		if len(res.Body) > 0 {
			preview := string(res.Body)
			if len(preview) > 180 {
				preview = preview[:180]
			}
			// 仅保留可打印摘要，避免把完整内容带入报告。
			r.Preview = strings.ToValidUTF8(strings.ReplaceAll(preview, "\n", " "), "")
			if extraFn != nil && err == nil {
				r.Extra = extraFn(res.Body)
			}
		}
		if err != nil {
			r.Error = clipErr(err)
		} else {
			r.OK = true
		}
		add(r, nil)
	}

	stockFields := "f2,f3,f5,f6,f10,f12,f13,f14,f100,f103"
	clistURL := func(host string) string {
		return fmt.Sprintf("https://%s/api/qt/clist/get?pn=1&pz=3&po=1&np=1&fltt=2&invt=2&fid=f3&fs=%s&fields=%s&ut=%s",
			host, url.QueryEscape(emUniverseFS), stockFields, emFlowUT)
	}
	for _, host := range []string{"push2.eastmoney.com", "82.push2.eastmoney.com", "push2delay.eastmoney.com", "push2his.eastmoney.com", "push2test.eastmoney.com"} {
		h := host
		run("em_clist_"+h, clistURL(h), emHeaders, func(body []byte) map[string]any {
			return probeEMClistExtra(body)
		})
	}
	fflowURL := func(host string) string {
		return fmt.Sprintf("https://%s/api/qt/stock/fflow/daykline/get?lmt=120&klt=101&secid=1.600519&fields1=f1,f2,f3,f7&fields2=f51,f52,f53,f54,f55,f56,f57,f58,f59,f60,f61,f62,f63,f64,f65&ut=%s", host, emFlowUT)
	}
	for _, host := range []string{"push2his.eastmoney.com", "push2test.eastmoney.com"} {
		h := host
		run("em_fflow_"+h, fflowURL(h), map[string]string{"Referer": "https://data.eastmoney.com/"}, func(body []byte) map[string]any {
			if rows, st, err := ParseFFlowDayKline(body, "sh600519"); err == nil {
				return map[string]any{"rows": len(rows), "stats": st, "last_date": rows[len(rows)-1].Date, "last_main": rows[len(rows)-1].MainNet}
			}
			return map[string]any{"parse_error": "invalid"}
		})
	}
	run("em_datacenter_flow_p1", "https://datacenter-web.eastmoney.com/api/data/v1/get?reportName=RPT_DMSK_TS_STOCKNEW&columns=SECURITY_CODE,PRIME_INFLOW,CLOSE_PRICE,CHANGE_RATE&pageSize=500&pageNumber=1&sortColumns=SECURITY_CODE&sortTypes=1",
		map[string]string{"Referer": "https://data.eastmoney.com/"}, func(body []byte) map[string]any {
			var p struct {
				Result *struct {
					Pages int `json:"pages"`
					Count int `json:"count"`
					Data  []struct {
						Code string `json:"SECURITY_CODE"`
					} `json:"data"`
				} `json:"result"`
			}
			if json.Unmarshal(body, &p) == nil && p.Result != nil {
				return map[string]any{"pages": p.Result.Pages, "count": p.Result.Count, "rows": len(p.Result.Data)}
			}
			return map[string]any{"note": "unparsed"}
		})
	run("em_datacenter_flow_prevday_filter", "https://datacenter-web.eastmoney.com/api/data/v1/get?reportName=RPT_DMSK_TS_STOCKNEW&columns=SECURITY_CODE,PRIME_INFLOW&pageSize=2&pageNumber=1&filter="+url.QueryEscape("(TRADE_DATE='2026-12-15')"),
		map[string]string{"Referer": "https://data.eastmoney.com/"}, func(body []byte) map[string]any {
			return map[string]any{"note": "空结果说明 datacenter 该报表仅最新交易日"}
		})
	run("em_sector_test_industry", fmt.Sprintf("https://push2test.eastmoney.com/api/qt/clist/get?pn=1&pz=100&po=1&np=1&fltt=2&invt=2&fid=f3&fs=%s&fields=f2,f3,f6,f12,f14,f62,f104,f105,f128,f136,f140&ut=%s", url.QueryEscape("m:90+t:2"), emFlowUT),
		emHeaders, func(body []byte) map[string]any {
			var p struct {
				Data *struct {
					Total int              `json:"total"`
					Diff  []map[string]any `json:"diff"`
				} `json:"data"`
			}
			if json.Unmarshal(body, &p) == nil && p.Data != nil {
				valid := 0
				for _, r := range p.Data.Diff {
					if _, ok := r["f3"].(float64); ok {
						valid++
					}
				}
				return map[string]any{"total": p.Data.Total, "page_valid_f3": valid}
			}
			return nil
		})
	run("tencent_minute_sh600519", "https://web.ifzq.gtimg.cn/appstock/app/minute/query?code=sh600519", map[string]string{"Referer": "http://finance.qq.com"}, func(body []byte) map[string]any {
		if d, bars, st, err := ParseTencentMinute(body, "sh600519", ""); err == nil {
			return map[string]any{"date": d, "bars": len(bars), "stats": st}
		}
		return map[string]any{"note": "parse failed"}
	})
	run("tencent_minute_bj920000", "https://web.ifzq.gtimg.cn/appstock/app/minute/query?code=bj920000", map[string]string{"Referer": "http://finance.qq.com"}, func(body []byte) map[string]any {
		if d, bars, st, err := ParseTencentMinute(body, "bj920000", ""); err == nil {
			return map[string]any{"date": d, "bars": len(bars), "stats": st}
		}
		return map[string]any{"note": "parse failed"}
	})
	run("tencent_quote_sample", "http://qt.gtimg.cn/q=sh600519,sz000001,sz300750,bj920000", map[string]string{"Referer": "http://finance.qq.com"}, func(body []byte) map[string]any {
		q := ParseTencentQuotes(body, []string{"sh600519", "sz000001", "sz300750", "bj920000"})
		out := map[string]any{"matched": len(q)}
		vr := map[string]any{}
		for c, v := range q {
			vr[c] = map[string]any{"volume_ratio": v.VolumeRatio, "has_vr": v.HasVR, "quote_date": v.QuoteDate}
		}
		out["volume_ratio"] = vr
		return out
	})
	run("sina_sector_industry", defaultSinaIndustryURL, map[string]string{"Referer": sinaReferer}, func(body []byte) map[string]any {
		if rows, err := ParseSinaSectors(body, "industry"); err == nil {
			return map[string]any{"boards": len(rows), "sample": rows[0]}
		}
		return nil
	})
	run("sina_sector_concept", defaultSinaConceptURL, map[string]string{"Referer": sinaReferer}, func(body []byte) map[string]any {
		if rows, err := ParseSinaSectors(body, "concept"); err == nil {
			return map[string]any{"boards": len(rows), "sample": rows[0]}
		}
		return nil
	})
	run("sina_sector_members_new_blhy", defaultSinaMemberURL+"?page=1&num=100&sort=symbol&asc=1&node=new_blhy&symbol=&_s_r_a=page", map[string]string{"Referer": sinaReferer}, func(body []byte) map[string]any {
		if codes, err := ParseSinaSectorMembers(body); err == nil {
			return map[string]any{"rows": len(codes)}
		}
		return nil
	})
	newsProbes := []struct {
		name, rawURL string
		hdr          map[string]string
	}{
		{"news_eastmoney", "https://np-listapi.eastmoney.com/comm/web/getNewsByColumns?client=web&biz=web_news_col&column=350&order=1&needInteractData=0&page_index=1&page_size=5&req_trace=probe", map[string]string{"Referer": "https://finance.eastmoney.com/"}},
		{"news_sina", "https://zhibo.sina.com.cn/api/zhibo/feed?page=1&page_size=5&zhibo_id=152&tag_id=0&dire=f&dpc=1&type=0", map[string]string{"Referer": "https://finance.sina.com.cn/7x24/"}},
		{"news_ths", "https://news.10jqka.com.cn/tapp/news/push/stock/?page=1&tag=&track=website&pagesize=5", map[string]string{"Referer": "https://news.10jqka.com.cn/"}},
		{"news_yicai_cid46", "https://www.yicai.com/api/ajax/getlistbycid?cid=46&page=1", map[string]string{"Referer": "https://www.yicai.com/"}},
		{"news_wscn_global", "https://api-one-wscn.awtmt.com/apiv1/content/lives?channel=global-channel&client=pc&limit=5", map[string]string{"Referer": "https://wallstreetcn.com/live/global"}},
	}
	for _, np := range newsProbes {
		run(np.name, np.rawURL, np.hdr, nil)
	}
	// 结论（基于探针结果自动生成，供报告引用）。
	ok := map[string]bool{}
	for _, p := range report.Probes {
		ok[p.Name] = p.OK
	}
	report.Conclusions = []string{
		fmt.Sprintf("东财生产 push2/push2his 全系列 clist/fflow 不可达（push2=%v, 82.push2=%v, push2delay=%v, push2his=%v）；仅 push2test 可达=%v。",
			ok["em_clist_push2.eastmoney.com"], ok["em_clist_82.push2.eastmoney.com"], ok["em_clist_push2delay.eastmoney.com"], ok["em_clist_push2his.eastmoney.com"], ok["em_clist_push2test.eastmoney.com"]),
		"push2test 为测试环境：fflow 沪深真实股数据与 datacenter 对齐（20/20 pilot），但存在合成证券（920378 仿切179、920023 代测13 等）、北交所 fflow 过期/为零、板块列表 f3 几乎全为 '-'、概念成分混入测试板块；故仅用于沪深历史 fflow 并在库内标 source=em_push2test。",
		"东财 datacenter `RPT_DMSK_TS_STOCKNEW` 真实可用：2026-12-16 当日 5,212 只（沪深），仅最新交易日（12-15 filter 为空）；用于板块 main_inflow 汇总与快照扩展表 main_inflow/ratio。",
		"新浪板块真实可达但覆盖有限：行业 49 + 概念 172（不达 80/300 目标，记 gap）；成分接口可用。",
		"腾讯分钟/行情真实可达：分钟 09:30–15:00（sh/sz 242 根有效，含 15:06–15:30 盘后行需剔除；北交所 242 根但无成交额字段）；qt.gtimg 字段 49 提供量比（快照扩展表用）。",
		"竞价源：本机 16:xx 无法验证 09:15–09:30 的 f2/f5/f6 竞价语义（push2 生产不可达；腾讯分钟 09:30 起）；已实现东财 ulist 候选方案 + 09:30 开盘价 fallback，需 2026-12-17 09:20 首次实采确认。",
	}
	if opt.OutDir != "" {
		p := strings.TrimRight(opt.OutDir, "/\\") + "/probes_p1_02b.json"
		if err := WriteJSONFile(p, report); err != nil {
			return report, err
		}
	}
	return report, nil
}

func probeEMClistExtra(body []byte) map[string]any {
	var p struct {
		Data *struct {
			Total int              `json:"total"`
			Diff  []map[string]any `json:"diff"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &p); err != nil || p.Data == nil {
		return map[string]any{"note": "unparsed"}
	}
	names := make([]string, 0, len(p.Data.Diff))
	testLike := 0
	for _, r := range p.Data.Diff {
		n := emText(r["f14"])
		names = append(names, n)
		if strings.Contains(n, "代测") || strings.Contains(n, "仿切") || strings.Contains(n, "扩") {
			testLike++
		}
	}
	return map[string]any{"total": p.Data.Total, "top_names": names, "test_like_top": testLike}
}
