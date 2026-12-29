package model

import "time"

type StudyRecord struct {
	ID       int64
	UserID   int64
	CourseID int64
	LessonID int64
	Position int
	Finished int
}

type ProgressReq struct {
	LessonID int64 `json:"lessonId" form:"lessonId" binding:"required"`
	Position int   `json:"position" form:"position" binding:"min=0"`
}

// LessonInfo 一节课属于哪门课、多长、视频地址：连着章节表查出来
type LessonInfo struct {
	ID       int64
	CourseID int64
	Duration int
	IsFree   int
	VideoURL string
}

// TimeLayout 接口文档里的时间格式（和 Spring Boot 课一样）：
// 参考时间 2006-01-02 15:04:05，中间的空格换成文档里的 T
const TimeLayout = "2006-01-02 15:04:05"

// TimeString 时间换成字符串指针：没学过的课是 nil，JSON 里还是 null
func TimeString(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(TimeLayout)
	return &s
}

// MyCourse 我的课程接数据库查出来的一行
type MyCourse struct {
	CourseID      int64
	Title         string
	Cover         *string
	TeacherName   string
	Progress      int
	LastLearnTime *time.Time
}

// MyCourseVO 我的课程：返回给前端，时间是格式化好的字符串
type MyCourseVO struct {
	CourseID      int64   `json:"courseId"`
	Title         string  `json:"title"`
	Cover         *string `json:"cover"`
	TeacherName   string  `json:"teacherName"`
	Progress      int     `json:"progress"`
	LastLearnTime *string `json:"lastLearnTime"`
}

// ContinueRow 继续学习接数据库查出来的一行
type ContinueRow struct {
	CourseID      int64
	CourseTitle   string
	LessonID      int64
	LessonTitle   string
	Position      int
	Duration      int
	LastLearnTime *time.Time
}

// ContinueVO 继续学习：最近看的那一节，返回给前端
type ContinueVO struct {
	CourseID      int64   `json:"courseId"`
	CourseTitle   string  `json:"courseTitle"`
	LessonID      int64   `json:"lessonId"`
	LessonTitle   string  `json:"lessonTitle"`
	Position      int     `json:"position"`
	Duration      int     `json:"duration"`
	LastLearnTime *string `json:"lastLearnTime"`
}
