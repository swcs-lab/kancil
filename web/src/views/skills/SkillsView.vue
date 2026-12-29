<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  HiOutlineArrowPath as Loader2,
  HiOutlineArrowUpTray as FileUp,
  HiOutlineCheckCircle as CheckCircle,
  HiOutlineGlobeAlt as Globe,
  HiOutlineMagnifyingGlass as Search,
  HiOutlineTrash as Trash2,
} from 'vue-icons-plus/hi2'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import WorkspaceLayout from '@/components/layout/WorkspaceLayout.vue'
import { setupService, type ExploreSkill, type ImportedItem } from '@/services/setup.service'
import { useLanguageStore } from '@/stores/languageStore'
import { useSetupStore } from '@/stores/setupStore'

type SkillsSection = 'explorer' | 'installed'

const setupStore = useSetupStore()
const { language } = useLanguageStore()

const activeSection = ref<SkillsSection>('explorer')
const fileInputRef = ref<HTMLInputElement | null>(null)
const importing = ref(false)
const importError = ref('')
const searchQuery = ref('')

// Explorer (skills.sh) state
const exploreQuery = ref('')
const exploreResults = ref<ExploreSkill[]>([])
const loadingExplore = ref(false)
const exploreError = ref('')
const busySkillId = ref('')
const togglingSlug = ref('')
const skillErrors = ref<Record<string, string>>({})

const pendingDeleteTarget = ref<{ slug: string; name: string; source: 'explorer' | 'installed' } | null>(
  null,
)

const installedItems = ref<ImportedItem[]>([])

async function loadInstalledSkills() {
  try {
    installedItems.value = await setupService.listInstalledSkills()
  } catch {
    // fallback to setupStore status if available
    installedItems.value = setupStore.status?.imported_items ?? []
  }
}

const filteredInstalled = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return installedItems.value
  return installedItems.value.filter(
    (item) =>
      (item.name || '').toLowerCase().includes(q) ||
      (item.slug || '').toLowerCase().includes(q) ||
      (item.description || '').toLowerCase().includes(q) ||
      (item.tags || []).join(' ').toLowerCase().includes(q),
  )
})

async function searchSkillsSh() {
  loadingExplore.value = true
  exploreError.value = ''
  try {
    exploreResults.value = await setupService.exploreSkills(exploreQuery.value)
  } catch (err) {
    exploreError.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    loadingExplore.value = false
  }
}

async function handleInstallRemote(skill: ExploreSkill) {
  busySkillId.value = skill.id
  exploreError.value = ''
  delete skillErrors.value[skill.id]
  try {
    await setupService.installRemoteSkill({
      source: skill.source,
      skill_id: skill.skill_id,
      name: skill.name,
    })
    await loadInstalledSkills()
    skill.installed = true
  } catch (err) {
    const msg = err instanceof Error ? err.message : language('common.status.error')
    skillErrors.value[skill.id] = msg
  } finally {
    busySkillId.value = ''
  }
}

async function handleFileSelect(event: Event) {
  const target = event.target as HTMLInputElement
  const files = target.files ? Array.from(target.files) : []
  if (!files.length) return
  importing.value = true
  importError.value = ''
  try {
    await setupService.importFiles(files)
    await loadInstalledSkills()
  } catch (err) {
    importError.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    importing.value = false
    target.value = ''
  }
}

async function handleToggle(slug: string, currentEnabled: boolean) {
  togglingSlug.value = slug
  try {
    await setupService.toggleSkill(slug, !currentEnabled)
    await loadInstalledSkills()
  } catch {
    // ignore non-blocking error
  } finally {
    togglingSlug.value = ''
  }
}

async function confirmDeleteSkill() {
  if (!pendingDeleteTarget.value) return
  const target = pendingDeleteTarget.value
  pendingDeleteTarget.value = null
  try {
    await setupService.deleteImport(target.slug)
    await loadInstalledSkills()
    for (const r of exploreResults.value) {
      if (r.slug === target.slug) {
        r.installed = false
      }
    }
  } catch {
    // ignore non-blocking error
  }
}

onMounted(() => {
  void loadInstalledSkills()
  void searchSkillsSh()
})
</script>

