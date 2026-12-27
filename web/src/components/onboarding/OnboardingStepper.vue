<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import {
  ArrowLeft,
  ArrowRight,
  Check,
  CheckCircle2,
  Cpu,
  FileCode2,
  FileUp,
  KeyRound,
  Layers,
  Loader2,
  Lock,
  ShieldCheck,
  Sparkles,
  Trash2,
  UserCheck,
} from 'lucide-vue-next'
import {
  setupService,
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
  defaultModel: string
  defaultBaseUrl: string
  needsBaseUrl: boolean
}

const PROVIDERS: ProviderOption[] = [
  {
    id: 'openai',
    label: 'OpenAI',
    description: 'GPT-4o, o1, and OpenAI reasoning models',
    defaultModel: 'gpt-4o-mini',
    defaultBaseUrl: '',
    needsBaseUrl: false,
  },
  {
    id: 'anthropic',
    label: 'Anthropic',
    description: 'Claude 3.5 Sonnet & Haiku via Anthropic API',
    defaultModel: 'claude-3-5-sonnet-latest',
    defaultBaseUrl: '',
    needsBaseUrl: false,
  },
  {
    id: 'gemini',
    label: 'Gemini',
    description: 'Google Gemini 2.0 Flash & Pro models',
    defaultModel: 'gemini-2.0-flash',
    defaultBaseUrl: '',
    needsBaseUrl: false,
  },
  {
    id: 'deepseek',
    label: 'DeepSeek',
    description: 'DeepSeek Chat & Reasoner via DeepSeek API',
    defaultModel: 'deepseek-chat',
    defaultBaseUrl: 'https://api.deepseek.com/v1',
    needsBaseUrl: false,
  },
  {
    id: 'command_code',
    label: 'Command Code',
    description: 'Command R / Command Code OpenAI-compatible API',
    defaultModel: 'command-r-plus',
    defaultBaseUrl: 'https://api.cohere.ai/compatibility/v1',
    needsBaseUrl: false,
  },
  {
    id: 'openai_compatible',
    label: 'OpenAI Compatible',
    description: 'Ollama, vLLM, LM Studio, or custom proxy URL',
    defaultModel: 'llama3.2',
    defaultBaseUrl: 'http://localhost:11434/v1',
    needsBaseUrl: true,
  },
]

const PERSONA_PRESETS = [
  {
    name: 'Kancil Engineering Assistant',
    prompt:
      'You are a concise, pragmatic software engineering assistant focused on Go, Vue, and clean architecture.',
  },
  {
    name: 'Research & Synthesis Analyst',
    prompt:
      'You summarize complex technical topics into clear, structured bullet points with verifiable facts.',
  },
  {
    name: 'DevOps & Automation Helper',
    prompt:
      'You help automate deployments, Docker builds, and shell workflows safely with clear explanations.',
  },
]

const STEPS = [
  { id: 1, title: 'Welcome' },
  { id: 2, title: 'AI Provider' },
  { id: 3, title: 'Persona' },
  { id: 4, title: 'Import Skills & Rules' },
  { id: 5, title: 'Access Security' },
  { id: 6, title: 'AI Summary' },
]

const currentStep = ref(1)

// Step 2: Provider
const selectedProviderId = ref('openai')
const apiKey = ref('')
const modelName = ref('gpt-4o-mini')
const baseUrl = ref('')

// Step 3: Persona (optional)
const personaName = ref('')
const personaPrompt = ref('')

// Step 4: Imports (optional)
const importedItems = ref<ImportedItem[]>([])
const importing = ref(false)
const importError = ref('')
const fileInputRef = ref<HTMLInputElement | null>(null)

// Step 5: Password
const passwordEnabled = ref(false)
const newPassword = ref('')
const confirmPassword = ref('')

// Step 6: Summary & Completion
const generatingSummary = ref(false)
const generatedSummary = ref('')
const summarySource = ref<'ai' | 'fallback'>('fallback')
const summaryWarning = ref('')
const completing = ref(false)
const submitError = ref('')

