<template>
  <div class="user-card">
    <div class="avatar" :style="avatarStyle">{{ avatarLetter }}</div>
    <div class="user-meta">
      <h3>{{ auth.username.value || 'User' }}</h3>
      <p>UID: {{ auth.uid.value || '-' }}</p>
    </div>
    <div class="user-actions">
      <button class="btn btn-secondary btn-compact" @click="ws.connect(auth.token.value)">连接</button>
      <button class="btn btn-ghost btn-compact" @click="$emit('logout')">退出</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useAuth } from '@/composables/useAuth'
import { useWebSocket } from '@/composables/useWebSocket'

defineEmits<{ logout: [] }>()

const auth = useAuth()
const ws = useWebSocket()

const avatarLetter = computed(() => (auth.username.value || 'U').slice(0, 1).toUpperCase())
const avatarStyle = computed(() => {
  if (auth.avatar.value) {
    return {
      backgroundImage: `url(${auth.avatar.value})`,
      backgroundSize: 'cover',
      color: 'transparent',
    }
  }
  return {}
})
</script>

<style scoped>
.user-card {
  display: flex;
  align-items: center;
  gap: 12px;
}

.avatar {
  width: 40px;
  height: 40px;
  border-radius: 6px;
  background: linear-gradient(135deg, #9fa4a8, #d8d8d8);
  display: grid;
  place-items: center;
  color: white;
  font-weight: 700;
  flex-shrink: 0;
}

.user-meta h3 {
  margin: 0;
  font-size: 16px;
}

.user-meta p {
  margin: 4px 0 0;
  color: var(--wx-muted);
  font-size: 12px;
}

.user-actions {
  margin-left: auto;
  display: flex;
  flex-direction: column;
  gap: 6px;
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

.btn-compact {
  padding: 6px 10px;
  font-size: 12px;
}

.btn-secondary {
  background: #ededed;
  color: var(--wx-text);
}

.btn-ghost {
  background: transparent;
  color: var(--wx-text);
  border: 1px solid var(--wx-border);
}
</style>
