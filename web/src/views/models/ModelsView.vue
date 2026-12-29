<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  HiOutlineArrowDown as ArrowDown,
  HiOutlineArrowUp as ArrowUp,
  HiOutlineChevronRight as ChevronRight,
  HiOutlineCog6Tooth as Cog,
  HiOutlineCpuChip as CpuIcon,
  HiOutlinePencilSquare as EditIcon,
  HiOutlinePlus as Plus,
  HiOutlineServerStack as ServerStack,
  HiOutlineSparkles as Sparkles,
  HiOutlineTrash as Trash,
} from 'vue-icons-plus/hi2'
import { RiPlugLine as PlugZap, RiRouteLine as RouteIcon } from 'vue-icons-plus/ri'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import WorkspaceLayout from '@/components/layout/WorkspaceLayout.vue'
import DynamicForm from '@/components/pkg/DynamicForm.vue'
import { DynamicSwitch } from '@/components/pkg/dynamic'
import type { DynamicFormField } from '@/components/pkg/dynamic/types'
import {
  modelsService,
  type ModelRouter,
  type ModelRouterEntry,
  type ProviderConfig,
} from '@/services/models.service'
import { setupService } from '@/services/setup.service'
import { useLanguageStore } from '@/stores/languageStore'
import { useToastStore } from '@/stores/toastStore'
import {
  getSupportedEffortLevels,
  PROVIDERS,
  type EffortLevel,
} from '@/utils/providersCatalog'

type ModelsSubTab = 'providers' | 'routers' | 'setting' | null

const route = useRoute()
const router = useRouter()
const languageStore = useLanguageStore()
const { language } = languageStore
const { showToast } = useToastStore()

const activeSubTab = computed<ModelsSubTab>(() => {
  if (route.path === '/model/providers') return 'providers'
  if (route.path === '/model/routers') return 'routers'
  if (route.path === '/model/setting') return 'setting'
  return null
})

function openSubSection(tab: Exclude<ModelsSubTab, null>) {
  void router.push(`/model/${tab}`)
}

const loading = ref(false)

// Providers (Multi-account) state
const configuredProviders = ref<ProviderConfig[]>([])
const selectedProviderType = ref<string>('')
const accountModalOpen = ref(false)
const savingAccount = ref(false)
const testingModalAccount = ref(false)
const modalTestStatus = ref<'idle' | 'success' | 'error'>('idle')
const modalTestMessage = ref('')
const testingAccountId = ref<number | null>(null)
const accountTestStatus = reactive<Record<number, 'success' | 'error'>>({})
const togglingAccountId = ref<number | null>(null)
const pendingDeleteAccount = ref<ProviderConfig | null>(null)

const accountForm = reactive<{
  id: number
  label: string
  api_key: string
  base_url: string
  is_active: boolean
}>({
  id: 0,
  label: '',
  api_key: '',
  base_url: '',
  is_active: true,
})

const selectedProviderMeta = computed(
  () => PROVIDERS.find((p) => p.id === selectedProviderType.value) ?? null,
)

const accountsForSelectedProvider = computed(() =>
  configuredProviders.value.filter((p) => p.provider_type === selectedProviderType.value),
)

const activeProvidersList = computed(() =>
  configuredProviders.value.filter((p) => p.is_active),
)

const accountFormFields = computed<DynamicFormField[]>(() => [
  {
    key: 'label',
    label: language('workspace.models.account_name_label'),
    type: 'text',
    placeholder: language('workspace.models.account_name_placeholder'),
    required: true,
    col: 12,
  },
  {
    key: 'api_key',
    label: language('workspace.models.api_key_label'),
    type: 'password',
    placeholder: language('workspace.models.api_key_placeholder'),
    required: accountForm.id === 0,
    hiddenFn: () => accountForm.id > 0,
    col: 12,
  },
  {
    key: 'base_url',
    label: language('workspace.models.base_url_label'),
    type: 'url',
    placeholder: 'http://localhost:11434/v1',
    hiddenFn: () => accountForm.id > 0 || !selectedProviderMeta.value?.needsBaseUrl,
    col: 12,
  },
])

function updateAccountField(key: string, val: unknown) {
  ;(accountForm as Record<string, unknown>)[key] = val
  if (key === 'api_key' || key === 'base_url') {
    modalTestStatus.value = 'idle'
    modalTestMessage.value = ''
  }
}

function openAddAccountModal() {
  accountForm.id = 0
  accountForm.label = ''
  accountForm.api_key = ''
  accountForm.base_url = ''
  accountForm.is_active = true
  modalTestStatus.value = 'idle'
  modalTestMessage.value = ''
  accountModalOpen.value = true
}

function openEditAccountModal(acc: ProviderConfig) {
  accountForm.id = acc.id
  accountForm.label = acc.label
  accountForm.api_key = ''
  accountForm.base_url = acc.base_url || ''
  accountForm.is_active = acc.is_active
  modalTestStatus.value = 'idle'
  modalTestMessage.value = ''
  accountModalOpen.value = true
}

async function testModalAccountConnection() {
  if (testingModalAccount.value) return
  if (!accountForm.api_key.trim() && !selectedProviderMeta.value?.needsBaseUrl) return
  testingModalAccount.value = true
  modalTestStatus.value = 'idle'
  modalTestMessage.value = ''
  try {
    const res = await modelsService.testDraftProvider({
      provider_type: selectedProviderType.value,
      api_key: accountForm.api_key.trim(),
      base_url: accountForm.base_url.trim(),
    })
    modalTestStatus.value = res.connected ? 'success' : 'error'
    modalTestMessage.value = res.connected
      ? res.reply || language('workspace.models.connection_ok')
      : res.error || language('workspace.models.connection_failed')
  } catch (err) {
    modalTestStatus.value = 'error'
    modalTestMessage.value =
      err instanceof Error ? err.message : language('workspace.models.connection_failed')
  } finally {
    testingModalAccount.value = false
  }
}

async function saveAccountConfig() {
  if (!accountForm.label.trim()) return
  if (accountForm.id === 0 && !accountForm.api_key.trim()) return
  savingAccount.value = true
  try {
    const saved = await modelsService.saveProvider({
      id: accountForm.id || undefined,
      provider_type: selectedProviderType.value,
      label: accountForm.label.trim(),
      api_key: accountForm.api_key,
      base_url: accountForm.base_url.trim(),
      is_active: accountForm.is_active,
    })
    const idx = configuredProviders.value.findIndex((p) => p.id === saved.id)
    if (idx >= 0) {
      configuredProviders.value[idx] = saved
    } else {
      configuredProviders.value.push(saved)
    }
    if (modalTestStatus.value === 'success') {
      accountTestStatus[saved.id] = 'success'
    }
    accountModalOpen.value = false
    showToast(language('workspace.models.provider_saved'), saved.label)
  } catch (err) {
    showToast(
      language('common.status.error'),
      err instanceof Error ? err.message : language('common.status.error'),
    )
  } finally {
    savingAccount.value = false
  }
}

