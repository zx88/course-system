package service

import (
	"testing"

	"course-system/model"
)

func TestBuildCategoryTree(t *testing.T) {
	one := int64(1)
	two := int64(2)
	list := []model.Category{
		{ID: 1, Name: "后端", ParentID: nil},
		{ID: 2, Name: "前端", ParentID: nil},
		{ID: 100, Name: "Go", ParentID: &one},
		{ID: 101, Name: "Java", ParentID: &one},
		{ID: 200, Name: "Vue", ParentID: &two},
	}
	tree := buildCategoryTree(list)

	if len(tree) != 2 {
		t.Fatalf("一级分类数 = %d, want 2", len(tree))
	}
	if tree[0].ID != 1 || tree[1].ID != 2 {
		t.Errorf("一级分类顺序不对: %d, %d", tree[0].ID, tree[1].ID)
	}
	if len(tree[0].Children) != 2 || tree[0].Children[0].Name != "Go" {
		t.Errorf("一级分类 1 的子分类不对: %+v", tree[0].Children)
	}
	if len(tree[1].Children) != 1 || tree[1].Children[0].Name != "Vue" {
		t.Errorf("一级分类 2 的子分类不对: %+v", tree[1].Children)
	}
	// 子分类自己的 children 给空数组，前端不用判空
	if tree[0].Children[0].Children == nil {
		t.Error("子分类的 children 应该是空数组而不是 nil")
	}
}
