<script setup lang="ts">
import { onMounted } from 'vue'
import AppHeader from '@/components/AppHeader.vue'
import AuthDialog from '@/components/AuthDialog.vue'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()

// 刷新页面后带着 token 恢复用户信息
onMounted(() => {
  if (userStore.token) {
    userStore.fetchInfo()
  }
})
</script>

<template>
  <AppHeader />
  <main class="app-main">
    <router-view />
  </main>
  <AuthDialog />
</template>

<style scoped>
.app-main {
  min-height: calc(100vh - 64px);
}
</style>
