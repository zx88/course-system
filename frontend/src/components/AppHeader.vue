<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Search } from '@element-plus/icons-vue'
import { useUserStore } from '@/stores/user'
import { firstChar, formatBalance, resolveAsset } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const navs = [
  { label: '首页', path: '/' },
  { label: '全部课程', path: '/courses' },
  { label: '我的课程', path: '/my-courses' },
]

const keyword = ref(typeof route.query.keyword === 'string' ? route.query.keyword : '')
const avatarError = ref(false)

const activePath = computed(() => route.path)

watch(
  () => route.query.keyword,
  (value) => {
    if (route.name === 'courses' || route.name === 'home') {
      keyword.value = typeof value === 'string' ? value : ''
    }
  },
)

watch(
  () => userStore.user?.avatar,
  () => {
    avatarError.value = false
  },
)

function search() {
  const value = keyword.value.trim()
  router.push({ path: '/courses', query: value ? { keyword: value } : {} })
}

function handleCommand(command: string) {
  if (command === 'myCourses') {
    router.push('/my-courses')
    return
  }
  if (command === 'profile') {
    router.push('/profile')
    return
  }
  if (command === 'logout') {
    userStore.logout()
    ElMessage.success('已退出登录')
    router.push('/')
  }
}
</script>

<template>
  <header class="app-header">
    <div class="header-inner">
      <router-link to="/" class="logo">
        <span class="logo-mark">
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path d="M9 7.2 16.4 12 9 16.8z" />
          </svg>
        </span>
        <span class="logo-text">课程平台</span>
      </router-link>

      <nav class="nav">
        <router-link
          v-for="item in navs"
          :key="item.path"
          :to="item.path"
          class="nav-item"
          :class="{ active: activePath === item.path }"
        >
          {{ item.label }}
        </router-link>
      </nav>

      <div class="header-right">
        <el-input
          v-model="keyword"
          class="search"
          placeholder="搜索课程"
          :prefix-icon="Search"
          clearable
          @keyup.enter="search"
          @clear="search"
        />

        <template v-if="userStore.isLogin">
          <el-dropdown trigger="click" @command="handleCommand">
            <div class="user-chip">
              <img
                v-if="userStore.user?.avatar && !avatarError"
                class="avatar"
                :src="resolveAsset(userStore.user.avatar)"
                alt="头像"
                @error="avatarError = true"
              />
              <span v-else class="avatar avatar-text">{{ firstChar(userStore.nickname) }}</span>
              <span class="nickname">{{ userStore.nickname }}</span>
            </div>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="myCourses">我的课程</el-dropdown-item>
                <el-dropdown-item command="profile">个人资料</el-dropdown-item>
                <el-dropdown-item command="logout" divided>退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
          <span class="balance" :class="{ flash: userStore.balanceFlash }">
            余额 {{ formatBalance(userStore.balance) }}
          </span>
        </template>

        <template v-else>
          <el-button link class="register-btn" @click="userStore.openAuth('register')">注册</el-button>
          <el-button type="primary" class="login-btn" @click="userStore.openAuth('login')">登录</el-button>
        </template>
      </div>
    </div>
  </header>
</template>

<style scoped>
.app-header {
  position: sticky;
  top: 0;
  z-index: 100;
  background: #fff;
  border-bottom: 1px solid var(--line);
}

.header-inner {
  max-width: 1240px;
  margin: 0 auto;
  padding: 0 28px;
  height: 64px;
  display: flex;
  align-items: center;
  gap: 28px;
}

.logo {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

.logo-mark {
  width: 30px;
  height: 30px;
  border-radius: 9px;
  background: var(--brand);
  display: flex;
  align-items: center;
  justify-content: center;
}

.logo-mark svg {
  width: 19px;
  height: 19px;
  fill: #fff;
}

.logo-text {
  font-size: 17px;
  font-weight: 700;
  letter-spacing: 0.2px;
}

.nav {
  display: flex;
  gap: 28px;
  height: 100%;
  flex-shrink: 0;
}

.nav-item {
  position: relative;
  display: flex;
  align-items: center;
  font-size: 15px;
  color: var(--text-2);
  transition: color 0.15s;
}

.nav-item:hover {
  color: var(--brand);
}

.nav-item.active {
  color: var(--brand);
  font-weight: 600;
}

.nav-item.active::after {
  content: '';
  position: absolute;
  left: 0;
  right: 0;
  bottom: 10px;
  height: 2px;
  border-radius: 2px;
  background: var(--brand);
}

.header-right {
  margin-left: auto;
  display: flex;
  align-items: center;
  gap: 16px;
}

.search {
  width: 220px;
}

.search :deep(.el-input__wrapper) {
  border-radius: 999px;
  padding: 1px 14px;
}

.register-btn {
  font-size: 15px;
  color: var(--brand);
}

.login-btn {
  height: 36px;
  padding: 0 22px;
  border-radius: 8px;
  font-size: 15px;
}

.user-chip {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  outline: none;
}

.avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  object-fit: cover;
  flex-shrink: 0;
}

.avatar-text {
  display: flex;
  align-items: center;
  justify-content: center;
  background: #fdecc8;
  color: #96690f;
  font-size: 14px;
  font-weight: 600;
}

.nickname {
  font-size: 15px;
  font-weight: 600;
}

.balance {
  font-size: 14px;
  color: var(--text-2);
  padding: 3px 0;
  transition: background 0.2s, color 0.2s;
}

.balance.flash {
  padding: 3px 10px;
  border-radius: 999px;
  background: #fff3e3;
  color: #d97706;
  font-weight: 600;
}

@media (max-width: 900px) {
  .header-inner {
    gap: 16px;
  }

  .nav {
    gap: 18px;
  }

  .search {
    width: 150px;
  }
}

@media (max-width: 720px) {
  .nav {
    display: none;
  }
}
</style>