<template>
  <WorkspaceLayout :top-title="language('workspace.skills.title')">
    <div class="flex min-h-0 flex-1 overflow-hidden">
      <!-- Skills Left Sub-Sidebar -->
      <aside
        class="w-52 shrink-0 border-e border-slate-200/90 bg-[#f8fafc] p-2.5 dark:border-slate-800/80 dark:bg-[#0b1120]"
      >
        <p class="px-2.5 pb-2 text-[11px] font-bold tracking-wider text-slate-400 uppercase dark:text-slate-500">
          {{ language('workspace.skills.title') }}
        </p>
        <div class="space-y-1">
          <button
            type="button"
            class="flex w-full items-center gap-2 rounded-xl px-3 py-2 text-left text-xs font-semibold transition"
            :class="
              activeSection === 'explorer'
                ? 'border-s-2 border-[#1d63dc] bg-sky-100/80 text-[#1d63dc] dark:border-sky-400 dark:bg-slate-800/90 dark:text-sky-300'
                : 'border-s-2 border-transparent text-slate-600 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70'
            "
            @click="activeSection = 'explorer'"
          >
            <Globe class="size-4" />
            <span>{{ language('workspace.skills.nav_explorer') }}</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center justify-between gap-2 rounded-xl px-3 py-2 text-left text-xs font-semibold transition"
            :class="
              activeSection === 'installed'
                ? 'border-s-2 border-[#1d63dc] bg-sky-100/80 text-[#1d63dc] dark:border-sky-400 dark:bg-slate-800/90 dark:text-sky-300'
                : 'border-s-2 border-transparent text-slate-600 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70'
            "
            @click="activeSection = 'installed'"
          >
            <span class="flex items-center gap-2">
              <CheckCircle class="size-4" />
              <span>{{ language('workspace.skills.nav_installed') }}</span>
            </span>
            <span
              class="rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
            >
              {{ installedItems.length }}
            </span>
          </button>
        </div>
      </aside>

      <!-- Skills Content -->
      <main class="flex-1 overflow-y-auto px-6 py-6">
        <div class="mx-auto max-w-3xl space-y-5">
          <!-- Explorer Section (skills.sh) -->
          <template v-if="activeSection === 'explorer'">
            <div>
              <h1 class="text-xl font-extrabold tracking-tight text-slate-800 dark:text-slate-100">
                {{ language('workspace.skills.explorer_title') }}
              </h1>
              <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                {{ language('workspace.skills.explorer_sh_subtitle') }}
              </p>
            </div>

            <form class="flex items-center gap-2" @submit.prevent="searchSkillsSh">
              <div class="flex flex-1 items-center gap-2 rounded-xl border border-slate-200 bg-white px-3 py-2 dark:border-slate-800 dark:bg-slate-900">
                <Search class="size-4 text-slate-400" />
                <input
                  v-model="exploreQuery"
                  type="text"
                  :placeholder="language('workspace.skills.search_sh_placeholder')"
                  class="w-full bg-transparent text-xs text-slate-800 outline-none placeholder:text-slate-400 dark:text-slate-100"
                />
              </div>
              <button
                type="submit"
                :disabled="loadingExplore"
                class="rounded-xl bg-[#1d63dc] px-4 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc] disabled:opacity-55"
              >
                {{ language('common.action.search') }}
              </button>
            </form>

            <p v-if="exploreError" class="text-xs font-semibold text-red-600 dark:text-red-400">
              {{ exploreError }}
            </p>

            <div v-if="loadingExplore" class="py-8 text-center text-xs text-slate-500">
              <Loader2 class="mx-auto mb-2 size-5 animate-spin" />
              {{ language('common.status.loading') }}
            </div>

            <div v-else-if="exploreResults.length" class="space-y-2.5">
              <div
                v-for="sk in exploreResults"
                :key="sk.id"
                class="flex items-center justify-between gap-3 rounded-2xl border border-slate-200/90 bg-[#f8fafc] px-5 py-4 dark:border-slate-800 dark:bg-slate-900/75"
              >
                <div class="min-w-0 flex-1 space-y-0.5">
                  <div class="flex flex-wrap items-center gap-2">
                    <span class="text-xs font-bold text-slate-800 dark:text-slate-100">
                      {{ sk.name }}
                    </span>
                    <span
                      class="rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
                    >
                      {{ sk.source }}
                    </span>
                  </div>
                  <p class="font-mono text-[10px] text-slate-400 dark:text-slate-500">
                    {{ language('workspace.skills.installs_count', { count: sk.installs }) }}
                  </p>
                  <p
                    v-if="skillErrors[sk.id]"
                    class="pt-0.5 text-[11px] font-medium text-red-600 dark:text-red-400"
                  >
                    {{ skillErrors[sk.id] }}
                  </p>
                </div>

                <button
                  v-if="sk.installed"
                  type="button"
                  class="shrink-0 rounded-xl border border-red-200 bg-white px-3 py-1.5 text-xs font-bold text-red-600 transition hover:bg-red-50 dark:border-red-900/60 dark:bg-slate-900 dark:text-red-400 dark:hover:bg-red-950/30"
                  @click="
                    pendingDeleteTarget = { slug: sk.slug, name: sk.name, source: 'explorer' }
                  "
                >
                  {{ language('workspace.skills.uninstall') }}
                </button>
                <button
                  v-else
                  type="button"
                  :disabled="busySkillId === sk.id"
                  class="inline-flex shrink-0 items-center gap-1.5 rounded-xl bg-[#1d63dc] px-3 py-1.5 text-xs font-bold text-white transition hover:bg-[#1552bc] disabled:opacity-55"
                  @click="handleInstallRemote(sk)"
                >
                  <Loader2 v-if="busySkillId === sk.id" class="size-3.5 animate-spin" />
                  <span>{{ language('workspace.skills.install') }}</span>
                </button>
              </div>
            </div>

            <div
              v-else
              class="rounded-2xl border border-slate-200/90 bg-[#f8fafc] px-4 py-8 text-center text-xs text-slate-500 dark:border-slate-800 dark:bg-slate-900/75 dark:text-slate-400"
            >
              {{ language('workspace.skills.explorer_empty') }}
            </div>
          </template>

          <!-- Installed Section (Upload + Enable/Disable + Delete) -->
          <template v-else>
            <input
              ref="fileInputRef"
              type="file"
              accept=".zip,.md,.markdown"
              multiple
              class="hidden"
              @change="handleFileSelect"
            />

            <div class="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h1 class="text-xl font-extrabold tracking-tight text-slate-800 dark:text-slate-100">
                  {{ language('workspace.skills.installed_title') }}
                </h1>
                <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                  {{ language('workspace.skills.installed_subtitle') }}
                </p>
              </div>

              <button
                type="button"
                :disabled="importing"
                class="inline-flex items-center gap-2 rounded-xl bg-[#1d63dc] px-3.5 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc] disabled:opacity-55"
                @click="fileInputRef?.click()"
              >
                <Loader2 v-if="importing" class="size-3.5 animate-spin" />
                <FileUp v-else class="size-3.5" />
                <span>{{ language('workspace.tools.upload_hint') }}</span>
              </button>
            </div>

            <p v-if="importError" class="text-xs font-semibold text-red-600 dark:text-red-400">
              {{ importError }}
            </p>

            <div class="flex items-center gap-2 rounded-xl border border-slate-200 bg-white px-3 py-2 dark:border-slate-800 dark:bg-slate-900">
              <Search class="size-4 text-slate-400" />
              <input
                v-model="searchQuery"
                type="text"
                :placeholder="language('workspace.secondary.filter_placeholder')"
                class="w-full bg-transparent text-xs text-slate-800 outline-none placeholder:text-slate-400 dark:text-slate-100"
              />
            </div>

            <div v-if="filteredInstalled.length" class="space-y-2.5">
              <div
                v-for="(item, idx) in filteredInstalled"
                :key="`${item.slug || item.filename}-${idx}`"
                class="flex items-start justify-between gap-3 rounded-2xl border border-slate-200/90 bg-[#f8fafc] px-5 py-4 dark:border-slate-800 dark:bg-slate-900/75"
              >
                <div class="min-w-0 flex-1 space-y-1">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <span
                      class="text-xs font-bold"
                      :class="
                        item.enabled === false
                          ? 'text-slate-400 line-through dark:text-slate-500'
                          : 'text-slate-800 dark:text-slate-100'
                      "
                    >
                      {{ item.name }}
                    </span>
                    <span
                      class="rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 text-[10px] font-semibold text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
                    >
                      {{ item.kind }}
                    </span>
                    <span
                      v-if="item.vector_synced"
                      class="rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 text-[10px] text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
                    >
                      vector
                    </span>
                  </div>
                  <p v-if="item.description" class="text-xs text-slate-500 dark:text-slate-400">
                    {{ item.description }}
                  </p>
                </div>

                <div class="flex shrink-0 items-center gap-1.5">
                  <button
                    v-if="item.kind === 'skill' && item.slug"
                    type="button"
                    :disabled="togglingSlug === item.slug"
                    class="rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-[11px] font-semibold text-slate-700 transition hover:border-[#1d63dc]/40 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200"
                    @click="handleToggle(item.slug, item.enabled !== false)"
                  >
                    {{
                      item.enabled === false
                        ? language('workspace.skills.enable')
                        : language('workspace.skills.disable')
                    }}
                  </button>

                  <button
                    type="button"
                    :title="language('common.action.delete')"
                    :aria-label="language('common.action.delete')"
                    class="rounded-lg p-1.5 text-slate-400 transition hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40 dark:hover:text-red-400"
                    @click="
                      pendingDeleteTarget = {
                        slug: item.slug || item.filename,
                        name: item.name,
                        source: 'installed',
                      }
                    "
                  >
                    <Trash2 class="size-3.5" />
                  </button>
                </div>
              </div>
            </div>

            <div
              v-else
              class="rounded-2xl border border-slate-200/90 bg-[#f8fafc] px-4 py-8 text-center text-xs text-slate-500 dark:border-slate-800 dark:bg-slate-900/75 dark:text-slate-400"
            >
              {{ language('workspace.tools.empty') }}
            </div>
          </template>
        </div>
      </main>
    </div>

    <ConfirmDialog
      :open="Boolean(pendingDeleteTarget)"
      :title="language('common.confirm.delete_title')"
      :message="
        language('common.confirm.delete_message', {
          name: pendingDeleteTarget?.name || '',
        })
      "
      :confirm-label="
        pendingDeleteTarget?.source === 'explorer'
          ? language('workspace.skills.uninstall')
          : language('common.action.delete')
      "
      @confirm="confirmDeleteSkill"
      @cancel="pendingDeleteTarget = null"
    />
  </WorkspaceLayout>
</template>
