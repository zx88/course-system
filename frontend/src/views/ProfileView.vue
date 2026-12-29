<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormItemRule, FormRules } from 'element-plus'
import { updateInfo, updatePassword } from '@/api/user'
import { useUserStore } from '@/stores/user'
import { firstChar, formatBalance } from '@/utils/format'

const userStore = useUserStore()

const infoFormRef = ref<FormInstance>()
const passwordFormRef = ref<FormInstance>()
const savingInfo = ref(false)
const savingPassword = ref(false)

const infoForm = reactive({
  username: '',
  nickname: '',
  phone: '',
  gender: 0,
})

const passwordForm = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: '',
})

const infoRules: FormRules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { pattern: /^[a-zA-Z0-9_]{4,16}$/, message: '4-16 位字母、数字或下划线', trigger: 'blur' },
  ],
  nickname: [
    { required: true, message: '请输入昵称', trigger: 'blur' },
    { max: 20, message: '昵称最多 20 个字', trigger: 'blur' },
  ],
  phone: [
    { required: true, message: '请输入手机号', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '手机号格式不正确', trigger: 'blur' },
  ],
}

const confirmRule: FormItemRule = {
  validator: (_rule, value, callback) => {
    if (!value) {
      callback(new Error('请再次输入新密码'))
    } else if (value !== passwordForm.newPassword) {
      callback(new Error('两次输入的密码不一致'))
    } else {
      callback()
    }
  },
  trigger: 'blur',
}

const passwordRules: FormRules = {
  oldPassword: [{ required: true, message: '请输入原密码', trigger: 'blur' }],
  newPassword: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { min: 6, max: 20, message: '密码长度为 6-20 位', trigger: 'blur' },
  ],
  confirmPassword: [confirmRule],
}

// 用户信息可能在页面挂载后才拉到，拉到后回填表单
watch(
  () => userStore.user,
  (user) => {
    if (!user) return
    infoForm.username = user.username
    infoForm.nickname = user.nickname
    infoForm.phone = user.phone
    infoForm.gender = user.gender
  },
  { immediate: true },
)

async function saveInfo() {
  const form = infoFormRef.value
  if (!form) return
  const valid = await form.validate().catch(() => false)
  if (!valid) return
  savingInfo.value = true
  try {
    await updateInfo({ ...infoForm })
    await userStore.fetchInfo()
    ElMessage.success('资料已更新')
  } finally {
    savingInfo.value = false
  }
}

async function savePassword() {
  const form = passwordFormRef.value
  if (!form) return
  const valid = await form.validate().catch(() => false)
  if (!valid) return
  savingPassword.value = true
  try {
    await updatePassword({
      oldPassword: passwordForm.oldPassword,
      newPassword: passwordForm.newPassword,
    })
    ElMessage.success('密码已修改')
    form.resetFields()
  } finally {
    savingPassword.value = false
  }
}

onMounted(() => {
  userStore.fetchInfo()
})
</script>

