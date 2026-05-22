import { ref } from 'vue'
import { getItem, setItem } from '@/utils/storage'
import type { Session } from '@/types/chat'

const SESSIONS_KEY = 'combat-im.sessions'
const sessions = ref<Session[]>([])

export function useSessions() {
  function loadFromStorage() {
    const parsed = getItem<Session[]>(SESSIONS_KEY, [])
    if (!Array.isArray(parsed)) {
      sessions.value = []
      return
    }
    sessions.value = parsed
      .map(s => ({
        toId: s && s.toId != null ? String(s.toId) : '',
        chatType: Number(s && s.chatType) || 1,
        lastSeq: Number(s && s.lastSeq) || 0,
        firstSeq: Number(s && s.firstSeq) || 0,
        readSeq: Number(s && s.readSeq) || 0,
        peerReadSeq: Number(s && s.peerReadSeq) || 0,
      }))
      .filter(s => s.toId)
  }

  function persist() {
    setItem(SESSIONS_KEY, sessions.value)
  }

  function addSession(toId: string, chatType: number) {
    const exists = sessions.value.some(s => s.toId === toId && s.chatType === chatType)
    if (!exists) {
      sessions.value.unshift({
        toId,
        chatType,
        lastSeq: 0,
        firstSeq: 0,
        readSeq: 0,
        peerReadSeq: 0,
      })
      persist()
    }
  }

  function getSession(toId: string, chatType: number): Session | undefined {
    return sessions.value.find(s => s.toId === toId && s.chatType === chatType)
  }

  function updateLastSeq(toId: string, chatType: number, seq: number) {
    const safeSeq = Number(seq)
    if (!Number.isFinite(safeSeq) || safeSeq <= 0) return
    let session = getSession(toId, chatType)
    if (!session) {
      session = { toId, chatType, lastSeq: safeSeq, firstSeq: safeSeq, readSeq: 0, peerReadSeq: 0 }
      sessions.value.unshift(session)
    } else {
      if ((session.lastSeq || 0) < safeSeq) session.lastSeq = safeSeq
      if (!session.firstSeq || safeSeq < session.firstSeq) session.firstSeq = safeSeq
    }
    persist()
  }

  function updateReadSeq(toId: string, chatType: number, seq: number) {
    const safeSeq = Number(seq)
    if (!Number.isFinite(safeSeq) || safeSeq <= 0) return
    let session = getSession(toId, chatType)
    if (!session) {
      session = { toId, chatType, lastSeq: 0, firstSeq: 0, readSeq: safeSeq, peerReadSeq: 0 }
      sessions.value.unshift(session)
    } else if ((session.readSeq || 0) < safeSeq) {
      session.readSeq = safeSeq
    }
    persist()
  }

  function updatePeerReadSeq(toId: string, chatType: number, seq: number) {
    const safeSeq = Number(seq)
    if (!Number.isFinite(safeSeq) || safeSeq <= 0) return
    let session = getSession(toId, chatType)
    if (!session) {
      session = { toId, chatType, lastSeq: 0, firstSeq: 0, readSeq: 0, peerReadSeq: safeSeq }
      sessions.value.unshift(session)
    } else if ((session.peerReadSeq || 0) < safeSeq) {
      session.peerReadSeq = safeSeq
    }
    persist()
  }

  function setFirstSeq(toId: string, chatType: number, seq: number) {
    const safeSeq = Number(seq)
    if (!Number.isFinite(safeSeq) || safeSeq <= 0) return
    let session = getSession(toId, chatType)
    if (!session) {
      session = { toId, chatType, lastSeq: 0, firstSeq: safeSeq, readSeq: 0, peerReadSeq: 0 }
      sessions.value.unshift(session)
    } else if (session.firstSeq !== safeSeq) {
      session.firstSeq = safeSeq
    }
    persist()
  }

  function resetFirstSeq(toId: string, chatType: number) {
    const session = getSession(toId, chatType)
    if (!session || !session.firstSeq) return
    session.firstSeq = 0
    persist()
  }

  return {
    sessions,
    loadFromStorage, addSession, getSession,
    updateLastSeq, updateReadSeq, updatePeerReadSeq,
    setFirstSeq, resetFirstSeq,
  }
}
