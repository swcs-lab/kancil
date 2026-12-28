<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import gsap from 'gsap'
import {
  HiOutlineArrowDownTray as Download,
  HiOutlineArrowLeft as ArrowLeft,
  HiOutlineArrowPath as Loader2,
  HiOutlineArrowRight as ArrowRight,
  HiOutlineArrowUpTray as FileUp,
  HiOutlineCheck as Check,
  HiOutlineCheckCircle as CheckCircle2,
  HiOutlineCodeBracket as FileCode2,
  HiOutlineCpuChip as Cpu,
  HiOutlineGlobeAlt as Globe,
  HiOutlineLockClosed as Lock,
  HiOutlineServer as HardDrive,
  HiOutlineSparkles as Sparkles,
  HiOutlineTrash as Trash2,
} from 'vue-icons-plus/hi2'
import { RiUserFollowLine as UserCheck } from 'vue-icons-plus/ri'
import ThemeToggleButton from '@/components/common/ThemeToggleButton.vue'
import DynamicForm from '@/components/pkg/DynamicForm.vue'
import type {
  DynamicFormField,
  DynamicFormFieldOption,
} from '@/components/pkg/dynamic/types'
import languages from '@/languages'
import { useLanguageStore } from '@/stores/languageStore'
import {
  setupService,
  type EmbeddingCatalogResult,
  type EmbeddingStatus,
  type EnrichedEmbeddingModel,
  type ImportedItem,
  type SetupStatus,
} from '@/services/setup.service'
import kancilLogoUrl from '@/assets/kancil-logo.svg'

const props = withDefaults(
  defineProps<{
    initialStatus?: SetupStatus | null
  }>(),
  {
    initialStatus: null,
  },
)

const emit = defineEmits<{
  completed: [status: SetupStatus]
}>()

interface ProviderOption {
  id: string
  label: string
  description: string
  needsBaseUrl: boolean
}

const PROVIDERS: ProviderOption[] = [
  {
    id: 'openai',
    label: 'OpenAI',
    description: 'GPT-4o, GPT-4.1, and o3 reasoning models',
    needsBaseUrl: false,
  },
  {
    id: 'anthropic',
    label: 'Anthropic',
    description: 'Claude 3.5 & 3.7 Sonnet and Haiku models',
    needsBaseUrl: false,
  },
  {
    id: 'gemini',
    label: 'Gemini',
    description: 'Google Gemini 2.0 & 2.5 Flash / Pro models',
    needsBaseUrl: false,
  },
  {
    id: 'deepseek',
    label: 'DeepSeek',
    description: 'DeepSeek Chat & Reasoner models',
    needsBaseUrl: false,
  },
  {
    id: 'command_code',
    label: 'Command Code',
    description: 'Unified coding & agent gateway (commandcode.ai)',
    needsBaseUrl: false,
  },
  {
    id: 'groq',
    label: 'Groq',
    description: 'Ultra-fast LPU inference for Llama & Mixtral',
    needsBaseUrl: false,
  },
  {
    id: 'mistral',
    label: 'Mistral',
    description: 'Mistral Large, Small & Codestral models',
    needsBaseUrl: false,
  },
  {
    id: 'xai',
    label: 'xAI (Grok)',
    description: 'Grok 2 & Grok reasoning models',
    needsBaseUrl: false,
  },
  {
    id: 'openrouter',
    label: 'OpenRouter',
    description: 'Unified router across 100+ hosted models',
    needsBaseUrl: false,
  },
  {
    id: 'together',
    label: 'Together AI',
    description: 'Open-weights Llama & Qwen inference cloud',
    needsBaseUrl: false,
  },
  {
    id: 'perplexity',
    label: 'Perplexity',
    description: 'Sonar search-grounded reasoning models',
    needsBaseUrl: false,
  },
  {
    id: 'openai_compatible',
    label: 'OpenAI Compatible',
    description: 'Custom Ollama, vLLM, LM Studio, or proxy endpoint',
    needsBaseUrl: true,
  },
]

const PERSONA_PRESETS = [
  {
    name: 'Kancil Engineering Assistant',
    prompt:
      'You are a concise, pragmatic software engineering assistant focused on clean architecture and reliable tooling.',
  },
  {
    name: 'Research & Synthesis Analyst',
    prompt:
      'You summarize complex topics into clear, structured bullet points with verifiable facts.',
  },
  {
    name: 'Automation Helper',
    prompt:
      'You help automate repetitive workflows safely with clear explanations and step-by-step checks.',
  },
]

const languageStore = useLanguageStore()
const { language } = languageStore

const WELCOME_GREETINGS = [
  'Welcome to Kancil',
  'Selamat Datang di Kancil',
  'Kancilへようこそ',
  '欢迎使用 Kancil',
  'مرحباً بك في Kancil',
  'Добро пожаловать в Kancil',
]

const welcomeIndex = ref(0)
const welcomeHeadingRef = ref<HTMLDivElement | null>(null)
let welcomeTimer: ReturnType<typeof setInterval> | null = null

const currentGreeting = computed(() => WELCOME_GREETINGS[welcomeIndex.value] ?? WELCOME_GREETINGS[0]!)

function startWelcomeRotation() {
  stopWelcomeRotation()
  welcomeTimer = setInterval(() => {
    if (currentStep.value !== 1 || !welcomeHeadingRef.value) return
    gsap.to(welcomeHeadingRef.value, {
      opacity: 0,
      y: -4,
      duration: 0.24,
      ease: 'power2.in',
      onComplete: () => {
        welcomeIndex.value = (welcomeIndex.value + 1) % WELCOME_GREETINGS.length
        if (welcomeHeadingRef.value) {
          gsap.fromTo(
            welcomeHeadingRef.value,
            { opacity: 0, y: 4 },
            { opacity: 1, y: 0, duration: 0.28, ease: 'power2.out' },
          )
        }
      },
    })
  }, 2000)
}

function stopWelcomeRotation() {
  if (welcomeTimer) {
    clearInterval(welcomeTimer)
    welcomeTimer = null
  }
}

const STEPS = computed(() => [
  { id: 1, title: language('onboarding.step.welcome') },
  { id: 2, title: language('onboarding.step.language') },
  { id: 3, title: language('onboarding.step.provider') },
  { id: 4, title: language('onboarding.step.embedding') },
  { id: 5, title: language('onboarding.step.persona') },
  { id: 6, title: language('onboarding.step.import') },
  { id: 7, title: language('onboarding.step.security') },
  { id: 8, title: language('onboarding.step.summary') },
])

const cardRef = ref<HTMLDivElement | null>(null)
const stepPaneRef = ref<HTMLDivElement | null>(null)
const currentStep = ref(1)
const isTransitioning = ref(false)

// Unified DynamicForm reactive state across steps
const formData = reactive<Record<string, unknown>>({
  provider_type: 'openai',
  base_url: '',
  api_key: '',
  model_name: '',
  embedding_model_id: '',
  persona_name: '',
  persona_prompt: '',
  password_enabled: false,
  new_password: '',
  confirm_password: '',
})

// Step 2: Live model loading & prompt-based connection test
const loadingModels = ref(false)
const modelError = ref('')
const testingConnection = ref(false)
const connectionStatusText = ref('')
const connectionSuccess = ref(false)
const modelList = ref<string[]>([])

function updateFormField(key: string, value: unknown) {
  formData[key] = value
  if (key === 'base_url' || key === 'api_key') {
    modelList.value = []
    formData.model_name = ''
    modelError.value = ''
    connectionSuccess.value = false
    connectionStatusText.value = ''
  } else if (key === 'model_name') {
    connectionSuccess.value = false
    connectionStatusText.value = ''
  }
}

