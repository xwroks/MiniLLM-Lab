// 本文件仅用于端到端验收：模拟 OpenAI 兼容接口，先发工具调用再返回严格 JSON 决策。
// 生产运行不会启动该程序。
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("MOCK_PORT")
	if port == "" {
		port = "8908"
	}
	http.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []struct {
				Role string `json:"role"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		hasTool := false
		for _, m := range req.Messages {
			if m.Role == "tool" {
				hasTool = true
			}
		}
		w.Header().Set("Content-Type", "application/json")
		if !hasTool {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []any{map[string]any{"message": map[string]any{
					"content": "",
					"tool_calls": []any{map[string]any{
						"id": "call_mock_1", "type": "function",
						"function": map[string]any{"name": "get_quote", "arguments": `{"codes":["sh600036"]}`},
					}},
				}}},
				"usage": map[string]any{"prompt_tokens": 120, "completion_tokens": 24},
			})
			return
		}
		content := `{"market_view":"银行板块偏强，量能温和","decisions":[{"code":"sh600036","action":"buy","shares":100,"confidence":0.71,"thesis":"现价41.83元、涨1.19%，MA5上穿MA20","risks":"大盘回落","invalidation":"跌破40元"}],"portfolio_note":"维持均衡仓位"}`
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": content}}},
			"usage":   map[string]any{"prompt_tokens": 220, "completion_tokens": 60},
		})
	})
	fmt.Println("mock llm on", port)
	_ = http.ListenAndServe("127.0.0.1:"+port, nil)
}
