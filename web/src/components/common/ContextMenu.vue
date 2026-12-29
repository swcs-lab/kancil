<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'
import { storeToRefs } from 'pinia'
import { useContextMenuStore, type ContextMenuItem } from '@/stores/contextMenuStore'

const menuStore = useContextMenuStore()
const { open, x, y, items } = storeToRefs(menuStore)
const { closeMenu } = menuStore

function handleSelect(item: ContextMenuItem) {
  if (item.disabled || item.divider) return
  const fn = item.action
  closeMenu()
  fn?.()
}

function handleKeyDown(e: KeyboardEvent) {
  if (e.key === 'Escape' && open.value) {
    closeMenu()
  }
}

function handleWindowClick() {
  if (open.value) {
    closeMenu()
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeyDown)
  window.addEventListener('click', handleWindowClick)
  window.addEventListener('scroll', handleWindowClick, true)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeyDown)
  window.removeEventListener('click', handleWindowClick)
  window.removeEventListener('scroll', handleWindowClick, true)
})
</script>

<template>
  <div
    v-if="open"
    :style="{ left: `${x}px`, top: `${y}px` }"
    class="fixed z-[120] min-w-[196px] rounded-xl border border-slate-200 bg-white p-1.5 text-xs shadow-xl dark:border-slate-700 dark:bg-[#0b1120]"
    @click.stop
    @contextmenu.prevent.stop
  >
    <template v-for="item in items" :key="item.id">
      <div
        v-if="item.divider"
        class="my-1 border-t border-slate-200/80 dark:border-slate-800"
      />
      <button
        v-else
        type="button"
        :disabled="item.disabled"
        class="flex w-full items-center justify-between gap-4 rounded-lg px-2.5 py-1.5 text-left font-medium transition disabled:opacity-40"
        :class="
          item.danger
            ? 'text-red-600 hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-950/40'
            : 'text-slate-700 hover:bg-slate-100 dark:text-slate-200 dark:hover:bg-slate-800'
        "
        @click="handleSelect(item)"
      >
        <span>{{ item.label }}</span>
        <span v-if="item.shortcut" class="font-mono text-[10px] text-slate-400">
          {{ item.shortcut }}
        </span>
      </button>
    </template>
  </div>
</template>
