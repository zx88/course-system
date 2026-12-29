<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { fetchCategories, fetchCourses } from '@/api/course'
import CourseCover from '@/components/CourseCover.vue'
import type { Category, FrontCourse } from '@/types'
import { formatPrice } from '@/utils/format'

const route = useRoute()
const router = useRouter()

const list = ref<FrontCourse[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 12
const loading = ref(false)

/** 分类树来自后端 /user/categories，一级分类带着 children */
const categories = ref<Category[]>([
  { id: 0, name: '全部', parentId: null, children: [] },
])

/** 后端只认 sort=hot，其它值一律按创建时间倒序（最新） */
const sorts = [
  { value: 'hot', label: '按学习人数' },
  { value: 'new', label: '最新发布' },
]

const keyword = computed(() => (typeof route.query.keyword === 'string' ? route.query.keyword : ''))
const categoryId = computed(() => Number(route.query.categoryId || 0))
const sort = computed(() => (route.query.sort === 'new' ? 'new' : 'hot'))
const sortLabel = computed(() => (sort.value === 'hot' ? '按学习人数' : '最新发布'))

/** 当前选中分类所属的一级分类，选的是子分类时也能定位到父级 */
const parentCategory = computed(() => {
  const id = categoryId.value
  if (!id) return null
  const top = categories.value.find((item) => item.id === id)
  if (top) return top
  return categories.value.find((item) => item.children?.some((child) => child.id === id)) ?? null
})

const subCategories = computed(() => parentCategory.value?.children ?? [])

/** 一级分类的激活态：选中的是它自己或它的子分类都算 */
function isCategoryActive(id: number) {
  if (id === 0) return categoryId.value === 0
  if (categoryId.value === id) return true
  const item = categories.value.find((entry) => entry.id === id)
  return Boolean(item?.children?.some((child) => child.id === categoryId.value))
}

function selectParentCategory() {
  if (parentCategory.value) {
    changeFilter({ categoryId: parentCategory.value.id })
  }
}

async function loadCategories() {
  try {
    const list = await fetchCategories()
    categories.value = [{ id: 0, name: '全部', parentId: null, children: [] }, ...list]
  } catch {
    // 分类拉取失败时保留「全部」，不影响课程列表
  }
}

async function load() {
  loading.value = true
  try {
    const data = await fetchCourses({
      page: page.value,
      pageSize,
      keyword: keyword.value,
      categoryId: categoryId.value || undefined,
      sort: sort.value,
    })
    list.value = data.rows || []
    total.value = data.total || 0
  } finally {
    loading.value = false
  }
}

function goDetail(id: number) {
  router.push(`/course/${id}`)
}

/** 切换筛选：写进 query，刷新或返回都能保持状态 */
function changeFilter(next: { categoryId?: number; sort?: string }) {
  const query: Record<string, string> = {}
  if (keyword.value) query.keyword = keyword.value
  const category = next.categoryId ?? categoryId.value
  if (category > 0) query.categoryId = String(category)
  const nextSort = next.sort ?? sort.value
  if (nextSort === 'new') query.sort = 'new'
  router.push({ path: '/courses', query })
}

watch([keyword, categoryId, sort], () => {
  if (page.value === 1) {
    load()
  } else {
    page.value = 1
  }
})

onMounted(() => {
  load()
  loadCategories()
})
</script>

<template>
  <div class="page">
    <div class="page-head">
      <h1>全部课程</h1>
      <span class="page-sub">
        <template v-if="keyword">关键词「{{ keyword }}」· </template>
        共 {{ total }} 门 · {{ sortLabel }}
      </span>
    </div>

    <div class="filter-bar">
      <div class="filter-left">
        <div class="category-tabs">
          <button
            v-for="item in categories"
            :key="item.id"
            type="button"
            class="category-tab"
            :class="{ active: isCategoryActive(item.id) }"
            @click="changeFilter({ categoryId: item.id })"
          >
            {{ item.name }}
          </button>
        </div>
        <div v-if="subCategories.length" class="subcategory-tabs">
          <button
            type="button"
            class="sub-tab"
            :class="{ active: categoryId === parentCategory?.id }"
            @click="selectParentCategory"
          >
            全部
          </button>
          <button
            v-for="child in subCategories"
            :key="child.id"
            type="button"
            class="sub-tab"
            :class="{ active: categoryId === child.id }"
            @click="changeFilter({ categoryId: child.id })"
          >
            {{ child.name }}
          </button>
        </div>
      </div>
      <div class="sort-tabs">
        <span class="sort-label">排序</span>
        <button
          v-for="item in sorts"
          :key="item.value"
          type="button"
          class="sort-tab"
          :class="{ active: sort === item.value }"
          @click="changeFilter({ sort: item.value })"
        >
          {{ item.label }}
        </button>
      </div>
    </div>

    <div v-loading="loading" class="grid-wrap">
      <div class="course-grid">
        <article v-for="course in list" :key="course.id" class="course-card" @click="goDetail(course.id)">
          <div class="card-cover">
            <CourseCover size="small" :title="course.title" :cover="course.cover" :course-id="course.id" />
          </div>
          <div class="card-body">
            <h3 class="card-title">{{ course.title }}</h3>
            <p class="card-meta">{{ course.teacherName }} · {{ course.studentCount }} 人在学</p>
            <p class="card-price" :class="{ free: course.price <= 0 }">{{ formatPrice(course.price) }}</p>
          </div>
        </article>
      </div>
      <el-empty v-if="!loading && !list.length" description="没有找到相关课程" />
    </div>

    <div v-if="total > pageSize" class="pager">
      <el-pagination
        v-model:current-page="page"
        :page-size="pageSize"
        :total="total"
        layout="prev, pager, next"
        background
        @current-change="load"
      />
    </div>
  </div>
</template>

<style scoped>
.filter-bar {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  margin: -6px 0 18px;
}

.filter-left {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.subcategory-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  align-items: center;
  padding-left: 10px;
  margin-left: 6px;
  border-left: 2px solid var(--line);
}

.sub-tab {
  padding: 3px 12px;
  border: none;
  border-radius: 999px;
  background: transparent;
  color: var(--text-3);
  font-size: 13px;
  cursor: pointer;
  transition: background 0.15s, color 0.15s;
}

.sub-tab:hover {
  background: #f2f5fb;
  color: var(--brand);
}

.sub-tab.active {
  background: #e8f0fe;
  color: var(--brand);
  font-weight: 600;
}

.category-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.category-tab {
  padding: 6px 14px;
  border: none;
  border-radius: 999px;
  background: transparent;
  color: var(--text-2);
  font-size: 14px;
  cursor: pointer;
  transition: background 0.15s, color 0.15s;
}

.category-tab:hover {
  background: #eef0f3;
  color: var(--text-1);
}

.category-tab.active {
  background: var(--brand-soft);
  color: var(--brand);
  font-weight: 600;
}

.sort-tabs {
  display: flex;
  align-items: center;
  gap: 2px;
  flex-shrink: 0;
  padding-top: 2px;
}

.sort-label {
  margin-right: 6px;
  font-size: 13px;
  color: var(--text-3);
}

.sort-tab {
  padding: 6px 10px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text-2);
  font-size: 13px;
  cursor: pointer;
  transition: background 0.15s, color 0.15s;
}

