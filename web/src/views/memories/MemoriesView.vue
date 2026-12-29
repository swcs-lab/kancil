<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import {
  HiOutlineArrowPath as RefreshCw,
  HiOutlineBookmarkSquare as BanksIcon,
  HiOutlineDocumentText as DirectivesIcon,
  HiOutlineLightBulb as ModelsIcon,
  HiOutlineMagnifyingGlass as Search,
  HiOutlinePlus as Plus,
  HiOutlineTrash as Trash2,
} from 'vue-icons-plus/hi2'
import { RiBrainLine as Brain } from 'vue-icons-plus/ri'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import WorkspaceLayout from '@/components/layout/WorkspaceLayout.vue'
import {
  memoryService,
  type MemoryBank,
  type MemoryDirective,
  type MemoryItem,
  type MemoryMentalModel,
} from '@/services/memory.service'
import { useLanguageStore } from '@/stores/languageStore'

type MemorySection = 'banks' | 'memories' | 'mental-models' | 'directives'

const { language } = useLanguageStore()

const activeSection = ref<MemorySection>('memories')
const banks = ref<MemoryBank[]>([])
const activeBankId = ref<number>(0)

const memories = ref<MemoryItem[]>([])
const mentalModels = ref<MemoryMentalModel[]>([])
const directives = ref<MemoryDirective[]>([])
const loading = ref(false)
const recallQuery = ref('')

// Forms
const bankForm = reactive({ name: '', description: '', mission: '' })
const retainForm = reactive({ content: '', kind: 'world', tags: '' })
const modelForm = reactive({ name: '', source_query: '', content: '' })
const directiveForm = reactive({ name: '', content: '', priority: 0 })

const pendingDelete = ref<{
  kind: 'bank' | 'memory' | 'mental-model' | 'directive'
  id: number
  label: string
} | null>(null)

const activeBank = computed(
  () => banks.value.find((b) => b.id === activeBankId.value) ?? banks.value[0] ?? null,
)

async function loadAll() {
  loading.value = true
  try {
    banks.value = await memoryService.listBanks()
    if (!activeBankId.value && banks.value[0]) {
      activeBankId.value = banks.value[0].id
    }
    if (activeBankId.value) {
      const [m, mm, d] = await Promise.all([
        memoryService.listMemories(activeBankId.value),
        memoryService.listMentalModels(activeBankId.value),
        memoryService.listDirectives(activeBankId.value),
      ])
      memories.value = m
      mentalModels.value = mm
      directives.value = d
    }
  } finally {
    loading.value = false
  }
}

async function handleSelectBank(id: number) {
  activeBankId.value = id
  await loadAll()
}

async function handleCreateBank() {
  if (!bankForm.name.trim()) return
  await memoryService.createBank({
    name: bankForm.name.trim(),
    description: bankForm.description.trim(),
    mission: bankForm.mission.trim(),
  })
  bankForm.name = ''
  bankForm.description = ''
  bankForm.mission = ''
  await loadAll()
}

async function handleRetain() {
  if (!retainForm.content.trim() || !activeBankId.value) return
  await memoryService.retain({
    bank_id: activeBankId.value,
    content: retainForm.content.trim(),
    kind: retainForm.kind,
    tags: retainForm.tags.trim(),
  })
  retainForm.content = ''
  retainForm.tags = ''
  await loadAll()
}

async function handleRecall() {
  if (!activeBankId.value) return
  if (!recallQuery.value.trim()) {
    memories.value = await memoryService.listMemories(activeBankId.value)
    return
  }
  memories.value = await memoryService.recall({
    bank_id: activeBankId.value,
    query: recallQuery.value.trim(),
  })
}

async function handleCreateMentalModel() {
  if (!modelForm.name.trim() || !activeBankId.value) return
  await memoryService.createMentalModel({
    bank_id: activeBankId.value,
    name: modelForm.name.trim(),
    source_query: modelForm.source_query.trim(),
    content: modelForm.content.trim(),
  })
  modelForm.name = ''
  modelForm.source_query = ''
  modelForm.content = ''
  await loadAll()
}

async function handleRefreshMentalModel(id: number) {
  await memoryService.refreshMentalModel(id)
  await loadAll()
}

async function handleCreateDirective() {
  if (!directiveForm.name.trim() || !directiveForm.content.trim() || !activeBankId.value) return
  await memoryService.createDirective({
    bank_id: activeBankId.value,
    name: directiveForm.name.trim(),
    content: directiveForm.content.trim(),
    priority: Number(directiveForm.priority) || 0,
  })
  directiveForm.name = ''
  directiveForm.content = ''
  directiveForm.priority = 0
  await loadAll()
}

