import { ref, computed } from 'vue'
import { useAuth } from '@/composables/useAuth'
import { useWebSocket } from '@/composables/useWebSocket'
import { useSessions } from '@/composables/useSessions'
import { useToast } from '@/composables/useToast'
import { api } from '@/utils/api'
import {
  CmdSendMsg, CmdPushMsg, CmdMsgRead, CmdMsgAck,
  ChatTypeSingle, ChatTypeGroup, ContentTypeText,
} from '@/types/protocol'
import type { PushMsgData, AckMsgData, ReadAckData } from '@/types/protocol'
import type { CurrentChat, MessageDisplay, PendingSend } from '@/types/chat'

const currentChat = ref<CurrentChat>({ toId: '', chatType: ChatTypeSingle })
const messages = ref<MessageDisplay[]>([])
const historyCursor = ref<number | null>(null)
const pendingSends = ref<Map<string, PendingSend>>(new Map())
const emptyStateVisible = computed(() => messages.value.length === 0)

let handlersRegistered = false

export function useChat() {
  const auth = useAuth()
  const ws = useWebSocket()
  const sessions = useSessions()
  const toast = useToast()

  function setupWsHandlers() {
    if (handlersRegistered) return
    handlersRegistered = true

    ws.addHandler(CmdPushMsg, (msg) => {
      const data = msg.data as PushMsgData
      if (!data) return
      const fromId = String(data.from_uid ?? '')
      const toId = String(data.to_id ?? '')
      const isGroup = data.chat_type === ChatTypeGroup
      const sessionToId = isGroup ? toId : fromId
      const sessionChatType = isGroup ? ChatTypeGroup : ChatTypeSingle

      sessions.updateLastSeq(sessionToId, sessionChatType, data.seq)

      const match = isGroup
        ? currentChat.value.toId === toId && currentChat.value.chatType === ChatTypeGroup
        : currentChat.value.chatType === ChatTypeSingle && currentChat.value.toId === fromId

      if (!match) {
        sessions.addSession(sessionToId, sessionChatType)
        toast.show('收到新消息')
        return
      }

      appendMessage({ text: data.content, direction: 'incoming', seq: null, read: true })
      sendReadAck(sessionToId, sessionChatType, data.seq)
    })

    ws.addHandler(CmdMsgAck, (msg) => {
      const data = msg.data as AckMsgData
      if (!data || !data.client_msg_id) return
      const pending = pendingSends.value.get(data.client_msg_id)
      if (!pending) return

      const seq = data.seq || msg.seq
      sessions.updateLastSeq(pending.toId, pending.chatType, seq)

      const idx = messages.value.findIndex(m => m.clientMsgId === data.client_msg_id)
      if (idx !== -1 && Number.isFinite(Number(seq)) && Number(seq) > 0) {
        messages.value[idx].seq = seq
        const peerReadSeq = sessions.getSession(pending.toId, pending.chatType)?.peerReadSeq ?? 0
        if (peerReadSeq >= Number(seq)) {
          messages.value[idx].read = true
        }
      }
      pendingSends.value.delete(data.client_msg_id)
    })

    ws.addHandler(CmdMsgRead, (msg) => {
      const data = msg.data as ReadAckData
      if (!data) return
      const fromId = String(data.from_uid ?? '')
      const chatType = Number(data.chat_type) || ChatTypeSingle
      const seq = data.seq || msg.seq
      if (!fromId) return

      sessions.updatePeerReadSeq(fromId, chatType, seq)

      if (currentChat.value.toId === fromId && currentChat.value.chatType === chatType) {
        const safeSeq = Number(seq)
        if (!Number.isFinite(safeSeq) || safeSeq <= 0) return
        messages.value.forEach(m => {
          if (m.direction === 'outgoing' && m.seq != null && m.seq <= safeSeq) {
            m.read = true
          }
        })
      }
    })
  }

  function setCurrentChat(toId: string, chatType: number) {
    currentChat.value = { toId, chatType }
    historyCursor.value = null
  }

  function appendMessage(msg: MessageDisplay) {
    messages.value.push(msg)
  }

  function sendMessage(text: string) {
    if (!currentChat.value.toId) return
    if (!ws.connected) {
      toast.show('Connect WebSocket first')
      return
    }

    const clientMsgId = `c_${Date.now()}`
    ws.send(CmdSendMsg, 0, {
      client_msg_id: clientMsgId,
      to_id: currentChat.value.toId,
      chat_type: currentChat.value.chatType,
      content_type: ContentTypeText,
      content: text,
    })

    appendMessage({ clientMsgId, text, direction: 'outgoing', seq: null, read: false })
    pendingSends.value.set(clientMsgId, {
      toId: currentChat.value.toId,
      chatType: currentChat.value.chatType,
    })
  }

  function sendReadAck(toId: string, chatType: number, seq: number) {
    if (!ws.connected) return
    const safeSeq = Number(seq)
    if (!Number.isFinite(safeSeq) || safeSeq <= 0) return
    const lastRead = sessions.getSession(toId, chatType)?.readSeq ?? 0
    if (safeSeq <= lastRead) return
    sessions.updateReadSeq(toId, chatType, safeSeq)
    ws.send(CmdMsgRead, safeSeq, {
      to_id: toId,
      chat_type: chatType,
      seq: safeSeq,
    })
  }

  async function loadHistory() {
    if (!currentChat.value.toId) {
      toast.show('Set a target first')
      return
    }
    const params = new URLSearchParams({
      to_id: String(currentChat.value.toId),
      chat_type: String(currentChat.value.chatType),
      limit: '7',
    })
    const firstSeq = sessions.getSession(currentChat.value.toId, currentChat.value.chatType)?.firstSeq ?? 0
    const lastSeq = sessions.getSession(currentChat.value.toId, currentChat.value.chatType)?.lastSeq ?? 0
    const seq = historyCursor.value == null
      ? (firstSeq > 0 ? firstSeq - 1 : lastSeq)
      : historyCursor.value - 1
    params.set('seq', String(seq))

    const res = await api(`/api/v1/messages/history?${params.toString()}`)
    if (!res.ok) { toast.show('History request failed'); return }
    const payload = await res.json()
    const items = (payload.data || []) as PushMsgData[]
    if (items.length === 0) { toast.show('No more history'); return }

    const sorted = items.slice().sort((a, b) => a.seq - b.seq)
    const peerReadSeq = sessions.getSession(currentChat.value.toId, currentChat.value.chatType)?.peerReadSeq ?? 0
    let maxIncomingSeq = 0

    const newMessages: MessageDisplay[] = []
    sorted.forEach(msg => {
      const fromId = String(msg.from_uid ?? '')
      const isOutgoing = fromId === auth.uid.value
      const msgSeq = Number(msg.seq)
      if (!isOutgoing && Number.isFinite(msgSeq) && msgSeq > maxIncomingSeq) {
        maxIncomingSeq = msgSeq
      }
      const read = isOutgoing ? Number(msg.seq) <= peerReadSeq : true
      newMessages.push({
        text: msg.content,
        direction: isOutgoing ? 'outgoing' : 'incoming',
        seq: isOutgoing ? msg.seq : null,
        read,
      })
    })

    messages.value = [...newMessages, ...messages.value]
    historyCursor.value = sorted[0].seq
    sessions.updateLastSeq(currentChat.value.toId, currentChat.value.chatType, sorted[0].seq)
    sessions.updateLastSeq(currentChat.value.toId, currentChat.value.chatType, sorted[sorted.length - 1].seq)
    sessions.setFirstSeq(currentChat.value.toId, currentChat.value.chatType, sorted[0].seq)
    if (maxIncomingSeq > 0) {
      sendReadAck(currentChat.value.toId, currentChat.value.chatType, maxIncomingSeq)
    }
  }

  async function loadOffline() {
    const res = await api('/api/v1/messages/offline')
    if (!res.ok) { toast.show('Offline request failed'); return }
    const payload = await res.json()
    const data = payload.data || {}
    const offlineMessages = (data.messages || []) as PushMsgData[]
    if (offlineMessages.length === 0) { toast.show('No offline messages'); return }

    offlineMessages.sort((a, b) => new Date(a.created_at).getTime() - new Date(b.created_at).getTime())

    const readAcks = new Map<string, number>()

    offlineMessages.forEach(msg => {
      const fromId = String(msg.from_uid ?? '')
      const toId = String(msg.to_id ?? '')
      const sessionToId = msg.chat_type === ChatTypeGroup ? toId : fromId
      const sessionChatType = msg.chat_type === ChatTypeGroup ? ChatTypeGroup : ChatTypeSingle
      const isOutgoing = fromId === auth.uid.value
      const peerReadSeq = sessions.getSession(sessionToId, sessionChatType)?.peerReadSeq ?? 0
      const read = isOutgoing ? Number(msg.seq) <= peerReadSeq : true

      appendMessage({
        text: msg.content,
        direction: isOutgoing ? 'outgoing' : 'incoming',
        seq: isOutgoing ? msg.seq : null,
        read,
      })

      if (!isOutgoing) {
        const msgSeq = Number(msg.seq)
        if (Number.isFinite(msgSeq) && msgSeq > 0) {
          const key = `${sessionChatType}:${sessionToId}`
          const cur = readAcks.get(key) ?? 0
          if (msgSeq > cur) readAcks.set(key, msgSeq)
        }
      }
      sessions.updateLastSeq(sessionToId, sessionChatType, msg.seq)
      sessions.addSession(sessionToId, sessionChatType)
    })

    readAcks.forEach((seq, key) => {
      const [chatTypeStr, ...toIdParts] = key.split(':')
      sendReadAck(toIdParts.join(':'), Number(chatTypeStr), seq)
    })
  }

  function clearMessages() {
    messages.value = []
    historyCursor.value = null
    if (currentChat.value.toId) {
      sessions.resetFirstSeq(currentChat.value.toId, currentChat.value.chatType)
    }
  }

  return {
    currentChat, messages, historyCursor, emptyStateVisible,
    setupWsHandlers, setCurrentChat, appendMessage,
    sendMessage, sendReadAck, loadHistory, loadOffline, clearMessages,
  }
}
