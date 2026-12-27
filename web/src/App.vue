<script setup lang="ts">
import { RouterView } from 'vue-router'
import { useHotReload } from '@/composables/useHotReload'
import { useThemeStore } from '@/stores/themeStore'

useThemeStore()
useHotReload()
</script>

<template>
  <RouterView />
</template>
