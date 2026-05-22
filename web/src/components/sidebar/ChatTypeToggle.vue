<template>
  <div class="segmented">
    <button
      :class="{ active: modelValue === 1 }"
      @click="$emit('update:modelValue', 1)"
    >私聊</button>
    <button
      :class="{ active: modelValue === 2 }"
      @click="$emit('update:modelValue', 2)"
    >群聊</button>
  </div>
</template>

<script setup lang="ts">
defineProps<{ modelValue: number }>()
defineEmits<{ 'update:modelValue': [value: number] }>()
</script>

<style scoped>
.segmented {
  display: flex;
  background: #ededed;
  border-radius: 6px;
  padding: 2px;
  gap: 4px;
}

.segmented button {
  flex: 1;
  border: none;
  background: transparent;
  padding: 6px 0;
  border-radius: 5px;
  cursor: pointer;
  color: var(--wx-muted);
  font-weight: 600;
}

.segmented button.active {
  background: white;
  color: var(--wx-text);
  border: 1px solid var(--wx-border);
}
</style>
