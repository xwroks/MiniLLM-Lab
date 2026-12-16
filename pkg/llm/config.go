package llm

// 接口协议标识：这是客户端协议分支所需的枚举，不是预设的模型配置。
// 具体的服务商、地址、密钥、模型、预算与运行参数必须由配置页输入并保存到配置文件。
const (
	ProviderOpenAICompat = "openai-compat"
	ProviderAnthropic    = "anthropic"
)

// ValidProvider 判断接口协议是否是客户端支持的值。
func ValidProvider(provider string) bool {
	switch provider {
	case ProviderOpenAICompat, ProviderAnthropic:
		return true
	default:
		return false
	}
}
