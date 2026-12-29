<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import {
  HiOutlineArrowPath as RefreshCw,
  HiOutlineCalendarDays as TimelineIcon,
  HiOutlineEye as EyeIcon,
  HiOutlineGlobeAlt as GlobeIcon,
  HiOutlineLightBulb as ModelsIcon,
  HiOutlineMagnifyingGlass as Search,
  HiOutlinePlus as Plus,
  HiOutlineShare as ConstellationIcon,
  HiOutlineSparkles as ExperienceIcon,
  HiOutlineTableCells as TableIcon,
  HiOutlineTag as TagIcon,
  HiOutlineTrash as Trash2,
} from 'vue-icons-plus/hi2'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import WorkspaceLayout from '@/components/layout/WorkspaceLayout.vue'
import MemoryConstellation from '@/components/memories/MemoryConstellation.vue'
import DynamicForm from '@/components/pkg/DynamicForm.vue'
import { DynamicSwitch } from '@/components/pkg/dynamic'
import type { DynamicFormField } from '@/components/pkg/dynamic/types'
import {
  memoryService,
  type MemoryBank,
  type MemoryGraphData,
  type MemoryGraphNode,
  type MemoryMentalModel,
} from '@/services/memory.service'
import { useLanguageStore } from '@/stores/languageStore'
import { useToastStore } from '@/stores/toastStore'

type MemorySection = 'world' | 'experience' | 'observation' | 'mental-models'
type MemoryViewMode = 'constellation' | 'table' | 'timeline'
type LinkKind = 'semantic' | 'temporal' | 'entity' | 'causal'

const { language } = useLanguageStore()
const { showToast } = useToastStore()

const activeSection = ref<MemorySection>('world')
const viewMode = ref<MemoryViewMode>('constellation')
const banks = ref<MemoryBank[]>([])
const activeBankId = ref<number>(0)
const loading = ref(false)

// Filters & Constellation visualization state
const textFilter = ref('')
const tagFilter = ref('')
const scopeFilter = ref('')
const colorBy = ref<'mentioned' | 'occurred' | 'tags'>('mentioned')
const groupByScope = ref(false)
const enabledLinks = reactive<Record<LinkKind, boolean>>({
  semantic: true,
  temporal: true,
  entity: true,
  causal: true,
})

const graphData = ref<MemoryGraphData>({
  bank_id: 0,
  kind: 'world',
  total_count: 0,
  counts: { world: 0, experience: 0, observation: 0, mental_models: 0 },
  scopes: [],
  date_range: { min: '', max: '' },
  nodes: [],
  links: [],
})

const mentalModels = ref<MemoryMentalModel[]>([])

// Modals (DynamicForm + non-dismissible Teleported overlays)
const bankModalOpen = ref(false)
const savingBank = ref(false)
const bankForm = reactive({ name: '', description: '', mission: '' })

const retainModalOpen = ref(false)
const savingRetain = ref(false)
const retainForm = reactive({
  kind: 'world',
  content: '',
  context: '',
  scope: '',
  tags: '',
  entities: '',
  source_fact_ids: '',
})

const mentalModelModalOpen = ref(false)
const savingMentalModel = ref(false)
const modelForm = reactive({ name: '', source_query: '', content: '' })

const pendingDelete = ref<{
  kind: 'memory' | 'mental-model'
  id: number
  label: string
} | null>(null)

const isFactSection = computed(() => activeSection.value !== 'mental-models')
const activeFactKind = computed<'world' | 'experience' | 'observation'>(() =>
  activeSection.value === 'mental-models' ? 'world' : activeSection.value,
)

const activeSubtitle = computed(() => {
  if (activeSection.value === 'world') return language('workspace.memories.world_facts_subtitle')
  if (activeSection.value === 'experience') return language('workspace.memories.experiences_subtitle')
  if (activeSection.value === 'observation') return language('workspace.memories.observations_subtitle')
  return language('workspace.memories.mental_models_subtitle')
})

const timelineNodes = computed(() =>
  [...graphData.value.nodes].sort(
    (a, b) => Date.parse(b.occurred_at) - Date.parse(a.occurred_at),
  ),
)

