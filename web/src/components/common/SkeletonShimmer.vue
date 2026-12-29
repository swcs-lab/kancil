<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import gsap from 'gsap'

defineProps<{
  className?: string
}>()

const barRef = ref<HTMLElement | null>(null)
let tween: gsap.core.Tween | null = null

onMounted(() => {
  if (!barRef.value) return
  tween = gsap.fromTo(
    barRef.value,
    { opacity: 0.35 },
    {
      opacity: 0.9,
      duration: 0.75,
      repeat: -1,
      yoyo: true,
      ease: 'sine.inOut',
    },
  )
})

onBeforeUnmount(() => {
  if (tween) {
    tween.kill()
    tween = null
  }
})
</script>

<template>
  <span
    ref="barRef"
    class="inline-block rounded bg-slate-300/80 dark:bg-slate-700/80"
    :class="className || 'h-3 w-20'"
  />
</template>
