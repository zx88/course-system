package middleware

import (
	"strings"

	"course-system/response"
	"course-system/utils"

	"github.com/gin-gonic/gin"
)

// UserIDKey 登录用户 ID 存在 gin.Context 里的键名
const UserIDKey = "userID"

// Auth 校验 Authorization: Bearer <token>，通过后把用户 ID 放进上下文；
// 校验不通过都返回 code 401，前端靠这个码全局清理登录态
func Auth(jwt *utils.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok || token == "" {
			response.ErrorWithCode(c, response.CodeUnauthorized, "请先登录")
			c.Abort()
			return
		}
		uid, err := jwt.ParseToken(token)
		if err != nil {
			response.ErrorWithCode(c, response.CodeUnauthorized, "登录已过期，请重新登录")
			c.Abort()
			return
		}
		c.Set(UserIDKey, uid)
		c.Next()
	}
}