const bankFormFields = computed<DynamicFormField[]>(() => [
  {
    key: 'name',
    label: language('workspace.memories.bank_name_placeholder'),
    type: 'text',
    placeholder: language('workspace.memories.bank_name_placeholder'),
    required: true,
    col: 12,
  },
  {
    key: 'description',
    label: language('workspace.memories.bank_desc_placeholder'),
    type: 'text',
    placeholder: language('workspace.memories.bank_desc_placeholder'),
    col: 12,
  },
  {
    key: 'mission',
    label: language('workspace.memories.bank_mission_placeholder'),
    type: 'textarea',
    rows: 2,
    placeholder: language('workspace.memories.bank_mission_placeholder'),
    col: 12,
  },
])

const retainFormFields = computed<DynamicFormField[]>(() => [
  {
    key: 'kind',
    label: language('workspace.memories.kind_label'),
    type: 'select',
    selectOptions: [
      { label: language('workspace.memories.nav_world_facts'), value: 'world' },
      { label: language('workspace.memories.nav_experiences'), value: 'experience' },
      { label: language('workspace.memories.nav_observations'), value: 'observation' },
    ],
    col: 12,
  },
  {
    key: 'content',
    label: language('workspace.memories.content_label'),
    type: 'textarea',
    rows: 3,
    placeholder: language('workspace.memories.retain_placeholder'),
    required: true,
    col: 12,
  },
  {
    key: 'tags',
    label: language('workspace.memories.color_by_tags'),
    type: 'text',
    placeholder: language('workspace.memories.tags_placeholder'),
    col: 6,
  },
  {
    key: 'scope',
    label: language('workspace.memories.scope_label'),
    type: 'text',
    placeholder: 'architecture, project...',
    col: 6,
  },
  {
    key: 'context',
    label: language('workspace.memories.context_label'),
    type: 'text',
    placeholder: 'session or source context',
    col: 6,
  },
  {
    key: 'entities',
    label: language('workspace.memories.entities_label'),
    type: 'text',
    placeholder: 'Kancil, GoFiber, SQLite',
    col: 6,
  },
  {
    key: 'source_fact_ids',
    label: language('workspace.memories.source_fact_ids_label'),
    type: 'text',
    placeholder: 'e.g. 1, 2',
    hiddenFn: () => retainForm.kind !== 'observation',
    col: 12,
  },
])

const mentalModelFormFields = computed<DynamicFormField[]>(() => [
  {
    key: 'name',
    label: language('workspace.memories.model_name_placeholder'),
    type: 'text',
    placeholder: language('workspace.memories.model_name_placeholder'),
    required: true,
    col: 12,
  },
  {
    key: 'source_query',
    label: language('workspace.memories.model_query_placeholder'),
    type: 'text',
    placeholder: language('workspace.memories.model_query_placeholder'),
    col: 12,
  },
  {
    key: 'content',
    label: language('workspace.memories.content_label'),
    type: 'textarea',
    rows: 3,
    placeholder: language('workspace.memories.mental_models_subtitle'),
    col: 12,
  },
])

function updateBankField(key: string, val: unknown) {
  ;(bankForm as Record<string, unknown>)[key] = val
}

function updateRetainField(key: string, val: unknown) {
  ;(retainForm as Record<string, unknown>)[key] = val
}

function updateMentalModelField(key: string, val: unknown) {
  ;(modelForm as Record<string, unknown>)[key] = val
}

async function loadSectionData() {
  if (!activeBankId.value) return
  loading.value = true
  try {
    const kindParam = activeSection.value === 'mental-models' ? 'world' : activeSection.value
    const [graph, mm] = await Promise.all([
      memoryService.getGraph({
        bank_id: activeBankId.value,
        kind: kindParam,
        q: textFilter.value.trim() || undefined,
        tag: tagFilter.value.trim() || undefined,
        scope: activeSection.value === 'observation' ? scopeFilter.value || undefined : undefined,
        limit: 1000,
      }),
      activeSection.value === 'mental-models'
        ? memoryService.listMentalModels(activeBankId.value)
        : Promise.resolve(mentalModels.value),
    ])
    graphData.value = graph
    if (activeSection.value === 'mental-models') {
      mentalModels.value = mm
    }
  } finally {
    loading.value = false
  }
}

async function loadBanksAndData() {
  loading.value = true
  try {
    banks.value = await memoryService.listBanks()
    if (!activeBankId.value && banks.value[0]) {
      activeBankId.value = banks.value[0].id
    }
    await loadSectionData()
  } finally {
    loading.value = false
  }
}

async function handleSelectBank(id: number) {
  activeBankId.value = id
  scopeFilter.value = ''
  await loadSectionData()
}

