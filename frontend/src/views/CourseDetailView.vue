<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { fetchCourseDetail } from '@/api/course'
import { buyCourse, getMyCourses } from '@/api/user'
import CourseCover from '@/components/CourseCover.vue'
import { useUserStore } from '@/stores/user'
import type { CourseDetail, Lesson } from '@/types'
import { formatDuration, formatPrice, markJustBought } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const courseId = computed(() => Number(route.params.id))
const course = ref<CourseDetail | null>(null)
const loading = ref(false)
const buying = ref(false)
/** 是否已经买过这门课 */
const owned = ref(false)

/** 开始学习默认从第一章第一节点进去 */
const firstLesson = computed<Lesson | null>(() => {
  for (const chapter of course.value?.chapters || []) {
    if (chapter.lessons?.length) return chapter.lessons[0]
  }
  return null
})

async function load() {
  loading.value = true
  try {
    course.value = await fetchCourseDetail(courseId.value)
    await loadOwned()
  } finally {
    loading.value = false
  }
}

async function loadOwned() {
  if (!userStore.isLogin) {
    owned.value = false
    return
  }
  const data = await getMyCourses({ page: 1, limit: 50 })
  owned.value = (data.rows || []).some((item) => item.courseId === courseId.value)
}

async function buy() {
  if (!userStore.isLogin) {
    userStore.openAuth('login')
    return
  }
  const target = course.value
  if (!target) return
  buying.value = true
  try {
    await buyCourse(target.id)
    owned.value = true
    markJustBought(target.id)
    ElMessage.success(target.price > 0 ? '购买成功' : '已加入我的课程')
    userStore.flashBalance()
    userStore.fetchInfo()
  } finally {
    buying.value = false
  }
}

function startStudy() {
  const lesson = firstLesson.value
  if (!lesson) {
    ElMessage.warning('该课程暂时没有课时')
    return
  }
  router.push({ path: `/learn/${courseId.value}`, query: { lessonId: String(lesson.id) } })
}

function openLesson(lesson: Lesson) {
  if (!userStore.isLogin) {
    userStore.openAuth('login')
    return
  }
  if (lesson.isFree !== 1 && !owned.value) {
    ElMessage.warning('购买课程后即可学习本节')
    return
  }
  router.push({ path: `/learn/${courseId.value}`, query: { lessonId: String(lesson.id) } })
}

function openReviews() {
  router.push(`/course/${courseId.value}/reviews`)
}

onMounted(load)
</script>

<template>
  <div v-loading="loading" class="page">
    <div v-if="course" class="detail">
      <div class="detail-top">
        <div class="cover">
          <CourseCover size="large" :title="course.title" :cover="course.cover" :course-id="course.id" />
        </div>

        <div class="info">
          <h1 class="title">{{ course.title }}</h1>
          <div class="tags">
            <span class="tag">{{ course.teacher.name }}</span>
            <span class="tag">{{ course.level }}</span>
            <span class="tag">{{ course.studentCount }} 人在学</span>
          </div>
          <p class="teacher">讲师：{{ course.teacher.name }}，{{ course.teacher.title }}</p>

          <div class="buy-row">
            <template v-if="owned">
              <span class="owned">已购买</span>
              <el-button class="start-btn" @click="startStudy">开始学习</el-button>
            </template>
            <template v-else>
              <span class="price" :class="{ free: course.price <= 0 }">{{ formatPrice(course.price) }}</span>
              <el-button type="primary" class="buy-btn" :loading="buying" @click="buy">
                {{ course.price > 0 ? '立即购买' : '免费学习' }}
              </el-button>
            </template>
          </div>
        </div>
      </div>

      <section class="catalog card">
        <div class="catalog-head">
          <h2>课程目录</h2>
          <el-link type="primary" :underline="false" @click="openReviews">
            课程评价 {{ (course.avgScore || 0).toFixed(1) }} 分 · {{ course.reviewCount }} 条
          </el-link>
        </div>

        <div v-for="chapter in course.chapters" :key="chapter.id" class="chapter">
          <p class="chapter-title">第 {{ chapter.sort }} 章 {{ chapter.title }}</p>
          <div v-for="lesson in chapter.lessons" :key="lesson.id" class="lesson" @click="openLesson(lesson)">
            <span class="lesson-title">{{ lesson.title }}</span>
            <span class="lesson-right">
              <el-tag v-if="lesson.isFree === 1 && !owned" size="small" type="success" effect="plain">试看</el-tag>
              <span class="lesson-duration">{{ formatDuration(lesson.duration) }}</span>
            </span>
          </div>
        </div>

        <el-empty v-if="!course.chapters?.length" description="课程目录整理中" :image-size="80" />
      </section>
    </div>
  </div>
</template>

<style scoped>
.detail {
  display: flex;
  flex-direction: column;
  gap: 26px;
}

.detail-top {
  display: flex;
  gap: 38px;
  align-items: flex-start;
}

.cover {
  width: 46%;
  max-width: 560px;
  aspect-ratio: 460 / 272;
  border-radius: 12px;
  overflow: hidden;
  flex-shrink: 0;
}

.info {
  flex: 1;
  min-width: 0;
  padding-top: 8px;
}

.title {
  margin: 0 0 14px;
  font-size: 26px;
  font-weight: 700;
}

.tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.tag {
  padding: 3px 10px;
  border-radius: 4px;
  background: #f0f2f5;
  color: var(--text-2);
  font-size: 13px;
}

.teacher {
  margin: 16px 0 0;
  font-size: 14px;
  color: var(--text-2);
}

.buy-row {
  display: flex;
  align-items: center;
  gap: 20px;
  margin-top: 28px;
}

.price {
  font-size: 26px;
  font-weight: 700;
  color: var(--danger);
}

.price.free {
  font-size: 22px;
  color: var(--success);
}

.buy-btn {
  height: 44px;
  padding: 0 32px;
  border-radius: 8px;
  font-size: 15px;
}

.owned {
  font-size: 17px;
  font-weight: 600;
  color: var(--success);
}

.start-btn {
  height: 44px;
  padding: 0 26px;
  border: none;
  border-radius: 8px;
  background: #22a13a;
  color: #fff;
  font-size: 15px;
}

.start-btn:hover {
  background: #1c8f33;
  color: #fff;
}

.catalog {
  padding: 22px 26px 26px;
}

.catalog-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.catalog-head h2 {
  margin: 0;
  font-size: 18px;
  font-weight: 700;
}

.chapter {
  margin-top: 16px;
}

.chapter-title {
  margin: 0 0 4px;
  font-size: 15px;
  font-weight: 600;
}

.lesson {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 9px 12px;
  border-radius: 6px;
  font-size: 14px;
  color: var(--text-2);
  cursor: pointer;
  transition: background 0.15s, color 0.15s;
}

.lesson:hover {
  background: #f7f8fa;
  color: var(--brand);
}

.lesson-title {
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.lesson-right {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-shrink: 0;
}

.lesson-duration {
  font-size: 13px;
  color: var(--text-3);
}

@media (max-width: 760px) {
  .detail-top {
    flex-direction: column;
    gap: 18px;
  }

  .cover {
    width: 100%;
  }

  .catalog {
    padding: 18px 16px 20px;
  }
}
</style>