async function toggleAccountActive(acc: ProviderConfig) {
  togglingAccountId.value = acc.id
  try {
    const saved = await modelsService.saveProvider({
      id: acc.id,
      provider_type: acc.provider_type,
      label: acc.label,
      base_url: acc.base_url,
      is_active: !acc.is_active,
    })
    const idx = configuredProviders.value.findIndex((p) => p.id === saved.id)
    if (idx >= 0) configuredProviders.value[idx] = saved
  } catch (err) {
    showToast(
      language('common.status.error'),
      err instanceof Error ? err.message : '',
    )
  } finally {
    togglingAccountId.value = null
  }
}

async function testAccount(acc: ProviderConfig) {
  testingAccountId.value = acc.id
  delete accountTestStatus[acc.id]
  try {
    const res = await modelsService.testProvider(acc.id)
    accountTestStatus[acc.id] = res.connected ? 'success' : 'error'
    showToast(
      res.connected
        ? language('workspace.models.connection_ok')
        : language('workspace.models.connection_failed'),
      res.reply || res.error || '',
    )
  } catch (err) {
    accountTestStatus[acc.id] = 'error'
    showToast(
      language('workspace.models.connection_failed'),
      err instanceof Error ? err.message : '',
    )
  } finally {
    testingAccountId.value = null
  }
}

async function confirmDeleteAccount() {
  if (!pendingDeleteAccount.value) return
  const target = pendingDeleteAccount.value
  pendingDeleteAccount.value = null
  try {
    await modelsService.deleteProvider(target.id)
    configuredProviders.value = configuredProviders.value.filter((p) => p.id !== target.id)
  } catch (err) {
    showToast(
      language('common.status.error'),
      err instanceof Error ? err.message : '',
    )
  }
}

// Routers state
const routers = ref<ModelRouter[]>([])
const selectedRouterId = ref<string>('')
const routerModalOpen = ref(false)
const routerModalMode = ref<'create' | 'edit'>('create')
const routerModalForm = reactive({
  name: '',
  system_prompt: '',
})
const savingRouter = ref(false)
const generatingRouterName = ref(false)
const improvingRouterPrompt = ref(false)
const lastImprovedRouterPrompt = ref('')
const lastImprovedRouterName = ref('')
const routerModalError = ref('')

const fallbackModalOpen = ref(false)
const savingFallback = ref(false)
const fallbackForm = reactive<{
  fallback_mode: 'error' | 'router' | 'orchestrator'
  fallback_router_id: string
}>({
  fallback_mode: 'error',
  fallback_router_id: '',
})

const addEntryOpen = ref(false)
const addEntryForm = reactive<{
  provider_id: number
  provider_type: string
  model_name: string
  effort_level: EffortLevel
}>({
  provider_id: 0,
  provider_type: '',
  model_name: '',
  effort_level: 'medium',
})
const addEntryModels = ref<string[]>([])
const loadingAddEntryModels = ref(false)
const pendingDeleteRouter = ref<ModelRouter | null>(null)
const pendingDeleteEntry = ref<ModelRouterEntry | null>(null)

const selectedRouter = computed(
  () => routers.value.find((r) => r.id === selectedRouterId.value) ?? null,
)

const addEntryEffortOptions = computed(() =>
  getSupportedEffortLevels(addEntryForm.provider_type, addEntryForm.model_name),
)

const isRouterAIBusy = computed(
  () => generatingRouterName.value || improvingRouterPrompt.value,
)

const routerPromptNonSpaceLen = computed(
  () => routerModalForm.system_prompt.replace(/\s+/g, '').length,
)

const routerPromptCharLen = computed(
  () => routerModalForm.system_prompt.length,
)

const routerHasName = computed(
  () => routerModalForm.name.trim().length > 0,
)

const isRouterImproveUnchanged = computed(
  () =>
    Boolean(lastImprovedRouterPrompt.value) &&
    routerModalForm.system_prompt.trim() === lastImprovedRouterPrompt.value.trim() &&
    routerModalForm.name.trim() === lastImprovedRouterName.value.trim(),
)

const canImproveRouterPrompt = computed(
  () =>
    !isRouterAIBusy.value &&
    (routerHasName.value || routerPromptNonSpaceLen.value >= 10) &&
    !isRouterImproveUnchanged.value,
)

async function handleGenerateRouterName() {
  if (isRouterAIBusy.value) return
  generatingRouterName.value = true
  routerModalError.value = ''
  try {
    const name = await modelsService.generateRouterName({
      name: routerModalForm.name.trim(),
      system_prompt: routerModalForm.system_prompt.trim(),
      language: languageStore.languageCode,
      existing_names: routers.value.map((r) => r.name),
    })
    if (name) {
      routerModalForm.name = name
    }
  } catch (err) {
    routerModalError.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    generatingRouterName.value = false
  }
}

async function handleImproveRouterPrompt() {
  if (!canImproveRouterPrompt.value) {
    return
  }
  improvingRouterPrompt.value = true
  routerModalError.value = ''
  try {
    const improved = await modelsService.improveRouterPrompt({
      name: routerModalForm.name.trim(),
      system_prompt: routerModalForm.system_prompt.trim(),
      language: languageStore.languageCode,
    })
    const trimmedImproved = improved?.trim() ?? ''
    if (!trimmedImproved || trimmedImproved === routerModalForm.system_prompt.trim()) {
      routerModalError.value = language('common.status.error')
      return
    }
    routerModalForm.system_prompt = trimmedImproved
    lastImprovedRouterPrompt.value = trimmedImproved
    lastImprovedRouterName.value = routerModalForm.name.trim()
  } catch (err) {
    routerModalError.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    improvingRouterPrompt.value = false
  }
}

const routerModalFields = computed<DynamicFormField[]>(() => [
  {
    key: 'name',
    label: language('workspace.models.router_name_label'),
    type: 'text',
    placeholder: language('workspace.models.router_name_placeholder'),
    required: true,
    disabled: isRouterAIBusy.value,
    sparkleLoading: generatingRouterName.value,
    actionButton: {
      title: language('onboarding.persona.button.generate_name'),
      disabled: isRouterAIBusy.value,
      loading: generatingRouterName.value,
      onClick: handleGenerateRouterName,
    },
    col: 12,
  },
  {
    key: 'system_prompt',
    label: language('workspace.models.router_prompt_label'),
    type: 'textarea',
    rows: 4,
    maxLength: 500,
    placeholder: language('workspace.models.router_prompt_placeholder'),
    disabled: isRouterAIBusy.value,
    sparkleLoading: improvingRouterPrompt.value,
    hintText: language('workspace.models.router_prompt_hint', {
      count: routerPromptCharLen.value,
    }),
    actionButton: {
      label: language('onboarding.persona.button.improve'),
      disabled: !canImproveRouterPrompt.value,
      loading: improvingRouterPrompt.value,
      onClick: handleImproveRouterPrompt,
    },
    col: 12,
  },
])

const otherRoutersOptions = computed(() =>
  routers.value
    .filter((r) => r.id !== selectedRouterId.value)
    .map((r) => ({ label: r.name, value: r.id })),
)

