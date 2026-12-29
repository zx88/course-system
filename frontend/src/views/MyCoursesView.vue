<script setup lang="ts">
import { onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { getMyCourses } from "@/api/user";
import CourseCover from "@/components/CourseCover.vue";
import type { MyCourse } from "@/types";
import { formatDateTime, readJustBought } from "@/utils/format";

const router = useRouter();

const list = ref<MyCourse[]>([]);
const total = ref(0);
const loading = ref(false);
const justBoughtId = ref(readJustBought());

async function load() {
  loading.value = true;
  try {
    const data = await getMyCourses({ page: 1, limit: 50 });
    list.value = data.rows || [];
    total.value = data.total || 0;
  } finally {
    loading.value = false;
  }
}

/** 学完的可以再看一遍，学一半的继续学习，没开始的显示开始学习 */
function actionText(progress: number) {
  if (progress >= 100) return "再看一遍";
  if (progress > 0) return "继续学习";
  return "开始学习";
}

function progressText(course: MyCourse) {
  if (course.progress >= 100) return "已学完";
  return `已学 ${course.progress}%`;
}

function goLearn(courseId: number) {
  router.push(`/learn/${courseId}`);
}

onMounted(load);
</script>

<template>
  <div class="page">
    <div class="page-head">
      <h1>我的课程</h1>
      <span class="page-sub">共 {{ total }} 门</span>
    </div>

    <div v-loading="loading" class="my-list">
      <div
        v-for="course in list"
        :key="course.courseId"
        class="my-row"
        :class="{ 'just-bought': course.courseId === justBoughtId }"
      >
        <span v-if="course.courseId === justBoughtId" class="just-badge"
          >刚购买</span
        >
        <div class="my-cover">
          <CourseCover
            size="tiny"
            :title="course.title"
            :cover="course.cover"
            :course-id="course.courseId"
          />
        </div>
        <div class="my-info">
          <h3>{{ course.title }}</h3>
          <p>
            {{ course.teacherName }} ·
            {{
              course.lastLearnTime
                ? `上次学习 ${formatDateTime(course.lastLearnTime)}`
                : "还没有开始"
            }}
          </p>
        </div>
        <div class="my-progress">
          <span class="progress-text">{{ progressText(course) }}</span>
          <el-progress
            class="progress-bar"
            :percentage="course.progress"
            :show-text="false"
          />
        </div>
        <el-button class="learn-btn" @click="goLearn(course.courseId)">
          {{ actionText(course.progress) }}
        </el-button>
      </div>

      <el-empty
        v-if="!loading && !list.length"
        description="还没有课程，去挑一门吧"
      >
        <el-button type="primary" @click="router.push('/courses')"
          >去逛逛</el-button
        >
      </el-empty>
    </div>
  </div>
</template>

<style scoped>
.my-list {
  display: flex;
  flex-direction: column;
  gap: 14px;
  min-height: 160px;
}

.my-row {
  position: relative;
  display: flex;
  align-items: center;
  gap: 18px;
  padding: 14px 20px;
  background: #fff;
  border: 1.5px solid transparent;
  border-radius: 10px;
  box-shadow: 0 1px 2px rgba(16, 24, 40, 0.04);
  transition:
    box-shadow 0.18s,
    border-color 0.18s;
}

.my-row:hover {
  box-shadow: 0 8px 20px rgba(16, 24, 40, 0.07);
}

.my-row.just-bought {
  border-color: #f0a92c;
}

.just-badge {
  position: absolute;
  top: -9px;
  left: 14px;
  padding: 4px 8px;
  border-radius: 4px 4px 4px 0;
  background: #f0a92c;
  color: #fff;
  font-size: 11px;
  line-height: 1;
}

.my-cover {
  width: 112px;
  height: 64px;
  border-radius: 6px;
  overflow: hidden;
  flex-shrink: 0;
}

.my-info {
  flex: 1;
  min-width: 0;
}

.my-info h3 {
  margin: 0;
  font-size: 17px;
  font-weight: 700;
  color: var(--text-1);
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.my-info p {
  margin: 6px 0 0;
  font-size: 13px;
  color: var(--text-3);
}

.my-progress {
  width: 220px;
  display: flex;
  align-items: center;
  gap: 10px;
  flex-shrink: 0;
}

.progress-text {
  font-size: 13px;
  color: var(--text-2);
  white-space: nowrap;
}

.progress-bar {
  flex: 1;
}

.progress-bar :deep(.el-progress-bar) {
  padding: 0;
}

.progress-bar :deep(.el-progress-bar__outer) {
  height: 6px;
}

.learn-btn {
  height: 36px;
  padding: 0 18px;
  border: none;
  border-radius: 8px;
  background: var(--brand-soft);
  color: var(--brand);
  font-size: 14px;
  flex-shrink: 0;
}

.learn-btn:hover {
  background: #e2ebfe;
  color: var(--brand);
}
</style>
