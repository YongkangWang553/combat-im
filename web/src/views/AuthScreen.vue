<template>
  <div class="app-shell">
    <div class="screen auth-screen">
      <div class="card auth-card">
        <div class="brand">
          <div class="brand-badge"></div>
          <div>
            <h1>combat-im</h1>
            <div class="section-title">WeChat-style IM</div>
          </div>
        </div>

        <div class="tabs">
          <button
            class="tab"
            :class="{ active: tab === 'login' }"
            @click="tab = 'login'"
          >登录</button>
          <button
            class="tab"
            :class="{ active: tab === 'register' }"
            @click="tab = 'register'"
          >注册</button>
        </div>

        <!-- Login -->
        <form v-if="tab === 'login'" @submit.prevent="handleLogin">
          <div class="field">
            <label for="login-username">账号</label>
            <input id="login-username" v-model="loginUsername" autocomplete="username" required>
          </div>
          <div class="field">
            <label for="login-password">密码</label>
            <input id="login-password" v-model="loginPassword" type="password" autocomplete="current-password" required>
          </div>
          <button class="btn btn-primary" type="submit">登录</button>
        </form>

        <!-- Register -->
        <form v-if="tab === 'register'" @submit.prevent="handleRegister">
          <div class="field">
            <label for="register-username">账号</label>
            <input id="register-username" v-model="regUsername" autocomplete="username" required>
          </div>
          <div class="field">
            <label for="register-password">密码</label>
            <input id="register-password" v-model="regPassword" type="password" autocomplete="new-password" required>
          </div>
          <div class="field">
            <label for="register-avatar">头像 URL（可选）</label>
            <input id="register-avatar" v-model="regAvatar" placeholder="https://">
          </div>
          <button class="btn btn-primary" type="submit">注册</button>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useAuth } from '@/composables/useAuth'
import { useToast } from '@/composables/useToast'

const emit = defineEmits<{ loginSuccess: [] }>()

const auth = useAuth()
const toast = useToast()

const tab = ref<'login' | 'register'>('login')
const loginUsername = ref('')
const loginPassword = ref('')
const regUsername = ref('')
const regPassword = ref('')
const regAvatar = ref('')

async function handleLogin() {
  const ok = await auth.login(loginUsername.value.trim(), loginPassword.value)
  if (ok) {
    emit('loginSuccess')
    toast.show('登录成功')
  } else {
    toast.show('登录失败')
  }
}

async function handleRegister() {
  const ok = await auth.register(regUsername.value.trim(), regPassword.value, regAvatar.value.trim())
  if (ok) {
    toast.show('注册成功')
    tab.value = 'login'
    loginUsername.value = regUsername.value
    loginPassword.value = regPassword.value
  } else {
    toast.show('注册失败')
  }
}
</script>

<style scoped>
.app-shell {
  min-height: 100vh;
  display: flex;
  align-items: stretch;
  justify-content: center;
  padding: 28px 18px;
  background: var(--wx-bg);
}

.screen {
  width: min(1200px, 100%);
  margin: auto;
}

.auth-screen {
  max-width: 420px;
  padding: 0;
}

.auth-card {
  padding: 30px 32px 32px;
}

.card {
  background: #ffffff;
  border: 1px solid var(--wx-border);
  box-shadow: var(--wx-shadow);
  border-radius: var(--wx-radius);
}

.brand {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 24px;
}

.brand-badge {
  width: 44px;
  height: 44px;
  border-radius: 10px;
  background: var(--wx-green);
  box-shadow: 0 6px 14px rgba(7, 193, 96, 0.28);
}

.brand h1 {
  margin: 0;
  font-size: 22px;
  letter-spacing: 0.2px;
}

.section-title {
  font-size: 13px;
  color: var(--wx-muted);
  margin: 4px 0 0;
}

.tabs {
  display: flex;
  background: #f3f3f3;
  border-radius: 6px;
  padding: 3px;
  margin-bottom: 24px;
  gap: 4px;
}

.tab {
  flex: 1;
  border: none;
  background: transparent;
  padding: 8px 12px;
  border-radius: 5px;
  font-weight: 600;
  color: var(--wx-muted);
  cursor: pointer;
}

.tab.active {
  background: #ffffff;
  color: var(--wx-text);
  border: 1px solid var(--wx-border);
}

.field {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 16px;
}

label {
  font-size: 13px;
  color: var(--wx-muted);
}

.btn {
  border: none;
  border-radius: 4px;
  padding: 10px 14px;
  font-weight: 600;
  cursor: pointer;
  transition: transform 0.1s ease;
}

.btn:active { transform: scale(0.98); }

.btn-primary {
  background: var(--wx-green);
  color: white;
  box-shadow: 0 6px 14px rgba(7, 193, 96, 0.25);
  width: 100%;
}
</style>
