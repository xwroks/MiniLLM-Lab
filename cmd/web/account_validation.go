package main

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	minUsernameRunes = 3
	maxUsernameRunes = 32
	minPasswordRunes = 6
	maxPasswordRunes = 128
	maxNicknameRunes = 32
)

// validateUsername 统一注册用户名的格式：去首尾空格、转小写，限制长度与字符集。
// 登录查询沿用同样的归一化规则，避免注册与登录大小写不一致。
func validateUsername(raw string) (string, error) {
	username := strings.ToLower(strings.TrimSpace(raw))
	n := utf8.RuneCountInString(username)
	if n < minUsernameRunes || n > maxUsernameRunes {
		return "", fmt.Errorf("用户名需为 %d-%d 位", minUsernameRunes, maxUsernameRunes)
	}
	for _, r := range username {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' || r == '.' {
			continue
		}
		return "", fmt.Errorf("用户名只能包含字母、数字、下划线、短横线或点")
	}
	return username, nil
}

// validatePassword 按字符数而不是字节数校验，避免两个汉字被当成 6 位密码。
func validatePassword(password string) error {
	n := utf8.RuneCountInString(password)
	if n < minPasswordRunes || n > maxPasswordRunes {
		return fmt.Errorf("密码需为 %d-%d 位", minPasswordRunes, maxPasswordRunes)
	}
	if strings.TrimSpace(password) == "" {
		return fmt.Errorf("密码不能全部为空白字符")
	}
	return nil
}

// normalizeNickname 去首尾空格；空昵称回退为用户名，并限制长度、拒绝控制字符。
func normalizeNickname(raw, username string) (string, error) {
	nickname := strings.TrimSpace(raw)
	if nickname == "" {
		nickname = username
	}
	if utf8.RuneCountInString(nickname) > maxNicknameRunes {
		return "", fmt.Errorf("昵称最多 %d 个字符", maxNicknameRunes)
	}
	for _, r := range nickname {
		if unicode.IsControl(r) {
			return "", fmt.Errorf("昵称不能包含控制字符")
		}
	}
	return nickname, nil
}

func validAvatar(avatar string, allowAdmin bool) bool {
	if avatar == "a0" {
		return allowAdmin
	}
	switch avatar {
	case "a1", "a2", "a3", "a4", "a5", "a6":
		return true
	default:
		return false
	}
}

func validRiskLevel(level string) bool {
	switch level {
	case "conservative", "balanced", "aggressive":
		return true
	default:
		return false
	}
}
