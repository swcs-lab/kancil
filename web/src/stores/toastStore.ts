import { ref } from 'vue'
import { defineStore } from 'pinia'

export interface ToastMessage {
  id: number
  message: string
  detail?: string
}

export const useToastStore = defineStore('toast', () => {
  const toasts = ref<ToastMessage[]>([])
  let nextId = 1

  function showToast(message: string, detail?: string, durationMs = 2400) {
    const id = nextId++
    toasts.value.push({ id, message, detail })
    setTimeout(() => {
      dismissToast(id)
    }, durationMs)
  }

  function dismissToast(id: number) {
    toasts.value = toasts.value.filter((t) => t.id !== id)
  }

  return {
    toasts,
    showToast,
    dismissToast,
  }
})
