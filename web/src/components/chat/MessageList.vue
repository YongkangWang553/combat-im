<template>
  <div class="messages" ref="listRef">
    <EmptyState v-if="messages.length === 0" />
    <MessageBubble
      v-for="(m, i) in messages"
      :key="i"
      :text="m.text"
      :direction="m.direction"
      :read="m.read"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, watch, nextTick } from 'vue'
import MessageBubble from './MessageBubble.vue'
import EmptyState from './EmptyState.vue'
import type { MessageDisplay } from '@/types/chat'

const props = defineProps<{ messages: MessageDisplay[] }>()

const listRef = ref<HTMLElement | null>(null)

watch(() => props.messages.length, async () => {
  await nextTick()
  if (listRef.value) {
    listRef.value.scrollTop = listRef.value.scrollHeight
  }
})
</script>

<style scoped>
.messages {
  flex: 1;
  padding: 18px 24px;
  overflow-y: auto;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
  background: var(--wx-chat);
}
</style>
