<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import gsap from 'gsap'
import {
  ArrowLeft,
  ArrowRight,
  Check,
  CheckCircle2,
  Cpu,
  Download,
  FileCode2,
  FileUp,
  HardDrive,
  Layers,
  Loader2,
  Lock,
  ShieldCheck,
  Sparkles,
  Trash2,
  UserCheck,
} from 'lucide-vue-next'
import ThemeToggleButton from '@/components/common/ThemeToggleButton.vue'
import DynamicForm from '@/components/pkg/DynamicForm.vue'
import type {
  DynamicFormField,
  DynamicFormFieldOption,
} from '@/components/pkg/dynamic/types'
import {
  setupService,
  type EmbeddingCatalogResult,
  type EmbeddingStatus,
  type EnrichedEmbeddingModel,
  type ImportedItem,
  type SetupStatus,
} from '@/services/setup.service'
import kancilLogoUrl from '@/assets/kancil-logo.svg'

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

const STEPS = [
  { id: 1, title: 'Welcome' },
  { id: 2, title: 'AI Provider' },
  { id: 3, title: 'Embedding Model' },
  { id: 4, title: 'Persona' },
  { id: 5, title: 'Import Skills & Rules' },
  { id: 6, title: 'Access Security' },
  { id: 7, title: 'AI Summary' },
]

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