const selectedProvider = computed(
  () => PROVIDERS.find((p) => p.id === String(formData.provider_type)) ?? PROVIDERS[0]!,
)

const savedProviderHasKey = computed(() => {
  const saved = props.initialStatus?.active_provider
  return Boolean(saved && saved.provider_type === String(formData.provider_type) && saved.has_api_key)
})

const isModelEnabled = computed(() => {
  if (selectedProvider.value.needsBaseUrl) {
    return String(formData.base_url || '').trim().length > 0
  }
  return String(formData.api_key || '').trim().length > 0 || savedProviderHasKey.value
})

function selectProvider(p: ProviderOption) {
  formData.provider_type = p.id
  modelList.value = []
  modelError.value = ''
  formData.model_name = ''
  formData.base_url = ''
  connectionStatusText.value = ''
  connectionSuccess.value = false
}

async function handleOpenModelDropdown() {
  if (!isModelEnabled.value || loadingModels.value) return
  loadingModels.value = true
  modelError.value = ''
  try {
    const res = await setupService.listModels({
      provider_type: String(formData.provider_type || 'openai'),
      api_key: String(formData.api_key || '').trim(),
      base_url: String(formData.base_url || '').trim(),
    })
    modelList.value = res.models
    modelError.value = res.error ?? ''
  } catch (err) {
    modelList.value = []
    modelError.value = err instanceof Error ? err.message : 'Failed to load models'
  } finally {
    loadingModels.value = false
  }
}

async function handleTestConnection() {
  const chosenModel = String(formData.model_name || '').trim()
  if (!chosenModel) return
  testingConnection.value = true
  connectionStatusText.value = ''
  connectionSuccess.value = false
  try {
    const res = await setupService.testConnection({
      provider_type: String(formData.provider_type || 'openai'),
      api_key: String(formData.api_key || '').trim(),
      base_url: String(formData.base_url || '').trim(),
      model_name: chosenModel,
    })
    connectionSuccess.value = res.connected
    connectionStatusText.value = res.message
  } catch (err) {
    connectionSuccess.value = false
    connectionStatusText.value = err instanceof Error ? err.message : 'Connection test failed'
  } finally {
    testingConnection.value = false
  }
}

const modelOptions = computed<DynamicFormFieldOption[]>(() =>
  modelList.value.map((m) => ({ label: m, value: m })),
)

const providerFields = computed<DynamicFormField[]>(() => [
  {
    key: 'base_url',
    label: language('onboarding.provider.field.base_url.label'),
    type: 'url',
    col: 12,
    required: true,
    placeholder: language('onboarding.provider.field.base_url.placeholder'),
    hiddenFn: (fd) => fd.provider_type !== 'openai_compatible',
  },
  {
    key: 'api_key',
    label: language('onboarding.provider.field.api_key.label'),
    type: 'password',
    col: 12,
    disableAutofill: true,
    required: !selectedProvider.value.needsBaseUrl,
    placeholder: selectedProvider.value.needsBaseUrl
      ? language('onboarding.provider.field.api_key.placeholder_optional')
      : language('onboarding.provider.field.api_key.placeholder_required'),
  },
  {
    key: 'model_name',
    label: language('onboarding.provider.field.model.label'),
    type: 'select',
    col: 12,
    required: true,
    disabled: !isModelEnabled.value,
    selectLoading: loadingModels.value,
    placeholder: isModelEnabled.value
      ? language('onboarding.provider.field.model.placeholder_ready')
      : selectedProvider.value.needsBaseUrl
        ? language('onboarding.provider.field.model.placeholder_base_url')
        : language('onboarding.provider.field.model.placeholder_api_key'),
    selectOptions: modelOptions.value,
    onSelectOpen: handleOpenModelDropdown,
  },
  {
    key: 'test_connection',
    type: 'button',
    col: 12,
    disabled: !String(formData.model_name || '').trim(),
    buttonLabel: language('onboarding.provider.button.test_connection'),
    buttonLoading: testingConnection.value,
    buttonStatusText: connectionStatusText.value,
    buttonStatusSuccess: connectionSuccess.value,
    onButtonClick: handleTestConnection,
  },
])

const providerFieldErrors = computed<Record<string, string | null>>(() => ({
  model_name: modelError.value || null,
}))

// Step 3: Offline Embedding Model (hugot ONNX + hardware-aware AI recommendation)
const embeddingStatus = ref<EmbeddingStatus>({
  ready: false,
  model_id: 'sentence-transformers/all-MiniLM-L6-v2',
  model_path: 'models/all-MiniLM-L6-v2',
  dimensions: 384,
})
const embeddingCatalog = ref<EmbeddingCatalogResult | null>(null)
const loadingEmbeddingCatalog = ref(false)
const downloadingEmbedding = ref(false)
const embeddingError = ref('')
const testingEmbedding = ref(false)
const embeddingTestResult = ref('')

const selectedEmbeddingId = computed(() => {
  const chosen = String(formData.embedding_model_id || '').trim()
  if (chosen) return chosen
  return (
    embeddingCatalog.value?.ai_recommendation.recommended_model_id ||
    embeddingStatus.value.model_id
  )
})

const selectedEmbeddingModel = computed<EnrichedEmbeddingModel | undefined>(() =>
  embeddingCatalog.value?.models.find((m) => m.id === selectedEmbeddingId.value),
)

const isSelectedEmbeddingReady = computed(() => {
  if (!embeddingStatus.value.ready) return false
  return embeddingStatus.value.model_id === selectedEmbeddingId.value
})

const embeddingModelFields = computed<DynamicFormField[]>(() => [
  {
    key: 'embedding_model_id',
    label: language('onboarding.embedding.field.model.label'),
    type: 'select',
    col: 12,
    required: true,
    selectLoading: loadingEmbeddingCatalog.value,
    placeholder: loadingEmbeddingCatalog.value
      ? language('onboarding.embedding.field.model.placeholder_loading')
      : language('onboarding.embedding.field.model.placeholder_ready'),
    selectOptions: (embeddingCatalog.value?.models ?? []).map((m) => ({
      label: m.label,
      value: m.id,
      tooltip: m.tooltip,
      badge: m.is_recommended ? language('onboarding.embedding.badge.ai_recommended') : m.status,
      badgeTone: m.status,
    })),
  },
])

async function refreshEmbeddingStatus() {
  try {
    embeddingStatus.value = await setupService.getEmbeddingStatus()
  } catch {
    // keep defaults
  }
}

async function loadEmbeddingCatalog() {
  loadingEmbeddingCatalog.value = true
  embeddingError.value = ''
  try {
    const res = await setupService.recommendEmbeddingModels({
      provider_type: String(formData.provider_type || ''),
      api_key: String(formData.api_key || '').trim(),
      base_url: String(formData.base_url || '').trim(),
      model_name: String(formData.model_name || '').trim(),
      language: languageStore.languageCode,
    })
    embeddingCatalog.value = res
    if (!String(formData.embedding_model_id || '').trim()) {
      formData.embedding_model_id = res.ai_recommendation.recommended_model_id
    }
  } catch (err) {
    embeddingError.value =
      err instanceof Error ? err.message : 'Failed to load embedding model catalog'
  } finally {
    loadingEmbeddingCatalog.value = false
  }
}

