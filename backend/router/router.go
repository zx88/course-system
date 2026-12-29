package router

import (
	"course-system/dao"
	"course-system/handler"
	"course-system/middleware"
	"course-system/service"
	"course-system/utils"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// Deps 路由层需要的全部基础设施，由 main 组装后传入
type Deps struct {
	DB    *gorm.DB
	Redis *redis.Client
	JWT   *utils.JWTManager
}

// Setup 注册所有路由：公开的在前，需要登录的在后。
// 新增业务模块时：在这里建 handler 并注册路由，main.go 不用动
func Setup(r *gin.Engine, d Deps) {
	r.Use(middleware.Timer(), gin.Recovery())
	pub := r.Group("/user")
	auth := r.Group("/user", middleware.Auth(d.JWT))

	// 学员模块：注册登录公开，改资料改密码要登录
	user := handler.NewUserHandler(service.NewUserService(dao.NewUserDao(d.DB), d.JWT))
	pub.POST("/register", user.Register)
	pub.POST("/login", user.Login)
	auth.GET("/info", user.Info)
	auth.PUT("/info", user.Update)
	auth.PUT("/password", user.UpdatePassword)

	// 课程模块：浏览、详情、分类公开
	course := handler.NewCourseHandler(service.NewCourseService(dao.NewCourseDao(d.DB), dao.NewCourseCache(d.Redis)))
	pub.GET("/courses", course.List)
	pub.GET("/courses/hot", course.Hot)
	pub.GET("/courses/:id", course.Detail)
	pub.GET("/categories", course.Categories)

	// 订单模块：购买要登录
	order := handler.NewOrderHandler(service.NewOrderService(d.DB, dao.NewCourseCache(d.Redis)))
	auth.POST("/orders", order.Buy)

	// 学习记录模块：进度上报、我的课程、视频地址、继续学习都要登录
	study := handler.NewStudyHandler(service.NewStudyService(dao.NewStudyDao(d.DB), dao.NewEnrollDao(d.DB)))
	auth.POST("/progress", study.Progress)
	auth.GET("/my-courses", study.MyCourses)
	auth.GET("/lessons/:id/video", study.Video)
	auth.GET("/continue", study.Continue)

	// 评价模块：看评价公开，发评价、删自己的评价要登录
	review := handler.NewReviewHandler(service.NewReviewService(dao.NewReviewDao(d.DB), dao.NewEnrollDao(d.DB)))
	pub.GET("/courses/:id/reviews", review.List)
	auth.POST("/reviews", review.Add)
	auth.DELETE("/reviews/:id", review.Delete)
}