const fallbackModalFields = computed<DynamicFormField[]>(() => [
  {
    key: 'fallback_mode',
    label: language('workspace.models.fallback_mode_label'),
    type: 'select',
    selectOptions: [
      { label: language('workspace.models.fallback_error'), value: 'error' },
      { label: language('workspace.models.fallback_router'), value: 'router' },
      { label: language('workspace.models.fallback_orchestrator'), value: 'orchestrator' },
    ],
    col: 12,
  },
  {
    key: 'fallback_router_id',
    label: language('workspace.models.fallback_target_router_label'),
    type: 'select',
    selectOptions: otherRoutersOptions.value,
    hiddenFn: (fd) => fd.fallback_mode !== 'router',
    col: 12,
  },
])

const activeAccountSelectOptions = computed(() =>
  activeProvidersList.value.map((p) => {
    const meta = PROVIDERS.find((m) => m.id === p.provider_type)
    const providerName = meta?.label ?? p.provider_type
    return {
      label: p.label ? `${p.label} (${providerName})` : providerName,
      value: p.id,
    }
  }),
)

const addEntryFields = computed<DynamicFormField[]>(() => [
  {
    key: 'provider_id',
    label: language('workspace.models.select_provider'),
    type: 'select',
    selectOptions: activeAccountSelectOptions.value,
    onFieldChange: (val) => {
      const idNum = Number(val) || 0
      const acc = activeProvidersList.value.find((p) => p.id === idNum)
      addEntryForm.provider_type = acc?.provider_type ?? ''
      addEntryForm.model_name = ''
      addEntryModels.value = []
    },
    col: 12,
  },
  {
    key: 'model_name',
    label: language('workspace.models.select_model'),
    type: 'select',
    selectOptions:
      addEntryModels.value.length > 0
        ? addEntryModels.value.map((m) => ({ label: m, value: m }))
        : addEntryForm.model_name
          ? [{ label: addEntryForm.model_name, value: addEntryForm.model_name }]
          : [],
    selectLoading: loadingAddEntryModels.value,
    onSelectOpen: () => {
      const acc = activeProvidersList.value.find((p) => p.id === addEntryForm.provider_id)
      if (acc && addEntryModels.value.length === 0 && !loadingAddEntryModels.value) {
        void loadModelsForEntryProvider(acc)
      }
    },
    placeholder: loadingAddEntryModels.value ? language('common.status.loading') : 'e.g. gpt-4o',
    col: 12,
  },
  {
    key: 'effort_level',
    label: language('workspace.models.effort_level'),
    type: 'select',
    selectOptions: addEntryEffortOptions.value.map((lvl) => ({ label: lvl, value: lvl })),
    col: 12,
  },
])

function updateRouterModalField(key: string, val: unknown) {
  ;(routerModalForm as Record<string, unknown>)[key] = val
}

function updateFallbackField(key: string, val: unknown) {
  ;(fallbackForm as Record<string, unknown>)[key] = val
}

function updateAddEntryField(key: string, val: unknown) {
  ;(addEntryForm as Record<string, unknown>)[key] = val
}

function selectRouter(r: ModelRouter) {
  selectedRouterId.value = r.id
}

function openCreateRouterModal() {
  routerModalMode.value = 'create'
  routerModalForm.name = ''
  routerModalForm.system_prompt = ''
  lastImprovedRouterPrompt.value = ''
  lastImprovedRouterName.value = ''
  routerModalError.value = ''
  routerModalOpen.value = true
}

function openEditRouterModal(r: ModelRouter) {
  routerModalMode.value = 'edit'
  routerModalForm.name = r.name
  routerModalForm.system_prompt = r.system_prompt
  lastImprovedRouterPrompt.value = ''
  lastImprovedRouterName.value = ''
  routerModalError.value = ''
  routerModalOpen.value = true
}

async function submitRouterModal() {
  if (!routerModalForm.name.trim() || savingRouter.value) return
  savingRouter.value = true
  try {
    if (routerModalMode.value === 'create') {
      const created = await modelsService.createRouter({
        name: routerModalForm.name.trim(),
        system_prompt: routerModalForm.system_prompt.trim(),
      })
      routers.value.push(created)
      selectRouter(created)
    } else if (selectedRouter.value) {
      const updated = await modelsService.updateRouter(selectedRouter.value.id, {
        name: routerModalForm.name.trim(),
        system_prompt: routerModalForm.system_prompt.trim(),
        fallback_mode: selectedRouter.value.fallback_mode,
        fallback_router_id: selectedRouter.value.fallback_router_id,
      })
      const idx = routers.value.findIndex((r) => r.id === updated.id)
      if (idx >= 0) routers.value[idx] = updated
      showToast(language('workspace.models.router_saved'), updated.name)
    }
    routerModalOpen.value = false
  } catch (err) {
    routerModalError.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    savingRouter.value = false
  }
}

function openFallbackModal() {
  if (!selectedRouter.value) return
  const mode = selectedRouter.value.fallback_mode
  fallbackForm.fallback_mode =
    mode === 'router' || mode === 'orchestrator' ? mode : 'error'
  fallbackForm.fallback_router_id =
    selectedRouter.value.fallback_router_id || otherRoutersOptions.value[0]?.value || ''
  fallbackModalOpen.value = true
}

async function saveFallbackConfig() {
  if (!selectedRouter.value || savingFallback.value) return
  savingFallback.value = true
  try {
    const updated = await modelsService.updateRouter(selectedRouter.value.id, {
      name: selectedRouter.value.name,
      system_prompt: selectedRouter.value.system_prompt,
      fallback_mode: fallbackForm.fallback_mode,
      fallback_router_id:
        fallbackForm.fallback_mode === 'router' ? fallbackForm.fallback_router_id : '',
    })
    const idx = routers.value.findIndex((r) => r.id === updated.id)
    if (idx >= 0) routers.value[idx] = updated
    fallbackModalOpen.value = false
    showToast(language('workspace.models.router_saved'), updated.name)
  } finally {
    savingFallback.value = false
  }
}

function describeRouterFallback(r: ModelRouter): string {
  if (r.fallback_mode === 'router') {
    const target = routers.value.find((item) => item.id === r.fallback_router_id)
    return target
      ? `${language('workspace.models.fallback_router')}: ${target.name}`
      : language('workspace.models.fallback_router')
  }
  if (r.fallback_mode === 'orchestrator') {
    return language('workspace.models.fallback_orchestrator')
  }
  return language('workspace.models.fallback_error')
}

async function confirmDeleteRouter() {
  if (!pendingDeleteRouter.value) return
  const target = pendingDeleteRouter.value
  pendingDeleteRouter.value = null
  await modelsService.deleteRouter(target.id)
  routers.value = routers.value.filter((r) => r.id !== target.id)
  if (selectedRouterId.value === target.id) {
    selectedRouterId.value = ''
  }
}

function openAddEntryModal() {
  const firstActive = activeProvidersList.value[0]
  addEntryForm.provider_id = firstActive?.id ?? 0
  addEntryForm.provider_type = firstActive?.provider_type ?? ''
  addEntryForm.model_name = firstActive?.model_name ?? ''
  addEntryForm.effort_level = 'medium'
  addEntryModels.value = []
  addEntryOpen.value = true
}

