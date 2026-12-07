package main

import (
	"strings"
	"testing"
)

func TestValidateUsername(t *testing.T) {
	got, err := validateUsername("  Admin_01  ")
	if err != nil || got != "admin_01" {
		t.Fatalf("got=%q err=%v", got, err)
	}
	for _, bad := range []string{"ab", "a b", "用户 名", strings.Repeat("a", 33), "用户"} {
		if _, err := validateUsername(bad); err == nil {
			t.Fatalf("expected invalid username %q", bad)
		}
	}
	if got, err := validateUsername("张三丰"); err != nil || got != "张三丰" {
		t.Fatalf("unicode username got=%q err=%v", got, err)
	}
}

func TestValidatePasswordCountsRunes(t *testing.T) {
	if err := validatePassword("123456"); err != nil {
		t.Fatal(err)
	}
	if err := validatePassword("密码密码"); err == nil {
		t.Fatal("4 个汉字不应通过 6 位校验")
	}
	if err := validatePassword("密码密码密码"); err != nil {
		t.Fatal(err)
	}
	if err := validatePassword("12345"); err == nil {
		t.Fatal("5 位不应通过")
	}
	if err := validatePassword(strings.Repeat("a", 129)); err == nil {
		t.Fatal("超长密码不应通过")
	}
	if err := validatePassword("      "); err == nil {
		t.Fatal("全空白密码不应通过")
	}
}

func TestNormalizeNickname(t *testing.T) {
	if got, err := normalizeNickname("  ", "admin"); err != nil || got != "admin" {
		t.Fatalf("empty nickname got=%q err=%v", got, err)
	}
	if got, err := normalizeNickname("  小明  ", "admin"); err != nil || got != "小明" {
		t.Fatalf("trim nickname got=%q err=%v", got, err)
	}
	if _, err := normalizeNickname(strings.Repeat("字", 33), "admin"); err == nil {
		t.Fatal("超长昵称不应通过")
	}
	if _, err := normalizeNickname("a\nb", "admin"); err == nil {
		t.Fatal("控制字符不应通过")
	}
}

func TestAvatarAndRiskWhitelist(t *testing.T) {
	if validAvatar("a0", false) || !validAvatar("a0", true) || !validAvatar("a1", false) || validAvatar("a9", false) {
		t.Fatal("头像白名单不正确")
	}
	if !validRiskLevel("balanced") || validRiskLevel("unknown") {
		t.Fatal("风险偏好白名单不正确")
	}
}
