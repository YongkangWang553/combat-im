<template>
  <li
    class="session-item"
    :class="{ active: isActive }"
    @click="$emit('select')"
  >
    <div>{{ label }} · {{ toId }}</div>
    <div class="section-title">打开</div>
  </li>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  toId: string
  chatType: number
  active?: boolean
}>()

defineEmits<{ select: [] }>()

const isActive = computed(() => props.active)
const label = computed(() => props.chatType === 2 ? '群聊' : '私聊')
</script>

<style scoped>
.session-item {
  padding: 8px 10px;
  border-radius: 6px;
  display: grid;
  grid-template-columns: 40px 1fr;
  gap: 10px;
  align-items: center;
  cursor: pointer;
}

.session-item::before {
  content: "";
  width: 36px;
  height: 36px;
  border-radius: 6px;
  background: #d9d9d9;
  display: block;
}

.session-item.active {
  background: #e6e6e6;
}

.section-title {
  font-size: 11px;
  color: var(--wx-muted);
  margin: 4px 0 0;
}
</style>
