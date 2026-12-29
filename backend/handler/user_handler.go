package handler

import (
	"course-system/middleware"
	"course-system/model"
	"course-system/response"
	"course-system/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(s *service.UserService) *UserHandler {
	return &UserHandler{svc: s}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req model.RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bindFail(c, err)
		return
	}
	if err := h.svc.Register(req); err != nil {
		fail(c, err)
		return
	}
	response.Success(c, nil)
}

func (h *UserHandler) Login(c *gin.Context) {
	var req model.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bindFail(c, err)
		return
	}
	vo, err := h.svc.Login(req)
	if err != nil {
		fail(c, err)
		return
	}
	response.Success(c, vo)
}

func (h *UserHandler) Info(c *gin.Context) {
	user, err := h.svc.Info(c.GetInt64(middleware.UserIDKey))
	if err != nil {
		fail(c, err)
		return
	}
	response.Success(c, user)
}

func (h *UserHandler) Update(c *gin.Context) {
	var req model.UserInfoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bindFail(c, err)
		return
	}
	if err := h.svc.Update(c.GetInt64(middleware.UserIDKey), req); err != nil {
		fail(c, err)
		return
	}
	response.Success(c, nil)
}

func (h *UserHandler) UpdatePassword(c *gin.Context) {
	var req model.UpdatePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bindFail(c, err)
		return
	}
	if err := h.svc.UpdatePassword(c.GetInt64(middleware.UserIDKey), req); err != nil {
		fail(c, err)
		return
	}
	response.Success(c, nil)
}
