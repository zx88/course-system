import { createRouter, createWebHistory } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/stores/user'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'home', component: () => import('@/views/CourseListView.vue') },
    { path: '/courses', name: 'courses', component: () => import('@/views/CourseListView.vue') },
    { path: '/course/:id', name: 'courseDetail', component: () => import('@/views/CourseDetailView.vue') },
    { path: '/course/:id/reviews', name: 'courseReviews', component: () => import('@/views/ReviewsView.vue') },
    {
      path: '/my-courses',
      name: 'myCourses',
      component: () => import('@/views/MyCoursesView.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/profile',
      name: 'profile',
      component: () => import('@/views/ProfileView.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/learn/:courseId',
      name: 'learn',
      component: () => import('@/views/LearnView.vue'),
      meta: { requiresAuth: true },
    },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
  scrollBehavior: () => ({ top: 0 }),
})

// 需要登录的页面：没登录就弹登录框并留在首页
router.beforeEach((to) => {
  if (!to.meta.requiresAuth) return true
  const userStore = useUserStore()
  if (userStore.isLogin) return true
  ElMessage.warning('请先登录')
  userStore.openAuth('login')
  return { path: '/' }
})

export default router
