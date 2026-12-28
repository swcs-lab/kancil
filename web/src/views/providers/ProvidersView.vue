<script setup lang="ts">
import WorkspaceLayout from '@/components/layout/WorkspaceLayout.vue'
import { useLanguageStore } from '@/stores/languageStore'
import { useSetupStore } from '@/stores/setupStore'

const setupStore = useSetupStore()
const { language } = useLanguageStore()
</script>

<template>
  <WorkspaceLayout :top-title="language('workspace.providers.title')">
    <main class="flex-1 overflow-y-auto px-6 py-6">
      <div class="mx-auto max-w-3xl space-y-5">
        <div>
          <h1 class="text-xl font-extrabold tracking-tight text-slate-800 dark:text-slate-100">
            {{ language('workspace.providers.title') }}
          </h1>
          <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
            {{ language('workspace.providers.subtitle') }}
          </p>
        </div>

        <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <div class="space-y-3 rounded-2xl border border-slate-200/90 bg-[#f8fafc] p-5 dark:border-slate-800 dark:bg-slate-900/75">
            <h2 class="text-sm font-bold text-slate-800 dark:text-slate-100">
              {{ language('workspace.providers.llm_heading') }}
            </h2>
            <div>
              <p class="text-[11px] font-bold text-slate-400 uppercase dark:text-slate-500">
                {{ language('workspace.providers.provider_label') }}
              </p>
              <p class="mt-0.5 text-xs font-semibold text-slate-700 dark:text-slate-200">
                {{ setupStore.status?.active_provider?.label || '-' }}
              </p>
            </div>
            <div>
              <p class="text-[11px] font-bold text-slate-400 uppercase dark:text-slate-500">
                {{ language('workspace.providers.model_label') }}
              </p>
              <p class="mt-0.5 font-mono text-xs text-slate-700 dark:text-slate-200">
                {{ setupStore.status?.active_provider?.model_name || '-' }}
              </p>
            </div>
            <div v-if="setupStore.status?.active_provider?.base_url">
              <p class="text-[11px] font-bold text-slate-400 uppercase dark:text-slate-500">
                {{ language('workspace.providers.endpoint_label') }}
              </p>
              <p class="mt-0.5 truncate font-mono text-xs text-slate-600 dark:text-slate-300">
                {{ setupStore.status.active_provider.base_url }}
              </p>
            </div>
          </div>

          <div class="space-y-3 rounded-2xl border border-slate-200/90 bg-[#f8fafc] p-5 dark:border-slate-800 dark:bg-slate-900/75">
            <div class="flex items-center justify-between gap-2">
              <h2 class="text-sm font-bold text-slate-800 dark:text-slate-100">
                {{ language('workspace.providers.embedding_heading') }}
              </h2>
              <span
                class="rounded border border-slate-200 bg-slate-100 px-2 py-0.5 text-[10px] font-semibold text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
              >
                {{
                  setupStore.status?.embedding_ready
                    ? language('workspace.providers.status_ready')
                    : language('workspace.providers.status_not_ready')
                }}
              </span>
            </div>
            <div>
              <p class="text-[11px] font-bold text-slate-400 uppercase dark:text-slate-500">
                {{ language('workspace.providers.model_label') }}
              </p>
              <p class="mt-0.5 font-mono text-xs text-slate-700 dark:text-slate-200">
                {{ setupStore.status?.embedding_model_id || '-' }}
              </p>
            </div>
            <div v-if="setupStore.status?.embedding_vector_dim">
              <p class="mt-0.5 font-mono text-xs text-slate-600 dark:text-slate-300">
                {{ language('workspace.providers.vector_dim', { dim: setupStore.status.embedding_vector_dim }) }}
              </p>
            </div>
          </div>
        </div>
      </div>
    </main>
  </WorkspaceLayout>
</template>
