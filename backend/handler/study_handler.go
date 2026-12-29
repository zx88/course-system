package handler

import (
	"course-system/middleware"
	"course-system/model"
	"course-system/response"
	"course-system/service"

	"github.com/gin-gonic/gin"
)

type StudyHandler struct {
	svc *service.StudyService
}

func NewStudyHandler(svc *service.StudyService) *StudyHandler {
	return &StudyHandler{svc: svc}
}

func (h *StudyHandler) MyCourses(c *gin.Context) {
	var q model.PageQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		bindFail(c, err)
		return
	}
	pr, err := h.svc.MyCourses(c.GetInt64(middleware.UserIDKey), q.Page, q.Limit)
	if err != nil {
		fail(c, err)
		return
	}
	response.Success(c, pr)
}

func (h *StudyHandler) Progress(c *gin.Context) {
	var req model.ProgressReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bindFail(c, err)
		return
	}
	progress, err := h.svc.SaveProgress(c.GetInt64(middleware.UserIDKey), req)
	if err != nil {
		fail(c, err)
		return
	}
	response.Success(c, progress)
}

func (h *StudyHandler) Video(c *gin.Context) {
	id, ok := pathID(c, "小节编号要是数字")
	if !ok {
		return
	}
	url, err := h.svc.VideoURL(c.GetInt64(middleware.UserIDKey), id)
	if err != nil {
		fail(c, err)
		return
	}
	response.Success(c, url)
}

func (h *StudyHandler) Continue(c *gin.Context) {
	vo, err := h.svc.Continue(c.GetInt64(middleware.UserIDKey))
	if err != nil {
		fail(c, err)
		return
	}
	response.Success(c, vo)
}
