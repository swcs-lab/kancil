import { ref } from 'vue'
import { defineStore } from 'pinia'

export type SecondaryTab = 'explorer' | 'source-control' | 'artifact'

export const DEFAULT_SIDEBAR_WIDTH = 272
export const MIN_SIDEBAR_WIDTH = 200
export const MAX_SIDEBAR_WIDTH = 480
export const SIDEBAR_COLLAPSE_THRESHOLD = 140

export const DEFAULT_SECONDARY_WIDTH = 336
export const MIN_SECONDARY_WIDTH = 240
export const MAX_SECONDARY_WIDTH = 520

function getInitialSidebarWidth(): number {
  if (typeof localStorage === 'undefined') return DEFAULT_SIDEBAR_WIDTH
  const raw = Number(localStorage.getItem('kancil-sidebar-width'))
  if (!Number.isFinite(raw) || raw < MIN_SIDEBAR_WIDTH || raw > MAX_SIDEBAR_WIDTH) {
    return DEFAULT_SIDEBAR_WIDTH
  }
  return raw
}

function getInitialSecondaryWidth(): number {
  if (typeof localStorage === 'undefined') return DEFAULT_SECONDARY_WIDTH
  const raw = Number(localStorage.getItem('kancil-secondary-width'))
  if (!Number.isFinite(raw) || raw < MIN_SECONDARY_WIDTH || raw > MAX_SECONDARY_WIDTH) {
    return DEFAULT_SECONDARY_WIDTH
  }
  return raw
}

export const useSidebarStore = defineStore('sidebar', () => {
  const sidebarWidth = ref<number>(getInitialSidebarWidth())
  const secondarySidebarWidth = ref<number>(getInitialSecondaryWidth())
  const secondaryOpen = ref<boolean>(
    typeof localStorage !== 'undefined' && localStorage.getItem('kancil-secondary-open') === '1',
  )
  const secondaryTab = ref<SecondaryTab>(
    typeof localStorage !== 'undefined' &&
      localStorage.getItem('kancil-secondary-tab') === 'source-control'
      ? 'source-control'
      : 'explorer',
  )

  function setSecondaryOpen(open: boolean) {
    secondaryOpen.value = open
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem('kancil-secondary-open', open ? '1' : '0')
    }
  }

  function toggleSecondary() {
    setSecondaryOpen(!secondaryOpen.value)
  }

  function setSecondaryTab(tab: SecondaryTab) {
    secondaryTab.value = tab
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem('kancil-secondary-tab', tab)
    }
  }

  function setSidebarWidth(width: number) {
    const clamped = Math.max(MIN_SIDEBAR_WIDTH, Math.min(MAX_SIDEBAR_WIDTH, Math.round(width)))
    sidebarWidth.value = clamped
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem('kancil-sidebar-width', String(clamped))
    }
  }

  function resetSidebarWidth() {
    setSidebarWidth(DEFAULT_SIDEBAR_WIDTH)
  }

  function setSecondarySidebarWidth(width: number) {
    const clamped = Math.max(MIN_SECONDARY_WIDTH, Math.min(MAX_SECONDARY_WIDTH, Math.round(width)))
    secondarySidebarWidth.value = clamped
    if (typeof localStorage !== 'undefined') {
      localStorage.setItem('kancil-secondary-width', String(clamped))
    }
  }

  function resetSecondarySidebarWidth() {
    setSecondarySidebarWidth(DEFAULT_SECONDARY_WIDTH)
  }

  return {
    sidebarWidth,
    secondarySidebarWidth,
    secondaryOpen,
    secondaryTab,
    setSecondaryOpen,
    toggleSecondary,
    setSecondaryTab,
    setSidebarWidth,
    resetSidebarWidth,
    setSecondarySidebarWidth,
    resetSecondarySidebarWidth,
  }
})
