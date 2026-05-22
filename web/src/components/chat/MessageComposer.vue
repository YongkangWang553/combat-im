<template>
  <div class="composer">
    <textarea
      v-model="text"
      placeholder="输入消息"
      @keydown="onKeydown"
    ></textarea>
    <button class="btn btn-primary" @click="send">发送</button>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

const emit = defineEmits<{ send: [text: string] }>()

const text = ref('')

function send() {
  const val = text.value.trim()
  if (!val) return
  emit('send', val)
  text.value = ''
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    send()
  }
}
</script>

<style scoped>
.composer {
  display: flex;
  gap: 12px;
  padding: 12px 16px;
  border-top: 1px solid var(--wx-border);
  background: #f7f7f7;
}

.composer textarea {
  flex: 1;
  min-height: 68px;
  background: #ffffff;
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
}
</style>
