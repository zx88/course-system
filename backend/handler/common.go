package handler

import (
	"errors"
	"io"
	"log/slog"
	"strconv"

	"course-system/response"
	"course-system/service"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// tips 校验没通过时的提示：字段名.规则 -> 中文
var tips = map[string]string{
	"Username.required":    "用户名不能为空",
	"Password.required":    "密码不能为空",
	"Password.min":         "密码是 6 到 20 位",
	"Password.max":         "密码是 6 到 20 位",
	"Nickname.required":    "昵称不能为空",
	"Nickname.max":         "昵称不能超过 20 个字",
	"Phone.required":       "手机号不能为空",
	"Gender.min":           "性别只能是 0、1、2",
	"Gender.max":           "性别只能是 0、1、2",
	"OldPassword.required": "旧密码不能为空",
	"NewPassword.required": "新密码不能为空",
	"NewPassword.min":      "新密码是 6 到 20 位",
	"NewPassword.max":      "新密码是 6 到 20 位",
	"Page.min":             "页码从 1 开始",
	"PageSize.min":         "每页至少 1 条",
	"PageSize.max":         "每页最多 50 条",
	"Limit.min":            "至少取 1 条",
	"Limit.max":            "最多取 50 条",
	"CourseID.required":    "课程不能为空",
	"LessonID.required":    "小节编号不能为空",
	"Position.min":         "秒数不能是负数",
	"Score.required":       "评分不能为空",
	"Score.min":            "评分是 1 到 5",
	"Score.max":            "评分是 1 到 5",
	"Content.required":     "评价内容不能为空",
	"Content.max":          "评价不能超过 500 个字",
}

// bindFail 参数没绑上：校验没通过给第一条提示，格式不对给一句统一的
func bindFail(c *gin.Context, err error) {
	if errs, ok := errors.AsType[validator.ValidationErrors](err); ok {
		e := errs[0]
		if msg, ok := tips[e.Field()+"."+e.Tag()]; ok {
			response.Error(c, msg)
			return
		}
		response.Error(c, "参数 "+e.Field()+" 不符合 "+e.Tag()+" 规则")
		return
	}
	// page=abc 这类数字解析失败，把出错的值告诉前端
	var numErr *strconv.NumError
	if errors.As(err, &numErr) {
		response.Error(c, "参数 "+numErr.Num+" 不是合法数字")
		return
	}
	// 空 body 时 ShouldBindJSON 返回 io.EOF，这是「没传 JSON」而不是格式写错
	if errors.Is(err, io.EOF) {
		response.Error(c, "请求体不能为空，需要传 JSON")
		return
	}
	slog.Error("参数绑定失败", "path", c.Request.URL.Path, "err", err)
	response.Error(c, "参数格式不对: "+err.Error())
}

// pathID 解析路径里的 :id，不是正整数就直接回错误，调用方拿到 false 后 return 即可
func pathID(c *gin.Context, msg string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(c, msg)
		return 0, false
	}
	return id, true
}

// fail 业务错误原样返回；别的错误记日志，只给前端一句统一的提示
func fail(c *gin.Context, err error) {
	if be, ok := errors.AsType[*service.BizError](err); ok {
		response.Error(c, be.Msg)
		return
	}
	slog.Error("出错了", "path", c.Request.URL.Path, "err", err)
	response.Error(c, "系统繁忙，请稍后再试")
}
