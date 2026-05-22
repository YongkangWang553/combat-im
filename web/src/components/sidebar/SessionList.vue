<template>
  <div class="section-title">
    <span>会话</span>
    <button class="btn btn-ghost btn-compact" @click="$emit('history')">历史</button>
  </div>
  <ul class="session-list" v-if="sessions.length > 0">
    <SessionItem
      v-for="s in sessions"
      :key="`${s.chatType}-${s.toId}`"
      :to-id="s.toId"
      :chat-type="s.chatType"
      :active="s.toId === currentChat.toId && s.chatType === currentChat.chatType"
      @select="$emit('select', s.toId, s.chatType)"
    />
  </ul>
  <div class="section-title" v-else>暂无会话</div>
</template>

<script setup lang="ts">
import SessionItem from './SessionItem.vue'
import type { Session, CurrentChat } from '@/types/chat'

defineProps<{
  sessions: Session[]
  currentChat: CurrentChat
}>()

defineEmits<{
  select: [toId: string, chatType: number]
  history: []
}>()
</script>

<style scoped>
.section-title {
  font-size: 13px;
  color: var(--wx-muted);
  margin: 4px 0 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.session-list {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
  overflow-y: auto;
  flex: 1;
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

.btn-ghost {
  background: transparent;
  color: var(--wx-text);
  border: 1px solid var(--wx-border);
}
</style>