const isModelEnabled = computed(() => {
  if (selectedProvider.value.needsBaseUrl) {
    return String(formData.base_url || '').trim().length > 0
  }
  return String(formData.api_key || '').trim().length > 0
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
    label: 'Base URL',
    type: 'url',
    col: 12,
    required: true,
    placeholder: 'http://localhost:11434/v1',
    hiddenFn: (fd) => fd.provider_type !== 'openai_compatible',
  },
  {
    key: 'api_key',
    label: 'API Key',
    type: 'password',
    col: 12,
    disableAutofill: true,
    required: !selectedProvider.value.needsBaseUrl,
    placeholder: selectedProvider.value.needsBaseUrl
      ? 'Optional for local OpenAI Compatible endpoint'
      : 'Enter provider API key...',
  },
  {
    key: 'model_name',
    label: 'Model',
    type: 'select',
    col: 12,
    required: true,
    disabled: !isModelEnabled.value,
    selectLoading: loadingModels.value,
    placeholder: isModelEnabled.value
      ? 'Search & select model...'
      : selectedProvider.value.needsBaseUrl
        ? 'Enter Base URL first to load models...'
        : 'Enter API Key first to load models...',
    selectOptions: modelOptions.value,
    onSelectOpen: handleOpenModelDropdown,
  },
  {
    key: 'test_connection',
    type: 'button',
    col: 12,
    disabled: !String(formData.model_name || '').trim(),
    buttonLabel: 'Test Connection',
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
    label: 'Local Embedding Model',
    type: 'select',
    col: 12,
    required: true,
    selectLoading: loadingEmbeddingCatalog.value,
    placeholder: loadingEmbeddingCatalog.value
      ? 'Detecting hardware & asking AI for recommendation...'
      : 'Search & select local embedding model...',
    selectOptions: (embeddingCatalog.value?.models ?? []).map((m) => ({
      label: m.label,
      value: m.id,
      tooltip: m.tooltip,
      badge: m.is_recommended ? 'AI Recommended' : m.status,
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

// Step 4: Persona
const personaFields: DynamicFormField[] = [
  {
    key: 'persona_name',
    label: 'Persona Name',
    type: 'text',
    col: 12,
    placeholder: 'e.g., Kancil Engineering Assistant',
  },
  {
    key: 'persona_prompt',
    label: 'System Prompt',
    type: 'textarea',
    col: 12,
    rows: 4,
    placeholder: 'Describe tone, domain focus, or formatting rules...',
  },
]

// Step 6: Access Security
const passwordFields: DynamicFormField[] = [
  {
    key: 'password_enabled',
    label: 'Require Password to Access Kancil?',
    type: 'switch',
    col: 12,
    placeholder: 'Protect your workspace with a local access password',
    booleanDefault: false,
  },
  {
    key: 'new_password',
    label: 'New Password',
    type: 'password',
    col: 12,
    placeholder: 'Minimum 6 characters',
    showOnTrue: 'password_enabled',
  },
  {
    key: 'confirm_password',
    label: 'Confirm Password',
    type: 'password',
    col: 12,
    placeholder: 'Re-enter new password',
    showOnTrue: 'password_enabled',
  },
]

const passwordFieldErrors = computed<Record<string, string | null>>(() => {
  const errs: Record<string, string | null> = {}
  if (!formData.password_enabled) return errs
  const newPwd = String(formData.new_password || '')
  const confirmPwd = String(formData.confirm_password || '')
  if (newPwd.length > 0 && newPwd.length < 6) {
    errs.new_password = 'Password must be at least 6 characters.'
  }
  if (confirmPwd.length > 0 && newPwd !== confirmPwd) {
    errs.confirm_password = 'Passwords do not match.'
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
  if (currentStep.value === 2) {
    if (selectedProvider.value.needsBaseUrl && !String(formData.base_url || '').trim()) {
      return false
    }
    return connectionSuccess.value && Boolean(String(formData.model_name || '').trim())
  }
  if (currentStep.value === 3) {
    return (
      !loadingEmbeddingCatalog.value &&
      !downloadingEmbedding.value &&
      isSelectedEmbeddingReady.value
    )
  }
  if (currentStep.value === 6 && formData.password_enabled) {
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

watch(currentStep, (step) => {
  if (step === 3) {
    void refreshEmbeddingStatus()
    void loadEmbeddingCatalog()
  }
  if (step === 7) {
    void loadAISummary()
  }
})

onMounted(() => {
  void refreshEmbeddingStatus()
  if (cardRef.value) {
    gsap.fromTo(
      cardRef.value,
      { opacity: 0, y: 14 },
      { opacity: 1, y: 0, duration: 0.45, ease: 'power2.out' },
    )
  }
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

function nextStep() {
  if (!canProceed.value || currentStep.value >= STEPS.length) return
  goToStep(currentStep.value + 1)
}

function skipStep() {
  if (currentStep.value >= STEPS.length) return
  goToStep(currentStep.value + 1)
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
              <span class="truncate">{{ step.id }}. {{ step.title }}</span>
            </div>
          </nav>
        </div>

        <div class="hidden border-t border-slate-200/80 pt-4 lg:block dark:border-slate-800">
          <p class="text-[11px] font-medium text-slate-400 dark:text-slate-500">
            Quick Setup · SWCS Foundation
          </p>
        </div>
      </aside>

      <!-- Right Main Content Pane -->
      <div class="flex flex-1 flex-col justify-between p-6 sm:p-8">
        <div ref="stepPaneRef">
          <!-- STEP 1: Welcome -->
          <section v-if="currentStep === 1" class="space-y-5">
            <div>
              <h1
                class="text-2xl font-extrabold tracking-tight text-slate-900 sm:text-[26px] dark:text-white"
              >
                Welcome to Kancil
              </h1>
              <p class="mt-1.5 text-sm leading-relaxed text-slate-500 dark:text-slate-400">
                Configure your personal AI agent workspace, tools, and offline embeddings in under a
                minute.
              </p>
            </div>

            <div class="space-y-3 pt-1">
              <div
                class="flex items-start gap-3.5 rounded-xl border border-slate-200/90 bg-white p-4 dark:border-slate-800 dark:bg-slate-950/40"
              >
                <div
                  class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-sky-50 text-[#1d63dc] dark:bg-sky-950/60 dark:text-sky-400"
                >
                  <Cpu class="size-4" />
                </div>
                <div>
                  <p class="text-xs font-extrabold text-slate-900 dark:text-white">
                    Multi-Provider AI
                  </p>
                  <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                    Connect OpenAI, Anthropic, Gemini, DeepSeek, Command Code, Groq, or custom
                    endpoints.
                  </p>
                </div>
              </div>

              <div
                class="flex items-start gap-3.5 rounded-xl border border-slate-200/90 bg-white p-4 dark:border-slate-800 dark:bg-slate-950/40"
              >
                <div
                  class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-300"
                >
                  <Layers class="size-4" />
                </div>
                <div>
                  <p class="text-xs font-extrabold text-slate-900 dark:text-white">
                    Offline Embeddings & Custom Rules
                  </p>
                  <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                    Run local text embeddings offline and import ZIP or Markdown customizations.
                  </p>
                </div>
              </div>

              <div
                class="flex items-start gap-3.5 rounded-xl border border-slate-200/90 bg-white p-4 dark:border-slate-800 dark:bg-slate-950/40"
              >
                <div
                  class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-slate-100 text-slate-700 dark:bg-slate-800 dark:text-slate-300"
                >
                  <ShieldCheck class="size-4" />
                </div>
                <div>
                  <p class="text-xs font-extrabold text-slate-900 dark:text-white">
                    Private & Self-Contained
                  </p>
                  <p class="mt-0.5 text-xs text-slate-500 dark:text-slate-400">
                    Runs locally on your machine with optional password protection for your
                    workspace.
                  </p>
                </div>
              </div>
            </div>
          </section>

          <!-- STEP 2: AI Provider Selection -->
          <section v-else-if="currentStep === 2" class="space-y-4">
            <div>
              <h2 class="text-xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                Choose AI Provider
              </h2>
              <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                Select the AI provider Kancil will use.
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

          <!-- STEP 3: Download Offline Embedding Model -->
          <section v-else-if="currentStep === 3" class="space-y-4">
            <div class="flex items-start justify-between gap-2">
              <div>
                <h2 class="text-xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                  Download Embedding Model
                </h2>
                <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                  Download the local embedding model for completely offline vector search and memory.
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
                    ? 'Loading...'
                    : downloadingEmbedding
                      ? 'Downloading...'
                      : isSelectedEmbeddingReady
                        ? 'Ready'
                        : 'Not Downloaded'
                }}
              </span>
            </div>

            <div
              class="space-y-4 rounded-xl border border-slate-200 bg-[#f8fafc] p-5 dark:border-slate-800 dark:bg-slate-950/40"
            >
              <!-- Host Specs & AI Recommendation Banner -->
              <div
                v-if="embeddingCatalog"
                class="rounded-xl border border-sky-200/80 bg-sky-50/70 p-3.5 dark:border-sky-900/60 dark:bg-sky-950/30"
              >
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <div class="flex items-center gap-2 text-xs font-bold text-slate-800 dark:text-slate-100">
                    <Cpu class="size-4 text-[#1d63dc] dark:text-sky-400" />
                    <span>
                      {{ embeddingCatalog.device_specs.cpu_cores }} CPU Cores ·
                      {{ Math.round(embeddingCatalog.device_specs.total_ram_mb / 1024) }} GB RAM
                      ({{ Math.round(embeddingCatalog.device_specs.available_ram_mb / 1024) }} GB free) ·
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
                        ? 'AI Recommended'
                        : 'Hardware Match'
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
                  </div>
                  <p class="text-[11px] text-slate-500 dark:text-slate-400">
                    Min: {{ selectedEmbeddingModel.metadata.min_spec }} · Rec:
                    {{ selectedEmbeddingModel.metadata.rec_spec }}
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
                        ? 'Loading models...'
                        : downloadingEmbedding
                          ? 'Downloading model...'
                          : isSelectedEmbeddingReady
                            ? 'Model Ready Offline'
                            : 'Download Selected Model'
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
                  <span>{{ testingEmbedding ? 'Testing...' : 'Test Offline Embedding' }}</span>
                </button>
              </div>

              <div
                v-if="downloadingEmbedding"
                class="space-y-2 rounded-xl border border-sky-200/80 bg-sky-50/60 p-3.5 dark:border-sky-900/60 dark:bg-sky-950/30"
              >
                <div class="flex items-center justify-between text-[11px] font-semibold text-[#1d63dc] dark:text-sky-400">
                  <span>Downloading ONNX model &amp; tokenizer from Hugging Face...</span>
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

          <!-- STEP 4: Setup Persona (Optional) -->
          <section v-else-if="currentStep === 4" class="space-y-4">
            <div class="flex items-start justify-between gap-2">
              <div>
                <h2 class="text-xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                  Setup Persona
                </h2>
                <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                  Give Kancil a custom name and system instructions, or skip to use the default
                  persona.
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

          <!-- STEP 5: Import Skills / Workflows / Rules (Optional) -->
          <section v-else-if="currentStep === 5" class="space-y-4">
            <div class="flex items-start justify-between gap-2">
              <div>
                <h2 class="text-xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                  Import Skills, Workflows & Rules
                </h2>
                <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                  Upload ZIP archives or Markdown files to load custom agent instructions into
                  Kancil.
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
                Click to select or drag & drop ZIP or Markdown files
              </p>
              <p class="mt-1 text-[11px] text-slate-500 dark:text-slate-400">
                Files inside skills, workflows, or rules folders are auto-classified.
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

          <!-- STEP 6: Access Password (via DynamicForm) -->
          <section v-else-if="currentStep === 6" class="space-y-4">
            <div>
              <h2 class="text-xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                Access Security
              </h2>
              <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                Optionally protect Kancil with a local access password.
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
                  Setup Complete
                </h2>
                <p class="text-xs text-slate-500 dark:text-slate-400">
                  Review your AI-generated configuration summary before launching Kancil.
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
                    {{ generatingSummary ? 'Kancil AI is generating summary...' : 'AI Summary' }}
                  </span>
                </span>
                <span
                  v-if="!generatingSummary"
                  class="rounded-full bg-white px-2 py-0.5 text-[10px] font-bold text-slate-500 dark:bg-slate-900 dark:text-slate-400"
                >
                  {{ summarySource === 'ai' ? 'Generated by AI' : 'Local Summary' }}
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
                  <span>AI Provider</span>
                </div>
                <p class="mt-1 text-sm font-extrabold text-slate-900 dark:text-white">
                  {{ selectedProvider.label }}
                </p>
                <p class="mt-0.5 font-mono text-[11px] text-slate-500 dark:text-slate-400">
                  {{ String(formData.model_name || '') || 'Not selected' }}
                </p>
              </div>

              <div
                class="rounded-xl border border-slate-200 bg-white p-3.5 dark:border-slate-800 dark:bg-slate-950/40"
              >
                <div class="flex items-center gap-2 text-xs font-bold text-slate-500 dark:text-slate-400">
                  <HardDrive class="size-3.5 text-[#1d63dc] dark:text-sky-400" />
                  <span>Offline Embedding</span>
                </div>
                <p class="mt-1 text-sm font-extrabold text-slate-900 dark:text-white">
                  {{ embeddingStatus.ready ? 'Ready Offline' : 'Skipped' }}
                </p>
                <p class="mt-0.5 truncate font-mono text-[11px] text-slate-500 dark:text-slate-400">
                  {{ embeddingStatus.model_id }} ({{ embeddingStatus.dimensions }}-dim)
                </p>
              </div>

              <div
                class="rounded-xl border border-slate-200 bg-white p-3.5 dark:border-slate-800 dark:bg-slate-950/40"
              >
                <div class="flex items-center gap-2 text-xs font-bold text-slate-500 dark:text-slate-400">
                  <UserCheck class="size-3.5 text-[#1d63dc] dark:text-sky-400" />
                  <span>Persona</span>
                </div>
                <p class="mt-1 text-sm font-extrabold text-slate-900 dark:text-white">
                  {{ String(formData.persona_name || '').trim() || 'Default Kancil Assistant' }}
                </p>
                <p class="mt-0.5 truncate text-[11px] text-slate-500 dark:text-slate-400">
                  {{ String(formData.persona_prompt || '').trim() || 'Standard helpful mode' }}
                </p>
              </div>

              <div
                class="rounded-xl border border-slate-200 bg-white p-3.5 dark:border-slate-800 dark:bg-slate-950/40"
              >
                <div class="flex items-center gap-2 text-xs font-bold text-slate-500 dark:text-slate-400">
                  <FileCode2 class="size-3.5 text-[#1d63dc] dark:text-sky-400" />
                  <span>Imported Customizations</span>
                </div>
                <p class="mt-1 text-sm font-extrabold text-slate-900 dark:text-white">
                  {{ importedItems.length }} file(s)
                </p>
                <p class="mt-0.5 truncate text-[11px] text-slate-500 dark:text-slate-400">
                  {{
                    importedItems.length
                      ? importedItems.map((i) => i.name).join(', ')
                      : 'None imported'
                  }}
                </p>
              </div>

              <div
                class="rounded-xl border border-slate-200 bg-white p-3.5 sm:col-span-2 dark:border-slate-800 dark:bg-slate-950/40"
              >
                <div class="flex items-center gap-2 text-xs font-bold text-slate-500 dark:text-slate-400">
                  <Lock class="size-3.5 text-[#1d63dc] dark:text-sky-400" />
                  <span>Access Security</span>
                </div>
                <p class="mt-1 text-sm font-extrabold text-slate-900 dark:text-white">
                  {{ formData.password_enabled ? 'Password Protected' : 'Open Access' }}
                </p>
                <p class="mt-0.5 text-[11px] text-slate-500 dark:text-slate-400">
                  {{
                    formData.password_enabled
                      ? 'Protected with local password'
                      : 'No login required'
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
              <ArrowLeft class="size-3.5" />
              <span>Back</span>
            </button>
            <span class="text-xs font-medium text-slate-400 dark:text-slate-500">
              Step {{ currentStep }} of {{ STEPS.length }}
            </span>
          </div>

          <div class="flex items-center gap-2">
            <button
              v-if="currentStep === 3 || currentStep === 4 || currentStep === 5"
              type="button"
              class="rounded-xl px-3.5 py-2 text-xs font-semibold text-slate-500 transition hover:bg-slate-100 hover:text-slate-800 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-200"
              @click="skipStep"
            >
              Skip
            </button>

            <button
              v-if="currentStep < STEPS.length"
              type="button"
              :disabled="!canProceed || isTransitioning"
              class="inline-flex items-center gap-1.5 rounded-xl bg-[#1d63dc] px-5 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc] disabled:cursor-not-allowed disabled:opacity-45"
              @click="nextStep"
            >
              <span>{{ currentStep === 1 ? 'Get Started' : 'Continue' }}</span>
              <ArrowRight class="size-3.5" />
            </button>

            <button
              v-else
              type="button"
              :disabled="completing || generatingSummary"
              class="inline-flex items-center gap-1.5 rounded-xl bg-[#1d63dc] px-5 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc] disabled:cursor-not-allowed disabled:opacity-50"
              @click="finishSetup"
            >
              <Loader2 v-if="completing" class="size-3.5 animate-spin" />
              <span>{{ completing ? 'Saving...' : 'Launch Kancil' }}</span>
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