function openRetainModal() {
  retainForm.kind = activeSection.value === 'mental-models' ? 'world' : activeSection.value
  retainForm.content = ''
  retainForm.context = ''
  retainForm.scope = ''
  retainForm.tags = ''
  retainForm.entities = ''
  retainForm.source_fact_ids = ''
  retainModalOpen.value = true
}

async function submitBankModal() {
  if (!bankForm.name.trim() || savingBank.value) return
  savingBank.value = true
  try {
    await memoryService.createBank({
      name: bankForm.name.trim(),
      description: bankForm.description.trim(),
      mission: bankForm.mission.trim(),
    })
    bankForm.name = ''
    bankForm.description = ''
    bankForm.mission = ''
    bankModalOpen.value = false
    await loadBanksAndData()
    const newest = banks.value[banks.value.length - 1]
    if (newest) activeBankId.value = newest.id
    await loadSectionData()
  } catch (err) {
    showToast(language('common.status.error'), err instanceof Error ? err.message : '')
  } finally {
    savingBank.value = false
  }
}

async function submitRetainModal() {
  if (!retainForm.content.trim() || !activeBankId.value || savingRetain.value) return
  savingRetain.value = true
  try {
    await memoryService.retain({
      bank_id: activeBankId.value,
      content: retainForm.content.trim(),
      kind: retainForm.kind,
      tags: retainForm.tags.trim(),
      context: retainForm.context.trim(),
      scope: retainForm.scope.trim(),
      entities: retainForm.entities.trim(),
      source_fact_ids: retainForm.source_fact_ids.trim(),
    })
    retainModalOpen.value = false
    await loadSectionData()
  } catch (err) {
    showToast(language('common.status.error'), err instanceof Error ? err.message : '')
  } finally {
    savingRetain.value = false
  }
}

async function submitMentalModelModal() {
  if (!modelForm.name.trim() || !activeBankId.value || savingMentalModel.value) return
  savingMentalModel.value = true
  try {
    await memoryService.createMentalModel({
      bank_id: activeBankId.value,
      name: modelForm.name.trim(),
      source_query: modelForm.source_query.trim(),
      content: modelForm.content.trim(),
    })
    modelForm.name = ''
    modelForm.source_query = ''
    modelForm.content = ''
    mentalModelModalOpen.value = false
    await loadSectionData()
  } catch (err) {
    showToast(language('common.status.error'), err instanceof Error ? err.message : '')
  } finally {
    savingMentalModel.value = false
  }
}

async function handleRefreshMentalModel(id: number) {
  await memoryService.refreshMentalModel(id)
  await loadSectionData()
}

function toggleLinkKind(type: LinkKind) {
  enabledLinks[type] = !enabledLinks[type]
}

function requestDeleteNode(node: MemoryGraphNode) {
  pendingDelete.value = {
    kind: 'memory',
    id: node.id,
    label: node.content.slice(0, 48),
  }
}

async function executeConfirmedDelete() {
  if (!pendingDelete.value) return
  const target = pendingDelete.value
  pendingDelete.value = null
  if (target.kind === 'memory') {
    await memoryService.deleteMemory(target.id)
  } else {
    await memoryService.deleteMentalModel(target.id)
  }
  await loadSectionData()
}

function formatDate(raw: string): string {
  if (!raw) return '-'
  const d = new Date(raw)
  return Number.isNaN(d.getTime()) ? raw.slice(0, 10) : d.toISOString().slice(0, 10)
}

watch(activeSection, () => {
  scopeFilter.value = ''
  void loadSectionData()
})

watch(scopeFilter, () => {
  if (activeSection.value === 'observation') {
    void loadSectionData()
  }
})

onMounted(() => {
  void loadBanksAndData()
})
</script>