async function loadModelsForEntryProvider(prov: ProviderConfig) {
  loadingAddEntryModels.value = true
  try {
    const res = await setupService.listModels({
      provider_type: prov.provider_type,
      api_key: '',
      base_url: prov.base_url ?? '',
    })
    addEntryModels.value = res.models
    if (res.models.length > 0 && !res.models.includes(addEntryForm.model_name)) {
      addEntryForm.model_name = res.models[0] ?? ''
    }
  } catch {
    addEntryModels.value = []
  } finally {
    loadingAddEntryModels.value = false
  }
}

async function saveRouterEntry() {
  if (!selectedRouter.value || !addEntryForm.provider_type || !addEntryForm.model_name.trim()) {
    return
  }
  try {
    const entry = await modelsService.addRouterEntry(selectedRouter.value.id, {
      provider_id: addEntryForm.provider_id,
      provider_type: addEntryForm.provider_type,
      model_name: addEntryForm.model_name.trim(),
      effort_level: addEntryForm.effort_level,
    })
    selectedRouter.value.entries.push(entry)
    addEntryOpen.value = false
  } catch (err) {
    showToast(
      language('common.status.error'),
      err instanceof Error ? err.message : '',
    )
  }
}

async function moveRouterEntry(index: number, delta: -1 | 1) {
  if (!selectedRouter.value) return
  const list = selectedRouter.value.entries
  const next = index + delta
  if (next < 0 || next >= list.length) return
  const [moved] = list.splice(index, 1)
  if (!moved) return
  list.splice(next, 0, moved)
  await modelsService.reorderRouterEntries(
    selectedRouter.value.id,
    list.map((e) => e.id),
  )
}

async function confirmDeleteEntry() {
  if (!selectedRouter.value || !pendingDeleteEntry.value) return
  const target = pendingDeleteEntry.value
  pendingDeleteEntry.value = null
  await modelsService.deleteRouterEntry(selectedRouter.value.id, target.id)
  selectedRouter.value.entries = selectedRouter.value.entries.filter((e) => e.id !== target.id)
}

// Orchestrator setting state
const orchestratorForm = reactive<{
  provider_id: number
  provider_type: string
  model_name: string
  effort_level: EffortLevel
}>({
  provider_id: 0,
  provider_type: '',
  model_name: '',
  effort_level: 'low',
})
const orchestratorModels = ref<string[]>([])
const loadingOrchestratorModels = ref(false)
const savingOrchestrator = ref(false)

const orchestratorEffortOptions = computed(() =>
  getSupportedEffortLevels(orchestratorForm.provider_type, orchestratorForm.model_name),
)

const orchestratorFields = computed<DynamicFormField[]>(() => [
  {
    key: 'provider_id',
    label: language('workspace.models.select_provider'),
    type: 'select',
    selectOptions: activeAccountSelectOptions.value,
    onFieldChange: (val) => {
      const idNum = Number(val) || 0
      const acc = activeProvidersList.value.find((p) => p.id === idNum)
      orchestratorForm.provider_type = acc?.provider_type ?? ''
      orchestratorModels.value = []
    },
    col: 12,
  },
  {
    key: 'model_name',
    label: language('workspace.models.select_model'),
    type: 'select',
    selectOptions:
      orchestratorModels.value.length > 0
        ? orchestratorModels.value.map((m) => ({ label: m, value: m }))
        : orchestratorForm.model_name
          ? [{ label: orchestratorForm.model_name, value: orchestratorForm.model_name }]
          : [],
    selectLoading: loadingOrchestratorModels.value,
    onSelectOpen: () => {
      const acc = activeProvidersList.value.find((p) => p.id === orchestratorForm.provider_id)
      if (acc && orchestratorModels.value.length === 0 && !loadingOrchestratorModels.value) {
        void loadOrchestratorModels(acc)
      }
    },
    col: 12,
  },
  {
    key: 'effort_level',
    label: language('workspace.models.effort_level'),
    type: 'select',
    selectOptions: orchestratorEffortOptions.value.map((lvl) => ({ label: lvl, value: lvl })),
    col: 12,
  },
])

function updateOrchestratorField(key: string, val: unknown) {
  ;(orchestratorForm as Record<string, unknown>)[key] = val
}

async function loadOrchestratorModels(prov: ProviderConfig | undefined) {
  if (!prov) {
    orchestratorModels.value = []
    return
  }
  loadingOrchestratorModels.value = true
  try {
    const res = await setupService.listModels({
      provider_type: prov.provider_type,
      api_key: '',
      base_url: prov.base_url ?? '',
    })
    orchestratorModels.value = res.models
  } catch {
    orchestratorModels.value = []
  } finally {
    loadingOrchestratorModels.value = false
  }
}

async function saveOrchestrator() {
  savingOrchestrator.value = true
  try {
    await modelsService.saveOrchestrator({
      provider_id: orchestratorForm.provider_id,
      provider_type: orchestratorForm.provider_type,
      model_name: orchestratorForm.model_name,
      effort_level: orchestratorForm.effort_level,
    })
    showToast(language('workspace.models.orchestrator_saved'), orchestratorForm.model_name)
  } finally {
    savingOrchestrator.value = false
  }
}

function getProviderIconUrl(providerType: string): string {
  return PROVIDERS.find((p) => p.id === providerType)?.iconUrl ?? ''
}

function resolveAccountLabel(entry: ModelRouterEntry): string {
  if (entry.provider_id) {
    const found = configuredProviders.value.find((p) => p.id === entry.provider_id)
    if (found?.label) return found.label
  }
  return PROVIDERS.find((p) => p.id === entry.provider_type)?.label ?? entry.provider_type
}

const providersLoaded = ref(false)
const routersLoaded = ref(false)
const orchestratorLoaded = ref(false)

async function ensureProvidersLoaded() {
  if (providersLoaded.value) return
  loading.value = true
  try {
    configuredProviders.value = await modelsService.listProviders()
    providersLoaded.value = true
  } catch {
    // ignore transient fetch error
  } finally {
    loading.value = false
  }
}

async function selectProviderType(providerId: string) {
  selectedProviderType.value = providerId
  try {
    const list = await modelsService.listProviders(providerId)
    configuredProviders.value = [
      ...configuredProviders.value.filter((p) => p.provider_type !== providerId),
      ...list,
    ]
    providersLoaded.value = true
  } catch {
    // ignore transient fetch error
  }
}

async function ensureRoutersLoaded() {
  if (routersLoaded.value) return
  try {
    const rts = await modelsService.listRouters()
    routers.value = rts
    routersLoaded.value = true
  } catch {
    // ignore transient fetch error
  }
}

