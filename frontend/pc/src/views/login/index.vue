<script setup lang="ts">
import { ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { User, Lock } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'

const router = useRouter()
const route = useRoute()
const user = useUserStore()

const loginFormRef = ref<FormInstance>()
const loading = ref(false)

const loginForm = ref({
  phone: '',
  password: '',
})

const rules: FormRules = {
  phone: [
    { required: true, message: '请输入手机号', trigger: 'blur' },
    { pattern: /^1\d{10}$/, message: '手机号格式不正确', trigger: 'blur' },
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码至少6位', trigger: 'blur' },
  ],
}

async function handleLogin() {
  const valid = await loginFormRef.value?.validate().catch(() => false)
  if (!valid) return

  loading.value = true
  try {
    // TODO: 对接真实后端 API
    // 模拟登录，与 miniapp 端手机号一致
    const mockUsers: Record<string, { name: string; role: 'admin' | 'butler'; id: number }> = {
      '13812345678': { name: '用户小明', role: 'butler', id: 1 },
      '13611112222': { name: '管家小王', role: 'butler', id: 2 },
    }

    const info = mockUsers[loginForm.value.phone]
    if (!info) {
      ElMessage.error('账号或密码错误')
      return
    }

    user.setToken('mock-token-' + Date.now())
    user.setUserInfo({
      id: info.id,
      name: info.name,
      phone: loginForm.value.phone,
      role: info.role,
    })
    localStorage.setItem('userInfo', JSON.stringify(user.userInfo))

    ElMessage.success('登录成功')
    const redirect = (route.query.redirect as string) || '/dashboard'
    router.push(redirect)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login-page">
    <div class="login-card">
      <h2 class="login-title">乐龄旅居 · 管理端</h2>
      <el-form
        ref="loginFormRef"
        :model="loginForm"
        :rules="rules"
        label-width="0"
        size="large"
        @keyup.enter="handleLogin"
      >
        <el-form-item prop="phone">
          <el-input
            v-model="loginForm.phone"
            placeholder="手机号"
            :prefix-icon="User"
          />
        </el-form-item>
        <el-form-item prop="password">
          <el-input
            v-model="loginForm.password"
            type="password"
            placeholder="密码"
            show-password
            :prefix-icon="Lock"
          />
        </el-form-item>
        <el-form-item>
          <el-button
            type="primary"
            :loading="loading"
            style="width: 100%"
            @click="handleLogin"
          >
            登 录
          </el-button>
        </el-form-item>
      </el-form>
      <div class="login-tips">
        <p>测试账号：13812345678 / 任意密码</p>
        <p>管家账号：13611112222 / 任意密码</p>
      </div>
    </div>
  </div>
</template>

<style scoped lang="scss">
.login-page {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);

  .login-card {
    width: 420px;
    padding: 40px;
    background: #fff;
    border-radius: 12px;
    box-shadow: 0 8px 30px rgba(0, 0, 0, 0.15);

    .login-title {
      text-align: center;
      margin-bottom: 30px;
      font-size: 24px;
      color: #333;
    }

    .login-tips {
      margin-top: 16px;
      text-align: center;
      font-size: 12px;
      color: #999;

      p {
        margin: 4px 0;
      }
    }
  }
}
</style>
