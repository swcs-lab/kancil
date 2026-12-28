<script setup lang="ts">
import WorkspaceLayout from '@/components/layout/WorkspaceLayout.vue'
import { useLanguageStore } from '@/stores/languageStore'
import { useSetupStore } from '@/stores/setupStore'

const setupStore = useSetupStore()
const { language } = useLanguageStore()
</script>

<template>
  <WorkspaceLayout :top-title="language('workspace.agents.title')">
    <main class="flex-1 overflow-y-auto px-6 py-6">
      <div class="mx-auto max-w-3xl space-y-5">
        <div>
          <h1 class="text-xl font-extrabold tracking-tight text-slate-800 dark:text-slate-100">
            {{ language('workspace.agents.title') }}
          </h1>
          <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
            {{ language('workspace.agents.subtitle') }}
          </p>
        </div>

        <div class="space-y-4 rounded-2xl border border-slate-200/90 bg-[#f8fafc] p-5 dark:border-slate-800 dark:bg-slate-900/75">
          <div>
            <p class="text-[11px] font-bold tracking-wide text-slate-400 uppercase dark:text-slate-500">
              {{ language('workspace.agents.name_label') }}
            </p>
            <p class="mt-1 text-sm font-bold text-slate-800 dark:text-slate-100">
              {{ setupStore.status?.persona_name || 'Kancil' }}
            </p>
          </div>

          <div>
            <p class="text-[11px] font-bold tracking-wide text-slate-400 uppercase dark:text-slate-500">
              {{ language('workspace.agents.model_label') }}
            </p>
            <p class="mt-1 font-mono text-xs text-slate-700 dark:text-slate-300">
              {{
                setupStore.status?.active_provider
                  ? `${setupStore.status.active_provider.label} · ${setupStore.status.active_provider.model_name}`
                  : '-'
              }}
            </p>
          </div>

          <div>
            <p class="text-[11px] font-bold tracking-wide text-slate-400 uppercase dark:text-slate-500">
              {{ language('workspace.agents.prompt_label') }}
            </p>
            <p class="mt-1 whitespace-pre-line text-xs leading-relaxed text-slate-700 dark:text-slate-300">
              {{ setupStore.status?.persona_prompt || language('workspace.agents.empty_prompt') }}
            </p>
          </div>
        </div>
      </div>
    </main>
  </WorkspaceLayout>
</template>