async function ensureOrchestratorLoaded() {
  if (orchestratorLoaded.value) return
  try {
    const orch = await modelsService.getOrchestrator()
    const provs = configuredProviders.value
    const fallbackProv =
      provs.find((p) => p.id === orch.provider_id) ??
      provs.find((p) => p.provider_type === orch.provider_type && p.is_active) ??
      provs.find((p) => p.is_active)
    orchestratorForm.provider_id = fallbackProv?.id ?? 0
    orchestratorForm.provider_type = orch.provider_type || fallbackProv?.provider_type || ''
    orchestratorForm.model_name = orch.model_name || fallbackProv?.model_name || ''
    orchestratorForm.effort_level = (orch.effort_level as EffortLevel) || 'low'
    orchestratorLoaded.value = true
  } catch {
    // ignore transient fetch error
  }
}

async function loadTabData(tab: ModelsSubTab) {
  if (tab === 'providers') {
    selectedProviderType.value = ''
    await ensureProvidersLoaded()
  } else if (tab === 'routers') {
    selectedRouterId.value = ''
    await Promise.all([ensureProvidersLoaded(), ensureRoutersLoaded()])
  } else if (tab === 'setting') {
    await ensureProvidersLoaded()
    await ensureOrchestratorLoaded()
  }
}

watch(
  activeSubTab,
  (tab) => {
    void loadTabData(tab)
  },
  { immediate: true },
)
</script>

