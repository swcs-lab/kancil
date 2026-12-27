<script setup lang="ts">
import { Bot } from 'lucide-vue-next'
</script>

<template>
  <div class="flex min-h-screen flex-col items-center justify-center bg-[#f4f7fb] px-6 text-slate-900">
    <div class="flex flex-col items-center text-center">
      <div
        class="mb-4 flex size-16 items-center justify-center rounded-2xl bg-[#1d63dc] text-white shadow-lg shadow-[#1d63dc]/25 animate-pulse"
      >
        <Bot class="size-8" />
      </div>
      <h1 class="text-2xl font-black tracking-tight text-slate-900">
        Kancil<span class="text-[#1d63dc]">.AI</span>
      </h1>
      <p class="mt-1.5 text-xs font-medium text-slate-500">
        Pure-Go + LangChainGo Agent · Initializing workspace...
      </p>
      <div class="mt-6 h-1 w-36 overflow-hidden rounded-full bg-slate-200">
        <div class="splash-bar h-full w-1/2 rounded-full bg-[#1d63dc]" />
      </div>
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
