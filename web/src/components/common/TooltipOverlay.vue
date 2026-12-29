<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'

const visible = ref(false)
const text = ref('')
const pos = ref({ x: 0, y: 0 })

let hoverTimer: ReturnType<typeof setTimeout> | null = null
let activeEl: HTMLElement | null = null

function clearPending() {
  if (hoverTimer !== null) {
    clearTimeout(hoverTimer)
    hoverTimer = null
  }
  visible.value = false
  activeEl = null
}

function findTooltipTarget(target: EventTarget | null): HTMLElement | null {
  let el = target instanceof HTMLElement ? target : null
  while (el && el !== document.body) {
    const rawTitle = el.getAttribute('title')
    if (rawTitle && rawTitle.trim() !== '') {
      el.setAttribute('data-tooltip', rawTitle)
      el.removeAttribute('title')
      return el
    }
    const stored = el.getAttribute('data-tooltip')
    if (stored && stored.trim() !== '') {
      return el
    }
    el = el.parentElement
  }
  return null
}

function positionForElement(el: HTMLElement) {
  const rect = el.getBoundingClientRect()
  const margin = 8
  const estWidth = Math.min(280, Math.max(80, text.value.length * 7 + 20))
  let x = rect.left + rect.width / 2 - estWidth / 2
  x = Math.max(margin, Math.min(window.innerWidth - estWidth - margin, x))
  let y = rect.bottom + 6
  if (y + 32 > window.innerHeight - margin) {
    y = Math.max(margin, rect.top - 34)
  }
  pos.value = { x, y }
}

function handleMouseOver(e: MouseEvent) {
  const target = findTooltipTarget(e.target)
  if (!target) {
    clearPending()
    return
  }
  if (target === activeEl) return
  clearPending()
  activeEl = target
  const tip = target.getAttribute('data-tooltip') ?? ''
  if (!tip.trim()) return
  hoverTimer = setTimeout(() => {
    if (!activeEl || !document.body.contains(activeEl)) return
    text.value = tip
    positionForElement(activeEl)
    visible.value = true
  }, 1000)
}

function handleMouseOut(e: MouseEvent) {
  if (!activeEl) return
  const related = e.relatedTarget as Node | null
  if (related && activeEl.contains(related)) return
  clearPending()
}

onMounted(() => {
  document.addEventListener('mouseover', handleMouseOver, true)
  document.addEventListener('mouseout', handleMouseOut, true)
  document.addEventListener('mousedown', clearPending, true)
  document.addEventListener('keydown', clearPending, true)
  window.addEventListener('scroll', clearPending, true)
})

onBeforeUnmount(() => {
  clearPending()
  document.removeEventListener('mouseover', handleMouseOver, true)
  document.removeEventListener('mouseout', handleMouseOut, true)
  document.removeEventListener('mousedown', clearPending, true)
  document.removeEventListener('keydown', clearPending, true)
  window.removeEventListener('scroll', clearPending, true)
})
</script>

<template>
  <Teleport to="body">
    <div
      v-if="visible && text"
      role="tooltip"
      class="pointer-events-none fixed z-[9999] max-w-[280px] rounded-lg border border-slate-700 bg-slate-900 px-2.5 py-1.5 text-[11px] font-medium leading-snug text-slate-100 shadow-lg"
      :style="{ left: `${pos.x}px`, top: `${pos.y}px` }"
    >
      {{ text }}
    </div>
  </Teleport>
</template>
