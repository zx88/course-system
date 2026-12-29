package handler

import (
	"course-system/middleware"
	"course-system/model"
	"course-system/response"
	"course-system/service"

	"github.com/gin-gonic/gin"
)

type ReviewHandler struct {
	svc *service.ReviewService
}

func NewReviewHandler(svc *service.ReviewService) *ReviewHandler {
	return &ReviewHandler{svc: svc}
}

func (h *ReviewHandler) Add(c *gin.Context) {
	var req model.ReviewReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bindFail(c, err)
		return
	}
	if err := h.svc.Add(c.GetInt64(middleware.UserIDKey), req); err != nil {
		fail(c, err)
		return
	}
	response.Success(c, nil)
}

// List 一门课的评价列表，不用登录也能看
func (h *ReviewHandler) List(c *gin.Context) {
	id, ok := pathID(c, "课程编号要是数字")
	if !ok {
		return
	}
	var q model.PageQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		bindFail(c, err)
		return
	}
	pr, err := h.svc.Page(id, q.Page, q.Limit)
	if err != nil {
		fail(c, err)
		return
	}
	response.Success(c, pr)
}

func (h *ReviewHandler) Delete(c *gin.Context) {
	id, ok := pathID(c, "评价编号要是数字")
	if !ok {
		return
	}
	if err := h.svc.Delete(c.GetInt64(middleware.UserIDKey), id); err != nil {
		fail(c, err)
		return
	}
	response.Success(c, nil)
}
