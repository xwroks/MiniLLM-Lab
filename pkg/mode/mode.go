// Package mode 定义 AI 决策模式及其切换规则。
// 手动交易已下线，系统仅保留 AI 建议与 AI 自主两种模式。
package mode

const (
	Advise = "advise"
	Auto   = "auto"
)

// Valid 判断是否为合法模式。
func Valid(m string) bool {
	return m == Advise || m == Auto
}

// NeedsConfirmation 切入 AI 自主必须二次确认。
func NeedsConfirmation(to string) bool { return to == Auto }

// CanTransition 返回模式切换是否允许。
// 两种模式之间都允许切换；真正的高风险控制由 autopilot 授权检查完成。
func CanTransition(from, to string) bool {
	return Valid(from) && Valid(to)
}

// Name 返回中文名，供日志/接口使用。
func Name(m string) string {
	switch m {
	case Advise:
		return "AI 建议"
	case Auto:
		return "AI 自主"
	default:
		return "未知模式"
	}
}