async function handleDownloadEmbedding() {
  downloadingEmbedding.value = true
  embeddingError.value = ''
  embeddingTestResult.value = ''
  try {
    await setupService.downloadSelectedEmbeddingModel(selectedEmbeddingId.value)
    await refreshEmbeddingStatus()
    await loadEmbeddingCatalog()
  } catch (err) {
    embeddingError.value =
      err instanceof Error ? err.message : 'Failed to download embedding model'
  } finally {
    downloadingEmbedding.value = false
  }
}

async function handleTestEmbedding() {
  testingEmbedding.value = true
  embeddingError.value = ''
  try {
    const res = await setupService.testEmbedding('Kancil offline ONNX embedding check')
    embeddingTestResult.value = `Verified ${res.dimensions}-dim vector offline: [${res.sample.map((n) => n.toFixed(4)).join(', ')}, ...]`
  } catch (err) {
    embeddingError.value = err instanceof Error ? err.message : 'Offline embedding test failed'
  } finally {
    testingEmbedding.value = false
  }
}

// Step 5: Persona
const personaFields = computed<DynamicFormField[]>(() => [
  {
    key: 'persona_name',
    label: language('onboarding.persona.field.name.label'),
    type: 'text',
    col: 12,
    placeholder: language('onboarding.persona.field.name.placeholder'),
  },
  {
    key: 'persona_prompt',
    label: language('onboarding.persona.field.prompt.label'),
    type: 'textarea',
    col: 12,
    rows: 4,
    placeholder: language('onboarding.persona.field.prompt.placeholder'),
  },
])

// Step 7: Access Security
const passwordFields = computed<DynamicFormField[]>(() => [
  {
    key: 'password_enabled',
    label: language('onboarding.security.field.enable.label'),
    type: 'switch',
    col: 12,
    placeholder: language('onboarding.security.field.enable.placeholder'),
    booleanDefault: false,
  },
  {
    key: 'new_password',
    label: language('onboarding.security.field.new_password.label'),
    type: 'password',
    col: 12,
    placeholder: language('onboarding.security.field.new_password.placeholder'),
    showOnTrue: 'password_enabled',
  },
  {
    key: 'confirm_password',
    label: language('onboarding.security.field.confirm_password.label'),
    type: 'password',
    col: 12,
    placeholder: language('onboarding.security.field.confirm_password.placeholder'),
    showOnTrue: 'password_enabled',
  },
])

const passwordFieldErrors = computed<Record<string, string | null>>(() => {
  const errs: Record<string, string | null> = {}
  if (!formData.password_enabled) return errs
  const newPwd = String(formData.new_password || '')
  const confirmPwd = String(formData.confirm_password || '')
  if (newPwd.length > 0 && newPwd.length < 6) {
    errs.new_password = language('onboarding.security.error.min_length')
  }
  if (confirmPwd.length > 0 && newPwd !== confirmPwd) {
    errs.confirm_password = language('onboarding.security.error.mismatch')
  }
  return errs
})

// Step 5: Imports (optional)
const importedItems = ref<ImportedItem[]>([])
const importing = ref(false)
const importError = ref('')
const fileInputRef = ref<HTMLInputElement | null>(null)

// Step 7: Summary & Completion
const generatingSummary = ref(false)
const generatedSummary = ref('')
const summarySource = ref<'ai' | 'fallback'>('fallback')
const summaryWarning = ref('')
const completing = ref(false)
const submitError = ref('')

const canProceed = computed(() => {
  if (currentStep.value === 3) {
    if (selectedProvider.value.needsBaseUrl && !String(formData.base_url || '').trim()) {
      return false
    }
    return connectionSuccess.value && Boolean(String(formData.model_name || '').trim())
  }
  if (currentStep.value === 4) {
    return (
      !loadingEmbeddingCatalog.value &&
      !downloadingEmbedding.value &&
      isSelectedEmbeddingReady.value
    )
  }
  if (currentStep.value === 7 && formData.password_enabled) {
    if (props.initialStatus?.password_required && !formData.new_password && !formData.confirm_password) {
      return true
    }
    const newPwd = String(formData.new_password || '')
    const confirmPwd = String(formData.confirm_password || '')
    return newPwd.length >= 6 && newPwd === confirmPwd
  }
  return true
})

async function handleFileSelect(event: Event) {
  const target = event.target as HTMLInputElement
  const files = target.files ? Array.from(target.files) : []
  if (!files.length) return
  await uploadFiles(files)
  target.value = ''
}

async function handleDrop(event: DragEvent) {
  const files = event.dataTransfer?.files ? Array.from(event.dataTransfer.files) : []
  if (!files.length) return
  await uploadFiles(files)
}

async function uploadFiles(files: File[]) {
  importing.value = true
  importError.value = ''
  try {
    const items = await setupService.importFiles(files)
    importedItems.value = [...importedItems.value, ...items]
  } catch (err) {
    importError.value = err instanceof Error ? err.message : 'Failed to import files'
  } finally {
    importing.value = false
  }
}

function removeImportedItem(index: number) {
  importedItems.value.splice(index, 1)
}

function applyPreset(preset: { name: string; prompt: string }) {
  formData.persona_name = preset.name
  formData.persona_prompt = preset.prompt
}

async function loadAISummary() {
  generatingSummary.value = true
  summaryWarning.value = ''
  const chosenModel = String(formData.model_name || '').trim()
  try {
    const res = await setupService.generateSummary({
      provider_type: selectedProvider.value.id,
      provider_label: selectedProvider.value.label,
      api_key: String(formData.api_key || '').trim(),
      base_url: String(formData.base_url || '').trim(),
      model_name: chosenModel,
      persona_name: String(formData.persona_name || '').trim(),
      persona_prompt: String(formData.persona_prompt || '').trim(),
      language: languageStore.languageCode,
      embedding_model_id: selectedEmbeddingId.value,
      embedding_vector_dim:
        selectedEmbeddingModel.value?.metadata.vector_dim ?? embeddingStatus.value.dimensions,
      imported_items: importedItems.value,
      password_enabled: Boolean(formData.password_enabled),
    })
    generatedSummary.value = res.summary
    summarySource.value = res.generated_by
    summaryWarning.value = res.warning ?? ''
  } catch {
    generatedSummary.value = `Kancil is configured with ${selectedProvider.value.label} (${chosenModel}).`
    summarySource.value = 'fallback'
  } finally {
    generatingSummary.value = false
  }
}

function hydrateFromStatus(st: SetupStatus | null | undefined) {
  if (!st) return
  if (st.default_language) {
    const matchedLang = languages.find((l) => l.code === st.default_language)
    if (matchedLang) {
      languageStore.setLanguage(matchedLang.code)
    }
  }
  if (st.active_provider) {
    formData.provider_type = st.active_provider.provider_type
    formData.base_url = st.active_provider.base_url ?? ''
    formData.model_name = st.active_provider.model_name ?? ''
    if (st.active_provider.model_name) {
      modelList.value = [st.active_provider.model_name]
    }
    if ((st.active_provider.has_api_key || st.active_provider.provider_type === 'openai_compatible') && st.active_provider.model_name) {
      connectionSuccess.value = true
    }
  }
  if (st.embedding_model_id) {
    formData.embedding_model_id = st.embedding_model_id
    embeddingStatus.value.model_id = st.embedding_model_id
  }
  if (st.embedding_vector_dim && st.embedding_vector_dim > 0) {
    embeddingStatus.value.dimensions = st.embedding_vector_dim
  }
  if (typeof st.embedding_ready === 'boolean') {
    embeddingStatus.value.ready = st.embedding_ready
  }
  if (st.persona_name) {
    formData.persona_name = st.persona_name
  }
  if (st.persona_prompt) {
    formData.persona_prompt = st.persona_prompt
  }
  if (st.imported_items?.length) {
    importedItems.value = [...st.imported_items]
  }
  if (st.password_required) {
    formData.password_enabled = true
  }
  if (st.onboarding_step && st.onboarding_step >= 1 && st.onboarding_step <= STEPS.value.length) {
    currentStep.value = st.onboarding_step
  }
}

