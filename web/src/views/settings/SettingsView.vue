<script setup lang="ts">
import ThemeToggleButton from '@/components/common/ThemeToggleButton.vue'
import WorkspaceLayout from '@/components/layout/WorkspaceLayout.vue'
import languages from '@/languages'
import { setupService } from '@/services/setup.service'
import { useLanguageStore, type LanguageCode } from '@/stores/languageStore'
import { useSetupStore } from '@/stores/setupStore'

const setupStore = useSetupStore()
const languageStore = useLanguageStore()
const { language, setLanguage } = languageStore

async function selectLanguage(code: LanguageCode) {
  setLanguage(code)
  if (setupStore.status) {
    setupStore.status.default_language = code
  }
  try {
    await setupService.updateLanguage(code)
  } catch {
    // non-blocking save
  }
}
</script>

<template>
  <WorkspaceLayout :top-title="language('workspace.settings.title')">
    <main class="flex-1 overflow-y-auto px-6 py-6">
      <div class="mx-auto max-w-3xl space-y-5">
        <div>
          <h1 class="text-xl font-extrabold tracking-tight text-slate-800 dark:text-slate-100">
            {{ language('workspace.settings.title') }}
          </h1>
          <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
            {{ language('workspace.settings.subtitle') }}
          </p>
        </div>

        <!-- Language Selector -->
        <div class="space-y-3 rounded-2xl border border-slate-200/90 bg-[#f8fafc] p-5 dark:border-slate-800 dark:bg-slate-900/75">
          <div>
            <h2 class="text-sm font-bold text-slate-800 dark:text-slate-100">
              {{ language('workspace.settings.language_label') }}
            </h2>
            <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
              {{ language('workspace.settings.language_hint') }}
            </p>
          </div>
          <div class="grid grid-cols-2 gap-2.5 sm:grid-cols-3">
            <button
              v-for="lang in languages"
              :key="lang.code"
              type="button"
              class="flex items-center gap-2.5 rounded-xl border px-3 py-2 text-start transition"
              :class="
                languageStore.languageCode === lang.code
                  ? 'border-[#1d63dc] bg-sky-50/70 dark:border-sky-500 dark:bg-slate-800'
                  : 'border-slate-200 bg-white hover:border-slate-300 dark:border-slate-700 dark:bg-slate-900 dark:hover:border-slate-600'
              "
              @click="selectLanguage(lang.code)"
            >
              <img :src="lang.flag" :alt="lang.nativeLabel" class="h-4 w-5 shrink-0 rounded-xs object-cover" />
              <span class="truncate text-xs font-semibold text-slate-800 dark:text-slate-100">
                {{ lang.nativeLabel }}
              </span>
            </button>
          </div>
        </div>

        <!-- Appearance -->
        <div class="flex items-center justify-between gap-4 rounded-2xl border border-slate-200/90 bg-[#f8fafc] p-5 dark:border-slate-800 dark:bg-slate-900/75">
          <div>
            <h2 class="text-sm font-bold text-slate-800 dark:text-slate-100">
              {{ language('workspace.settings.theme_label') }}
            </h2>
            <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
              {{ language('workspace.settings.theme_hint') }}
            </p>
          </div>
          <ThemeToggleButton />
        </div>

        <!-- Access Security -->
        <div class="rounded-2xl border border-slate-200/90 bg-[#f8fafc] p-5 dark:border-slate-800 dark:bg-slate-900/75">
          <h2 class="text-sm font-bold text-slate-800 dark:text-slate-100">
            {{ language('workspace.settings.security_label') }}
          </h2>
          <p class="mt-1 text-xs text-slate-600 dark:text-slate-300">
            {{
              setupStore.status?.password_required
                ? language('workspace.settings.security_protected')
                : language('workspace.settings.security_open')
            }}
          </p>
        </div>
      </div>
    </main>
  </WorkspaceLayout>
</template>