async function executeConfirmedDelete() {
  if (!pendingDelete.value) return
  const target = pendingDelete.value
  pendingDelete.value = null
  if (target.kind === 'bank') {
    await memoryService.deleteBank(target.id)
    if (activeBankId.value === target.id) activeBankId.value = 0
  } else if (target.kind === 'memory') {
    await memoryService.deleteMemory(target.id)
  } else if (target.kind === 'mental-model') {
    await memoryService.deleteMentalModel(target.id)
  } else {
    await memoryService.deleteDirective(target.id)
  }
  await loadAll()
}

onMounted(() => {
  void loadAll()
})
</script>

<template>
  <WorkspaceLayout :top-title="language('workspace.memories.title')">
    <div class="flex min-h-0 flex-1 overflow-hidden">
      <!-- Memories Left Sub-Sidebar (Hindsight-style) -->
      <aside
        class="w-52 shrink-0 border-e border-slate-200/90 bg-[#f8fafc] p-2.5 dark:border-slate-800/80 dark:bg-[#0b1120]"
      >
        <p class="px-2.5 pb-2 text-[11px] font-bold tracking-wider text-slate-400 uppercase dark:text-slate-500">
          {{ language('workspace.memories.title') }}
        </p>

        <div class="mb-3 px-1">
          <select
            :value="activeBankId"
            class="w-full rounded-lg border border-slate-200 bg-white px-2.5 py-1.5 text-xs font-semibold text-slate-700 outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200"
            @change="handleSelectBank(Number(($event.target as HTMLSelectElement).value))"
          >
            <option v-for="b in banks" :key="b.id" :value="b.id">
              {{ b.name }}
            </option>
          </select>
        </div>

        <div class="space-y-1">
          <button
            type="button"
            class="flex w-full items-center gap-2 rounded-xl px-3 py-2 text-left text-xs font-semibold transition"
            :class="
              activeSection === 'banks'
                ? 'border-s-2 border-[#1d63dc] bg-sky-100/80 text-[#1d63dc] dark:border-sky-400 dark:bg-slate-800/90 dark:text-sky-300'
                : 'border-s-2 border-transparent text-slate-600 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70'
            "
            @click="activeSection = 'banks'"
          >
            <BanksIcon class="size-4" />
            <span>{{ language('workspace.memories.nav_banks') }}</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center justify-between gap-2 rounded-xl px-3 py-2 text-left text-xs font-semibold transition"
            :class="
              activeSection === 'memories'
                ? 'border-s-2 border-[#1d63dc] bg-sky-100/80 text-[#1d63dc] dark:border-sky-400 dark:bg-slate-800/90 dark:text-sky-300'
                : 'border-s-2 border-transparent text-slate-600 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70'
            "
            @click="activeSection = 'memories'"
          >
            <span class="flex items-center gap-2">
              <Brain class="size-4" />
              <span>{{ language('workspace.memories.nav_memories') }}</span>
            </span>
            <span class="font-mono text-[10px] text-slate-400">{{ memories.length }}</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center justify-between gap-2 rounded-xl px-3 py-2 text-left text-xs font-semibold transition"
            :class="
              activeSection === 'mental-models'
                ? 'border-s-2 border-[#1d63dc] bg-sky-100/80 text-[#1d63dc] dark:border-sky-400 dark:bg-slate-800/90 dark:text-sky-300'
                : 'border-s-2 border-transparent text-slate-600 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70'
            "
            @click="activeSection = 'mental-models'"
          >
            <span class="flex items-center gap-2">
              <ModelsIcon class="size-4" />
              <span>{{ language('workspace.memories.nav_mental_models') }}</span>
            </span>
            <span class="font-mono text-[10px] text-slate-400">{{ mentalModels.length }}</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center justify-between gap-2 rounded-xl px-3 py-2 text-left text-xs font-semibold transition"
            :class="
              activeSection === 'directives'
                ? 'border-s-2 border-[#1d63dc] bg-sky-100/80 text-[#1d63dc] dark:border-sky-400 dark:bg-slate-800/90 dark:text-sky-300'
                : 'border-s-2 border-transparent text-slate-600 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70'
            "
            @click="activeSection = 'directives'"
          >
            <span class="flex items-center gap-2">
              <DirectivesIcon class="size-4" />
              <span>{{ language('workspace.memories.nav_directives') }}</span>
            </span>
            <span class="font-mono text-[10px] text-slate-400">{{ directives.length }}</span>
          </button>
        </div>
      </aside>

      <!-- Memories Content -->
      <main class="flex-1 overflow-y-auto px-6 py-6">
        <div class="mx-auto max-w-3xl space-y-5">
          <!-- BANKS -->
          <template v-if="activeSection === 'banks'">
            <div>
              <h1 class="text-xl font-extrabold tracking-tight text-slate-800 dark:text-slate-100">
                {{ language('workspace.memories.nav_banks') }}
              </h1>
              <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                {{ language('workspace.memories.banks_subtitle') }}
              </p>
            </div>

            <form
              class="space-y-3 rounded-2xl border border-slate-200/90 bg-[#f8fafc] p-4 dark:border-slate-800 dark:bg-slate-900/75"
              @submit.prevent="handleCreateBank"
            >
              <div class="grid gap-3 sm:grid-cols-2">
                <input
                  v-model="bankForm.name"
                  type="text"
                  :placeholder="language('workspace.memories.bank_name_placeholder')"
                  class="rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs text-slate-800 outline-none focus:border-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                />
                <input
                  v-model="bankForm.description"
                  type="text"
                  :placeholder="language('workspace.memories.bank_desc_placeholder')"
                  class="rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs text-slate-800 outline-none focus:border-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                />
              </div>
              <input
                v-model="bankForm.mission"
                type="text"
                :placeholder="language('workspace.memories.bank_mission_placeholder')"
                class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs text-slate-800 outline-none focus:border-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
              />
              <button
                type="submit"
                class="inline-flex items-center gap-1.5 rounded-xl bg-[#1d63dc] px-4 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc]"
              >
                <Plus class="size-3.5" />
                <span>{{ language('workspace.memories.create_bank') }}</span>
              </button>
            </form>

            <div class="space-y-2.5">
              <div
                v-for="b in banks"
                :key="b.id"
                class="flex items-start justify-between gap-3 rounded-2xl border border-slate-200/90 bg-[#f8fafc] px-5 py-4 dark:border-slate-800 dark:bg-slate-900/75"
              >
                <div class="min-w-0 flex-1 space-y-1">
                  <button
                    type="button"
                    class="text-left text-xs font-bold text-slate-800 hover:text-[#1d63dc] dark:text-slate-100 dark:hover:text-sky-400"
                    @click="handleSelectBank(b.id)"
                  >
                    {{ b.name }}
                  </button>
                  <p v-if="b.description" class="text-xs text-slate-500 dark:text-slate-400">
                    {{ b.description }}
                  </p>
                  <p v-if="b.mission" class="text-[11px] text-slate-400 dark:text-slate-500">
                    {{ b.mission }}
                  </p>
                </div>
                <button
                  v-if="banks.length > 1"
                  type="button"
                  :aria-label="language('common.action.delete')"
                  class="rounded-lg p-1.5 text-slate-400 transition hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40 dark:hover:text-red-400"
                  @click="pendingDelete = { kind: 'bank', id: b.id, label: b.name }"
                >
                  <Trash2 class="size-3.5" />
                </button>
              </div>
            </div>
          </template>

          <!-- MEMORIES (RETAIN & RECALL) -->
          <template v-else-if="activeSection === 'memories'">
            <div>
              <h1 class="text-xl font-extrabold tracking-tight text-slate-800 dark:text-slate-100">
                {{ language('workspace.memories.nav_memories') }}
              </h1>
              <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                {{ activeBank?.name }} — {{ language('workspace.memories.memories_subtitle') }}
              </p>
            </div>

            <!-- Retain Form -->
            <form
              class="space-y-3 rounded-2xl border border-slate-200/90 bg-[#f8fafc] p-4 dark:border-slate-800 dark:bg-slate-900/75"
              @submit.prevent="handleRetain"
            >
              <textarea
                v-model="retainForm.content"
                rows="2"
                :placeholder="language('workspace.memories.retain_placeholder')"
                class="w-full resize-none rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs text-slate-800 outline-none focus:border-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
              />
              <div class="flex flex-wrap items-center gap-2">
                <select
                  v-model="retainForm.kind"
                  class="rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs text-slate-700 outline-none dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200"
                >
                  <option value="world">world</option>
                  <option value="experience">experience</option>
                  <option value="opinion">opinion</option>
                  <option value="observation">observation</option>
                </select>
                <input
                  v-model="retainForm.tags"
                  type="text"
                  :placeholder="language('workspace.memories.tags_placeholder')"
                  class="flex-1 rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs text-slate-800 outline-none focus:border-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                />
                <button
                  type="submit"
                  class="inline-flex items-center gap-1.5 rounded-xl bg-[#1d63dc] px-4 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc]"
                >
                  <Plus class="size-3.5" />
                  <span>{{ language('workspace.memories.retain_button') }}</span>
                </button>
              </div>
            </form>

            <!-- Recall Search -->
            <form class="flex items-center gap-2" @submit.prevent="handleRecall">
              <div class="flex flex-1 items-center gap-2 rounded-xl border border-slate-200 bg-white px-3 py-2 dark:border-slate-800 dark:bg-slate-900">
                <Search class="size-4 text-slate-400" />
                <input
                  v-model="recallQuery"
                  type="text"
                  :placeholder="language('workspace.memories.recall_placeholder')"
                  class="w-full bg-transparent text-xs text-slate-800 outline-none placeholder:text-slate-400 dark:text-slate-100"
                />
              </div>
              <button
                type="submit"
                class="rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-bold text-slate-700 transition hover:border-[#1d63dc]/40 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200"
              >
                {{ language('workspace.memories.recall_button') }}
              </button>
            </form>

            <div v-if="memories.length" class="space-y-2.5">
              <div
                v-for="m in memories"
                :key="m.id"
                class="flex items-start justify-between gap-3 rounded-2xl border border-slate-200/90 bg-[#f8fafc] px-5 py-4 dark:border-slate-800 dark:bg-slate-900/75"
              >
                <div class="min-w-0 flex-1 space-y-1">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <span
                      class="rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
                    >
                      {{ m.kind }}
                    </span>
                    <span
                      v-if="m.vector_synced"
                      class="rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 text-[10px] text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
                    >
                      vector
                    </span>
                    <span v-if="m.tags" class="font-mono text-[10px] text-slate-400">
                      {{ m.tags }}
                    </span>
                  </div>
                  <p class="text-xs leading-relaxed text-slate-800 dark:text-slate-100">
                    {{ m.content }}
                  </p>
                </div>
                <button
                  type="button"
                  :title="language('common.action.delete')"
                  :aria-label="language('common.action.delete')"
                  class="rounded-lg p-1.5 text-slate-400 transition hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40 dark:hover:text-red-400"
                  @click="
                    pendingDelete = {
                      kind: 'memory',
                      id: m.id,
                      label: m.content.slice(0, 40),
                    }
                  "
                >
                  <Trash2 class="size-3.5" />
                </button>
              </div>
            </div>

            <div
              v-else
              class="rounded-2xl border border-slate-200/90 bg-[#f8fafc] px-4 py-8 text-center text-xs text-slate-500 dark:border-slate-800 dark:bg-slate-900/75 dark:text-slate-400"
            >
              {{ language('workspace.memories.empty') }}
            </div>
          </template>

          <!-- MENTAL MODELS -->
          <template v-else-if="activeSection === 'mental-models'">
            <div>
              <h1 class="text-xl font-extrabold tracking-tight text-slate-800 dark:text-slate-100">
                {{ language('workspace.memories.nav_mental_models') }}
              </h1>
              <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                {{ language('workspace.memories.mental_models_subtitle') }}
              </p>
            </div>

            <form
              class="space-y-3 rounded-2xl border border-slate-200/90 bg-[#f8fafc] p-4 dark:border-slate-800 dark:bg-slate-900/75"
              @submit.prevent="handleCreateMentalModel"
            >
              <div class="grid gap-3 sm:grid-cols-2">
                <input
                  v-model="modelForm.name"
                  type="text"
                  :placeholder="language('workspace.memories.model_name_placeholder')"
                  class="rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs text-slate-800 outline-none focus:border-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                />
                <input
                  v-model="modelForm.source_query"
                  type="text"
                  :placeholder="language('workspace.memories.model_query_placeholder')"
                  class="rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs text-slate-800 outline-none focus:border-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
                />
              </div>
              <button
                type="submit"
                class="inline-flex items-center gap-1.5 rounded-xl bg-[#1d63dc] px-4 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc]"
              >
                <Plus class="size-3.5" />
                <span>{{ language('workspace.memories.create_mental_model') }}</span>
              </button>
            </form>

            <div v-if="mentalModels.length" class="space-y-2.5">
              <div
                v-for="mm in mentalModels"
                :key="mm.id"
                class="rounded-2xl border border-slate-200/90 bg-[#f8fafc] p-4 dark:border-slate-800 dark:bg-slate-900/75"
              >
                <div class="flex items-start justify-between gap-3">
                  <div>
                    <h3 class="text-xs font-bold text-slate-800 dark:text-slate-100">
                      {{ mm.name }}
                    </h3>
                    <p v-if="mm.source_query" class="font-mono text-[10px] text-slate-400">
                      {{ mm.source_query }}
                    </p>
                  </div>
                  <div class="flex items-center gap-1">
                    <button
                      type="button"
                      class="inline-flex items-center gap-1 rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-[11px] font-semibold text-slate-700 hover:border-[#1d63dc]/40 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200"
                      @click="handleRefreshMentalModel(mm.id)"
                    >
                      <RefreshCw class="size-3" />
                      <span>{{ language('workspace.secondary.refresh') }}</span>
                    </button>
                    <button
                      type="button"
                      :title="language('common.action.delete')"
                      :aria-label="language('common.action.delete')"
                      class="rounded-lg p-1.5 text-slate-400 transition hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40 dark:hover:text-red-400"
                      @click="
                        pendingDelete = { kind: 'mental-model', id: mm.id, label: mm.name }
                      "
                    >
                      <Trash2 class="size-3.5" />
                    </button>
                  </div>
                </div>
                <pre
                  v-if="mm.content"
                  class="mt-2 whitespace-pre-wrap font-sans text-xs leading-relaxed text-slate-600 dark:text-slate-300"
                >{{ mm.content }}</pre>
              </div>
            </div>

            <div
              v-else
              class="rounded-2xl border border-slate-200/90 bg-[#f8fafc] px-4 py-8 text-center text-xs text-slate-500 dark:border-slate-800 dark:bg-slate-900/75 dark:text-slate-400"
            >
              {{ language('workspace.memories.empty') }}
            </div>
          </template>

          <!-- DIRECTIVES -->
          <template v-else>
            <div>
              <h1 class="text-xl font-extrabold tracking-tight text-slate-800 dark:text-slate-100">
                {{ language('workspace.memories.nav_directives') }}
              </h1>
              <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                {{ language('workspace.memories.directives_subtitle') }}
              </p>
            </div>

            <form
              class="space-y-3 rounded-2xl border border-slate-200/90 bg-[#f8fafc] p-4 dark:border-slate-800 dark:bg-slate-900/75"
              @submit.prevent="handleCreateDirective"
            >
              <input
                v-model="directiveForm.name"
                type="text"
                :placeholder="language('workspace.memories.directive_name_placeholder')"
                class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs text-slate-800 outline-none focus:border-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
              />
              <textarea
                v-model="directiveForm.content"
                rows="2"
                :placeholder="language('workspace.memories.directive_content_placeholder')"
                class="w-full resize-none rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs text-slate-800 outline-none focus:border-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
              />
              <button
                type="submit"
                class="inline-flex items-center gap-1.5 rounded-xl bg-[#1d63dc] px-4 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc]"
              >
                <Plus class="size-3.5" />
                <span>{{ language('workspace.memories.create_directive') }}</span>
              </button>
            </form>

            <div v-if="directives.length" class="space-y-2.5">
              <div
                v-for="d in directives"
                :key="d.id"
                class="flex items-start justify-between gap-3 rounded-2xl border border-slate-200/90 bg-[#f8fafc] px-5 py-4 dark:border-slate-800 dark:bg-slate-900/75"
              >
                <div class="min-w-0 flex-1 space-y-1">
                  <h3 class="text-xs font-bold text-slate-800 dark:text-slate-100">{{ d.name }}</h3>
                  <p class="text-xs text-slate-600 dark:text-slate-300">{{ d.content }}</p>
                </div>
                <button
                  type="button"
                  :title="language('common.action.delete')"
                  :aria-label="language('common.action.delete')"
                  class="rounded-lg p-1.5 text-slate-400 transition hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40 dark:hover:text-red-400"
                  @click="pendingDelete = { kind: 'directive', id: d.id, label: d.name }"
                >
                  <Trash2 class="size-3.5" />
                </button>
              </div>
            </div>

            <div
              v-else
              class="rounded-2xl border border-slate-200/90 bg-[#f8fafc] px-4 py-8 text-center text-xs text-slate-500 dark:border-slate-800 dark:bg-slate-900/75 dark:text-slate-400"
            >
              {{ language('workspace.memories.empty') }}
            </div>
          </template>
        </div>
      </main>
    </div>

    <ConfirmDialog
      :open="Boolean(pendingDelete)"
      :title="language('common.confirm.delete_title')"
      :message="
        language('common.confirm.delete_message', {
          name: pendingDelete?.label || '',
        })
      "
      @confirm="executeConfirmedDelete"
      @cancel="pendingDelete = null"
    />
  </WorkspaceLayout>
</template>