watch(currentStep, (step) => {
  if (step === 1) {
    startWelcomeRotation()
  } else {
    stopWelcomeRotation()
  }
  if (step === 4) {
    void refreshEmbeddingStatus()
    void loadEmbeddingCatalog()
  }
  if (step === 8) {
    void loadAISummary()
  }
})

onMounted(() => {
  hydrateFromStatus(props.initialStatus)
  if (currentStep.value === 1) {
    startWelcomeRotation()
  } else if (currentStep.value === 4) {
    void refreshEmbeddingStatus()
    void loadEmbeddingCatalog()
  } else if (currentStep.value === 8) {
    void loadAISummary()
  }
  if (cardRef.value) {
    gsap.fromTo(
      cardRef.value,
      { opacity: 0, y: 14 },
      { opacity: 1, y: 0, duration: 0.45, ease: 'power2.out' },
    )
  }
})

onUnmounted(() => {
  stopWelcomeRotation()
})

function goToStep(targetStep: number) {
  if (isTransitioning.value || targetStep === currentStep.value) return
  if (!stepPaneRef.value) {
    currentStep.value = targetStep
    return
  }

  isTransitioning.value = true
  gsap.to(stepPaneRef.value, {
    opacity: 0,
    y: -6,
    duration: 0.18,
    ease: 'power2.in',
    onComplete: async () => {
      currentStep.value = targetStep
      await nextTick()
      if (stepPaneRef.value) {
        gsap.fromTo(
          stepPaneRef.value,
          { opacity: 0, y: 8 },
          {
            opacity: 1,
            y: 0,
            duration: 0.26,
            ease: 'power2.out',
            onComplete: () => {
              isTransitioning.value = false
            },
          },
        )
      } else {
        isTransitioning.value = false
      }
    },
  })
}

async function persistProgress(targetStep: number) {
  try {
    await setupService.saveProgress({
      step: targetStep,
      language: languageStore.languageCode,
      provider_type: selectedProvider.value.id,
      provider_label: selectedProvider.value.label,
      api_key: String(formData.api_key || '').trim(),
      base_url: String(formData.base_url || '').trim(),
      model_name: String(formData.model_name || '').trim(),
      embedding_model_id: selectedEmbeddingId.value,
      embedding_vector_dim:
        selectedEmbeddingModel.value?.metadata.vector_dim ?? embeddingStatus.value.dimensions,
      persona_name: String(formData.persona_name || '').trim(),
      persona_prompt: String(formData.persona_prompt || '').trim(),
      imported_items: importedItems.value,
      sync_imports: currentStep.value >= 6,
      password_enabled: Boolean(formData.password_enabled),
      new_password: String(formData.new_password || ''),
      confirm_password: String(formData.confirm_password || ''),
    })
  } catch {
    // non-blocking draft save
  }
}

async function nextStep() {
  if (!canProceed.value || currentStep.value >= STEPS.value.length) return
  const target = currentStep.value + 1
  await persistProgress(target)
  goToStep(target)
}

async function skipStep() {
  if (currentStep.value >= STEPS.value.length) return
  const target = currentStep.value + 1
  await persistProgress(target)
  goToStep(target)
}

function prevStep() {
  if (currentStep.value <= 1) return
  goToStep(currentStep.value - 1)
}

async function finishSetup() {
  completing.value = true
  submitError.value = ''
  const chosenModel = String(formData.model_name || '').trim()
  try {
    const status = await setupService.completeSetup({
      provider_type: selectedProvider.value.id,
      provider_label: selectedProvider.value.label,
      api_key: String(formData.api_key || '').trim(),
      base_url: String(formData.base_url || '').trim(),
      model_name: chosenModel,
      persona_name: String(formData.persona_name || '').trim(),
      persona_prompt: String(formData.persona_prompt || '').trim(),
      language: languageStore.languageCode,
      embedding_model_id: selectedEmbeddingId.value,
      embedding_vector_dim:
        selectedEmbeddingModel.value?.metadata.vector_dim ?? embeddingStatus.value.dimensions,
      imported_items: importedItems.value,
      password_enabled: Boolean(formData.password_enabled),
      new_password: String(formData.new_password || ''),
      confirm_password: String(formData.confirm_password || ''),
      summary: generatedSummary.value,
    })

    if (cardRef.value) {
      gsap.to(cardRef.value, {
        opacity: 0,
        y: -8,
        duration: 0.25,
        ease: 'power2.in',
        onComplete: () => emit('completed', status),
      })
    } else {
      emit('completed', status)
    }
  } catch (err) {
    submitError.value = err instanceof Error ? err.message : 'Failed to save configuration'
  } finally {
    completing.value = false
  }
}
</script>

