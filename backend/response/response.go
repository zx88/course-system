package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Body struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"`
}

// CodeUnauthorized 未登录或登录已过期，前端靠这个码全局清理登录态
const CodeUnauthorized = 401

// PageResult 分页结果。Rows 用 any 是因为不同列表装的类型不一样：
// 课程列表是 []*model.FrontCourse，我的课程是 []model.MyCourseVO
type PageResult struct {
	Total int64 `json:"total"`
	Rows  any   `json:"rows"`
}

// Success 统一成功响应，data 为空时不输出该字段
func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Body{Code: 0, Msg: "成功", Data: data})
}

// Error 统一失败响应
func Error(c *gin.Context, msg string) {
	c.JSON(http.StatusOK, Body{Code: 1, Msg: msg})
}

// ErrorWithCode 指定业务错误码的失败响应，比如 401
func ErrorWithCode(c *gin.Context, code int, msg string) {
	c.JSON(http.StatusOK, Body{Code: code, Msg: msg})
}
