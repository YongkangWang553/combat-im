import { ref, computed } from 'vue'
import { CmdPing, CmdPong } from '@/types/protocol'
import type { WSMessage } from '@/types/protocol'

type MessageHandler = (msg: WSMessage) => void

const connected = ref(false)
const statusText = computed(() => connected.value ? '已连接' : '未连接')

let ws: WebSocket | null = null
let pingTimer: ReturnType<typeof setInterval> | null = null
const handlers = new Map<number, Set<MessageHandler>>()

export function useWebSocket() {
  function connect(token: string) {
    if (ws && ws.readyState === WebSocket.OPEN) return

    const scheme = location.protocol === 'https:' ? 'wss' : 'ws'
    ws = new WebSocket(`${scheme}://${location.host}/ws?token=${encodeURIComponent(token)}`)

    ws.onopen = () => {
      connected.value = true
      startPing()
    }

    ws.onclose = () => {
      connected.value = false
      stopPing()
    }

    ws.onerror = () => {
      connected.value = false
    }

    ws.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data) as WSMessage
        const cmdHandlers = handlers.get(msg.cmd)
        if (cmdHandlers) {
          cmdHandlers.forEach(h => h(msg))
        }
      } catch {
        // ignore malformed
      }
    }
  }

  function disconnect() {
    stopPing()
    if (ws) {
      ws.close()
      ws = null
    }
    connected.value = false
  }

  function send(cmd: number, seq: number, data: unknown) {
    if (!ws || ws.readyState !== WebSocket.OPEN) return
    ws.send(JSON.stringify({ cmd, seq, data }))
  }

  function addHandler(cmd: number, handler: MessageHandler) {
    let s = handlers.get(cmd)
    if (!s) {
      s = new Set()
      handlers.set(cmd, s)
    }
    s.add(handler)
  }

  function removeHandler(cmd: number, handler: MessageHandler) {
    handlers.get(cmd)?.delete(handler)
  }

  function startPing() {
    stopPing()
    pingTimer = setInterval(() => {
      send(CmdPing, 0, {})
    }, 30000)
  }

  function stopPing() {
    if (pingTimer) {
      clearInterval(pingTimer)
      pingTimer = null
    }
  }

  return { connected, statusText, connect, disconnect, send, addHandler, removeHandler }
}
