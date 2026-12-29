<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { fetchCourseDetail } from '@/api/course'
import { getLessonVideo, saveProgress } from '@/api/user'
import type { Chapter, CourseDetail, Lesson } from '@/types'
import { formatDuration, resolveAsset } from '@/utils/format'

const route = useRoute()

const courseId = computed(() => Number(route.params.courseId))
const course = ref<CourseDetail | null>(null)
const loading = ref(false)

const videoRef = ref<HTMLVideoElement>()
const currentLesson = ref<Lesson | null>(null)
const currentChapter = ref<Chapter | null>(null)

const videoUrl = ref('')
const videoError = ref('')
const playing = ref(false)
const currentTime = ref(0)
const duration = ref(0)

/** 上一次上报进度的时间戳，5 秒上报一次 */
let lastReportAt = 0

const chapterLabel = computed(() =>
  currentChapter.value ? `第 ${currentChapter.value.sort} 章 · ${currentChapter.value.title}` : '',
)

const totalDuration = computed(() => duration.value || currentLesson.value?.duration || 0)

const progressPercent = computed(() => {
  if (!totalDuration.value) return 0
  return Math.min(100, (currentTime.value / totalDuration.value) * 100)
})

function findLesson(lessonId: number): { chapter: Chapter; lesson: Lesson } | null {
  for (const chapter of course.value?.chapters || []) {
    const lesson = chapter.lessons?.find((item) => item.id === lessonId)
    if (lesson) return { chapter, lesson }
  }
  return null
}

async function selectLesson(lesson: Lesson, chapter: Chapter) {
  currentLesson.value = lesson
  currentChapter.value = chapter
  videoUrl.value = ''
  videoError.value = ''
  playing.value = false
  currentTime.value = 0
  duration.value = lesson.duration
  lastReportAt = 0

  try {
    const url = await getLessonVideo(lesson.id)
    if (!url) {
      videoError.value = '这一节还没有上传视频'
      return
    }
    videoUrl.value = resolveAsset(url)
    await nextTick()
    const video = videoRef.value
    if (video) {
      video.load()
      await video.play().catch(() => {
        playing.value = false
      })
    }
  } catch {
    videoError.value = '这一节暂时无法播放'
  }
}

async function load() {
  loading.value = true
  try {
    const detail = await fetchCourseDetail(courseId.value)
    course.value = detail

    const queryLessonId = Number(route.query.lessonId || 0)
    const found = queryLessonId ? findLesson(queryLessonId) : null
    if (found) {
      await selectLesson(found.lesson, found.chapter)
      return
    }
    const firstChapter = detail.chapters?.find((chapter) => chapter.lessons?.length)
    if (firstChapter) {
      await selectLesson(firstChapter.lessons[0], firstChapter)
    }
  } finally {
    loading.value = false
  }
}

function reportProgress(position: number) {
  const lesson = currentLesson.value
  if (!lesson) return
  saveProgress(lesson.id, Math.max(0, position)).catch(() => {
    // 进度上报失败不打扰用户
  })
}

function togglePlay() {
  const video = videoRef.value
  if (!video || !videoUrl.value) return
  if (video.paused) {
    video.play().catch(() => {
      playing.value = false
    })
  } else {
    video.pause()
  }
}

function onPlay() {
  playing.value = true
}

function onPause() {
  playing.value = false
  if (currentLesson.value) {
    reportProgress(Math.floor(videoRef.value?.currentTime || currentTime.value))
  }
}

function onLoadedMetadata() {
  const video = videoRef.value
  if (video && Number.isFinite(video.duration)) {
    duration.value = video.duration
  }
}

function onTimeUpdate() {
  const video = videoRef.value
  if (!video) return
  currentTime.value = video.currentTime
  const now = Date.now()
  if (now - lastReportAt >= 5000) {
    lastReportAt = now
    reportProgress(Math.floor(video.currentTime))
  }
}

function onEnded() {
  playing.value = false
  reportProgress(Math.round(totalDuration.value))
}

function onVideoError() {
  videoError.value = '视频加载失败，请稍后重试'
}

function seek(event: MouseEvent) {
  const bar = event.currentTarget as HTMLElement
  const rect = bar.getBoundingClientRect()
  const ratio = Math.min(1, Math.max(0, (event.clientX - rect.left) / rect.width))
  if (!totalDuration.value) return
  const video = videoRef.value
  if (video && videoUrl.value) {
    video.currentTime = ratio * totalDuration.value
    currentTime.value = video.currentTime
    return
  }
  // 没有视频也能点击进度条定位并上报进度，方便测试
  currentTime.value = ratio * totalDuration.value
  reportProgress(Math.floor(currentTime.value))
}

onMounted(load)

onBeforeUnmount(() => {
  const video = videoRef.value
  if (video) video.pause()
  if (currentLesson.value && currentTime.value > 0) {
    reportProgress(Math.floor(currentTime.value))
  }
})
</script>

