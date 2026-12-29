package service

import (
	"course-system/dao"
	"course-system/model"
	"course-system/response"
)

type ReviewService struct {
	review *dao.ReviewDao
	enroll *dao.EnrollDao
}

func NewReviewService(reviewDao *dao.ReviewDao, enrollDao *dao.EnrollDao) *ReviewService {
	return &ReviewService{
		review: reviewDao,
		enroll: enrollDao,
	}
}

// Add 先确认买过课、且没评价过，再写评价
func (s *ReviewService) Add(userID int64, req model.ReviewReq) error {
	bought, err := s.enroll.Exists(userID, req.CourseID)
	if err != nil {
		return err
	}
	if !bought {
		return ErrReviewNeedBuy
	}
	reviewed, err := s.review.Exists(userID, req.CourseID)
	if err != nil {
		return err
	}
	if reviewed {
		return ErrReviewed
	}
	err = s.review.Add(&model.CourseReview{
		UserID:   userID,
		CourseID: req.CourseID,
		Score:    req.Score,
		Content:  req.Content,
	})
	// 两个请求同时评价：唯一索引兜底
	if isDuplicate(err, "uk_user_course") {
		return ErrReviewed
	}
	return err
}

// Page 一门课的评价列表，分页
func (s *ReviewService) Page(courseID int64, page, pageSize int) (response.PageResult, error) {
	rows, total, err := s.review.PageByCourse(courseID, page, pageSize)
	if err != nil {
		return response.PageResult{}, err
	}
	return response.PageResult{Total: total, Rows: rows}, nil
}

// Delete 只能删自己写的那条评价
func (s *ReviewService) Delete(userID, id int64) error {
	n, err := s.review.Delete(id, userID)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNoReview
	}
	return nil
}
