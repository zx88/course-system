package service

import (
	"errors"
	"strings"

	"github.com/go-sql-driver/mysql"
)

// BizError 业务错误：提示是写给学员看的，handler 原样返回
type BizError struct {
	Msg string
}

func (e *BizError) Error() string {
	return e.Msg
}

func biz(msg string) error {
	return &BizError{Msg: msg}
}

var (
	ErrUsernameFormat = biz("用户名是 4 到 16 位的字母、数字或下划线")
	ErrPhoneFormat    = biz("手机号格式不对")
	ErrUserExists     = biz("用户名已经被注册了")
	ErrPhoneExists    = biz("手机号已经被别的学员用了")
	ErrLoginFailed    = biz("用户名或密码错误")
	ErrUserDisabled   = biz("账号已被禁用")
	ErrOldPassword    = biz("旧密码不对")
	ErrSamePassword   = biz("新密码不能和旧密码一样")
	ErrCourseNotFound = biz("课程不存在或已下架")
	ErrBought         = biz("您已购买该课程")
	ErrNotMoney       = biz("余额不足")
	ErrNoLesson       = biz("小节不存在")
	ErrNotBought      = biz("还没有购买这门课")
	ErrNeedBuy        = biz("购买以后才能观看")
	ErrReviewNeedBuy  = biz("购买以后才能评价")
	ErrReviewed       = biz("已经评价过这门课了")
	ErrNoReview       = biz("评价不存在")
)

// isDuplicate 判断是否是唯一索引冲突（MySQL 错误码 1062）
func isDuplicate(err error, key string) bool {
	if err == nil {
		return false
	}
	var me *mysql.MySQLError
	return errors.As(err, &me) && me.Number == 1062 && strings.Contains(me.Message, key)
}
