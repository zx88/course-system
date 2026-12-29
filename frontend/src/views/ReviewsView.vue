<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { createReview, deleteReview, fetchCourseDetail, fetchReviews } from '@/api/course'
import { useUserStore } from '@/stores/user'
import type { CourseDetail, Review } from '@/types'
import { firstChar, formatDate } from '@/utils/format'

const route = useRoute()
const userStore = useUserStore()

const courseId = computed(() => Number(route.params.id))
const course = ref<CourseDetail | null>(null)
const reviews = ref<Review[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const loading = ref(false)
const submitting = ref(false)
const score = ref(5)
const content = ref('')

async function loadDetail() {
  course.value = await fetchCourseDetail(courseId.value)
}

async function loadReviews() {
  loading.value = true
  try {
    const data = await fetchReviews(courseId.value, { page: page.value, limit: pageSize })
    reviews.value = data.rows || []
    total.value = data.total || 0
  } finally {
    loading.value = false
  }
}

async function submit() {
  if (!userStore.isLogin) {
    userStore.openAuth('login')
    return
  }
  if (!content.value.trim()) {
    ElMessage.warning('写点学习感受再发表吧')
    return
  }
  submitting.value = true
  try {
    await createReview({ courseId: courseId.value, score: score.value, content: content.value.trim() })
    ElMessage.success('评价已发表')
    content.value = ''
    page.value = 1
    await Promise.all([loadDetail(), loadReviews()])
  } finally {
    submitting.value = false
  }
}

/** 评价人编号和当前登录用户一致就是自己的评价，高亮显示 */
function isMine(review: Review) {
  return Boolean(userStore.user?.id) && review.userId === userStore.user?.id
}

async function remove(review: Review) {
  await ElMessageBox.confirm('确定要删除这条评价吗？', '删除评价', { type: 'warning' })
  await deleteReview(review.id)
  ElMessage.success('评价已删除')
  await Promise.all([loadDetail(), loadReviews()])
}

onMounted(() => {
  loadDetail()
  loadReviews()
})
</script>

<template>
  <div class="page">
    <div class="page-head">
      <h1>{{ course?.title || '课程评价' }}</h1>
      <span class="page-sub">课程评价 · 共 {{ total }} 条</span>
    </div>

    <div class="review-form card">
      <el-rate v-model="score" :max="5" />
      <el-input
        v-model="content"
        class="review-input"
        placeholder="说说你的学习感受…"
        maxlength="500"
        @keyup.enter="submit"
      />
      <el-button type="primary" class="publish-btn" :loading="submitting" @click="submit">发表</el-button>
    </div>

    <div v-loading="loading" class="review-list card">
      <div v-for="review in reviews" :key="review.id" class="review-row" :class="{ mine: isMine(review) }">
        <div class="review-avatar">{{ firstChar(review.nickname) }}</div>
        <div class="review-main">
          <div class="review-head">
            <span class="review-nick">{{ review.nickname }}</span>
            <el-rate :model-value="review.score" disabled size="small" />
          </div>
          <p class="review-content">{{ review.content }}</p>
        </div>
        <div class="review-side">
          <el-link
            v-if="isMine(review)"
            type="danger"
            :underline="false"
            class="review-del"
            @click="remove(review)"
          >
            删除
          </el-link>
          <span class="review-date">{{ formatDate(review.createTime) }}</span>
        </div>
      </div>

      <el-empty v-if="!loading && !reviews.length" description="还没有评价，来写第一条吧" :image-size="80" />
    </div>

    <div v-if="total > pageSize" class="pager">
      <el-pagination
        v-model:current-page="page"
        :page-size="pageSize"
        :total="total"
        layout="prev, pager, next"
        background
        @current-change="loadReviews"
      />
    </div>
  </div>
</template>

<style scoped>
.review-form {
  display: flex;
  align-items: center;
  gap: 18px;
  padding: 16px 20px;
  margin-bottom: 16px;
}

.review-input {
  flex: 1;
}

.review-input :deep(.el-input__wrapper) {
  border-radius: 8px;
}

.publish-btn {
  width: 92px;
  height: 38px;
  border-radius: 8px;
  font-size: 15px;
  flex-shrink: 0;
}

.review-list {
  padding: 0 20px;
  overflow: hidden;
  min-height: 120px;
}

.review-row {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  padding: 16px 0;
  border-bottom: 1px solid var(--line);
}

.review-row:last-of-type {
  border-bottom: none;
}

.review-row.mine {
  margin: 0 -20px;
  padding: 16px 20px;
  background: #fffaf0;
}

.review-avatar {
  width: 38px;
  height: 38px;
  border-radius: 50%;
  background: #e8f0fe;
  color: var(--brand);
  font-size: 15px;
  font-weight: 600;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.review-main {
  flex: 1;
  min-width: 0;
}

.review-head {
  display: flex;
  align-items: center;
  gap: 10px;
}

.review-nick {
  font-size: 15px;
  font-weight: 600;
  color: var(--text-1);
}

.review-content {
  margin: 6px 0 0;
  font-size: 14px;
  line-height: 1.6;
  color: var(--text-2);
  word-break: break-word;
}

.review-side {
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
  padding-top: 2px;
}

.review-date {
  font-size: 13px;
  color: var(--text-3);
}

.review-del {
  font-size: 13px;
}

.pager {
  display: flex;
  justify-content: center;
  margin-top: 24px;
}

@media (max-width: 640px) {
  .review-form {
    flex-wrap: wrap;
  }

  .review-input {
    flex-basis: 100%;
    order: 3;
  }
}
</style>
