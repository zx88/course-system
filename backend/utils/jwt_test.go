package utils

import (
	"testing"
	"time"
)

func TestJWTManager(t *testing.T) {
	m := NewJWTManager("test-secret", time.Hour)

	id, err := m.GenerateToken(42)
	if err != nil {
		t.Fatalf("签发 token 失败: %v", err)
	}
	got, err := m.ParseToken(id)
	if err != nil {
		t.Fatalf("解析 token 失败: %v", err)
	}
	if got != 42 {
		t.Errorf("user_id = %d, want 42", got)
	}
}

func TestParseTokenExpired(t *testing.T) {
	m := NewJWTManager("test-secret", -time.Minute)
	token, err := m.GenerateToken(1)
	if err != nil {
		t.Fatalf("签发 token 失败: %v", err)
	}
	if _, err := m.ParseToken(token); err == nil {
		t.Error("过期 token 应该解析失败")
	}
}

func TestParseTokenWrongSecret(t *testing.T) {
	token, err := NewJWTManager("secret-a", time.Hour).GenerateToken(1)
	if err != nil {
		t.Fatalf("签发 token 失败: %v", err)
	}
	if _, err := NewJWTManager("secret-b", time.Hour).ParseToken(token); err == nil {
		t.Error("密钥不同的 token 应该解析失败")
	}
}
