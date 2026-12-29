package model

import "time"

type CourseReview struct {
	ID       int64
	UserID   int64
	CourseID int64
	Score    int
	Content  string
}

type ReviewReq struct {
	CourseID int64  `json:"courseId" binding:"required"`
	Score    int    `json:"score" binding:"required,min=1,max=5"`
	Content  string `json:"content" binding:"required,max=500"`
}

// Review 评价列表的一行：连着学员表带出昵称，userId 让前端判断是不是自己的评价
type Review struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"userId"`
	Score      int       `json:"score"`
	Content    string    `json:"content"`
	Nickname   string    `json:"nickname"`
	CreateTime time.Time `json:"createTime"`
}