<template>
  <div v-loading="loading" class="learn-page">
    <div v-if="course" class="learn-grid">
      <section class="player">
        <video
          ref="videoRef"
          class="video"
          :src="videoUrl || undefined"
          preload="metadata"
          @play="onPlay"
          @pause="onPause"
          @timeupdate="onTimeUpdate"
          @loadedmetadata="onLoadedMetadata"
          @ended="onEnded"
          @error="onVideoError"
        />

        <div v-if="!playing" class="overlay" :class="{ dim: Boolean(videoUrl) }" @click="togglePlay">
          <p class="overlay-chapter">{{ chapterLabel }}</p>
          <h1 class="overlay-title">{{ currentLesson?.title || '课程暂时没有课时' }}</h1>
          <p v-if="course.subtitle" class="overlay-sub">{{ course.subtitle }}</p>
          <p v-if="videoError" class="overlay-error">{{ videoError }}</p>
        </div>

        <div class="controls">
          <button class="play-btn" type="button" @click="togglePlay">
            <svg v-if="!playing" viewBox="0 0 24 24" aria-hidden="true">
              <path d="M8 5.5v13l11-6.5z" />
            </svg>
            <svg v-else viewBox="0 0 24 24" aria-hidden="true">
              <path d="M7 5h3.2v14H7zM13.8 5H17v14h-3.2z" />
            </svg>
          </button>
          <span class="time">{{ formatDuration(currentTime) }}</span>
          <div class="bar" @click="seek">
            <div class="bar-played" :style="{ width: `${progressPercent}%` }" />
            <span class="bar-dot" :style="{ left: `${progressPercent}%` }" />
          </div>
          <span class="time">{{ formatDuration(totalDuration) }}</span>
        </div>
      </section>

      <aside class="side">
        <h2 class="side-title">{{ course.title }}</h2>
        <div v-for="chapter in course.chapters" :key="chapter.id" class="chapter-block">
          <p class="side-chapter">第 {{ chapter.sort }} 章 {{ chapter.title }}</p>
          <button
            v-for="lesson in chapter.lessons"
            :key="lesson.id"
            type="button"
            class="lesson-line"
            :class="{ active: lesson.id === currentLesson?.id }"
            @click="selectLesson(lesson, chapter)"
          >
            <span class="line-title">{{ lesson.title }}</span>
            <span class="line-duration">{{ formatDuration(lesson.duration) }}</span>
          </button>
        </div>
      </aside>
    </div>
  </div>
</template>

<style scoped>
.learn-page {
  min-height: calc(100vh - 64px);
  background: #131316;
  padding: 20px 24px 30px;
}

.learn-grid {
  max-width: 1400px;
  margin: 0 auto;
  display: grid;
  grid-template-columns: minmax(0, 1fr) 370px;
  gap: 18px;
  align-items: stretch;
  height: calc(100vh - 134px);
  min-height: 400px;
}

.player {
  position: relative;
  height: 100%;
  background: #17171a;
  border-radius: 12px;
  overflow: hidden;
}

.video {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: contain;
  background: #17171a;
}

.overlay {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 0 9%;
  background: #17171a;
  cursor: pointer;
}

.overlay.dim {
  background: rgba(23, 23, 26, 0.72);
}

.overlay-chapter {
  margin: 0 0 14px;
  font-size: 15px;
  color: #a0a5ad;
}

.overlay-title {
  margin: 0;
  font-size: 38px;
  font-weight: 700;
  color: #fff;
  letter-spacing: 0.5px;
}

.overlay-sub {
  margin: 16px 0 0;
  font-size: 17px;
  color: #b8bcc4;
}

.overlay-error {
  margin: 16px 0 0;
  font-size: 14px;
  color: #ff8a80;
}

.controls {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 14px 18px;
  background: linear-gradient(to top, rgba(0, 0, 0, 0.75), rgba(0, 0, 0, 0));
}

.play-btn {
  width: 26px;
  height: 26px;
  padding: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  border: none;
  background: transparent;
  color: #fff;
  cursor: pointer;
}

.play-btn svg {
  width: 16px;
  height: 16px;
  fill: currentColor;
}

.time {
  font-size: 13px;
  color: #e8eaed;
  font-variant-numeric: tabular-nums;
}

.bar {
  position: relative;
  flex: 1;
  height: 4px;
  border-radius: 2px;
  background: #4a4d52;
  cursor: pointer;
}

.bar-played {
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  border-radius: 2px;
  background: #e8eaed;
}

.bar-dot {
  position: absolute;
  top: 50%;
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: #fff;
  transform: translate(-50%, -50%);
}

.side {
  height: 100%;
  background: #17171a;
  border-radius: 12px;
  padding: 20px 18px 24px;
  overflow-y: auto;
}

.side-title {
  margin: 0 0 16px;
  font-size: 18px;
  font-weight: 700;
  color: #fff;
}

.side-chapter {
  margin: 16px 0 6px;
  font-size: 15px;
  color: #9aa0a6;
}

.lesson-line {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 9px 12px;
  border: none;
  border-left: 3px solid transparent;
  border-radius: 4px;
  background: transparent;
  color: #d7dbe0;
  font-size: 15px;
  text-align: left;
  cursor: pointer;
  transition: background 0.15s;
}

.lesson-line:hover {
  background: #202024;
}

.lesson-line.active {
  background: #1e3a5f;
  border-left-color: #e8eaed;
  color: #fff;
}

.line-title {
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.line-duration {
  flex-shrink: 0;
  font-size: 13px;
  color: #8f959e;
}

.lesson-line.active .line-duration {
  color: #c7d6ea;
}

@media (max-width: 1024px) {
  .learn-grid {
    grid-template-columns: minmax(0, 1fr);
    height: auto;
    min-height: 0;
  }

  .player {
    height: auto;
    aspect-ratio: 16 / 9;
  }

  .side {
    height: auto;
    max-height: none;
  }
}
</style>
