import { ref } from 'vue'

export interface ToastItem {
  id: number
  text: string
  shown: boolean
}

let nextId = 0
const toasts = ref<ToastItem[]>([])

export function useToast() {
  function show(text: string, duration = 2400) {
    const id = nextId++
    const item: ToastItem = { id, text, shown: false }
    toasts.value.push(item)
    requestAnimationFrame(() => {
      item.shown = true
    })
    setTimeout(() => {
      item.shown = false
      setTimeout(() => {
        const idx = toasts.value.findIndex(t => t.id === id)
        if (idx !== -1) toasts.value.splice(idx, 1)
      }, 200)
    }, duration)
  }

  return { toasts, show }
}
