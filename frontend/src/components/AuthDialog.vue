<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { register as registerApi } from '@/api/user'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()

const loginFormRef = ref<FormInstance>()
const registerFormRef = ref<FormInstance>()
const loading = ref(false)

const loginForm = reactive({
  username: '',
  password: '',
})

const registerForm = reactive({
  username: '',
  password: '',
  nickname: '',
  phone: '',
})

const loginRules: FormRules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
}

const registerRules: FormRules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, max: 20, message: '密码长度为 6-20 位', trigger: 'blur' },
  ],
  nickname: [{ required: true, message: '请输入昵称', trigger: 'blur' }],
  phone: [
    { required: true, message: '请输入手机号', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '手机号格式不正确', trigger: 'blur' },
  ],
}

const isLoginMode = computed(() => userStore.authMode === 'login')

const visible = computed({
  get: () => userStore.authVisible,
  set: (value: boolean) => {
    if (value) {
      userStore.authVisible = true
    } else {
      userStore.closeAuth()
    }
  },
})

// 切换登录 / 注册时清掉上一个表单的红色提示
watch(
  () => userStore.authMode,
  () => {
    loginFormRef.value?.clearValidate()
    registerFormRef.value?.clearValidate()
  },
)

async function submitLogin() {
  const form = loginFormRef.value
  if (!form) return
  const valid = await form.validate().catch(() => false)
  if (!valid) return
  loading.value = true
  try {
    await userStore.login({ ...loginForm })
    ElMessage.success('登录成功')
    loginForm.password = ''
  } finally {
    loading.value = false
  }
}

async function submitRegister() {
  const form = registerFormRef.value
  if (!form) return
  const valid = await form.validate().catch(() => false)
  if (!valid) return
  loading.value = true
  try {
    await registerApi({ ...registerForm })
    ElMessage.success('注册成功，请登录')
    loginForm.username = registerForm.username
    loginForm.password = ''
    userStore.openAuth('login')
  } finally {
    loading.value = false
  }
}

function submit() {
  if (isLoginMode.value) {
    submitLogin()
  } else {
    submitRegister()
  }
}

function switchMode() {
  userStore.openAuth(isLoginMode.value ? 'register' : 'login')
}
</script>

<template>
  <el-dialog v-model="visible" class="auth-dialog" width="440px" align-center>
    <template #header>
      <h2 class="auth-title">{{ isLoginMode ? '登录课程平台' : '注册新账号' }}</h2>
    </template>

    <el-form
      v-if="isLoginMode"
      ref="loginFormRef"
      :model="loginForm"
      :rules="loginRules"
      label-position="top"
      @submit.prevent
    >
      <el-form-item label="用户名" prop="username">
        <el-input v-model="loginForm.username" size="large" placeholder="请输入用户名" />
      </el-form-item>
      <el-form-item label="密码" prop="password">
        <el-input
          v-model="loginForm.password"
          type="password"
          size="large"
          show-password
          placeholder="请输入密码"
          @keyup.enter="submit"
        />
      </el-form-item>
    </el-form>

    <el-form
      v-else
      ref="registerFormRef"
      :model="registerForm"
      :rules="registerRules"
      label-position="top"
      @submit.prevent
    >
      <el-form-item label="用户名" prop="username">
        <el-input v-model="registerForm.username" size="large" placeholder="请输入用户名" />
      </el-form-item>
      <el-form-item label="密码" prop="password">
        <el-input
          v-model="registerForm.password"
          type="password"
          size="large"
          show-password
          placeholder="6-20 位密码"
        />
      </el-form-item>
      <el-form-item label="昵称" prop="nickname">
        <el-input v-model="registerForm.nickname" size="large" placeholder="请输入昵称" />
      </el-form-item>
      <el-form-item label="手机号" prop="phone">
        <el-input
          v-model="registerForm.phone"
          size="large"
          placeholder="请输入手机号"
          maxlength="11"
          @keyup.enter="submit"
        />
      </el-form-item>
    </el-form>

    <el-button type="primary" class="submit-btn" size="large" :loading="loading" @click="submit">
      {{ isLoginMode ? '登录' : '注册' }}
    </el-button>

    <p class="switch-line">
      {{ isLoginMode ? '还没有账号？' : '已有账号？' }}
      <el-link type="primary" :underline="false" @click="switchMode">
        {{ isLoginMode ? '去注册' : '去登录' }}
      </el-link>
    </p>
  </el-dialog>
</template>

<style scoped>
.auth-title {
  margin: 0;
  font-size: 22px;
  font-weight: 700;
}

.submit-btn {
  width: 100%;
  height: 44px;
  margin-top: 6px;
  font-size: 16px;
  border-radius: 8px;
}

.switch-line {
  margin: 14px 0 0;
  text-align: center;
  font-size: 13px;
  color: var(--text-3);
}

.switch-line :deep(.el-link) {
  font-size: 13px;
  vertical-align: baseline;
}
</style>

<style>
/* el-dialog 内部结构由 Element Plus 渲染，单独用非 scoped 样式调整间距 */
.auth-dialog {
  border-radius: 14px;
}

.auth-dialog .el-dialog__header {
  padding: 4px 0 2px;
  margin-right: 0;
}

.auth-dialog .el-dialog__body {
  padding: 14px 0 4px;
}

.auth-dialog .el-form-item {
  margin-bottom: 16px;
}

.auth-dialog .el-form-item__label {
  padding-bottom: 6px;
  font-size: 14px;
  line-height: 20px;
  color: var(--text-2);
}

.auth-dialog .el-input__wrapper {
  border-radius: 8px;
}
</style>
