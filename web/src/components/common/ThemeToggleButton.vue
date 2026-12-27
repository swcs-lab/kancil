<script setup lang="ts">
import { Moon, Sun } from 'lucide-vue-next'
import { useThemeStore } from '@/stores/themeStore'

const themeStore = useThemeStore()
</script>

<template>
  <button
    type="button"
    :aria-label="themeStore.isDark ? 'Switch to light mode' : 'Switch to dark mode'"
    class="inline-flex size-9 items-center justify-center rounded-xl border border-slate-200 bg-white/90 text-slate-600 shadow-xs backdrop-blur-xs transition hover:border-[#1d63dc]/40 hover:bg-sky-50 hover:text-[#1d63dc] dark:border-slate-700 dark:bg-slate-900/90 dark:text-slate-300 dark:hover:border-sky-500/40 dark:hover:bg-slate-800 dark:hover:text-sky-400"
    @click="themeStore.toggleDark()"
  >
    <Sun v-if="themeStore.isDark" class="size-4" />
    <Moon v-else class="size-4" />
  </button>
</template>
