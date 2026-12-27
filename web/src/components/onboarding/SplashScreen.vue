<script setup lang="ts">
import kancilLogoUrl from '@/assets/kancil-logo.svg'
</script>

<template>
  <div
    class="relative flex min-h-screen flex-col items-center justify-center overflow-hidden bg-[#f7f9fc] px-6 text-slate-900"
  >
    <!-- Subtle architectural grid backdrop -->
    <div
      aria-hidden="true"
      class="pointer-events-none absolute inset-0 bg-[radial-gradient(#cbd5e1_1px,transparent_1px)] [background-size:24px_24px] opacity-45 [mask-image:radial-gradient(ellipse_55%_55%_at_50%_50%,#000_40%,transparent_100%)]"
    />

    <div class="relative z-10 flex flex-col items-center text-center">
      <div class="mb-4 rounded-2xl p-1 shadow-lg shadow-[#1d63dc]/15">
        <img :src="kancilLogoUrl" alt="Kancil Agent AI" class="size-18" />
      </div>

      <div class="flex items-center gap-2">
        <h1 class="text-2xl font-black tracking-tight text-slate-900">Kancil</h1>
        <span
          class="rounded-full border border-slate-200 bg-white px-2.5 py-0.5 text-[10px] font-bold tracking-widest text-[#1d63dc]"
        >
          AGENT AI
        </span>
      </div>

      <div class="mt-5 h-1 w-44 overflow-hidden rounded-full bg-slate-200/90">
        <div class="splash-bar h-full w-1/2 rounded-full bg-[#1d63dc]" />
      </div>

      <p class="mt-3 font-mono text-[10px] font-medium tracking-[0.18em] text-slate-400 uppercase">
        PURE-GO · LANGCHAINGO · SQLITE WAL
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
