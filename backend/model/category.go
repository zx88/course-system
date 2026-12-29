package model

// Category 课程分类，对应 category 表
// ParentID 为空表示一级分类，Children 是该一级分类下的子分类
type Category struct {
	ID       int64      `json:"id"`
	Name     string     `json:"name"`
	ParentID *int64     `json:"parentId"`
	Children []Category `json:"children" gorm:"-"`
}
