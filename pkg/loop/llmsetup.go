package loop

import (
	"aiguling/pkg/config"
	"aiguling/pkg/llm"
	llmagent "aiguling/pkg/llmagent"
	"log"
)

// SetupLLM 初始化 LLM 客户端
func SetupLLM(l *Loop, cfg config.LLMConfig, dataDir string) (*llm.Client, *llm.Budget, error) {
	if !cfg.Enabled {
		log.Printf("ℹ LLM 未启用（config.json 中 llm.enabled=false）：运行纯确定性引擎；")
		return nil, nil, nil
	}
	if cfg.APIKey == "" || cfg.BaseURL == "" || cfg.ModelDeep == "" {
		log.Printf("⚠ LLM 已启用但配置不完整（需 base_url/api_key/model_deep），回退纯确定性引擎；")
		return nil, nil, nil
	}
	budget := llm.NewBudget(cfg.DailyBudgetUSD)
	client := llm.NewClient(cfg.Provider, cfg.BaseURL, cfg.APIKey, cfg.ModelDeep, cfg.TimeoutSec, budget)
	l.llm = client
	l.llmCfg = cfg
	l.llmBudget = budget
	log.Printf("✓ LLM 已接入：%s:%s（决策模型 %s），日预算 $%.2f，每日自动进化：%v",
		cfg.Provider, cfg.ModelDeep, cfg.ModelDeep, cfg.DailyBudgetUSD, cfg.EvolveEnabled)
	return client, budget, nil
}

// ReloadLLM 热重建 LLM 会话（配置保存后调用，无需重启）
func (l *Loop) ReloadLLM(cfg config.LLMConfig, dataDir string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.llm = nil
	l.llmCfg = cfg
	l.userLLM = false
	if !cfg.Enabled {
		l.agent = nil
		log.Printf("ℹ LLM 未启用（config.json 中 llm.enabled=false）：运行纯确定性引擎；")
		return nil
	}
	if cfg.APIKey == "" || cfg.BaseURL == "" || cfg.ModelDeep == "" {
		l.agent = nil
		log.Printf("⚠ LLM 配置不完整，回退纯确定性引擎；")
		return nil
	}
	budget := llm.NewBudget(cfg.DailyBudgetUSD)
	client := llm.NewClient(cfg.Provider, cfg.BaseURL, cfg.APIKey, cfg.ModelDeep, cfg.TimeoutSec, budget)
	l.llm = client
	l.llmBudget = budget
	l.agent = llmagent.New(client, l.prov, l.cfg, l.search)
	log.Printf("✓ LLM 已接入：%s:%s（决策模型 %s），日预算 $%.2f，每日自动进化：%v",
		cfg.Provider, cfg.ModelDeep, cfg.ModelDeep, cfg.DailyBudgetUSD, cfg.EvolveEnabled)
	return nil
}
