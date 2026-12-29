package service

import "testing"

func TestCalcProgress(t *testing.T) {
	cases := []struct {
		name        string
		done, total int64
		want        int
	}{
		{"课程没有课时不除零", 0, 0, 0},
		{"总节数异常为负", 3, -1, 0},
		{"一节没看", 0, 10, 0},
		{"看完三分之一截断", 1, 3, 33},
		{"全部看完", 10, 10, 100},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := calcProgress(c.done, c.total); got != c.want {
				t.Errorf("calcProgress(%d, %d) = %d, want %d", c.done, c.total, got, c.want)
			}
		})
	}
}