<template>
  <div class="page">
    <div class="page-head">
      <h1>个人资料</h1>
      <span class="page-sub">账号信息与密码安全</span>
    </div>

    <div v-if="userStore.user" class="profile-grid">
      <aside class="card overview">
        <div class="avatar-big">{{ firstChar(userStore.nickname) }}</div>
        <h2 class="nick">{{ userStore.nickname }}</h2>
        <p class="account">@{{ userStore.user.username }}</p>
        <div class="wallet">
          <span>账户余额</span>
          <strong>{{ formatBalance(userStore.balance) }}</strong>
        </div>
        <p class="tip">头像上传暂未开放</p>
      </aside>

      <div class="forms">
        <section class="card form-card">
          <h3>基本资料</h3>
          <el-form ref="infoFormRef" :model="infoForm" :rules="infoRules" label-position="top">
            <div class="form-row">
              <el-form-item label="用户名" prop="username">
                <el-input v-model="infoForm.username" size="large" placeholder="4-16 位字母、数字或下划线" />
              </el-form-item>
              <el-form-item label="昵称" prop="nickname">
                <el-input v-model="infoForm.nickname" size="large" placeholder="请输入昵称" maxlength="20" />
              </el-form-item>
            </div>
            <div class="form-row">
              <el-form-item label="手机号" prop="phone">
                <el-input v-model="infoForm.phone" size="large" placeholder="请输入手机号" maxlength="11" />
              </el-form-item>
              <el-form-item label="性别" prop="gender">
                <el-radio-group v-model="infoForm.gender" class="gender-group">
                  <el-radio :value="0">保密</el-radio>
                  <el-radio :value="1">男</el-radio>
                  <el-radio :value="2">女</el-radio>
                </el-radio-group>
              </el-form-item>
            </div>
            <el-button type="primary" :loading="savingInfo" @click="saveInfo">保存修改</el-button>
          </el-form>
        </section>

        <section class="card form-card">
          <h3>修改密码</h3>
          <el-form ref="passwordFormRef" :model="passwordForm" :rules="passwordRules" label-position="top">
            <div class="form-row form-row-3">
              <el-form-item label="原密码" prop="oldPassword">
                <el-input
                  v-model="passwordForm.oldPassword"
                  type="password"
                  size="large"
                  show-password
                  placeholder="请输入原密码"
                />
              </el-form-item>
              <el-form-item label="新密码" prop="newPassword">
                <el-input
                  v-model="passwordForm.newPassword"
                  type="password"
                  size="large"
                  show-password
                  placeholder="6-20 位密码"
                />
              </el-form-item>
              <el-form-item label="确认新密码" prop="confirmPassword">
                <el-input
                  v-model="passwordForm.confirmPassword"
                  type="password"
                  size="large"
                  show-password
                  placeholder="请再次输入新密码"
                />
              </el-form-item>
            </div>
            <el-button type="primary" :loading="savingPassword" @click="savePassword">确认修改</el-button>
          </el-form>
        </section>
      </div>
    </div>
  </div>
</template>

<style scoped>
.profile-grid {
  display: grid;
  grid-template-columns: 300px minmax(0, 1fr);
  gap: 20px;
  align-items: start;
}

.overview {
  padding: 30px 24px 24px;
  text-align: center;
}

.avatar-big {
  width: 76px;
  height: 76px;
  margin: 0 auto 14px;
  border-radius: 50%;
  background: #fdecc8;
  color: #96690f;
  font-size: 30px;
  font-weight: 600;
  display: flex;
  align-items: center;
  justify-content: center;
}

.nick {
  margin: 0;
  font-size: 20px;
  font-weight: 700;
}

.account {
  margin: 6px 0 0;
  font-size: 13px;
  color: var(--text-3);
}

.wallet {
  margin-top: 22px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  border-radius: 10px;
  background: #f7f8fa;
}

.wallet span {
  font-size: 13px;
  color: var(--text-3);
}

.wallet strong {
  font-size: 18px;
  color: var(--text-1);
}

.tip {
  margin: 16px 0 0;
  font-size: 12px;
  color: var(--text-3);
}

.forms {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.form-card {
  padding: 22px 26px 24px;
}

.form-card h3 {
  margin: 0 0 18px;
  font-size: 17px;
  font-weight: 700;
}

.form-row {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0 22px;
}

.form-row-3 {
  grid-template-columns: repeat(3, minmax(0, 1fr));
}

.gender-group {
  height: 40px;
  display: flex;
  align-items: center;
}

.form-card :deep(.el-form-item__label) {
  font-size: 13px;
  color: var(--text-2);
}

.form-card :deep(.el-button) {
  min-width: 108px;
  margin-top: 4px;
}

@media (max-width: 900px) {
  .profile-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (max-width: 1100px) {
  .form-row-3 {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 560px) {
  .form-row {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
