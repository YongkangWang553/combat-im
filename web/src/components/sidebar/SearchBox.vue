<template>
  <div class="search-box">
    <input
      v-model="targetId"
      inputmode="numeric"
      placeholder="搜索或输入 ID"
      @keydown.enter="setTarget"
    >
    <button class="btn btn-primary btn-icon" @click="setTarget">+</button>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useToast } from '@/composables/useToast'
import { ChatTypeSingle } from '@/types/protocol'

const emit = defineEmits<{ setTarget: [toId: string, chatType: number] }>()
const toast = useToast()

const targetId = ref('')

function setTarget() {
  const val = targetId.value.trim()
  if (!/^\d+$/.test(val)) {
    toast.show('请输入有效的 ID')
    return
  }
  emit('setTarget', val, ChatTypeSingle)
}
</script>

<style scoped>
.search-box {
  display: flex;
  align-items: center;
  gap: 8px;
}

.search-box input {
  flex: 1;
  background: #ffffff;
}

.btn {
  border: none;
  border-radius: 4px;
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

.btn-icon {
  width: 34px;
  height: 34px;
  padding: 0;
  display: grid;
  place-items: center;
  font-size: 18px;
  line-height: 1;
}
</style>