<template>
  <div
    class="relative flex min-h-screen items-center justify-center bg-[#f4f7fb] px-4 py-8 text-slate-900 sm:px-6 dark:bg-[#0b0f17] dark:text-slate-100"
  >
    <!-- Top-Right Dark Mode Toggle -->
    <div class="fixed top-4 right-4 z-50">
      <ThemeToggleButton />
    </div>

    <div
      ref="cardRef"
      class="flex w-full max-w-4xl flex-col overflow-hidden rounded-2xl border border-slate-200/90 bg-white shadow-sm lg:min-h-[580px] lg:flex-row dark:border-slate-800 dark:bg-slate-900"
    >
      <!-- Left Rail (Desktop Vertical Stepper) -->
      <aside
        class="flex flex-col justify-between border-b border-slate-200/80 bg-[#f8fafc] p-5 lg:w-64 lg:shrink-0 lg:border-r lg:border-b-0 lg:p-6 dark:border-slate-800 dark:bg-slate-950/60"
      >
        <div>
          <!-- Brand Lockup -->
          <div class="flex items-center gap-2.5">
            <img :src="kancilLogoUrl" alt="Kancil Agent AI" class="size-8" />
            <span class="text-sm font-black tracking-tight text-slate-900 dark:text-white">
              Kancil <span class="text-[#1d63dc] dark:text-sky-400">Agent AI</span>
            </span>
          </div>

          <!-- Mobile Compact Progress -->
          <div class="mt-4 flex items-center gap-1.5 lg:hidden">
            <div
              v-for="step in STEPS"
              :key="`m-${step.id}`"
              class="h-1.5 flex-1 rounded-full transition-colors"
              :class="step.id <= currentStep ? 'bg-[#1d63dc]' : 'bg-slate-200 dark:bg-slate-800'"
            />
          </div>

          <!-- Desktop Vertical Stepper -->
          <nav aria-label="Onboarding progress" class="mt-7 hidden space-y-1 lg:block">
            <div
              v-for="step in STEPS"
              :key="step.id"
              class="flex items-center gap-3 rounded-xl px-3 py-2 text-xs transition"
              :class="
                step.id === currentStep
                  ? 'bg-sky-50 font-bold text-[#1d63dc] dark:bg-sky-950/50 dark:text-sky-400'
                  : step.id < currentStep
                    ? 'font-semibold text-slate-700 dark:text-slate-300'
                    : 'font-medium text-slate-400 dark:text-slate-500'
              "
            >
              <span
                class="flex size-5 shrink-0 items-center justify-center rounded-full text-[10px] font-bold transition"
                :class="
                  step.id === currentStep
                    ? 'bg-[#1d63dc] text-white'
                    : step.id < currentStep
                      ? 'bg-sky-100 text-[#1d63dc] dark:bg-sky-900/70 dark:text-sky-300'
                      : 'border border-slate-300 bg-white text-slate-400 dark:border-slate-700 dark:bg-slate-900'
                "
              >
                <Check v-if="step.id < currentStep" class="size-3" />
                <span v-else>{{ step.id }}</span>
              </span>
              <span class="truncate">{{ step.title }}</span>
            </div>
          </nav>
        </div>

        <div class="hidden border-t border-slate-200/80 pt-4 lg:block dark:border-slate-800">
          <p class="text-[11px] font-medium text-slate-400 dark:text-slate-500">
            {{ language('onboarding.brand.footer') }}
          </p>
        </div>
      </aside>

      <!-- Right Main Content Pane -->
      <div class="flex flex-1 flex-col justify-between p-6 sm:p-8">
        <div ref="stepPaneRef">
          <!-- STEP 1: Welcome Hero -->
          <section
            v-if="currentStep === 1"
            class="flex min-h-[340px] flex-col items-center justify-center px-2 py-6 text-center"
          >
            <img
              :src="kancilLogoUrl"
              alt="Kancil Agent AI"
              class="mb-5 size-20 object-contain"
            />

            <div ref="welcomeHeadingRef">
              <h1
                class="text-2xl font-extrabold tracking-tight text-slate-900 sm:text-3xl dark:text-white"
              >
                {{ currentGreeting }}
              </h1>
            </div>

            <p class="mt-3 max-w-md text-sm leading-relaxed text-slate-500 dark:text-slate-400">
              {{ language('onboarding.welcome.description') }}
            </p>
          </section>

          <!-- STEP 2: Choose Language -->
          <section v-else-if="currentStep === 2" class="space-y-4">
            <div>
              <h2 class="text-xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                {{ language('onboarding.language.title') }}
              </h2>
              <p class="mt-1 text-xs leading-relaxed text-slate-500 dark:text-slate-400">
                {{ language('onboarding.language.subtitle') }}
              </p>
            </div>

            <div class="grid grid-cols-1 gap-3 pt-1 sm:grid-cols-2">
              <button
                v-for="lang in languages"
                :key="lang.code"
                type="button"
                class="flex items-center justify-between gap-3 rounded-xl border p-3.5 text-start transition"
                :class="
                  languageStore.languageCode === lang.code
                    ? 'border-[#1d63dc] bg-sky-50/70 ring-1 ring-[#1d63dc]/30 dark:border-sky-500 dark:bg-sky-950/40'
                    : 'border-slate-200 bg-white hover:border-slate-300 dark:border-slate-800 dark:bg-slate-950/40 dark:hover:border-slate-700'
                "
                @click="languageStore.setLanguage(lang.code)"
              >
                <div class="flex min-w-0 items-center gap-3">
                  <img
                    :src="lang.flag"
                    :alt="lang.label"
                    class="h-6 w-8 shrink-0 rounded border border-slate-200/80 object-cover dark:border-slate-700"
                  />
                  <div class="min-w-0">
                    <p class="truncate text-xs font-extrabold text-slate-900 dark:text-white">
                      {{ lang.nativeLabel }}
                    </p>
                    <p class="mt-0.5 text-[11px] text-slate-500 dark:text-slate-400">
                      {{ lang.label }}
                    </p>
                  </div>
                </div>
                <div class="flex shrink-0 items-center gap-2">
                  <span
                    v-if="lang.rtl"
                    class="rounded-md border border-slate-200 bg-slate-100 px-1.5 py-0.5 text-[10px] font-semibold text-slate-600 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
                  >
                    {{ language('onboarding.language.rtl_badge') }}
                  </span>
                  <span
                    class="flex size-5 shrink-0 items-center justify-center rounded-full border"
                    :class="
                      languageStore.languageCode === lang.code
                        ? 'border-[#1d63dc] bg-[#1d63dc] text-white'
                        : 'border-slate-300 bg-white dark:border-slate-600 dark:bg-slate-900'
                    "
                  >
                    <Check v-if="languageStore.languageCode === lang.code" class="size-3" />
                  </span>
                </div>
              </button>
            </div>
          </section>

          <!-- STEP 3: AI Provider Selection -->
          <section v-else-if="currentStep === 3" class="space-y-4">
            <div>
              <h2 class="text-xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                {{ language('onboarding.provider.title') }}
              </h2>
              <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                {{ language('onboarding.provider.subtitle') }}
              </p>
            </div>

            <!-- Scrollable Provider List Only -->
            <div class="max-h-56 overflow-y-auto pr-1">
              <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
                <button
                  v-for="p in PROVIDERS"
                  :key="p.id"
                  type="button"
                  class="flex items-start justify-between gap-3 rounded-xl border p-3.5 text-left transition"
                  :class="
                    formData.provider_type === p.id
                      ? 'border-[#1d63dc] bg-sky-50/70 ring-2 ring-[#1d63dc]/15 dark:border-sky-500 dark:bg-sky-950/40'
                      : 'border-slate-200 bg-white hover:border-slate-300 hover:bg-slate-50 dark:border-slate-800 dark:bg-slate-950/40 dark:hover:border-slate-700 dark:hover:bg-slate-800/60'
                  "
                  @click="selectProvider(p)"
                >
                  <div>
                    <p class="text-xs font-extrabold text-slate-900 dark:text-white">
                      {{ p.label }}
                    </p>
                    <p class="mt-0.5 text-[11px] text-slate-500 dark:text-slate-400">
                      {{ p.description }}
                    </p>
                  </div>
                  <span
                    class="flex size-5 shrink-0 items-center justify-center rounded-full border"
                    :class="
                      formData.provider_type === p.id
                        ? 'border-[#1d63dc] bg-[#1d63dc] text-white'
                        : 'border-slate-300 bg-white dark:border-slate-600 dark:bg-slate-900'
                    "
                  >
                    <Check v-if="formData.provider_type === p.id" class="size-3" />
                  </span>
                </button>
              </div>
            </div>

            <!-- col-12 DynamicForm: Base URL (OpenAI Compatible only) -> API Key -> Model -> Test -->
            <div
              class="rounded-xl border border-slate-200 bg-[#f8fafc] p-4 dark:border-slate-800 dark:bg-slate-950/40"
            >
              <DynamicForm
                :fields="providerFields"
                :form-data="formData"
                :field-errors="providerFieldErrors"
                :on-change="updateFormField"
              />
            </div>
          </section>

          <!-- STEP 4: Download Offline Embedding Model -->
          <section v-else-if="currentStep === 4" class="space-y-4">
            <div class="flex items-start justify-between gap-2">
              <div>
                <h2 class="text-xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                  {{ language('onboarding.embedding.title') }}
                </h2>
                <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                  {{ language('onboarding.embedding.subtitle') }}
                </p>
              </div>
              <span
                class="rounded-full px-2.5 py-1 text-[11px] font-bold"
                :class="
                  loadingEmbeddingCatalog || downloadingEmbedding
                    ? 'bg-sky-50 text-[#1d63dc] dark:bg-sky-950/60 dark:text-sky-400'
                    : isSelectedEmbeddingReady
                      ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-950/60 dark:text-emerald-400'
                      : 'bg-slate-100 text-slate-500 dark:bg-slate-800 dark:text-slate-400'
                "
              >
                {{
                  loadingEmbeddingCatalog
                    ? language('onboarding.embedding.status.loading')
                    : downloadingEmbedding
                      ? language('onboarding.embedding.status.downloading')
                      : isSelectedEmbeddingReady
                        ? language('onboarding.embedding.status.ready')
                        : language('onboarding.embedding.status.not_downloaded')
                }}
              </span>
            </div>

            <div class="space-y-4">
              <!-- Host Specs & AI Recommendation Banner -->
              <div
                v-if="embeddingCatalog"
                class="rounded-xl border border-sky-200/80 bg-sky-50/70 p-3.5 dark:border-sky-900/60 dark:bg-sky-950/30"
              >
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <div class="flex items-center gap-2 text-xs font-bold text-slate-800 dark:text-slate-100">
                    <Cpu class="size-4 text-[#1d63dc] dark:text-sky-400" />
                    <span>
                      {{ embeddingCatalog.device_specs.cpu_cores }} {{ language('onboarding.embedding.spec.cpu_cores') }} ·
                      {{ Math.round(embeddingCatalog.device_specs.total_ram_mb / 1024) }} GB RAM
                      ({{ Math.round(embeddingCatalog.device_specs.available_ram_mb / 1024) }} GB {{ language('onboarding.embedding.spec.free') }}) ·
                      {{ embeddingCatalog.device_specs.os }}/{{ embeddingCatalog.device_specs.arch }}
                    </span>
                  </div>
                  <span
                    class="rounded-full px-2 py-0.5 text-[10px] font-bold uppercase tracking-wide"
                    :class="
                      embeddingCatalog.ai_recommendation.generated_by === 'ai'
                        ? 'bg-[#1d63dc] text-white'
                        : 'bg-slate-200 text-slate-700 dark:bg-slate-800 dark:text-slate-200'
                    "
                  >
                    {{
                      embeddingCatalog.ai_recommendation.generated_by === 'ai'
                        ? language('onboarding.embedding.badge.ai_recommended')
                        : language('onboarding.embedding.badge.hardware_match')
                    }}
                  </span>
                </div>
                <p class="mt-1.5 text-xs leading-relaxed text-slate-600 dark:text-slate-300">
                  {{ embeddingCatalog.ai_recommendation.reason }}
                </p>
              </div>

              <!-- Searchable Dropdown with Hover Tooltips (Notes) -->
              <DynamicForm
                :fields="embeddingModelFields"
                :form-data="formData"
                :on-change="updateFormField"
              />

              <!-- Selected Model Details -->
              <div
                v-if="selectedEmbeddingModel"
                class="flex items-start gap-3 rounded-xl border border-slate-200/80 bg-white p-3.5 dark:border-slate-800 dark:bg-slate-900/60"
              >
                <div
                  class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-sky-50 text-[#1d63dc] dark:bg-sky-950/60 dark:text-sky-400"
                >
                  <HardDrive class="size-4" />
                </div>
                <div class="min-w-0 flex-1 space-y-1">
                  <div class="flex flex-wrap items-center gap-2">
                    <p class="truncate font-mono text-xs font-extrabold text-slate-900 dark:text-white">
                      {{ selectedEmbeddingModel.id }}
                    </p>
                    <span class="rounded bg-slate-100 px-1.5 py-0.5 text-[10px] font-semibold text-slate-600 dark:bg-slate-800 dark:text-slate-300">
                      {{ selectedEmbeddingModel.metadata.size }}
                    </span>
                    <span class="rounded bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] font-semibold text-slate-600 dark:bg-slate-800 dark:text-slate-300">
                      {{ selectedEmbeddingModel.metadata.vector_dim }}-dim
                    </span>
                  </div>
                  <p class="text-[11px] text-slate-500 dark:text-slate-400">
                    {{ language('onboarding.embedding.spec.min') }}: {{ selectedEmbeddingModel.metadata.min_spec }} ·
                    {{ language('onboarding.embedding.spec.rec') }}: {{ selectedEmbeddingModel.metadata.rec_spec }}
                  </p>
                  <p class="text-[11px] leading-relaxed text-slate-600 dark:text-slate-300">
                    {{ selectedEmbeddingModel.tooltip }}
                  </p>
                </div>
              </div>

              <div class="flex flex-wrap items-center gap-2.5">
                <button
                  type="button"
                  :disabled="
                    loadingEmbeddingCatalog ||
                    downloadingEmbedding ||
                    isSelectedEmbeddingReady ||
                    !selectedEmbeddingId
                  "
                  class="inline-flex items-center gap-2 rounded-xl bg-[#1d63dc] px-4 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc] disabled:cursor-not-allowed disabled:opacity-55"
                  @click="handleDownloadEmbedding"
                >
                  <Loader2
                    v-if="loadingEmbeddingCatalog || downloadingEmbedding"
                    class="size-3.5 animate-spin"
                  />
                  <CheckCircle2 v-else-if="isSelectedEmbeddingReady" class="size-3.5" />
                  <Download v-else class="size-3.5" />
                  <span>
                    {{
                      loadingEmbeddingCatalog
                        ? language('onboarding.embedding.button.loading')
                        : downloadingEmbedding
                          ? language('onboarding.embedding.button.downloading')
                          : isSelectedEmbeddingReady
                            ? language('onboarding.embedding.button.ready')
                            : language('onboarding.embedding.button.download')
                    }}
                  </span>
                </button>

                <button
                  v-if="!loadingEmbeddingCatalog && !downloadingEmbedding && isSelectedEmbeddingReady"
                  type="button"
                  :disabled="testingEmbedding"
                  class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs font-bold text-slate-700 transition hover:border-[#1d63dc]/40 hover:bg-sky-50 hover:text-[#1d63dc] disabled:opacity-55 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800"
                  @click="handleTestEmbedding"
                >
                  <Loader2 v-if="testingEmbedding" class="size-3.5 animate-spin" />
                  <Sparkles v-else class="size-3.5 text-[#1d63dc] dark:text-sky-400" />
                  <span>
                    {{
                      testingEmbedding
                        ? language('onboarding.embedding.button.testing')
                        : language('onboarding.embedding.button.test')
                    }}
                  </span>
                </button>
              </div>

              <div
                v-if="downloadingEmbedding"
                class="space-y-2 rounded-xl border border-sky-200/80 bg-sky-50/60 p-3.5 dark:border-sky-900/60 dark:bg-sky-950/30"
              >
                <div class="flex items-center justify-between text-[11px] font-semibold text-[#1d63dc] dark:text-sky-400">
                  <span>{{ language('onboarding.embedding.downloading_hint') }}</span>
                  <span class="font-mono">{{ selectedEmbeddingId }}</span>
                </div>
                <div class="h-1.5 w-full overflow-hidden rounded-full bg-sky-200/70 dark:bg-sky-900/60">
                  <div class="download-loader-bar h-full w-2/5 rounded-full bg-[#1d63dc]" />
                </div>
              </div>

              <p
                v-if="embeddingTestResult"
                class="rounded-lg border border-emerald-200 bg-emerald-50/70 px-3 py-2 font-mono text-[11px] text-emerald-700 dark:border-emerald-900/60 dark:bg-emerald-950/30 dark:text-emerald-400"
              >
                {{ embeddingTestResult }}
              </p>

              <p v-if="embeddingError" class="text-xs font-semibold text-red-600 dark:text-red-400">
                {{ embeddingError }}
              </p>
            </div>
          </section>

          <!-- STEP 5: Setup Persona (Optional) -->
          <section v-else-if="currentStep === 5" class="space-y-4">
            <div class="flex items-start justify-between gap-2">
              <div>
                <h2 class="text-xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                  {{ language('onboarding.persona.title') }}
                </h2>
                <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                  {{ language('onboarding.persona.subtitle') }}
                </p>
              </div>
              <span
                class="rounded-full bg-slate-100 px-2.5 py-1 text-[11px] font-semibold text-slate-500 dark:bg-slate-800 dark:text-slate-400"
              >
                Optional
              </span>
            </div>

            <div class="flex flex-wrap gap-2">
              <button
                v-for="preset in PERSONA_PRESETS"
                :key="preset.name"
                type="button"
                class="rounded-full border border-slate-200 bg-slate-50 px-3 py-1.5 text-[11px] font-semibold text-slate-700 transition hover:border-[#1d63dc]/40 hover:bg-sky-50 hover:text-[#1d63dc] dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300 dark:hover:border-sky-500/40 dark:hover:text-sky-400"
                @click="applyPreset(preset)"
              >
                + {{ preset.name }}
              </button>
            </div>

            <div
              class="rounded-xl border border-slate-200 bg-[#f8fafc] p-4 dark:border-slate-800 dark:bg-slate-950/40"
            >
              <DynamicForm
                :fields="personaFields"
                :form-data="formData"
                :on-change="updateFormField"
              />
            </div>
          </section>

          <!-- STEP 6: Import Skills / Workflows / Rules (Optional) -->
          <section v-else-if="currentStep === 6" class="space-y-4">
            <div class="flex items-start justify-between gap-2">
              <div>
                <h2 class="text-xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                  {{ language('onboarding.import.title') }}
                </h2>
                <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                  {{ language('onboarding.import.subtitle') }}
                </p>
              </div>
              <span
                class="rounded-full bg-slate-100 px-2.5 py-1 text-[11px] font-semibold text-slate-500 dark:bg-slate-800 dark:text-slate-400"
              >
                Optional
              </span>
            </div>

            <div
              class="flex cursor-pointer flex-col items-center justify-center rounded-2xl border-2 border-dashed border-slate-300 bg-[#f8fafc] px-4 py-8 text-center transition hover:border-[#1d63dc] hover:bg-sky-50/40 dark:border-slate-700 dark:bg-slate-950/40 dark:hover:border-sky-500 dark:hover:bg-sky-950/20"
              @click="fileInputRef?.click()"
              @dragover.prevent
              @drop.prevent="handleDrop"
            >
              <input
                ref="fileInputRef"
                type="file"
                accept=".zip,.md,.markdown"
                multiple
                class="hidden"
                @change="handleFileSelect"
              />
              <Loader2 v-if="importing" class="mb-2 size-7 animate-spin text-[#1d63dc]" />
              <FileUp v-else class="mb-2 size-7 text-[#1d63dc]" />
              <p class="text-xs font-bold text-slate-800 dark:text-slate-200">
                {{
                  importing
                    ? language('onboarding.import.dropzone.parsing')
                    : language('onboarding.import.dropzone.title')
                }}
              </p>
              <p class="mt-1 text-[11px] text-slate-500 dark:text-slate-400">
                {{ language('onboarding.import.dropzone.subtitle') }}
              </p>
            </div>

            <p v-if="importError" class="text-xs font-semibold text-red-600 dark:text-red-400">
              {{ importError }}
            </p>

            <div v-if="importedItems.length" class="space-y-2">
              <p class="text-xs font-bold text-slate-700 dark:text-slate-300">
                Imported Items ({{ importedItems.length }})
              </p>
              <div class="max-h-44 space-y-1.5 overflow-y-auto pr-1">
                <div
                  v-for="(item, idx) in importedItems"
                  :key="`${item.filename}-${idx}`"
                  class="flex items-center justify-between gap-2 rounded-xl border border-slate-200 bg-white px-3 py-2 dark:border-slate-800 dark:bg-slate-950/40"
                >
                  <div class="flex min-w-0 items-center gap-2">
                    <span
                      class="rounded bg-sky-50 px-2 py-0.5 text-[10px] font-bold text-[#1d63dc] uppercase dark:bg-sky-950 dark:text-sky-400"
                    >
                      {{ item.kind }}
                    </span>
                    <span class="truncate text-xs font-semibold text-slate-800 dark:text-slate-200">
                      {{ item.name }}
                    </span>
                    <span class="hidden truncate font-mono text-[10px] text-slate-400 sm:inline">
                      {{ item.filename }}
                    </span>
                  </div>
                  <button
                    type="button"
                    aria-label="Remove imported item"
                    class="rounded-lg p-1 text-slate-400 transition hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40"
                    @click="removeImportedItem(idx)"
                  >
                    <Trash2 class="size-3.5" />
                  </button>
                </div>
              </div>
            </div>
          </section>

          <!-- STEP 7: Access Password (via DynamicForm) -->
          <section v-else-if="currentStep === 7" class="space-y-4">
            <div>
              <h2 class="text-xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                {{ language('onboarding.security.title') }}
              </h2>
              <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                {{ language('onboarding.security.subtitle') }}
              </p>
            </div>

            <div
              class="rounded-xl border border-slate-200 bg-[#f8fafc] p-4 dark:border-slate-800 dark:bg-slate-950/40"
            >
              <DynamicForm
                :fields="passwordFields"
                :form-data="formData"
                :field-errors="passwordFieldErrors"
                :on-change="updateFormField"
              />
            </div>
          </section>

          <!-- STEP 7: Setup Done & AI-Generated Summary -->
          <section v-else class="space-y-4">
            <div class="flex items-center gap-3">
              <div
                class="flex size-10 items-center justify-center rounded-xl bg-emerald-50 text-emerald-600 dark:bg-emerald-950/60 dark:text-emerald-400"
              >
                <CheckCircle2 class="size-5" />
              </div>
              <div>
                <h2 class="text-xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                  {{ language('onboarding.summary.title') }}
                </h2>
                <p class="text-xs text-slate-500 dark:text-slate-400">
                  {{ language('onboarding.summary.subtitle') }}
                </p>
              </div>
            </div>

            <!-- AI-Generated Summary Box -->
            <div
              class="rounded-xl border border-sky-200 bg-sky-50/60 p-4 dark:border-sky-900/60 dark:bg-sky-950/30"
            >
              <div class="mb-2 flex items-center justify-between">
                <span
                  class="inline-flex items-center gap-1.5 text-xs font-bold text-[#1d63dc] dark:text-sky-400"
                >
                  <Sparkles class="size-3.5" :class="generatingSummary ? 'animate-pulse' : ''" />
                  <span :class="generatingSummary ? 'ai-text-shimmer' : ''">
                    {{
                      generatingSummary
                        ? language('onboarding.summary.generating')
                        : language('onboarding.step.summary')
                    }}
                  </span>
                </span>
                <span
                  v-if="!generatingSummary"
                  class="rounded-full bg-white px-2 py-0.5 text-[10px] font-bold text-slate-500 dark:bg-slate-900 dark:text-slate-400"
                >
                  {{
                    summarySource === 'ai'
                      ? language('onboarding.summary.badge.ai')
                      : language('onboarding.summary.badge.default')
                  }}
                </span>
              </div>

              <div v-if="generatingSummary" class="space-y-2 py-1">
                <div class="h-3 w-full animate-pulse rounded bg-sky-200/70 dark:bg-sky-900/60" />
                <div class="h-3 w-5/6 animate-pulse rounded bg-sky-200/70 dark:bg-sky-900/60" />
              </div>
              <p v-else class="text-xs leading-relaxed text-slate-700 dark:text-slate-300">
                {{ generatedSummary }}
              </p>
              <p
                v-if="summaryWarning && !generatingSummary"
                class="mt-2 text-[11px] text-amber-700 dark:text-amber-400"
              >
                {{ summaryWarning }}
              </p>
            </div>

            <!-- Structured Summary Cards -->
            <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div
                class="rounded-xl border border-slate-200 bg-white p-3.5 dark:border-slate-800 dark:bg-slate-950/40"
              >
                <div class="flex items-center gap-2 text-xs font-bold text-slate-500 dark:text-slate-400">
                  <Cpu class="size-3.5 text-[#1d63dc] dark:text-sky-400" />
                  <span>{{ language('onboarding.summary.card.provider') }}</span>
                </div>
                <p class="mt-1 text-sm font-extrabold text-slate-900 dark:text-white">
                  {{ selectedProvider.label }}
                </p>
                <p class="mt-0.5 font-mono text-[11px] text-slate-500 dark:text-slate-400">
                  {{ String(formData.model_name || '') || '-' }}
                </p>
              </div>

              <div
                class="rounded-xl border border-slate-200 bg-white p-3.5 dark:border-slate-800 dark:bg-slate-950/40"
              >
                <div class="flex items-center gap-2 text-xs font-bold text-slate-500 dark:text-slate-400">
                  <Globe class="size-3.5 text-[#1d63dc] dark:text-sky-400" />
                  <span>{{ language('onboarding.summary.card.language') }}</span>
                </div>
                <p class="mt-1 text-sm font-extrabold text-slate-900 dark:text-white">
                  {{ languages.find((l) => l.code === languageStore.languageCode)?.nativeLabel }}
                </p>
                <p class="mt-0.5 font-mono text-[11px] text-slate-500 dark:text-slate-400">
                  {{ languageStore.direction.toUpperCase() }}
                </p>
              </div>

              <div
                class="rounded-xl border border-slate-200 bg-white p-3.5 dark:border-slate-800 dark:bg-slate-950/40"
              >
                <div class="flex items-center gap-2 text-xs font-bold text-slate-500 dark:text-slate-400">
                  <UserCheck class="size-3.5 text-[#1d63dc] dark:text-sky-400" />
                  <span>{{ language('onboarding.summary.card.persona') }}</span>
                </div>
                <p class="mt-1 text-sm font-extrabold text-slate-900 dark:text-white">
                  {{ String(formData.persona_name || '').trim() || language('onboarding.summary.card.persona_default') }}
                </p>
                <p class="mt-0.5 truncate text-[11px] text-slate-500 dark:text-slate-400">
                  {{
                    String(formData.persona_prompt || '').trim()
                      ? language('onboarding.summary.card.persona_custom_desc')
                      : language('onboarding.summary.card.persona_default_desc')
                  }}
                </p>
              </div>

              <div
                class="rounded-xl border border-slate-200 bg-white p-3.5 dark:border-slate-800 dark:bg-slate-950/40"
              >
                <div class="flex items-center gap-2 text-xs font-bold text-slate-500 dark:text-slate-400">
                  <FileCode2 class="size-3.5 text-[#1d63dc] dark:text-sky-400" />
                  <span>{{ language('onboarding.summary.card.imports') }}</span>
                </div>
                <p class="mt-1 text-sm font-extrabold text-slate-900 dark:text-white">
                  {{ importedItems.length }} {{ language('onboarding.summary.card.imports_unit') }}
                </p>
                <p class="mt-0.5 truncate text-[11px] text-slate-500 dark:text-slate-400">
                  {{
                    importedItems.length
                      ? importedItems.map((i) => i.name).join(', ')
                      : language('onboarding.summary.card.imports_none')
                  }}
                </p>
              </div>

              <div
                class="rounded-xl border border-slate-200 bg-white p-3.5 sm:col-span-2 dark:border-slate-800 dark:bg-slate-950/40"
              >
                <div class="flex items-center gap-2 text-xs font-bold text-slate-500 dark:text-slate-400">
                  <Lock class="size-3.5 text-[#1d63dc] dark:text-sky-400" />
                  <span>{{ language('onboarding.summary.card.security') }}</span>
                </div>
                <p class="mt-1 text-sm font-extrabold text-slate-900 dark:text-white">
                  {{
                    formData.password_enabled
                      ? language('onboarding.summary.card.security_protected')
                      : language('onboarding.summary.card.security_open')
                  }}
                </p>
                <p class="mt-0.5 text-[11px] text-slate-500 dark:text-slate-400">
                  {{
                    formData.password_enabled
                      ? language('onboarding.summary.card.security_protected_desc')
                      : language('onboarding.summary.card.security_open_desc')
                  }}
                </p>
              </div>
            </div>

            <p v-if="submitError" class="text-xs font-semibold text-red-600 dark:text-red-400">
              {{ submitError }}
            </p>
          </section>
        </div>

        <!-- Bottom Action Bar -->
        <div
          class="mt-8 flex items-center justify-between border-t border-slate-100 pt-5 dark:border-slate-800"
        >
          <div class="flex items-center gap-3">
            <button
              v-if="currentStep > 1"
              type="button"
              class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs font-bold text-slate-700 transition hover:bg-slate-50 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200 dark:hover:bg-slate-800"
              @click="prevStep"
            >
              <ArrowLeft class="size-3.5 rtl:rotate-180" />
              <span>{{ language('common.action.back') }}</span>
            </button>
            <span class="text-xs font-medium text-slate-400 dark:text-slate-500">
              {{ currentStep }} / {{ STEPS.length }}
            </span>
          </div>

          <div class="flex items-center gap-2">
            <button
              v-if="currentStep >= 5 && currentStep < STEPS.length"
              type="button"
              class="rounded-xl px-3.5 py-2 text-xs font-semibold text-slate-500 transition hover:bg-slate-100 hover:text-slate-800 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-200"
              @click="skipStep"
            >
              {{ language('common.action.skip') }}
            </button>

            <button
              v-if="currentStep < STEPS.length"
              type="button"
              :disabled="!canProceed || isTransitioning"
              class="inline-flex items-center gap-1.5 rounded-xl bg-[#1d63dc] px-5 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc] disabled:cursor-not-allowed disabled:opacity-45"
              @click="nextStep"
            >
              <span>
                {{
                  currentStep === 1
                    ? language('onboarding.button.get_started')
                    : language('common.action.continue')
                }}
              </span>
              <ArrowRight class="size-3.5 rtl:rotate-180" />
            </button>

            <button
              v-else
              type="button"
              :disabled="completing || generatingSummary"
              class="inline-flex items-center gap-1.5 rounded-xl bg-[#1d63dc] px-5 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc] disabled:cursor-not-allowed disabled:opacity-50"
              @click="finishSetup"
            >
              <Loader2 v-if="completing" class="size-3.5 animate-spin" />
              <span>
                {{
                  completing
                    ? language('common.action.saving')
                    : language('onboarding.button.launch')
                }}
              </span>
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.ai-text-shimmer {
  background: linear-gradient(
    90deg,
    #1d63dc 0%,
    #1d63dc 35%,
    #93c5fd 50%,
    #1d63dc 65%,
    #1d63dc 100%
  );
  background-size: 200% 100%;
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
  animation: ai-shimmer-sweep 1.3s linear infinite;
}

@keyframes ai-shimmer-sweep {
  0% {
    background-position: 200% 0;
  }
  100% {
    background-position: -200% 0;
  }
}

.download-loader-bar {
  animation: download-bar-slide 1.2s ease-in-out infinite;
}

@keyframes download-bar-slide {
  0% {
    transform: translateX(-100%);
  }
  100% {
    transform: translateX(260%);
  }
}
</style>
