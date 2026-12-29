import { ref } from 'vue'
import { defineStore } from 'pinia'

export interface ContextMenuItem {
  id: string
  label: string
  shortcut?: string
  danger?: boolean
  disabled?: boolean
  divider?: boolean
  action?: () => void
}

export const useContextMenuStore = defineStore('contextMenu', () => {
  const open = ref(false)
  const x = ref(0)
  const y = ref(0)
  const items = ref<ContextMenuItem[]>([])

  function showMenu(event: MouseEvent, menuItems: ContextMenuItem[]) {
    event.preventDefault()
    event.stopPropagation()
    const menuWidth = 210
    const menuHeight = menuItems.length * 32 + 16
    const vw = typeof window !== 'undefined' ? window.innerWidth : 1280
    const vh = typeof window !== 'undefined' ? window.innerHeight : 800
    x.value = Math.min(event.clientX, Math.max(8, vw - menuWidth - 8))
    y.value = Math.min(event.clientY, Math.max(8, vh - menuHeight - 8))
    items.value = menuItems
    open.value = true
  }

  function closeMenu() {
    open.value = false
    items.value = []
  }

  return {
    open,
    x,
    y,
    items,
    showMenu,
    closeMenu,
  }
})
