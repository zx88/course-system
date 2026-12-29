package model

// FrontCourse 列表的一行
type FrontCourse struct {
	ID           int64   `json:"id"`
	Title        string  `json:"title"`
	Cover        *string `json:"cover"`
	Price        float64 `json:"price"`
	Level        string  `json:"level"`
	StudentCount int     `json:"studentCount"`
	TeacherName  string  `json:"teacherName"`
	CategoryName string  `json:"categoryName"`
}

// Course 课程详情：课程本身 + 讲师 + 章节课时
type Course struct {
	ID           int64     `json:"id"`
	Title        string    `json:"title"`
	Subtitle     *string   `json:"subtitle"`
	Cover        *string   `json:"cover"`
	Price        float64   `json:"price"`
	Level        string    `json:"level"`
	CategoryID   int64     `json:"-"`
	TeacherID    int64     `json:"-"`
	Status       int       `json:"-"`
	StudentCount int       `json:"studentCount"`
	AvgScore     float64   `json:"avgScore"`
	ReviewCount  int64     `json:"reviewCount"`
	Teacher      Teacher   `json:"teacher"`
	Chapters     []Chapter `json:"chapters"`
}

// Teacher 讲师
type Teacher struct {
	ID     int64   `json:"id"`
	Name   string  `json:"name"`
	Title  string  `json:"title"`
	Intro  string  `json:"intro"`
	Avatar *string `json:"avatar"`
}

// Chapter 章节
type Chapter struct {
	ID       int64    `json:"id"`
	CourseID int64    `json:"-"`
	Title    string   `json:"title"`
	Sort     int      `json:"sort"`
	Lessons  []Lesson `json:"lessons"`
}

// Lesson 详情里的一节：没有视频地址这个字段
type Lesson struct {
	ID        int64  `json:"id"`
	ChapterID int64  `json:"chapterId"`
	Title     string `json:"title"`
	Duration  int    `json:"duration"`
	IsFree    int    `json:"isFree"`
}

// PageQuery 通用分页参数：不传就是第 1 页、每页 10 条
type PageQuery struct {
	Page  int `form:"page,default=1" binding:"min=1"`
	Limit int `form:"limit,default=10" binding:"min=1,max=50"`
}

// CourseQuery 课程列表查询参数
type CourseQuery struct {
	Page       int    `form:"page,default=1" binding:"min=1"`
	PageSize   int    `form:"pageSize,default=10" binding:"min=1,max=50"`
	CategoryID int64  `form:"categoryId"`
	Keyword    string `form:"keyword"`
	Sort       string `form:"sort"`
}

type HotCourse struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Hot   int    `json:"hot"`
}

// HotQuery 热门课程查询参数：不传 limit 就是 10，最多 50
type HotQuery struct {
	Limit int64 `form:"limit,default=10" binding:"min=1,max=50"`
}

// CourseEditReq 后台改课程：指针字段用来区分「没传」和「传了零值」
type CourseEditReq struct {
	Title      *string  `json:"title" binding:"omitempty,min=1,max=64"`
	Subtitle   *string  `json:"subtitle"`
	Cover      *string  `json:"cover"`
	Price      *float64 `json:"price" binding:"omitempty,min=0"`
	Level      *string  `json:"level"`
	CategoryID *int64   `json:"categoryId" binding:"omitempty,min=1"`
	TeacherID  *int64   `json:"teacherId" binding:"omitempty,min=1"`
	Status     *int     `json:"status" binding:"omitempty,oneof=0 1"`
}
