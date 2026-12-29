package handler

import (
	"course-system/middleware"
	"course-system/model"
	"course-system/response"
	"course-system/service"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	svc *service.OrderService
}

func NewOrderHandler(svc *service.OrderService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

func (h *OrderHandler) Buy(c *gin.Context) {
	var req model.OrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bindFail(c, err)
		return
	}
	orderOn, err := h.svc.Buy(c, c.GetInt64(middleware.UserIDKey), req.CourseID)
	if err != nil {
		fail(c, err)
		return
	}
	response.Success(c, orderOn)
}
