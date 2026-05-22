<template>
  <div class="message" :class="direction">
    {{ text }}
    <div class="read-indicator" :class="{ read }">{{ read ? '✓✓' : '✓' }}</div>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  text: string
  direction: 'incoming' | 'outgoing'
  read: boolean
}>()
</script>

<style scoped>
.message {
  max-width: 68%;
  padding: 8px 12px;
  border-radius: 6px;
  font-size: 14px;
  line-height: 1.5;
  position: relative;
  box-shadow: 0 1px 1px rgba(0, 0, 0, 0.08);
  white-space: pre-wrap;
  word-break: break-word;
}

.incoming {
  align-self: flex-start;
  background: var(--wx-bubble-in);
  color: var(--wx-text);
}

.incoming::before {
  content: "";
  position: absolute;
  left: -6px;
  top: 12px;
  width: 0;
  height: 0;
  border-top: 6px solid transparent;
  border-bottom: 6px solid transparent;
  border-right: 6px solid var(--wx-bubble-in);
}

.outgoing {
  align-self: flex-end;
  background: var(--wx-bubble-out);
  color: #1f1f1f;
}

.outgoing::before {
  content: "";
  position: absolute;
  right: -6px;
  top: 12px;
  width: 0;
  height: 0;
  border-top: 6px solid transparent;
  border-bottom: 6px solid transparent;
  border-left: 6px solid var(--wx-bubble-out);
}

.read-indicator {
  position: absolute;
  bottom: 2px;
  font-size: 12px;
  line-height: 12px;
  font-weight: 700;
  color: #1a3a6b;
  user-select: none;
}

.outgoing .read-indicator {
  left: -18px;
}

.incoming .read-indicator {
  right: -18px;
}
</style>
