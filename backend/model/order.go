package model

import "time"

// CourseOrder 课程订单，对应数据库中的 course_order 表
type CourseOrder struct {
	ID          int64     `json:"id"`          // 主键
	OrderNo     string    `json:"orderNo"`     // 订单号
	UserID      int64     `json:"userId"`      // 下单用户
	CourseID    int64     `json:"courseId"`    // 课程 id
	CourseTitle string    `json:"courseTitle"` // 下单时的课程标题，快照
	CoursePrice float64   `json:"coursePrice"` // 下单时的课程原价
	PayAmount   float64   `json:"payAmount"`   // 实付金额
	Status      int       `json:"status"`      // 0 待支付 1 已支付 2 已取消
	PayTime     time.Time `json:"payTime"`     // 支付时间
}

// Enrollment 报名记录，付完款才有一条，对应数据库中的 enrollment 表
type Enrollment struct {
	ID            int64      `json:"id"`            // 主键
	UserID        int64      `json:"userId"`        // 用户
	CourseID      int64      `json:"courseId"`      // 课程
	Progress      int        `json:"progress"`      // 学习进度，百分比
	LastLearnTime *time.Time `json:"lastLearnTime"` // 最后学习时间，没学过是 NULL
}

// OrderReq 下单请求参数
type OrderReq struct {
	CourseID int64 `json:"courseId" binding:"required"`
}