<template>
  <WorkspaceLayout :top-title="language('workspace.memories.title')">
    <div class="flex min-h-0 flex-1 overflow-hidden">
      <!-- Hindsight Left Sub-Sidebar: BANKS + 4 Fixed Sections -->
      <aside
        class="w-56 shrink-0 border-e border-slate-200/90 bg-[#f8fafc] p-3 dark:border-slate-800/80 dark:bg-[#0b1120]"
      >
        <div class="mb-2 flex items-center justify-between px-2">
          <p class="text-[11px] font-bold tracking-wider text-slate-400 uppercase dark:text-slate-500">
            {{ language('workspace.memories.banks_heading') }}
          </p>
          <button
            type="button"
            :title="language('workspace.memories.create_bank')"
            class="rounded-lg p-1 text-slate-500 transition hover:bg-slate-200/70 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100"
            @click="bankModalOpen = true"
          >
            <Plus class="size-3.5" />
          </button>
        </div>

        <div class="mb-3 px-1">
          <select
            :value="activeBankId"
            class="w-full rounded-xl border border-slate-200 bg-white px-2.5 py-2 text-xs font-semibold text-slate-700 outline-none focus:border-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200"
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
            class="flex w-full items-center justify-between gap-2 rounded-xl px-3 py-2 text-start text-xs font-semibold transition"
            :class="
              activeSection === 'world'
                ? 'border-s-2 border-[#1d63dc] bg-sky-100/80 text-[#1d63dc] dark:border-sky-400 dark:bg-slate-800/90 dark:text-sky-300'
                : 'border-s-2 border-transparent text-slate-600 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70'
            "
            @click="activeSection = 'world'"
          >
            <span class="flex items-center gap-2">
              <GlobeIcon class="size-4 shrink-0" />
              <span>{{ language('workspace.memories.nav_world_facts') }}</span>
            </span>
            <span class="font-mono text-[10px] text-slate-400">{{ graphData.counts.world }}</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center justify-between gap-2 rounded-xl px-3 py-2 text-start text-xs font-semibold transition"
            :class="
              activeSection === 'experience'
                ? 'border-s-2 border-[#1d63dc] bg-sky-100/80 text-[#1d63dc] dark:border-sky-400 dark:bg-slate-800/90 dark:text-sky-300'
                : 'border-s-2 border-transparent text-slate-600 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70'
            "
            @click="activeSection = 'experience'"
          >
            <span class="flex items-center gap-2">
              <ExperienceIcon class="size-4 shrink-0" />
              <span>{{ language('workspace.memories.nav_experiences') }}</span>
            </span>
            <span class="font-mono text-[10px] text-slate-400">{{ graphData.counts.experience }}</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center justify-between gap-2 rounded-xl px-3 py-2 text-start text-xs font-semibold transition"
            :class="
              activeSection === 'observation'
                ? 'border-s-2 border-[#1d63dc] bg-sky-100/80 text-[#1d63dc] dark:border-sky-400 dark:bg-slate-800/90 dark:text-sky-300'
                : 'border-s-2 border-transparent text-slate-600 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70'
            "
            @click="activeSection = 'observation'"
          >
            <span class="flex items-center gap-2">
              <EyeIcon class="size-4 shrink-0" />
              <span>{{ language('workspace.memories.nav_observations') }}</span>
            </span>
            <span class="font-mono text-[10px] text-slate-400">{{ graphData.counts.observation }}</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center justify-between gap-2 rounded-xl px-3 py-2 text-start text-xs font-semibold transition"
            :class="
              activeSection === 'mental-models'
                ? 'border-s-2 border-[#1d63dc] bg-sky-100/80 text-[#1d63dc] dark:border-sky-400 dark:bg-slate-800/90 dark:text-sky-300'
                : 'border-s-2 border-transparent text-slate-600 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70'
            "
            @click="activeSection = 'mental-models'"
          >
            <span class="flex items-center gap-2">
              <ModelsIcon class="size-4 shrink-0" />
              <span>{{ language('workspace.memories.nav_mental_models') }}</span>
            </span>
            <span class="font-mono text-[10px] text-slate-400">{{ graphData.counts.mental_models }}</span>
          </button>
        </div>
      </aside>

      <!-- Main Hindsight Workspace Area -->
      <main class="flex-1 overflow-y-auto px-6 py-5">
        <div class="mx-auto max-w-6xl space-y-4">
          <!-- WORLD FACTS / EXPERIENCES / OBSERVATIONS -->
          <template v-if="isFactSection">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <p class="text-xs text-slate-500 dark:text-slate-400">
                {{ activeSubtitle }}
              </p>
              <button
                type="button"
                class="inline-flex items-center gap-1.5 rounded-xl bg-[#1d63dc] px-3.5 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc]"
                @click="openRetainModal"
              >
                <Plus class="size-3.5" />
                <span>{{ language('workspace.memories.retain_button') }}</span>
              </button>
            </div>

            <!-- Filter Bar -->
            <div class="flex flex-wrap items-center gap-2.5">
              <div class="flex min-w-[240px] flex-1 items-center gap-2 rounded-xl border border-slate-200 bg-white px-3 py-2 dark:border-slate-800 dark:bg-slate-900">
                <Search class="size-4 shrink-0 text-slate-400" />
                <input
                  v-model="textFilter"
                  type="text"
                  :placeholder="language('workspace.memories.filter_text_placeholder')"
                  class="w-full bg-transparent text-xs text-slate-800 outline-none placeholder:text-slate-400 dark:text-slate-100"
                  @keydown.enter="loadSectionData"
                  @input="!textFilter && loadSectionData()"
                />
              </div>

              <div class="flex w-56 items-center gap-2 rounded-xl border border-slate-200 bg-white px-3 py-2 dark:border-slate-800 dark:bg-slate-900">
                <TagIcon class="size-4 shrink-0 text-slate-400" />
                <input
                  v-model="tagFilter"
                  type="text"
                  :placeholder="language('workspace.memories.filter_tag_placeholder')"
                  class="w-full bg-transparent text-xs text-slate-800 outline-none placeholder:text-slate-400 dark:text-slate-100"
                  @keydown.enter="loadSectionData"
                  @input="!tagFilter && loadSectionData()"
                />
              </div>

              <select
                v-if="activeSection === 'observation'"
                v-model="scopeFilter"
                class="rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs font-medium text-slate-700 outline-none dark:border-slate-800 dark:bg-slate-900 dark:text-slate-200"
              >
                <option value="">{{ language('workspace.memories.all_scopes') }}</option>
                <option v-for="sc in graphData.scopes" :key="sc" :value="sc">
                  {{ sc }}
                </option>
              </select>
            </div>

            <!-- Totals + Constellation / Table / Timeline View Switcher -->
            <div class="flex flex-wrap items-center justify-between gap-3">
              <p class="text-xs text-slate-500 dark:text-slate-400">
                {{
                  graphData.nodes.length < graphData.total_count
                    ? language('workspace.memories.showing_of_total', {
                        visible: graphData.nodes.length,
                        total: graphData.total_count,
                      })
                    : language('workspace.memories.total_memories', {
                        count: graphData.total_count,
                      })
                }}
              </p>

              <div class="inline-flex items-center rounded-xl border border-slate-200 bg-[#f8fafc] p-1 dark:border-slate-800 dark:bg-slate-900">
                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-semibold transition"
                  :class="
                    viewMode === 'constellation'
                      ? 'bg-white text-slate-900 shadow-xs dark:bg-slate-800 dark:text-white'
                      : 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'
                  "
                  @click="viewMode = 'constellation'"
                >
                  <ConstellationIcon class="size-3.5" />
                  <span>{{ language('workspace.memories.view_constellation') }}</span>
                </button>

                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-semibold transition"
                  :class="
                    viewMode === 'table'
                      ? 'bg-white text-slate-900 shadow-xs dark:bg-slate-800 dark:text-white'
                      : 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'
                  "
                  @click="viewMode = 'table'"
                >
                  <TableIcon class="size-3.5" />
                  <span>{{ language('workspace.memories.view_table') }}</span>
                </button>

                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-semibold transition"
                  :class="
                    viewMode === 'timeline'
                      ? 'bg-white text-slate-900 shadow-xs dark:bg-slate-800 dark:text-white'
                      : 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'
                  "
                  @click="viewMode = 'timeline'"
                >
                  <TimelineIcon class="size-3.5" />
                  <span>{{ language('workspace.memories.view_timeline') }}</span>
                </button>
              </div>
            </div>

            <!-- Constellation Graph Controls Bar -->
            <div
              v-if="viewMode === 'constellation'"
              class="flex flex-wrap items-center gap-4 text-xs text-slate-600 dark:text-slate-300"
            >
              <div v-if="activeSection === 'observation'" class="flex items-center gap-2">
                <TagIcon class="size-3.5 text-slate-400" />
                <span>{{ language('workspace.memories.group_by_scope') }}</span>
                <DynamicSwitch
                  :model-value="groupByScope"
                  :title="language('workspace.memories.group_by_scope')"
                  @toggle="groupByScope = !groupByScope"
                />
              </div>

              <div class="flex items-center gap-2">
                <span class="text-slate-500 dark:text-slate-400">
                  {{ language('workspace.memories.color_by_label') }}
                </span>
                <select
                  v-model="colorBy"
                  class="rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-xs font-medium text-slate-700 outline-none dark:border-slate-800 dark:bg-slate-900 dark:text-slate-200"
                >
                  <option value="mentioned">{{ language('workspace.memories.color_by_mentioned') }}</option>
                  <option value="occurred">{{ language('workspace.memories.color_by_occurred') }}</option>
                  <option value="tags">{{ language('workspace.memories.color_by_tags') }}</option>
                </select>
              </div>

              <div class="flex flex-wrap items-center gap-3">
                <span class="text-slate-500 dark:text-slate-400">
                  {{ language('workspace.memories.link_types_label') }}
                </span>
                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 text-xs transition"
                  :class="enabledLinks.semantic ? '' : 'opacity-40 line-through'"
                  @click="toggleLinkKind('semantic')"
                >
                  <span class="size-2 rounded-full bg-[#3b82f6]" />
                  <span>{{ language('workspace.memories.link_semantic') }}</span>
                </button>
                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 text-xs transition"
                  :class="enabledLinks.temporal ? '' : 'opacity-40 line-through'"
                  @click="toggleLinkKind('temporal')"
                >
                  <span class="size-2 rounded-full bg-[#14b8a6]" />
                  <span>{{ language('workspace.memories.link_temporal') }}</span>
                </button>
                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 text-xs transition"
                  :class="enabledLinks.entity ? '' : 'opacity-40 line-through'"
                  @click="toggleLinkKind('entity')"
                >
                  <span class="size-2 rounded-full bg-[#f59e0b]" />
                  <span>{{ language('workspace.memories.link_entity') }}</span>
                </button>
                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 text-xs transition"
                  :class="enabledLinks.causal ? '' : 'opacity-40 line-through'"
                  @click="toggleLinkKind('causal')"
                >
                  <span class="size-2 rounded-full bg-[#a855f7]" />
                  <span>{{ language('workspace.memories.link_causal') }}</span>
                </button>
              </div>
            </div>

            <!-- View 1: Hindsight Force-Directed Constellation -->
            <template v-if="viewMode === 'constellation'">
              <MemoryConstellation
                v-if="graphData.nodes.length"
                :nodes="graphData.nodes"
                :links="graphData.links"
                :total-count="graphData.total_count"
                :kind="activeFactKind"
                :color-by="colorBy"
                :group-by-scope="groupByScope && activeSection === 'observation'"
                :date-range="graphData.date_range"
                :enabled-links="enabledLinks"
                @toggle-link="toggleLinkKind"
                @delete-node="requestDeleteNode"
              />
              <div
                v-else
                class="flex flex-col items-center justify-center gap-3 rounded-2xl border border-dashed border-slate-300/90 bg-[#f8fafc] p-10 text-center dark:border-slate-800 dark:bg-slate-900/50"
              >
                <p class="max-w-sm text-xs text-slate-500 dark:text-slate-400">
                  {{ language('workspace.memories.empty') }}
                </p>
                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 rounded-xl bg-[#1d63dc] px-3.5 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc]"
                  @click="openRetainModal"
                >
                  <Plus class="size-3.5" />
                  <span>{{ language('workspace.memories.retain_button') }}</span>
                </button>
              </div>
            </template>

            <!-- View 2: Structured Table -->
            <div
              v-else-if="viewMode === 'table'"
              class="overflow-hidden rounded-2xl border border-slate-200/90 bg-[#f8fafc] dark:border-slate-800 dark:bg-slate-900/75"
            >
              <table v-if="graphData.nodes.length" class="w-full border-collapse text-start text-xs">
                <thead class="border-b border-slate-200 bg-slate-100/70 text-[11px] font-bold text-slate-500 uppercase dark:border-slate-800 dark:bg-slate-900 dark:text-slate-400">
                  <tr>
                    <th class="px-5 py-3 text-start">{{ language('workspace.memories.table_col_content') }}</th>
                    <th class="px-4 py-3 text-start">{{ language('workspace.memories.table_col_context') }}</th>
                    <th class="px-4 py-3 text-start">{{ language('workspace.memories.table_col_tags') }}</th>
                    <th class="px-4 py-3 text-start">{{ language('workspace.memories.table_col_date') }}</th>
                    <th class="px-4 py-3 text-end">{{ language('workspace.memories.table_col_actions') }}</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-slate-200/80 dark:divide-slate-800">
                  <tr
                    v-for="node in graphData.nodes"
                    :key="node.id"
                    class="transition hover:bg-white/60 dark:hover:bg-slate-800/40"
                  >
                    <td class="max-w-md px-5 py-3.5 leading-relaxed text-slate-800 dark:text-slate-100">
                      {{ node.content }}
                    </td>
                    <td class="px-4 py-3.5 text-slate-500 dark:text-slate-400">
                      <span v-if="node.scope" class="rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] dark:border-slate-700 dark:bg-slate-800">
                        {{ node.scope }}
                      </span>
                      <span v-if="node.context" class="ms-1 text-[11px]">{{ node.context }}</span>
                    </td>
                    <td class="px-4 py-3.5 font-mono text-[11px] text-slate-500 dark:text-slate-400">
                      {{ [...node.tags, ...node.entities].slice(0, 5).join(', ') || '-' }}
                    </td>
                    <td class="px-4 py-3.5 font-mono text-[11px] whitespace-nowrap text-slate-500 dark:text-slate-400">
                      {{ formatDate(node.occurred_at) }}
                    </td>
                    <td class="px-4 py-3.5 text-end">
                      <button
                        type="button"
                        :title="language('common.action.delete')"
                        class="rounded-lg p-1.5 text-slate-400 transition hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40 dark:hover:text-red-400"
                        @click="requestDeleteNode(node)"
                      >
                        <Trash2 class="size-3.5" />
                      </button>
                    </td>
                  </tr>
                </tbody>
              </table>
              <div v-else class="p-10 text-center text-xs text-slate-500 dark:text-slate-400">
                {{ language('workspace.memories.empty') }}
              </div>
            </div>

            <!-- View 3: Chronological Timeline -->
            <div v-else class="space-y-3">
              <div
                v-for="node in timelineNodes"
                :key="node.id"
                class="flex items-start justify-between gap-4 rounded-2xl border border-slate-200/90 bg-[#f8fafc] px-5 py-4 dark:border-slate-800 dark:bg-slate-900/75"
              >
                <div class="min-w-0 flex-1 space-y-1.5">
                  <div class="flex flex-wrap items-center gap-2 font-mono text-[11px] text-slate-400">
                    <span>{{ formatDate(node.occurred_at) }}</span>
                    <span
                      v-if="node.scope"
                      class="rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 text-[10px] text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
                    >
                      {{ node.scope }}
                    </span>
                    <span v-if="node.tags.length">· {{ node.tags.join(', ') }}</span>
                  </div>
                  <p class="text-xs leading-relaxed text-slate-800 dark:text-slate-100">
                    {{ node.content }}
                  </p>
                  <p v-if="node.entities.length" class="font-mono text-[10px] text-slate-500 dark:text-slate-400">
                    {{ language('workspace.memories.link_entity') }}: {{ node.entities.join(', ') }}
                  </p>
                </div>
                <button
                  type="button"
                  :title="language('common.action.delete')"
                  class="rounded-lg p-1.5 text-slate-400 transition hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40 dark:hover:text-red-400"
                  @click="requestDeleteNode(node)"
                >
                  <Trash2 class="size-3.5" />
                </button>
              </div>

              <div
                v-if="!timelineNodes.length"
                class="rounded-2xl border border-dashed border-slate-300/90 bg-[#f8fafc] p-10 text-center text-xs text-slate-500 dark:border-slate-800 dark:bg-slate-900/50 dark:text-slate-400"
              >
                {{ language('workspace.memories.empty') }}
              </div>
            </div>
          </template>

          <!-- MENTAL MODELS -->
          <template v-else>
            <div class="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h1 class="text-lg font-extrabold tracking-tight text-slate-800 dark:text-slate-100">
                  {{ language('workspace.memories.nav_mental_models') }}
                </h1>
                <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                  {{ language('workspace.memories.mental_models_subtitle') }}
                </p>
              </div>
              <button
                type="button"
                class="inline-flex items-center gap-1.5 rounded-xl bg-[#1d63dc] px-3.5 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc]"
                @click="mentalModelModalOpen = true"
              >
                <Plus class="size-3.5" />
                <span>{{ language('workspace.memories.create_mental_model') }}</span>
              </button>
            </div>

            <div v-if="mentalModels.length" class="space-y-3">
              <div
                v-for="mm in mentalModels"
                :key="mm.id"
                class="rounded-2xl border border-slate-200/90 bg-[#f8fafc] p-5 dark:border-slate-800 dark:bg-slate-900/75"
              >
                <div class="flex items-start justify-between gap-3">
                  <div>
                    <h3 class="text-xs font-bold text-slate-800 dark:text-slate-100">
                      {{ mm.name }}
                    </h3>
                    <p v-if="mm.source_query" class="mt-0.5 font-mono text-[10px] text-slate-400">
                      {{ mm.source_query }}
                    </p>
                  </div>
                  <div class="flex items-center gap-1.5">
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
                  class="mt-3 whitespace-pre-wrap font-sans text-xs leading-relaxed text-slate-600 dark:text-slate-300"
                >{{ mm.content }}</pre>
              </div>
            </div>

            <div
              v-else
              class="rounded-2xl border border-dashed border-slate-300/90 bg-[#f8fafc] p-10 text-center text-xs text-slate-500 dark:border-slate-800 dark:bg-slate-900/50 dark:text-slate-400"
            >
              {{ language('workspace.memories.empty') }}
            </div>
          </template>
        </div>
      </main>
    </div>

    <!-- Create Bank Modal (DynamicForm) -->
    <Teleport to="body">
      <div
        v-if="bankModalOpen"
        class="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 p-4"
      >
        <form
          class="w-full max-w-md space-y-4 rounded-2xl border border-slate-200 bg-[#f8fafc] p-5 shadow-xl dark:border-slate-800 dark:bg-[#0b1120]"
          @submit.prevent="submitBankModal"
        >
          <h3 class="text-sm font-extrabold text-slate-800 dark:text-slate-100">
            {{ language('workspace.memories.create_bank') }}
          </h3>
          <DynamicForm
            :fields="bankFormFields"
            :form-data="bankForm"
            :on-change="updateBankField"
          />
          <div class="flex justify-end gap-2">
            <button
              type="button"
              class="rounded-xl border border-slate-300 px-3 py-1.5 text-xs font-semibold text-slate-600 dark:border-slate-700 dark:text-slate-300"
              @click="bankModalOpen = false"
            >
              {{ language('common.action.cancel') }}
            </button>
            <button
              type="submit"
              :disabled="savingBank || !bankForm.name.trim()"
              class="rounded-xl bg-[#1d63dc] px-4 py-1.5 text-xs font-bold text-white disabled:opacity-50"
            >
              {{ language('common.action.save') }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>

    <!-- Retain Memory Modal (DynamicForm) -->
    <Teleport to="body">
      <div
        v-if="retainModalOpen"
        class="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 p-4"
      >
        <form
          class="w-full max-w-lg space-y-4 rounded-2xl border border-slate-200 bg-[#f8fafc] p-5 shadow-xl dark:border-slate-800 dark:bg-[#0b1120]"
          @submit.prevent="submitRetainModal"
        >
          <h3 class="text-sm font-extrabold text-slate-800 dark:text-slate-100">
            {{ language('workspace.memories.retain_modal_title') }}
          </h3>
          <DynamicForm
            :fields="retainFormFields"
            :form-data="retainForm"
            :on-change="updateRetainField"
          />
          <div class="flex justify-end gap-2">
            <button
              type="button"
              class="rounded-xl border border-slate-300 px-3 py-1.5 text-xs font-semibold text-slate-600 dark:border-slate-700 dark:text-slate-300"
              @click="retainModalOpen = false"
            >
              {{ language('common.action.cancel') }}
            </button>
            <button
              type="submit"
              :disabled="savingRetain || !retainForm.content.trim()"
              class="rounded-xl bg-[#1d63dc] px-4 py-1.5 text-xs font-bold text-white disabled:opacity-50"
            >
              {{ language('workspace.memories.retain_button') }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>

    <!-- Create Mental Model Modal (DynamicForm) -->
    <Teleport to="body">
      <div
        v-if="mentalModelModalOpen"
        class="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 p-4"
      >
        <form
          class="w-full max-w-md space-y-4 rounded-2xl border border-slate-200 bg-[#f8fafc] p-5 shadow-xl dark:border-slate-800 dark:bg-[#0b1120]"
          @submit.prevent="submitMentalModelModal"
        >
          <h3 class="text-sm font-extrabold text-slate-800 dark:text-slate-100">
            {{ language('workspace.memories.create_mental_model') }}
          </h3>
          <DynamicForm
            :fields="mentalModelFormFields"
            :form-data="modelForm"
            :on-change="updateMentalModelField"
          />
          <div class="flex justify-end gap-2">
            <button
              type="button"
              class="rounded-xl border border-slate-300 px-3 py-1.5 text-xs font-semibold text-slate-600 dark:border-slate-700 dark:text-slate-300"
              @click="mentalModelModalOpen = false"
            >
              {{ language('common.action.cancel') }}
            </button>
            <button
              type="submit"
              :disabled="savingMentalModel || !modelForm.name.trim()"
              class="rounded-xl bg-[#1d63dc] px-4 py-1.5 text-xs font-bold text-white disabled:opacity-50"
            >
              {{ language('common.action.save') }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>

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
