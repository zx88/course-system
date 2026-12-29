package handler

import (
	"course-system/model"
	"course-system/response"
	"course-system/service"

	"github.com/gin-gonic/gin"
)

type CourseHandler struct {
	svc *service.CourseService
}

func NewCourseHandler(s *service.CourseService) *CourseHandler {
	return &CourseHandler{svc: s}
}

func (h *CourseHandler) List(c *gin.Context) {
	var req model.CourseQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		bindFail(c, err)
		return
	}
	pr, err := h.svc.Page(&req)
	if err != nil {
		fail(c, err)
		return
	}
	response.Success(c, pr)
}

func (h *CourseHandler) Detail(c *gin.Context) {
	id, ok := pathID(c, "课程编号要是数字")
	if !ok {
		return
	}
	course, err := h.svc.Detail(c, id)
	if err != nil {
		fail(c, err)
		return
	}
	response.Success(c, course)
}

func (h *CourseHandler) Categories(c *gin.Context) {
	list, err := h.svc.Categories()
	if err != nil {
		fail(c, err)
		return
	}
	response.Success(c, list)
}

func (h *CourseHandler) Hot(c *gin.Context) {
	var req model.HotQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		bindFail(c, err)
		return
	}
	hotCourses, err := h.svc.Hot(c, req.Limit)
	if err != nil {
		fail(c, err)
		return
	}
	response.Success(c, hotCourses)
}

func (h *CourseHandler) Update(c *gin.Context) {
	id, ok := pathID(c, "课程编号要是数字")
	if !ok {
		return
	}
	var req model.CourseEditReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bindFail(c, err)
		return
	}
	if err := h.svc.Update(c, id, req); err != nil {
		fail(c, err)
		return
	}
	response.Success(c, nil)
}
