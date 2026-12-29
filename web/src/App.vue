<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'
import { RouterView } from 'vue-router'
import ContextMenu from '@/components/common/ContextMenu.vue'
import TooltipOverlay from '@/components/common/TooltipOverlay.vue'
import { useHotReload } from '@/composables/useHotReload'
import { useContextMenuStore } from '@/stores/contextMenuStore'
import { useThemeStore } from '@/stores/themeStore'

useThemeStore()
useHotReload()

const { closeMenu } = useContextMenuStore()

function handleGlobalContextMenu(e: MouseEvent) {
  e.preventDefault()
  closeMenu()
}

onMounted(() => {
  document.addEventListener('contextmenu', handleGlobalContextMenu)
})

onBeforeUnmount(() => {
  document.removeEventListener('contextmenu', handleGlobalContextMenu)
})
</script>

<template>
  <RouterView />
  <ContextMenu />
  <TooltipOverlay />
</template>
