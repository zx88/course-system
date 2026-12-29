<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { resolveAsset } from '@/utils/format'

const props = withDefaults(
  defineProps<{
    title: string
    cover?: string | null
    courseId?: number
    /** small 用在课程卡片，tiny 用在「我的课程」小封面，large 用在详情页 */
    size?: 'tiny' | 'small' | 'large'
  }>(),
  { cover: null, courseId: 0, size: 'small' },
)

const failed = ref(false)

watch(
  () => props.cover,
  () => {
    failed.value = false
  },
)

const src = computed(() => (props.cover ? resolveAsset(props.cover) : ''))

// 原型里封面是没有图片时的纯色渐变块，按课程名分色
const palettes: Array<[string, string]> = [
  ['#e8622c', '#d24d14'], // HTML / CSS
  ['#2f6ba8', '#24578a'], // Python
  ['#cfa011', '#b08608'], // JavaScript
  ['#0e7f96', '#0a687c'], // MySQL
  ['#00b4d8', '#0096b7'], // Go
  ['#a0522d', '#8a4524'], // Java
  ['#c0392b', '#a5342a'], // Redis
  ['#4f6bed', '#3b51c9'], // 其它
]

const gradient = computed(() => {
  const title = props.title || ''
  const rules: Array<[RegExp, number]> = [
    [/html|css/i, 0],
    [/python/i, 1],
    [/javascript/i, 2],
    [/mysql|数据库/i, 3],
    [/^go\b|golang/i, 4],
    [/java/i, 5],
    [/redis/i, 6],
  ]
  const hit = rules.find(([pattern]) => pattern.test(title))
  const index = hit ? hit[1] : Math.abs(props.courseId || title.length) % palettes.length
  const [from, to] = palettes[index]
  return `linear-gradient(135deg, ${from} 0%, ${to} 100%)`
})
</script>

<template>
  <div class="course-cover" :class="size" :style="{ background: gradient }">
    <img v-if="src && !failed" :src="src" :alt="title" @error="failed = true" />
    <span v-else class="cover-text">{{ title }}</span>
  </div>
</template>

<style scoped>
.course-cover {
  width: 100%;
  height: 100%;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
  text-align: center;
}

.course-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.cover-text {
  padding: 0 12px;
  color: #fff;
  font-weight: 700;
  line-height: 1.35;
  letter-spacing: 0.3px;
}

.course-cover.tiny .cover-text {
  font-size: 11px;
  padding: 0 8px;
}

.course-cover.small .cover-text {
  font-size: 20px;
}

.course-cover.large .cover-text {
  font-size: 38px;
}
</style>
