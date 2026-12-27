<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import gsap from 'gsap'
import { useThemeStore } from '@/stores/themeStore'
import kancilLogoUrl from '@/assets/kancil-logo.svg'

useThemeStore()

const props = withDefaults(
  defineProps<{
    exiting?: boolean
  }>(),
  {
    exiting: false,
  },
)

const emit = defineEmits<{
  exited: []
}>()

const rootRef = ref<HTMLDivElement | null>(null)
const contentRef = ref<HTMLDivElement | null>(null)

onMounted(() => {
  if (!rootRef.value || !contentRef.value) return
  gsap.fromTo(
    rootRef.value,
    { opacity: 0 },
    { opacity: 1, duration: 0.45, ease: 'power2.out' },
  )
  gsap.fromTo(
    contentRef.value,
    { opacity: 0, y: 12, scale: 0.96 },
    { opacity: 1, y: 0, scale: 1, duration: 0.5, ease: 'power2.out' },
  )
})

watch(
  () => props.exiting,
  (isExiting) => {
    if (!isExiting) return
    if (!rootRef.value) {
      emit('exited')
      return
    }
    gsap.to(rootRef.value, {
      opacity: 0,
      scale: 0.98,
      duration: 0.35,
      ease: 'power2.in',
      onComplete: () => emit('exited'),
    })
  },
)
</script>

<template>
  <div
    ref="rootRef"
    class="relative flex min-h-screen flex-col items-center justify-center overflow-hidden bg-[#f7f9fc] px-6 text-slate-900 dark:bg-[#0b0f17] dark:text-slate-100"
  >
    <!-- Subtle architectural grid backdrop -->
    <div
      aria-hidden="true"
      class="pointer-events-none absolute inset-0 bg-[radial-gradient(#cbd5e1_1px,transparent_1px)] [background-size:24px_24px] opacity-45 [mask-image:radial-gradient(ellipse_55%_55%_at_50%_50%,#000_40%,transparent_100%)] dark:bg-[radial-gradient(#1e293b_1px,transparent_1px)]"
    />

    <div ref="contentRef" class="relative z-10 flex flex-col items-center text-center">
      <img
        :src="kancilLogoUrl"
        alt="Kancil Agent AI"
        class="mb-4 size-20 drop-shadow-md"
      />

      <div class="flex items-center gap-2">
        <h1 class="text-2xl font-black tracking-tight text-slate-900 dark:text-white">Kancil</h1>
        <span
          class="rounded-full border border-slate-200 bg-white px-2.5 py-0.5 text-[10px] font-bold tracking-widest text-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-sky-400"
        >
          AGENT AI
        </span>
      </div>

      <div class="mt-5 h-1 w-44 overflow-hidden rounded-full bg-slate-200/90 dark:bg-slate-800">
        <div class="splash-bar h-full w-1/2 rounded-full bg-[#1d63dc]" />
      </div>

      <p class="mt-3 text-xs font-medium text-slate-500 dark:text-slate-400">
        Preparing your intelligent workspace...
      </p>
    </div>
  </div>
</template>

<style scoped>
.splash-bar {
  animation: splash-slide 1.1s ease-in-out infinite;
}

@keyframes splash-slide {
  0% {
    transform: translateX(-100%);
  }
  100% {
    transform: translateX(220%);
  }
}
</style>
