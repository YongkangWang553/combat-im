<template>
  <div class="app-shell">
    <div class="screen app-screen">
      <div class="main">
        <!-- Sidebar -->
        <aside class="sidebar">
          <UserCard @logout="$emit('logout')" />

          <SearchBox @set-target="onSetTarget" />

          <ChatTypeToggle
            :model-value="chat.currentChat.value.chatType"
            @update:model-value="onChatTypeChange"
          />

          <SessionList
            :sessions="sessions.sessions.value"
            :current-chat="chat.currentChat.value"
            @select="onSessionSelect"
            @history="chat.loadHistory()"
          />
        </aside>

        <!-- Chat Panel -->
        <section class="chat-panel">
          <ChatHeader
            :to-id="chat.currentChat.value.toId"
            :chat-type="chat.currentChat.value.chatType"
            @offline="chat.loadOffline()"
            @clear="chat.clearMessages()"
          />

          <MessageList :messages="chat.messages.value" />

          <MessageComposer @send="onSend" />
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { useAuth } from '@/composables/useAuth'
import { useWebSocket } from '@/composables/useWebSocket'
import { useSessions } from '@/composables/useSessions'
import { useChat } from '@/composables/useChat'

import UserCard from '@/components/sidebar/UserCard.vue'
import SearchBox from '@/components/sidebar/SearchBox.vue'
import ChatTypeToggle from '@/components/sidebar/ChatTypeToggle.vue'
import SessionList from '@/components/sidebar/SessionList.vue'
import ChatHeader from '@/components/chat/ChatHeader.vue'
import MessageList from '@/components/chat/MessageList.vue'
import MessageComposer from '@/components/chat/MessageComposer.vue'

defineEmits<{ logout: [] }>()

const auth = useAuth()
const ws = useWebSocket()
const sessions = useSessions()
const chat = useChat()

onMounted(() => {
  sessions.loadFromStorage()
  chat.setupWsHandlers()
  ws.connect(auth.token.value)
})

onUnmounted(() => {
  ws.disconnect()
})

function onSetTarget(toId: string, chatType: number) {
  chat.setCurrentChat(toId, chatType)
  sessions.addSession(toId, chatType)
}

function onSessionSelect(toId: string, chatType: number) {
  chat.setCurrentChat(toId, chatType)
}

function onChatTypeChange(chatType: number) {
  if (chat.currentChat.value.toId) {
    chat.setCurrentChat(chat.currentChat.value.toId, chatType)
  }
}

function onSend(text: string) {
  chat.sendMessage(text)
}
</script>

<style scoped>
.app-shell {
  min-height: 100vh;
  display: flex;
  align-items: stretch;
  justify-content: center;
  padding: 28px 18px;
  background: var(--wx-bg);
}

.screen {
  width: min(1200px, 100%);
  margin: auto;
}

.main {
  display: grid;
  grid-template-columns: 300px 1fr;
  height: 720px;
  background: var(--wx-panel);
  border: 1px solid #cfcfcf;
  border-radius: var(--wx-radius);
  overflow: hidden;
}

.sidebar {
  padding: 16px;
  background: var(--wx-panel);
  border-right: 1px solid var(--wx-border);
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.chat-panel {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: var(--wx-chat);
  min-height: 0;
}

@media (max-width: 960px) {
  .main {
    grid-template-columns: 1fr;
  }
  .sidebar {
    order: 2;
    border-right: none;
    border-top: 1px solid var(--wx-border);
  }
}
</style>