<template>
  <WorkspaceLayout :top-title="language('workspace.models.title')">
    <div class="flex min-h-0 flex-1 overflow-hidden">
      <!-- Left Sub-Sidebar: Providers / Routers / Setting -->
      <aside class="w-48 shrink-0 border-e border-slate-200/90 bg-[#f8fafc] p-3 dark:border-slate-800/80 dark:bg-[#0b1120]">
        <p class="mb-2 px-2.5 text-[11px] font-bold tracking-wider text-slate-400 uppercase dark:text-slate-500">
          {{ language('workspace.models.title') }}
        </p>
        <div class="space-y-1">
          <button
            type="button"
            class="flex w-full items-center gap-2 rounded-xl px-2.5 py-2 text-start text-xs font-semibold transition"
            :class="
              activeSubTab === 'providers'
                ? 'bg-sky-100/80 text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
                : 'text-slate-600 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70'
            "
            @click="openSubSection('providers')"
          >
            <ServerStack class="size-4 shrink-0" />
            <span>{{ language('workspace.models.tab_providers') }}</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center gap-2 rounded-xl px-2.5 py-2 text-start text-xs font-semibold transition"
            :class="
              activeSubTab === 'routers'
                ? 'bg-sky-100/80 text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
                : 'text-slate-600 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70'
            "
            @click="openSubSection('routers')"
          >
            <RouteIcon class="size-4 shrink-0" />
            <span>{{ language('workspace.models.tab_routers') }}</span>
          </button>

          <button
            type="button"
            class="flex w-full items-center gap-2 rounded-xl px-2.5 py-2 text-start text-xs font-semibold transition"
            :class="
              activeSubTab === 'setting'
                ? 'bg-sky-100/80 text-[#1d63dc] dark:bg-slate-800 dark:text-sky-300'
                : 'text-slate-600 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/70'
            "
            @click="openSubSection('setting')"
          >
            <Cog class="size-4 shrink-0" />
            <span>{{ language('workspace.models.tab_setting') }}</span>
          </button>
        </div>
      </aside>

      <!-- TAB 1: PROVIDERS (Favicons + Multi-Account List + DynamicForm Modal) -->
      <div v-if="activeSubTab === 'providers'" class="flex min-h-0 flex-1 overflow-hidden">
        <div class="w-56 shrink-0 overflow-y-auto border-e border-slate-200/80 bg-[#f8fafc]/60 p-2.5 dark:border-slate-800/80 dark:bg-slate-900/40">
          <p class="mb-2 px-2 text-[11px] font-bold tracking-wider text-slate-400 uppercase dark:text-slate-500">
            {{ language('workspace.models.tab_providers') }}
          </p>
          <div class="space-y-1">
            <button
              v-for="p in PROVIDERS"
              :key="p.id"
              type="button"
              class="flex w-full items-center justify-between gap-2 rounded-xl px-2.5 py-2 text-start text-xs font-medium transition"
              :class="
                selectedProviderType === p.id
                  ? 'bg-white text-[#1d63dc] shadow-xs dark:bg-slate-800 dark:text-sky-300'
                  : 'text-slate-600 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/60'
              "
              @click="selectProviderType(p.id)"
            >
              <div class="flex min-w-0 items-center gap-2">
                <img
                  :src="p.iconUrl"
                  :alt="p.label"
                  class="size-4 shrink-0 rounded-xs object-contain"
                />
                <span class="truncate">{{ p.label }}</span>
              </div>
              <span
                class="size-2 shrink-0 rounded-full"
                :class="
                  configuredProviders.some((c) => c.provider_type === p.id && c.is_active)
                    ? 'bg-emerald-500'
                    : 'bg-slate-300 dark:bg-slate-600'
                "
              />
            </button>
          </div>
        </div>

        <main class="flex-1 overflow-y-auto p-6">
          <div v-if="selectedProviderMeta" class="mx-auto max-w-2xl space-y-5">
            <div class="flex items-center justify-between gap-3">
              <div class="flex items-center gap-3">
                <img
                  :src="selectedProviderMeta.iconUrl"
                  :alt="selectedProviderMeta.label"
                  class="size-8 shrink-0 rounded-lg border border-slate-200/80 bg-white p-1 object-contain dark:border-slate-700 dark:bg-slate-900"
                />
                <h1 class="text-lg font-extrabold text-slate-800 dark:text-slate-100">
                  {{ selectedProviderMeta.label }}
                </h1>
              </div>
              <button
                type="button"
                class="inline-flex shrink-0 items-center gap-1.5 rounded-xl bg-[#1d63dc] px-3.5 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc]"
                @click="openAddAccountModal"
              >
                <Plus class="size-3.5" />
                <span>{{ language('workspace.models.add_account') }}</span>
              </button>
            </div>

            <!-- Accounts List -->
            <div v-if="accountsForSelectedProvider.length" class="space-y-3">
              <div
                v-for="acc in accountsForSelectedProvider"
                :key="acc.id"
                class="flex items-center justify-between gap-4 rounded-2xl border border-slate-200/90 bg-[#f8fafc] px-5 py-4 dark:border-slate-800 dark:bg-slate-900/75"
              >
                <div class="min-w-0 space-y-1">
                  <div class="flex items-center gap-2">
                    <span
                      class="size-2 shrink-0 rounded-full"
                      :class="acc.is_active ? 'bg-emerald-500' : 'bg-slate-400'"
                    />
                    <span class="truncate text-sm font-bold text-slate-800 dark:text-slate-100">
                      {{ acc.label || selectedProviderMeta.label }}
                    </span>
                  </div>
                  <div class="flex flex-wrap items-center gap-2 text-[11px] text-slate-500 dark:text-slate-400">
                    <span class="font-mono">
                      {{ acc.has_api_key ? '••••••••••••' : language('workspace.models.api_key_missing') }}
                    </span>
                    <span v-if="acc.base_url" class="truncate font-mono">· {{ acc.base_url }}</span>
                  </div>
                </div>

                <div class="flex shrink-0 items-center gap-2">
                  <DynamicSwitch
                    :model-value="acc.is_active"
                    :disabled="togglingAccountId === acc.id"
                    :title="language('workspace.models.provider_active')"
                    @toggle="toggleAccountActive(acc)"
                  />
                  <button
                    type="button"
                    :disabled="testingAccountId === acc.id"
                    :title="language('workspace.models.test_connection')"
                    class="relative overflow-hidden rounded-lg border p-1.5 transition disabled:opacity-70"
                    :class="
                      testingAccountId === acc.id
                        ? 'border-[#1d63dc]/60 bg-[#1d63dc]/10 text-[#1d63dc] dark:border-sky-400/60 dark:bg-sky-400/10 dark:text-sky-400'
                        : accountTestStatus[acc.id] === 'success'
                          ? 'border-emerald-500 text-emerald-600 hover:bg-emerald-50 dark:border-emerald-500 dark:text-emerald-400 dark:hover:bg-emerald-950/30'
                          : accountTestStatus[acc.id] === 'error'
                            ? 'border-red-500 text-red-600 hover:bg-red-50 dark:border-red-500 dark:text-red-400 dark:hover:bg-red-950/30'
                            : 'border-slate-200 text-slate-500 hover:bg-white hover:text-[#1d63dc] dark:border-slate-700 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-sky-400'
                    "
                    @click="testAccount(acc)"
                  >
                    <span
                      v-if="testingAccountId === acc.id"
                      class="kancil-sparkle-sweep pointer-events-none absolute inset-0 bg-gradient-to-r from-transparent via-[#1d63dc]/20 to-transparent dark:via-sky-400/20"
                    />
                    <Sparkles v-if="testingAccountId === acc.id" class="kancil-sparkle-twinkle relative size-3.5" />
                    <PlugZap v-else class="relative size-3.5" />
                  </button>
                  <button
                    type="button"
                    :title="language('common.action.edit')"
                    class="rounded-lg border border-slate-200 p-1.5 text-slate-500 transition hover:bg-white hover:text-slate-800 dark:border-slate-700 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100"
                    @click="openEditAccountModal(acc)"
                  >
                    <EditIcon class="size-3.5" />
                  </button>
                  <button
                    type="button"
                    :title="language('common.action.delete')"
                    class="rounded-lg border border-slate-200 p-1.5 text-slate-400 transition hover:border-red-200 hover:bg-red-50 hover:text-red-600 dark:border-slate-700 dark:hover:border-red-900/50 dark:hover:bg-red-950/40"
                    @click="pendingDeleteAccount = acc"
                  >
                    <Trash class="size-3.5" />
                  </button>
                </div>
              </div>
            </div>

            <div
              v-else
              class="flex flex-col items-center justify-center gap-3 rounded-2xl border border-dashed border-slate-300/90 bg-[#f8fafc]/60 px-6 py-8 text-center dark:border-slate-800 dark:bg-slate-900/40"
              style="padding: 48px 32px"
            >
              <div
                class="flex size-10 items-center justify-center rounded-xl bg-slate-200/70 text-slate-500 dark:bg-slate-800 dark:text-slate-400"
              >
                <ServerStack class="size-5" />
              </div>
              <p class="max-w-sm text-xs leading-relaxed text-slate-500 dark:text-slate-400">
                {{ language('workspace.models.no_accounts') }}
              </p>
            </div>
          </div>

          <div
            v-else
            class="flex h-full items-center justify-center p-8 text-center text-xs text-slate-400"
          >
            {{ language('workspace.models.select_provider_prompt') }}
          </div>
        </main>
      </div>

      <!-- TAB 2: ROUTERS -->
      <div v-else-if="activeSubTab === 'routers'" class="flex min-h-0 flex-1 overflow-hidden">
        <div class="w-56 shrink-0 overflow-y-auto border-e border-slate-200/80 bg-[#f8fafc]/60 p-2.5 dark:border-slate-800/80 dark:bg-slate-900/40">
          <div class="mb-2 flex items-center justify-between px-2">
            <p class="text-[11px] font-bold tracking-wider text-slate-400 uppercase dark:text-slate-500">
              {{ language('workspace.models.tab_routers') }}
            </p>
            <button
              type="button"
              :title="language('workspace.models.add_router')"
              class="rounded-lg p-1 text-slate-500 hover:bg-slate-200/70 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-800"
              @click="openCreateRouterModal"
            >
              <Plus class="size-3.5" />
            </button>
          </div>
          <div class="space-y-1">
            <button
              v-for="r in routers"
              :key="r.id"
              type="button"
              class="flex w-full items-center justify-between gap-2 rounded-xl px-2.5 py-2 text-start text-xs font-medium transition"
              :class="
                selectedRouterId === r.id
                  ? 'bg-white text-[#1d63dc] shadow-xs dark:bg-slate-800 dark:text-sky-300'
                  : 'text-slate-600 hover:bg-slate-200/60 dark:text-slate-300 dark:hover:bg-slate-800/60'
              "
              @click="selectRouter(r)"
            >
              <span class="truncate">{{ r.name }}</span>
              <span class="font-mono text-[10px] text-slate-400">{{ r.entries.length }}</span>
            </button>
            <p v-if="!routers.length" class="px-2 py-3 text-[11px] text-slate-400">
              {{ language('workspace.models.no_routers') }}
            </p>
          </div>
        </div>

        <main class="flex-1 overflow-y-auto p-6">
          <div v-if="selectedRouter" class="mx-auto max-w-2xl space-y-5">
            <div class="flex items-center justify-between gap-3">
              <h1 class="text-lg font-extrabold text-slate-800 dark:text-slate-100">
                {{ selectedRouter.name }}
              </h1>
              <div class="flex shrink-0 items-center gap-2">
                <button
                  type="button"
                  class="inline-flex items-center gap-1 rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 transition hover:bg-slate-100 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800"
                  @click="openEditRouterModal(selectedRouter)"
                >
                  <EditIcon class="size-3.5" />
                  <span>{{ language('common.action.edit') }}</span>
                </button>
                <button
                  type="button"
                  class="inline-flex items-center gap-1 rounded-xl border border-red-200 px-3 py-1.5 text-xs font-semibold text-red-600 transition hover:bg-red-50 dark:border-red-900/50 dark:text-red-400 dark:hover:bg-red-950/40"
                  @click="pendingDeleteRouter = selectedRouter"
                >
                  <Trash class="size-3.5" />
                  <span>{{ language('common.action.delete') }}</span>
                </button>
              </div>
            </div>

            <!-- Models Priority List -->
            <div class="space-y-3 rounded-2xl border border-slate-200/90 bg-[#f8fafc] p-5 dark:border-slate-800 dark:bg-slate-900/75">
              <div class="flex items-center justify-end">
                <button
                  type="button"
                  :disabled="!activeProvidersList.length"
                  class="inline-flex items-center gap-1 rounded-xl bg-[#1d63dc] px-3 py-1.5 text-xs font-bold text-white transition hover:bg-[#1552bc] disabled:opacity-40"
                  @click="openAddEntryModal"
                >
                  <Plus class="size-3.5" />
                  <span>{{ language('workspace.models.add_model') }}</span>
                </button>
              </div>

              <div v-if="selectedRouter.entries.length" class="space-y-2">
                <div
                  v-for="(entry, idx) in selectedRouter.entries"
                  :key="entry.id"
                  class="flex items-center justify-between gap-3 rounded-xl border border-slate-200 bg-white px-4 py-3 text-xs dark:border-slate-800 dark:bg-slate-950"
                >
                  <div class="flex min-w-0 items-center gap-3">
                    <span class="font-mono text-[11px] font-bold text-slate-400">#{{ idx + 1 }}</span>
                    <img
                      :src="getProviderIconUrl(entry.provider_type)"
                      :alt="entry.provider_type"
                      class="size-4 shrink-0 rounded-xs object-contain"
                    />
                    <div class="min-w-0">
                      <p class="truncate font-mono font-semibold text-slate-800 dark:text-slate-100">
                        {{ entry.model_name }}
                      </p>
                      <p class="text-[11px] text-slate-500 dark:text-slate-400">
                        {{ resolveAccountLabel(entry) }} - {{ entry.effort_level }}
                      </p>
                    </div>
                  </div>
                  <div class="flex items-center gap-1">
                    <button
                      type="button"
                      :disabled="idx === 0"
                      :title="language('workspace.models.move_up')"
                      class="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700 disabled:opacity-30 dark:hover:bg-slate-800"
                      @click="moveRouterEntry(idx, -1)"
                    >
                      <ArrowUp class="size-3.5" />
                    </button>
                    <button
                      type="button"
                      :disabled="idx === selectedRouter.entries.length - 1"
                      :title="language('workspace.models.move_down')"
                      class="rounded-lg p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700 disabled:opacity-30 dark:hover:bg-slate-800"
                      @click="moveRouterEntry(idx, 1)"
                    >
                      <ArrowDown class="size-3.5" />
                    </button>
                    <button
                      type="button"
                      :title="language('common.action.delete')"
                      class="rounded-lg p-1.5 text-slate-400 hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40"
                      @click="pendingDeleteEntry = entry"
                    >
                      <Trash class="size-3.5" />
                    </button>
                  </div>
                </div>
              </div>
              <p v-else class="py-4 text-center text-xs text-slate-400">
                {{ language('workspace.models.no_router_models') }}
              </p>
            </div>

            <!-- Fallback Strategy Card -->
            <button
              type="button"
              class="flex w-full items-center justify-between gap-4 rounded-2xl border border-slate-200/90 bg-[#f8fafc] px-5 py-4 text-start transition hover:border-[#1d63dc]/50 dark:border-slate-800 dark:bg-slate-900/75 dark:hover:border-sky-500/50"
              @click="openFallbackModal"
            >
              <div>
                <h2 class="text-sm font-bold text-slate-800 dark:text-slate-100">
                  {{ language('workspace.models.fallback_title') }}
                </h2>
                <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                  {{ describeRouterFallback(selectedRouter) }}
                </p>
              </div>
              <ChevronRight class="size-4 shrink-0 text-slate-400" />
            </button>
          </div>
          <div v-else class="flex h-full items-center justify-center text-xs text-slate-400">
            {{ language('workspace.models.select_or_create_router') }}
          </div>
        </main>
      </div>

      <!-- TAB 3: SETTING (Orchestrator Model via DynamicForm) -->
      <main v-else-if="activeSubTab === 'setting'" class="flex-1 overflow-y-auto p-6">
        <div class="mx-auto max-w-xl space-y-5">
          <div>
            <h1 class="text-lg font-extrabold text-slate-800 dark:text-slate-100">
              {{ language('workspace.models.orchestrator_title') }}
            </h1>
            <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
              {{ language('workspace.models.orchestrator_desc') }}
            </p>
          </div>

          <div class="space-y-4 rounded-2xl border border-slate-200/90 bg-[#f8fafc] p-5 dark:border-slate-800 dark:bg-slate-900/75">
            <DynamicForm
              :fields="orchestratorFields"
              :form-data="orchestratorForm"
              :on-change="updateOrchestratorField"
            />
            <div class="flex justify-end pt-2">
              <button
                type="button"
                :disabled="savingOrchestrator"
                class="rounded-xl bg-[#1d63dc] px-4 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc] disabled:opacity-50"
                @click="saveOrchestrator"
              >
                {{ language('common.action.save') }}
              </button>
            </div>
          </div>
        </div>
      </main>

      <!-- /models Unselected Landing Prompt -->
      <main v-else class="flex flex-1 items-center justify-center overflow-y-auto p-8">
        <div class="flex max-w-md flex-col items-center gap-3 rounded-2xl border border-dashed border-slate-200/90 bg-[#f8fafc] p-10 text-center dark:border-slate-800 dark:bg-slate-900/50">
          <div class="flex size-11 items-center justify-center rounded-xl bg-slate-200/70 text-slate-600 dark:bg-slate-800 dark:text-slate-300">
            <CpuIcon class="size-5" />
          </div>
          <h2 class="text-sm font-bold text-slate-800 dark:text-slate-100">
            {{ language('workspace.models.title') }}
          </h2>
          <p class="text-xs leading-relaxed text-slate-500 dark:text-slate-400">
            {{ language('workspace.models.select_section_prompt') }}
          </p>
        </div>
      </main>
    </div>

    <!-- Add / Edit Provider Account Modal (DynamicForm) -->
    <Teleport to="body">
      <div
        v-if="accountModalOpen"
        class="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 p-4"
      >
        <form
          class="w-full max-w-md space-y-4 rounded-2xl border border-slate-200 bg-[#f8fafc] p-5 shadow-xl dark:border-slate-800 dark:bg-[#0b1120]"
          @submit.prevent="saveAccountConfig"
        >
          <h3 class="text-sm font-extrabold text-slate-800 dark:text-slate-100">
            {{
              accountForm.id > 0
                ? language('workspace.models.edit_account')
                : language('workspace.models.add_account')
            }}
          </h3>
          <DynamicForm
            :fields="accountFormFields"
            :form-data="accountForm"
            :on-change="updateAccountField"
          />
          <p
            v-if="modalTestMessage && accountForm.id === 0"
            class="text-xs font-semibold"
            :class="
              modalTestStatus === 'success'
                ? 'text-emerald-600 dark:text-emerald-400'
                : 'text-red-600 dark:text-red-400'
            "
          >
            {{ modalTestMessage }}
          </p>
          <div
            class="flex items-center gap-2 pt-2"
            :class="accountForm.id === 0 ? 'justify-between' : 'justify-end'"
          >
            <button
              v-if="accountForm.id === 0"
              type="button"
              :disabled="
                testingModalAccount ||
                (!accountForm.api_key.trim() && !selectedProviderMeta?.needsBaseUrl)
              "
              class="relative inline-flex items-center gap-1.5 overflow-hidden rounded-xl border px-3 py-1.5 text-xs font-semibold transition disabled:opacity-45"
              :class="
                testingModalAccount
                  ? 'border-[#1d63dc]/60 bg-[#1d63dc]/10 text-[#1d63dc] dark:border-sky-400/60 dark:bg-sky-400/10 dark:text-sky-400'
                  : modalTestStatus === 'success'
                    ? 'border-emerald-500 text-emerald-600 dark:border-emerald-500 dark:text-emerald-400'
                    : modalTestStatus === 'error'
                      ? 'border-red-500 text-red-600 dark:border-red-500 dark:text-red-400'
                      : 'border-slate-300 text-slate-700 hover:border-[#1d63dc]/50 hover:text-[#1d63dc] dark:border-slate-700 dark:text-slate-200 dark:hover:border-sky-400/50 dark:hover:text-sky-400'
              "
              @click="testModalAccountConnection"
            >
              <span
                v-if="testingModalAccount"
                class="kancil-sparkle-sweep pointer-events-none absolute inset-0 bg-gradient-to-r from-transparent via-[#1d63dc]/20 to-transparent dark:via-sky-400/20"
              />
              <Sparkles v-if="testingModalAccount" class="kancil-sparkle-twinkle relative size-3.5" />
              <PlugZap v-else class="relative size-3.5" />
              <span class="relative">{{ language('workspace.models.test_connection') }}</span>
            </button>
            <div class="flex items-center gap-2">
              <button
                type="button"
                class="rounded-xl border border-slate-300 px-3 py-1.5 text-xs font-semibold text-slate-600 dark:border-slate-700 dark:text-slate-300"
                @click="accountModalOpen = false"
              >
                {{ language('common.action.cancel') }}
              </button>
              <button
                type="submit"
                :disabled="savingAccount"
                class="rounded-xl bg-[#1d63dc] px-4 py-1.5 text-xs font-bold text-white disabled:opacity-50"
              >
                {{ language('common.action.save') }}
              </button>
            </div>
          </div>
        </form>
      </div>
    </Teleport>

    <!-- Create / Edit Router Modal (DynamicForm + AI Helpers) -->
    <Teleport to="body">
      <div
        v-if="routerModalOpen"
        class="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 p-4"
      >
        <form
          class="w-full max-w-lg space-y-4 rounded-2xl border border-slate-200 bg-[#f8fafc] p-5 shadow-xl dark:border-slate-800 dark:bg-[#0b1120]"
          @submit.prevent="submitRouterModal"
        >
          <h3 class="text-sm font-extrabold text-slate-800 dark:text-slate-100">
            {{
              routerModalMode === 'edit'
                ? language('workspace.models.edit_router')
                : language('workspace.models.add_router')
            }}
          </h3>
          <DynamicForm
            :fields="routerModalFields"
            :form-data="routerModalForm"
            :on-change="updateRouterModalField"
          />
          <p v-if="routerModalError" class="text-xs font-semibold text-red-600 dark:text-red-400">
            {{ routerModalError }}
          </p>
          <div class="flex justify-end gap-2">
            <button
              type="button"
              class="rounded-xl border border-slate-300 px-3 py-1.5 text-xs font-semibold text-slate-600 dark:border-slate-700 dark:text-slate-300"
              @click="routerModalOpen = false"
            >
              {{ language('common.action.cancel') }}
            </button>
            <button
              type="submit"
              :disabled="savingRouter || isRouterAIBusy"
              class="rounded-xl bg-[#1d63dc] px-4 py-1.5 text-xs font-bold text-white disabled:opacity-50"
            >
              {{ language('common.action.save') }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>

    <!-- Fallback Config Modal (DynamicForm) -->
    <Teleport to="body">
      <div
        v-if="fallbackModalOpen"
        class="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 p-4"
      >
        <form
          class="w-full max-w-md space-y-4 rounded-2xl border border-slate-200 bg-[#f8fafc] p-5 shadow-xl dark:border-slate-800 dark:bg-[#0b1120]"
          @submit.prevent="saveFallbackConfig"
        >
          <h3 class="text-sm font-extrabold text-slate-800 dark:text-slate-100">
            {{ language('workspace.models.fallback_title') }}
          </h3>
          <DynamicForm
            :fields="fallbackModalFields"
            :form-data="fallbackForm"
            :on-change="updateFallbackField"
          />
          <div class="flex justify-end gap-2 pt-2">
            <button
              type="button"
              class="rounded-xl border border-slate-300 px-3 py-1.5 text-xs font-semibold text-slate-600 dark:border-slate-700 dark:text-slate-300"
              @click="fallbackModalOpen = false"
            >
              {{ language('common.action.cancel') }}
            </button>
            <button
              type="submit"
              :disabled="savingFallback"
              class="rounded-xl bg-[#1d63dc] px-4 py-1.5 text-xs font-bold text-white disabled:opacity-50"
            >
              {{ language('common.action.save') }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>

    <!-- Add Model to Router Modal (DynamicForm) -->
    <Teleport to="body">
      <div
        v-if="addEntryOpen"
        class="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 p-4"
      >
        <form
          class="w-full max-w-md space-y-4 rounded-2xl border border-slate-200 bg-[#f8fafc] p-5 shadow-xl dark:border-slate-800 dark:bg-[#0b1120]"
          @submit.prevent="saveRouterEntry"
        >
          <h3 class="text-sm font-extrabold text-slate-800 dark:text-slate-100">
            {{ language('workspace.models.add_model') }}
          </h3>
          <DynamicForm
            :fields="addEntryFields"
            :form-data="addEntryForm"
            :on-change="updateAddEntryField"
          />
          <div class="flex justify-end gap-2 pt-2">
            <button
              type="button"
              class="rounded-xl border border-slate-300 px-3 py-1.5 text-xs font-semibold text-slate-600 dark:border-slate-700 dark:text-slate-300"
              @click="addEntryOpen = false"
            >
              {{ language('common.action.cancel') }}
            </button>
            <button
              type="submit"
              class="rounded-xl bg-[#1d63dc] px-4 py-1.5 text-xs font-bold text-white"
            >
              {{ language('common.action.save') }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>

    <ConfirmDialog
      :open="Boolean(pendingDeleteAccount)"
      :title="language('workspace.models.delete_account_title')"
      :message="language('workspace.models.delete_account_message', { name: pendingDeleteAccount?.label ?? '' })"
      :confirm-label="language('common.action.delete')"
      @confirm="confirmDeleteAccount"
      @cancel="pendingDeleteAccount = null"
    />

    <ConfirmDialog
      :open="Boolean(pendingDeleteRouter)"
      :title="language('workspace.models.delete_router_title')"
      :message="language('workspace.models.delete_router_message', { name: pendingDeleteRouter?.name ?? '' })"
      :confirm-label="language('common.action.delete')"
      @confirm="confirmDeleteRouter"
      @cancel="pendingDeleteRouter = null"
    />

    <ConfirmDialog
      :open="Boolean(pendingDeleteEntry)"
      :title="language('workspace.models.delete_entry_title')"
      :message="language('workspace.models.delete_entry_message', { name: pendingDeleteEntry?.model_name ?? '' })"
      :confirm-label="language('common.action.delete')"
      @confirm="confirmDeleteEntry"
      @cancel="pendingDeleteEntry = null"
    />
  </WorkspaceLayout>
</template>