.sort-tab:hover {
  color: var(--brand);
}

.sort-tab.active {
  background: var(--brand-soft);
  color: var(--brand);
  font-weight: 600;
}

.grid-wrap {
  min-height: 220px;
}

.course-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 20px;
}

.course-card {
  background: #fff;
  border-radius: 10px;
  overflow: hidden;
  cursor: pointer;
  box-shadow: 0 1px 2px rgba(16, 24, 40, 0.05);
  transition: transform 0.18s ease, box-shadow 0.18s ease;
}

.course-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 10px 22px rgba(16, 24, 40, 0.08);
}

.card-cover {
  aspect-ratio: 8 / 3;
}

.card-body {
  padding: 12px 14px 16px;
}

.card-title {
  margin: 0;
  font-size: 16px;
  font-weight: 700;
  color: var(--text-1);
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.card-meta {
  margin: 6px 0 0;
  font-size: 13px;
  color: var(--text-3);
}

.card-price {
  margin: 10px 0 0;
  font-size: 16px;
  font-weight: 700;
  color: var(--danger);
}

.card-price.free {
  color: var(--success);
}

.pager {
  display: flex;
  justify-content: center;
  margin-top: 28px;
}

@media (max-width: 1000px) {
  .course-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 820px) {
  .course-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 560px) {
  .course-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
