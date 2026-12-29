package service

import (
	"course-system/dao"
	"course-system/model"
	"course-system/response"
	"errors"

	"gorm.io/gorm"
)

type StudyService struct {
	study  *dao.StudyDao
	enroll *dao.EnrollDao
}

func NewStudyService(studyDao *dao.StudyDao, enrollDao *dao.EnrollDao) *StudyService {
	return &StudyService{
		study:  studyDao,
		enroll: enrollDao,
	}
}

// SaveProgress 记录看到第几秒，返回这门课的进度
func (s *StudyService) SaveProgress(userID int64, req model.ProgressReq) (int, error) {
	lesson, err := s.study.GetLesson(req.LessonID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, ErrNoLesson
	}
	if err != nil {
		return 0, err
	}
	bought, err := s.enroll.Exists(userID, lesson.CourseID)
	if err != nil {
		return 0, err
	}
	if !bought {
		return 0, ErrNotBought
	}
	finished := 0
	if float64(req.Position) >= float64(lesson.Duration)*0.9 {
		finished = 1
	}
	r := model.StudyRecord{
		UserID:   userID,
		CourseID: lesson.CourseID,
		LessonID: lesson.ID,
		Position: req.Position,
		Finished: finished,
	}
	if err := s.study.Save(&r); err != nil {
		return 0, err
	}
	done, err := s.study.CountFinished(userID, lesson.CourseID)
	if err != nil {
		return 0, err
	}
	total, err := s.study.CountLessons(lesson.CourseID)
	if err != nil {
		return 0, err
	}
	progress := calcProgress(done, total)
	// 记录进度
	if err := s.enroll.UpdateProgress(userID, lesson.CourseID, progress); err != nil {
		return 0, err
	}
	return progress, nil
}

// MyCourses 我的课程：分页返回，最近学过的在前
func (s *StudyService) MyCourses(userID int64, page, pageSize int) (response.PageResult, error) {
	rows, total, err := s.enroll.ListMine(userID, page, pageSize)
	if err != nil {
		return response.PageResult{}, err
	}
	vos := make([]model.MyCourseVO, 0, len(rows))
	for _, r := range rows {
		vos = append(vos, model.MyCourseVO{
			CourseID:      r.CourseID,
			Title:         r.Title,
			Cover:         r.Cover,
			TeacherName:   r.TeacherName,
			Progress:      r.Progress,
			LastLearnTime: model.TimeString(r.LastLearnTime),
		})
	}
	return response.PageResult{Total: total, Rows: vos}, nil
}

// VideoURL 免费试看的小节，或者买过这门课，才给地址
func (s *StudyService) VideoURL(userID, lessonID int64) (string, error) {
	lesson, err := s.study.GetLesson(lessonID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", ErrNoLesson
	}
	if err != nil {
		return "", err
	}
	if lesson.IsFree == 1 {
		return lesson.VideoURL, nil
	}
	bought, err := s.enroll.Exists(userID, lesson.CourseID)
	if err != nil {
		return "", err
	}
	if !bought {
		return "", ErrNeedBuy
	}
	return lesson.VideoURL, nil
}

// calcProgress 课程进度 = 看完的小节数 ÷ 总节数；课程没有课时时不算除零，返回 0
func calcProgress(done, total int64) int {
	if total <= 0 {
		return 0
	}
	return int(done * 100 / total)
}

// Continue 继续学习：最近看的那一节，没有学习记录就返回空
func (s *StudyService) Continue(userID int64) (*model.ContinueVO, error) {
	row, err := s.study.LastStudy(userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &model.ContinueVO{
		CourseID:      row.CourseID,
		CourseTitle:   row.CourseTitle,
		LessonID:      row.LessonID,
		LessonTitle:   row.LessonTitle,
		Position:      row.Position,
		Duration:      row.Duration,
		LastLearnTime: model.TimeString(row.LastLearnTime),
	}, nil
}
