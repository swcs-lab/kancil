<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, watch } from 'vue'
import { storeToRefs } from 'pinia'
import { RouterView, useRoute } from 'vue-router'
import ContextMenu from '@/components/common/ContextMenu.vue'
import TooltipOverlay from '@/components/common/TooltipOverlay.vue'
import SecondarySidebar from '@/components/layout/SecondarySidebar.vue'
import { useHotReload } from '@/composables/useHotReload'
import { useChatStore } from '@/stores/chatStore'
import { useContextMenuStore } from '@/stores/contextMenuStore'
import { useSetupStore } from '@/stores/setupStore'
import { useSidebarStore } from '@/stores/sidebarStore'
import { useTabStore } from '@/stores/tabStore'
import { useThemeStore } from '@/stores/themeStore'

useThemeStore()
useHotReload()

const route = useRoute()
const chatStore = useChatStore()
const setupStore = useSetupStore()
const sidebarStore = useSidebarStore()
const { secondaryOpen, secondaryTab } = storeToRefs(sidebarStore)
const { setSecondaryOpen, setSecondaryTab } = sidebarStore
const tabStore = useTabStore()
const { openFileTab } = tabStore
const { closeMenu } = useContextMenuStore()

const isSecondaryVisible = computed(
  () =>
    setupStore.initialized &&
    !setupStore.needsUnlock &&
    route.name === 'project' &&
    Boolean(chatStore.currentFolder) &&
    secondaryOpen.value,
)

watch(
  () => route.name,
  (name) => {
    if (name !== 'project') {
      setSecondaryOpen(false)
    }
  },
  { immediate: true },
)

function handleOpenFile(payload: { path: string; name: string }) {
  openFileTab(
    chatStore.activeProjectId,
    chatStore.currentFolder || '',
    payload.path,
    payload.name,
  )
}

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
  <div class="flex h-screen w-screen overflow-hidden bg-[#f1f5f9] dark:bg-[#0f172a]">
    <div class="min-w-0 flex-1 overflow-hidden">
      <RouterView />
    </div>
    <SecondarySidebar
      :open="isSecondaryVisible"
      :active-tab="secondaryTab"
      :root-path="chatStore.currentFolder || ''"
      @update:active-tab="setSecondaryTab"
      @close="setSecondaryOpen(false)"
      @open-file="handleOpenFile"
    />
  </div>
  <ContextMenu />
  <TooltipOverlay />
</template>
