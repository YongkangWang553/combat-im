<template>
  <AuthScreen v-if="!isAuthenticated" @login-success="onLogin" />
  <MainScreen v-else @logout="onLogout" />
  <ToastContainer />
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useAuth } from '@/composables/useAuth'
import AuthScreen from '@/views/AuthScreen.vue'
import MainScreen from '@/views/MainScreen.vue'
import ToastContainer from '@/components/common/ToastContainer.vue'

const { isAuthenticated, login, register, logout, init } = useAuth()

onMounted(() => {
  init()
})

function onLogin() {
  // isAuthenticated 已经变为 true，v-if 自动切换
}

function onLogout() {
  logout()
}
</script>
