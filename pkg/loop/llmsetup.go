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
	m, ok := cfg.DefaultPlatformModel()
	if !ok || !PlatformModelReady(cfg, m) {
		log.Printf("⚠ LLM 已启用但平台模型目录无可用模型（需在管理端配置页配置并启用模型），回退纯确定性引擎；")
		return nil, nil, nil
	}
	budget := platformModelBudget(m, nil, cfg.DailyBudgetUSD)
	client := newPlatformClient(cfg, m, budget)
	l.llm = client
	l.llmCfg = cfg
	l.llmBudget = budget
	l.llmModelID = m.ID
	l.llmModelName = m.DisplayName()
	log.Printf("✓ LLM 已接入：%s:%s（%s），每日自动进化：%v",
		m.Provider, m.ModelDeep, m.DisplayName(), cfg.EvolveEnabled)
	return client, budget, nil
}

// ReloadLLM 热重建 LLM 会话（配置保存后调用，无需重启）
func (l *Loop) ReloadLLM(cfg config.LLMConfig, dataDir string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.llm = nil
	l.llmCfg = cfg
	l.userLLM = false
	l.llmModelID = ""
	l.llmModelName = ""
	if !cfg.Enabled {
		l.agent = nil
		log.Printf("ℹ LLM 未启用（config.json 中 llm.enabled=false）：运行纯确定性引擎；")
		return nil
	}
	m, ok := cfg.DefaultPlatformModel()
	if !ok || !PlatformModelReady(cfg, m) {
		l.agent = nil
		log.Printf("⚠ LLM 平台模型目录无可用模型，回退纯确定性引擎；")
		return nil
	}
	budget := platformModelBudget(m, l.platformBudget, cfg.DailyBudgetUSD)
	client := newPlatformClient(cfg, m, budget)
	l.llm = client
	l.llmBudget = budget
	l.llmModelID = m.ID
	l.llmModelName = m.DisplayName()
	l.agent = llmagent.New(client, l.prov, l.cfg, l.search)
	log.Printf("✓ LLM 已接入：%s:%s（%s），每日自动进化：%v",
		m.Provider, m.ModelDeep, m.DisplayName(), cfg.EvolveEnabled)
	return nil
}