const selectedProvider = computed(
  () => PROVIDERS.find((p) => p.id === selectedProviderId.value) ?? PROVIDERS[0]!,
)

function selectProvider(p: ProviderOption) {
  selectedProviderId.value = p.id
  modelName.value = p.defaultModel
  baseUrl.value = p.defaultBaseUrl
}

const passwordError = computed(() => {
  if (!passwordEnabled.value) return ''
  if (newPassword.value.length > 0 && newPassword.value.length < 6) {
    return 'Password must be at least 6 characters.'
  }
  if (confirmPassword.value.length > 0 && newPassword.value !== confirmPassword.value) {
    return 'Passwords do not match.'
  }
  return ''
})

const canProceed = computed(() => {
  if (currentStep.value === 2) {
    if (selectedProvider.value.needsBaseUrl && !baseUrl.value.trim()) return false
    return Boolean(selectedProviderId.value)
  }
  if (currentStep.value === 5 && passwordEnabled.value) {
    return newPassword.value.length >= 6 && newPassword.value === confirmPassword.value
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
  personaName.value = preset.name
  personaPrompt.value = preset.prompt
}

async function loadAISummary() {
  generatingSummary.value = true
  summaryWarning.value = ''
  try {
    const res = await setupService.generateSummary({
      provider_type: selectedProvider.value.id,
      provider_label: selectedProvider.value.label,
      api_key: apiKey.value.trim(),
      base_url: baseUrl.value.trim(),
      model_name: modelName.value.trim() || selectedProvider.value.defaultModel,
      persona_name: personaName.value.trim(),
      persona_prompt: personaPrompt.value.trim(),
      imported_items: importedItems.value,
      password_enabled: passwordEnabled.value,
    })
    generatedSummary.value = res.summary
    summarySource.value = res.generated_by
    summaryWarning.value = res.warning ?? ''
  } catch {
    generatedSummary.value = `Kancil is configured with ${selectedProvider.value.label} (${modelName.value || selectedProvider.value.defaultModel}).`
    summarySource.value = 'fallback'
  } finally {
    generatingSummary.value = false
  }
}

watch(currentStep, (step) => {
  if (step === 6) {
    void loadAISummary()
  }
})

function nextStep() {
  if (!canProceed.value) return
  if (currentStep.value < 6) {
    currentStep.value += 1
  }
}

function prevStep() {
  if (currentStep.value > 1) {
    currentStep.value -= 1
  }
}

async function finishSetup() {
  completing.value = true
  submitError.value = ''
  try {
    const status = await setupService.completeSetup({
      provider_type: selectedProvider.value.id,
      provider_label: selectedProvider.value.label,
      api_key: apiKey.value.trim(),
      base_url: baseUrl.value.trim(),
      model_name: modelName.value.trim() || selectedProvider.value.defaultModel,
      persona_name: personaName.value.trim(),
      persona_prompt: personaPrompt.value.trim(),
      imported_items: importedItems.value,
      password_enabled: passwordEnabled.value,
      new_password: newPassword.value,
      confirm_password: confirmPassword.value,
      summary: generatedSummary.value,
    })
    emit('completed', status)
  } catch (err) {
    submitError.value = err instanceof Error ? err.message : 'Failed to save configuration'
  } finally {
    completing.value = false
  }
}
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-[#f4f7fb] px-4 py-8 text-slate-900 sm:px-6">
    <div
      class="flex w-full max-w-4xl flex-col overflow-hidden rounded-2xl border border-slate-200/90 bg-white shadow-sm lg:min-h-[540px] lg:flex-row"
    >
      <!-- Left Rail (Desktop Vertical Stepper) -->
      <aside
        class="flex flex-col justify-between border-b border-slate-200/80 bg-[#f8fafc] p-5 lg:w-64 lg:shrink-0 lg:border-r lg:border-b-0 lg:p-6"
      >
        <div>
          <!-- Brand Lockup -->
          <div class="flex items-center gap-2.5">
            <img :src="kancilLogoUrl" alt="Kancil Agent AI" class="size-8" />
            <span class="text-sm font-black tracking-tight text-slate-900">
              Kancil <span class="text-[#1d63dc]">Agent AI</span>
            </span>
          </div>

          <!-- Mobile Compact Progress -->
          <div class="mt-4 flex items-center gap-1.5 lg:hidden">
            <div
              v-for="step in STEPS"
              :key="`m-${step.id}`"
              class="h-1.5 flex-1 rounded-full transition-colors"
              :class="step.id <= currentStep ? 'bg-[#1d63dc]' : 'bg-slate-200'"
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
                  ? 'bg-sky-50 font-bold text-[#1d63dc]'
                  : step.id < currentStep
                    ? 'font-semibold text-slate-700'
                    : 'font-medium text-slate-400'
              "
            >
              <span
                class="flex size-5 shrink-0 items-center justify-center rounded-full text-[10px] font-bold transition"
                :class="
                  step.id === currentStep
                    ? 'bg-[#1d63dc] text-white'
                    : step.id < currentStep
                      ? 'bg-sky-100 text-[#1d63dc]'
                      : 'border border-slate-300 bg-white text-slate-400'
                "
              >
                <Check v-if="step.id < currentStep" class="size-3" />
                <span v-else>{{ step.id }}</span>
              </span>
              <span class="truncate">{{ step.id }}. {{ step.title }}</span>
            </div>
          </nav>
        </div>

        <div class="hidden border-t border-slate-200/80 pt-4 lg:block">
          <p class="font-mono text-[10px] font-medium tracking-wider text-slate-400 uppercase">
            Pure-Go · SQLite WAL
          </p>
        </div>
      </aside>

      <!-- Right Main Content Pane -->
      <div class="flex flex-1 flex-col justify-between p-6 sm:p-8">
        <div>
          <!-- STEP 1: Welcome -->
          <section v-if="currentStep === 1" class="space-y-5">
            <div>
              <h1 class="text-2xl font-extrabold tracking-tight text-slate-900 sm:text-[26px]">
                Welcome to Kancil
              </h1>
              <p class="mt-1.5 text-sm leading-relaxed text-slate-500">
                Set up your local Pure-Go + LangChainGo AI agent workspace with embedded UI and
                SQLite storage in under a minute.
              </p>
            </div>

            <div class="space-y-3 pt-1">
              <div
                class="flex items-start gap-3.5 rounded-xl border border-slate-200/90 bg-white p-4"
              >
                <div
                  class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-sky-50 text-[#1d63dc]"
                >
                  <Cpu class="size-4" />
                </div>
                <div>
                  <p class="text-xs font-extrabold text-slate-900">Multi-Provider AI</p>
                  <p class="mt-0.5 text-xs text-slate-500">
                    Connect OpenAI, Anthropic, Gemini, DeepSeek, Command Code, or custom endpoints.
                  </p>
                </div>
              </div>

              <div
                class="flex items-start gap-3.5 rounded-xl border border-slate-200/90 bg-white p-4"
              >
                <div
                  class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-slate-100 text-slate-700"
                >
                  <Layers class="size-4" />
                </div>
                <div>
                  <p class="text-xs font-extrabold text-slate-900">Skills, Workflows & Rules</p>
                  <p class="mt-0.5 text-xs text-slate-500">
                    Import ZIP archives or Markdown customizations directly into SQLite.
                  </p>
                </div>
              </div>

              <div
                class="flex items-start gap-3.5 rounded-xl border border-slate-200/90 bg-white p-4"
              >
                <div
                  class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-slate-100 text-slate-700"
                >
                  <ShieldCheck class="size-4" />
                </div>
                <div>
                  <p class="text-xs font-extrabold text-slate-900">Zero-CGO Single Binary</p>
                  <p class="mt-0.5 text-xs text-slate-500">
                    Self-contained executable with SQLite WAL storage and optional password lock.
                  </p>
                </div>
              </div>
            </div>
          </section>

          <!-- STEP 2: AI Provider Selection -->
          <section v-else-if="currentStep === 2" class="space-y-4">
            <div>
              <h2 class="text-xl font-extrabold tracking-tight text-slate-900">
                Choose AI Provider
              </h2>
              <p class="mt-1 text-xs text-slate-500">
                Select the LangChainGo LLM backend Kancil will use.
              </p>
            </div>

            <div class="grid grid-cols-1 gap-2.5 sm:grid-cols-2">
              <button
                v-for="p in PROVIDERS"
                :key="p.id"
                type="button"
                class="flex items-start justify-between gap-3 rounded-xl border p-3.5 text-left transition"
                :class="
                  selectedProviderId === p.id
                    ? 'border-[#1d63dc] bg-sky-50/70 ring-2 ring-[#1d63dc]/15'
                    : 'border-slate-200 bg-white hover:border-slate-300 hover:bg-slate-50'
                "
                @click="selectProvider(p)"
              >
                <div>
                  <p class="text-xs font-extrabold text-slate-900">{{ p.label }}</p>
                  <p class="mt-0.5 text-[11px] text-slate-500">{{ p.description }}</p>
                </div>
                <span
                  class="flex size-5 shrink-0 items-center justify-center rounded-full border"
                  :class="
                    selectedProviderId === p.id
                      ? 'border-[#1d63dc] bg-[#1d63dc] text-white'
                      : 'border-slate-300 bg-white'
                  "
                >
                  <Check v-if="selectedProviderId === p.id" class="size-3" />
                </span>
              </button>
            </div>

            <div class="space-y-3 rounded-xl border border-slate-200 bg-[#f8fafc] p-4">
              <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div>
                  <label class="mb-1 block text-xs font-bold text-slate-700">API Key</label>
                  <input
                    v-model="apiKey"
                    type="password"
                    placeholder="sk-... (optional for local testing)"
                    class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs text-slate-900 outline-none focus:border-[#1d63dc] focus:ring-2 focus:ring-[#1d63dc]/15"
                  />
                </div>
                <div>
                  <label class="mb-1 block text-xs font-bold text-slate-700">Model</label>
                  <input
                    v-model="modelName"
                    type="text"
                    :placeholder="selectedProvider.defaultModel"
                    class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs text-slate-900 outline-none focus:border-[#1d63dc] focus:ring-2 focus:ring-[#1d63dc]/15"
                  />
                </div>
              </div>

              <div
                v-if="
                  selectedProvider.needsBaseUrl ||
                  selectedProvider.id === 'deepseek' ||
                  selectedProvider.id === 'command_code'
                "
              >
                <label class="mb-1 block text-xs font-bold text-slate-700">
                  Base URL {{ selectedProvider.needsBaseUrl ? '(Required)' : '(Optional Override)' }}
                </label>
                <input
                  v-model="baseUrl"
                  type="url"
                  :placeholder="selectedProvider.defaultBaseUrl || 'https://api.example.com/v1'"
                  class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs text-slate-900 outline-none focus:border-[#1d63dc] focus:ring-2 focus:ring-[#1d63dc]/15"
                />
              </div>
            </div>
          </section>

          <!-- STEP 3: Setup Persona (Optional) -->
          <section v-else-if="currentStep === 3" class="space-y-4">
            <div class="flex items-start justify-between gap-2">
              <div>
                <h2 class="text-xl font-extrabold tracking-tight text-slate-900">
                  Setup Persona
                </h2>
                <p class="mt-1 text-xs text-slate-500">
                  Give Kancil a custom name and system instructions, or skip to use the default
                  persona.
                </p>
              </div>
              <span
                class="rounded-full bg-slate-100 px-2.5 py-1 text-[11px] font-semibold text-slate-500"
              >
                Optional
              </span>
            </div>

            <div class="flex flex-wrap gap-2">
              <button
                v-for="preset in PERSONA_PRESETS"
                :key="preset.name"
                type="button"
                class="rounded-full border border-slate-200 bg-slate-50 px-3 py-1.5 text-[11px] font-semibold text-slate-700 transition hover:border-[#1d63dc]/40 hover:bg-sky-50 hover:text-[#1d63dc]"
                @click="applyPreset(preset)"
              >
                + {{ preset.name }}
              </button>
            </div>

            <div class="space-y-3">
              <div>
                <label class="mb-1 block text-xs font-bold text-slate-700">Persona Name</label>
                <input
                  v-model="personaName"
                  type="text"
                  placeholder="e.g., Kancil Engineering Assistant"
                  class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs text-slate-900 outline-none focus:border-[#1d63dc] focus:ring-2 focus:ring-[#1d63dc]/15"
                />
              </div>
              <div>
                <label class="mb-1 block text-xs font-bold text-slate-700">System Prompt</label>
                <textarea
                  v-model="personaPrompt"
                  rows="4"
                  placeholder="Describe tone, domain focus, or formatting rules..."
                  class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs text-slate-900 outline-none focus:border-[#1d63dc] focus:ring-2 focus:ring-[#1d63dc]/15"
                />
              </div>
            </div>
          </section>

          <!-- STEP 4: Import Skills / Workflows / Rules (Optional) -->
          <section v-else-if="currentStep === 4" class="space-y-4">
            <div class="flex items-start justify-between gap-2">
              <div>
                <h2 class="text-xl font-extrabold tracking-tight text-slate-900">
                  Import Skills, Workflows & Rules
                </h2>
                <p class="mt-1 text-xs text-slate-500">
                  Upload ZIP archives or Markdown files to load custom agent instructions into
                  Kancil.
                </p>
              </div>
              <span
                class="rounded-full bg-slate-100 px-2.5 py-1 text-[11px] font-semibold text-slate-500"
              >
                Optional
              </span>
            </div>

            <div
              class="flex cursor-pointer flex-col items-center justify-center rounded-2xl border-2 border-dashed border-slate-300 bg-[#f8fafc] px-4 py-8 text-center transition hover:border-[#1d63dc] hover:bg-sky-50/40"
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
              <p class="text-xs font-bold text-slate-800">
                Click to select or drag & drop ZIP or Markdown files
              </p>
              <p class="mt-1 text-[11px] text-slate-500">
                Files inside skills, workflows, or rules folders are auto-classified.
              </p>
            </div>

            <p v-if="importError" class="text-xs font-semibold text-red-600">
              {{ importError }}
            </p>

            <div v-if="importedItems.length" class="space-y-2">
              <p class="text-xs font-bold text-slate-700">
                Imported Items ({{ importedItems.length }})
              </p>
              <div class="max-h-44 space-y-1.5 overflow-y-auto pr-1">
                <div
                  v-for="(item, idx) in importedItems"
                  :key="`${item.filename}-${idx}`"
                  class="flex items-center justify-between gap-2 rounded-xl border border-slate-200 bg-white px-3 py-2"
                >
                  <div class="flex min-w-0 items-center gap-2">
                    <span
                      class="rounded bg-sky-50 px-2 py-0.5 text-[10px] font-bold text-[#1d63dc] uppercase"
                    >
                      {{ item.kind }}
                    </span>
                    <span class="truncate text-xs font-semibold text-slate-800">
                      {{ item.name }}
                    </span>
                    <span class="hidden truncate font-mono text-[10px] text-slate-400 sm:inline">
                      {{ item.filename }}
                    </span>
                  </div>
                  <button
                    type="button"
                    aria-label="Remove imported item"
                    class="rounded-lg p-1 text-slate-400 transition hover:bg-red-50 hover:text-red-600"
                    @click="removeImportedItem(idx)"
                  >
                    <Trash2 class="size-3.5" />
                  </button>
                </div>
              </div>
            </div>
          </section>

          <!-- STEP 5: Access Password -->
          <section v-else-if="currentStep === 5" class="space-y-4">
            <div>
              <h2 class="text-xl font-extrabold tracking-tight text-slate-900">
                Access Security
              </h2>
              <p class="mt-1 text-xs text-slate-500">
                Optionally protect Kancil with a local access password (hashed with bcrypt in
                SQLite).
              </p>
            </div>

            <div
              class="flex items-center justify-between rounded-xl border border-slate-200 bg-[#f8fafc] p-4"
            >
              <div class="flex items-center gap-3">
                <div
                  class="flex size-9 items-center justify-center rounded-xl bg-white text-[#1d63dc] shadow-xs"
                >
                  <KeyRound class="size-4" />
                </div>
                <div>
                  <p class="text-xs font-bold text-slate-900">
                    Require Password to Access Kancil?
                  </p>
                  <p class="text-[11px] text-slate-500">
                    {{
                      passwordEnabled
                        ? 'Password protection enabled'
                        : 'Open access (no password required)'
                    }}
                  </p>
                </div>
              </div>

              <button
                type="button"
                role="switch"
                :aria-checked="passwordEnabled"
                class="relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200"
                :class="passwordEnabled ? 'bg-[#1d63dc]' : 'bg-slate-300'"
                @click="passwordEnabled = !passwordEnabled"
              >
                <span
                  class="pointer-events-none inline-block size-5 transform rounded-full bg-white shadow-xs transition duration-200"
                  :class="passwordEnabled ? 'translate-x-5' : 'translate-x-0'"
                />
              </button>
            </div>

            <div
              v-if="passwordEnabled"
              class="space-y-3 rounded-xl border border-slate-200 bg-white p-4"
            >
              <div>
                <label class="mb-1 block text-xs font-bold text-slate-700">New Password</label>
                <input
                  v-model="newPassword"
                  type="password"
                  placeholder="Minimum 6 characters"
                  class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs text-slate-900 outline-none focus:border-[#1d63dc] focus:ring-2 focus:ring-[#1d63dc]/15"
                />
              </div>
              <div>
                <label class="mb-1 block text-xs font-bold text-slate-700">Confirm Password</label>
                <input
                  v-model="confirmPassword"
                  type="password"
                  placeholder="Re-enter new password"
                  class="w-full rounded-lg border border-slate-200 bg-white px-3 py-2 text-xs text-slate-900 outline-none focus:border-[#1d63dc] focus:ring-2 focus:ring-[#1d63dc]/15"
                />
              </div>
              <p v-if="passwordError" class="text-xs font-semibold text-red-600">
                {{ passwordError }}
              </p>
            </div>
          </section>

          <!-- STEP 6: Setup Done & AI-Generated Summary -->
          <section v-else class="space-y-4">
            <div class="flex items-center gap-3">
              <div
                class="flex size-10 items-center justify-center rounded-xl bg-emerald-50 text-emerald-600"
              >
                <CheckCircle2 class="size-5" />
              </div>
              <div>
                <h2 class="text-xl font-extrabold tracking-tight text-slate-900">
                  Setup Complete
                </h2>
                <p class="text-xs text-slate-500">
                  Review your AI-generated configuration summary before launching Kancil.
                </p>
              </div>
            </div>

            <!-- AI-Generated Summary Box -->
            <div class="rounded-xl border border-sky-200 bg-sky-50/60 p-4">
              <div class="mb-2 flex items-center justify-between">
                <span class="inline-flex items-center gap-1.5 text-xs font-bold text-[#1d63dc]">
                  <Sparkles class="size-3.5" :class="generatingSummary ? 'animate-pulse' : ''" />
                  <span :class="generatingSummary ? 'ai-text-shimmer' : ''">
                    {{ generatingSummary ? 'Kancil AI is generating summary...' : 'AI Summary' }}
                  </span>
                </span>
                <span
                  v-if="!generatingSummary"
                  class="rounded-full bg-white px-2 py-0.5 text-[10px] font-bold text-slate-500"
                >
                  {{ summarySource === 'ai' ? 'Generated by LangChainGo' : 'Local Summary' }}
                </span>
              </div>

              <div v-if="generatingSummary" class="space-y-2 py-1">
                <div class="h-3 w-full animate-pulse rounded bg-sky-200/70" />
                <div class="h-3 w-5/6 animate-pulse rounded bg-sky-200/70" />
              </div>
              <p v-else class="text-xs leading-relaxed text-slate-700">
                {{ generatedSummary }}
              </p>
              <p v-if="summaryWarning && !generatingSummary" class="mt-2 text-[11px] text-amber-700">
                {{ summaryWarning }}
              </p>
            </div>

            <!-- Structured Summary Cards -->
            <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div class="rounded-xl border border-slate-200 bg-white p-3.5">
                <div class="flex items-center gap-2 text-xs font-bold text-slate-500">
                  <Cpu class="size-3.5 text-[#1d63dc]" />
                  <span>AI Provider</span>
                </div>
                <p class="mt-1 text-sm font-extrabold text-slate-900">
                  {{ selectedProvider.label }}
                </p>
                <p class="mt-0.5 font-mono text-[11px] text-slate-500">
                  {{ modelName || selectedProvider.defaultModel }}
                </p>
              </div>

              <div class="rounded-xl border border-slate-200 bg-white p-3.5">
                <div class="flex items-center gap-2 text-xs font-bold text-slate-500">
                  <UserCheck class="size-3.5 text-[#1d63dc]" />
                  <span>Persona</span>
                </div>
                <p class="mt-1 text-sm font-extrabold text-slate-900">
                  {{ personaName.trim() || 'Default Kancil Assistant' }}
                </p>
                <p class="mt-0.5 truncate text-[11px] text-slate-500">
                  {{ personaPrompt.trim() || 'Standard helpful mode' }}
                </p>
              </div>

              <div class="rounded-xl border border-slate-200 bg-white p-3.5">
                <div class="flex items-center gap-2 text-xs font-bold text-slate-500">
                  <FileCode2 class="size-3.5 text-[#1d63dc]" />
                  <span>Imported Customizations</span>
                </div>
                <p class="mt-1 text-sm font-extrabold text-slate-900">
                  {{ importedItems.length }} file(s)
                </p>
                <p class="mt-0.5 truncate text-[11px] text-slate-500">
                  {{
                    importedItems.length
                      ? importedItems.map((i) => i.name).join(', ')
                      : 'None imported'
                  }}
                </p>
              </div>

              <div class="rounded-xl border border-slate-200 bg-white p-3.5">
                <div class="flex items-center gap-2 text-xs font-bold text-slate-500">
                  <Lock class="size-3.5 text-[#1d63dc]" />
                  <span>Access Security</span>
                </div>
                <p class="mt-1 text-sm font-extrabold text-slate-900">
                  {{ passwordEnabled ? 'Password Protected' : 'Open Access' }}
                </p>
                <p class="mt-0.5 text-[11px] text-slate-500">
                  {{ passwordEnabled ? 'Bcrypt hash saved to SQLite' : 'No login required' }}
                </p>
              </div>
            </div>

            <p v-if="submitError" class="text-xs font-semibold text-red-600">
              {{ submitError }}
            </p>
          </section>
        </div>

        <!-- Bottom Action Bar -->
        <div class="mt-8 flex items-center justify-between border-t border-slate-100 pt-5">
          <div class="flex items-center gap-3">
            <button
              v-if="currentStep > 1"
              type="button"
              class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-4 py-2 text-xs font-bold text-slate-700 transition hover:bg-slate-50"
              @click="prevStep"
            >
              <ArrowLeft class="size-3.5" />
              <span>Back</span>
            </button>
            <span class="text-xs font-medium text-slate-400">
              Step {{ currentStep }} of {{ STEPS.length }}
            </span>
          </div>

          <div class="flex items-center gap-2">
            <button
              v-if="currentStep === 3 || currentStep === 4"
              type="button"
              class="rounded-xl px-3.5 py-2 text-xs font-semibold text-slate-500 transition hover:bg-slate-100 hover:text-slate-800"
              @click="nextStep"
            >
              Skip
            </button>

            <button
              v-if="currentStep < 6"
              type="button"
              :disabled="!canProceed"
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
</style>
