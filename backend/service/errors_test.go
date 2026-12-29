package service

import (
	"errors"
	"fmt"
	"testing"

	"github.com/go-sql-driver/mysql"
)

func TestIsDuplicate(t *testing.T) {
	newDup := func(key string) *mysql.MySQLError {
		return &mysql.MySQLError{
			Number:  1062,
			Message: fmt.Sprintf("Duplicate entry 'abc' for key 'user.%s'", key),
		}
	}

	cases := []struct {
		name string
		err  error
		key  string
		want bool
	}{
		{"nil 错误", nil, "uk_username", false},
		{"不是 1062", errors.New("connection refused"), "uk_username", false},
		{"1062 但索引名不同", newDup("uk_phone"), "uk_username", false},
		{"1062 且索引名匹配", newDup("uk_username"), "uk_username", true},
		{"1062 被包装后仍能识别", fmt.Errorf("插入失败: %w", newDup("uk_phone")), "uk_phone", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := isDuplicate(c.err, c.key); got != c.want {
				t.Errorf("isDuplicate(%v, %q) = %v, want %v", c.err, c.key, got, c.want)
			}
		})
	}
}
