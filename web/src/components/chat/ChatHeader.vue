<template>
  <div class="chat-header">
    <div>
      <div class="chat-title">{{ title }}</div>
      <div class="chat-subtitle">{{ subtitle }}</div>
    </div>
    <div class="chat-controls">
      <div class="ws-indicator">
        <span class="status-dot" :class="{ online: ws.connected.value }"></span>
        <span>{{ ws.statusText.value }}</span>
      </div>
      <button class="btn btn-ghost btn-compact" @click="$emit('offline')">离线</button>
      <button class="btn btn-secondary btn-compact" @click="$emit('clear')">清空</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useWebSocket } from '@/composables/useWebSocket'
import { ChatTypeSingle } from '@/types/protocol'

const props = defineProps<{
  toId: string
  chatType: number
}>()

defineEmits<{
  offline: []
  clear: []
}>()

const ws = useWebSocket()

const title = computed(() => {
  if (!props.toId) return '未选择会话'
  const label = props.chatType === ChatTypeSingle ? '私聊' : '群聊'
  return `${label} · ${props.toId}`
})

const subtitle = computed(() => props.toId ? '已就绪' : '选择或添加联系人开始聊天')
</script>

<style scoped>
.chat-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 20px;
  border-bottom: 1px solid var(--wx-border);
}

.chat-title {
  font-weight: 600;
}

.chat-subtitle {
  font-size: 12px;
  color: var(--wx-muted);
  margin-top: 4px;
}

.chat-controls {
  display: flex;
  align-items: center;
  gap: 8px;
}

.ws-indicator {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--wx-muted);
}

.status-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: #cfcfcf;
  box-shadow: 0 0 0 3px rgba(180, 180, 180, 0.2);
}

.status-dot.online {
  background: var(--wx-green);
  box-shadow: 0 0 0 3px rgba(7, 193, 96, 0.2);
}

.btn {
  border: none;
  border-radius: 4px;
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
