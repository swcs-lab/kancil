<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import {
  HiOutlineArrowPath as Loader2,
  HiOutlineCheckCircle as CheckCircle,
  HiOutlineExclamationCircle as AlertCircle,
  HiOutlinePencilSquare as Pencil,
  HiOutlinePlus as Plus,
  HiOutlineTrash as Trash2,
  HiOutlineWrenchScrewdriver as Wrench,
  HiOutlineXMark as X,
} from 'vue-icons-plus/hi2'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import WorkspaceLayout from '@/components/layout/WorkspaceLayout.vue'
import {
  mcpService,
  type MCPServer,
  type MCPTestResult,
  type SaveMCPServerInput,
} from '@/services/mcp.service'
import { useLanguageStore } from '@/stores/languageStore'

const { language } = useLanguageStore()

const servers = ref<MCPServer[]>([])
const loading = ref(true)
const error = ref('')
const expandedId = ref<number | null>(null)
const testingRowId = ref<number | null>(null)
const pendingDeleteServer = ref<MCPServer | null>(null)

// Modal state
const modalOpen = ref(false)
const editingId = ref<number | null>(null)
const saving = ref(false)
const testingModal = ref(false)
const modalError = ref('')
const testResult = ref<MCPTestResult | null>(null)

const form = reactive({
  name: '',
  transport: 'stdio' as 'stdio' | 'http',
  command: '',
  argsText: '',
  envText: '',
  url: '',
  headersText: '',
  enabled: true,
})

async function loadServers() {
  loading.value = true
  error.value = ''
  try {
    servers.value = await mcpService.list()
  } catch (err) {
    error.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    loading.value = false
  }
}

function openCreateModal() {
  editingId.value = null
  form.name = ''
  form.transport = 'stdio'
  form.command = ''
  form.argsText = ''
  form.envText = ''
  form.url = ''
  form.headersText = ''
  form.enabled = true
  modalError.value = ''
  testResult.value = null
  modalOpen.value = true
}

function openEditModal(item: MCPServer) {
  editingId.value = item.id
  form.name = item.name
  form.transport = item.transport === 'http' ? 'http' : 'stdio'
  form.command = item.command
  form.argsText = (item.args || []).join(' ')
  form.envText = Object.entries(item.env || {})
    .map(([k, v]) => `${k}=${v}`)
    .join('\n')
  form.url = item.url
  form.headersText = Object.entries(item.headers || {})
    .map(([k, v]) => `${k}=${v}`)
    .join('\n')
  form.enabled = item.enabled
  modalError.value = ''
  testResult.value =
    item.tools.length > 0 || item.last_status !== 'untested'
      ? {
          connected: item.last_status === 'connected',
          tools_count: item.tools_count,
          tools: item.tools,
          latency_ms: 0,
          error: item.last_error,
        }
      : null
  modalOpen.value = true
}

function parseArgs(raw: string): string[] {
  return raw
    .split(/\s+/)
    .map((s) => s.trim())
    .filter(Boolean)
}

function parseKeyValues(raw: string): Record<string, string> {
  const out: Record<string, string> = {}
  for (const line of raw.split('\n')) {
    const trimmed = line.trim()
    if (!trimmed) continue
    const eq = trimmed.indexOf('=')
    if (eq <= 0) continue
    out[trimmed.slice(0, eq).trim()] = trimmed.slice(eq + 1).trim()
  }
  return out
}

async function handleTestModal() {
  testingModal.value = true
  modalError.value = ''
  testResult.value = null
  try {
    const res = await mcpService.test({
      transport: form.transport,
      command: form.command.trim(),
      args: parseArgs(form.argsText),
      env: parseKeyValues(form.envText),
      url: form.url.trim(),
      headers: parseKeyValues(form.headersText),
    })
    testResult.value = res
  } catch (err) {
    modalError.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    testingModal.value = false
  }
}

async function handleSave() {
  if (!form.name.trim()) {
    modalError.value = language('common.validation.required')
    return
  }
  saving.value = true
  modalError.value = ''
  try {
    const payload: SaveMCPServerInput = {
      name: form.name.trim(),
      transport: form.transport,
      command: form.command.trim(),
      args: parseArgs(form.argsText),
      env: parseKeyValues(form.envText),
      url: form.url.trim(),
      headers: parseKeyValues(form.headersText),
      enabled: form.enabled,
    }
    if (testResult.value) {
      payload.tools = testResult.value.tools
      payload.last_status = testResult.value.connected ? 'connected' : 'error'
      payload.last_error = testResult.value.error || ''
    }
    if (editingId.value) {
      await mcpService.update(editingId.value, payload)
    } else {
      await mcpService.create(payload)
    }
    modalOpen.value = false
    await loadServers()
  } catch (err) {
    modalError.value = err instanceof Error ? err.message : language('common.status.error')
  } finally {
    saving.value = false
  }
}

async function handleTestRow(item: MCPServer) {
  testingRowId.value = item.id
  try {
    await mcpService.test({ id: item.id, transport: item.transport === 'http' ? 'http' : 'stdio' })
    await loadServers()
  } catch {
    // ignore non-blocking error
  } finally {
    testingRowId.value = null
  }
}

async function confirmDeleteServer() {
  if (!pendingDeleteServer.value) return
  const target = pendingDeleteServer.value
  pendingDeleteServer.value = null
  try {
    await mcpService.remove(target.id)
    await loadServers()
  } catch {
    // ignore non-blocking error
  }
}

onMounted(() => {
  void loadServers()
})
</script>

<template>
  <WorkspaceLayout :top-title="language('workspace.tools.mcp_title')">
    <main class="flex-1 overflow-y-auto px-6 py-6">
      <div class="mx-auto max-w-3xl space-y-5">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div>
            <h1 class="text-xl font-extrabold tracking-tight text-slate-800 dark:text-slate-100">
              {{ language('workspace.tools.mcp_title') }}
            </h1>
            <p class="mt-1 text-xs text-slate-500 dark:text-slate-400">
              {{ language('workspace.tools.mcp_subtitle') }}
            </p>
          </div>

          <button
            type="button"
            class="inline-flex items-center gap-2 rounded-xl bg-[#1d63dc] px-3.5 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc]"
            @click="openCreateModal"
          >
            <Plus class="size-3.5" />
            <span>{{ language('workspace.tools.add_mcp') }}</span>
          </button>
        </div>

        <p v-if="error" class="text-xs font-semibold text-red-600 dark:text-red-400">
          {{ error }}
        </p>

        <div v-if="loading" class="py-8 text-center text-xs text-slate-500">
          <Loader2 class="mx-auto mb-2 size-5 animate-spin" />
          {{ language('common.status.loading') }}
        </div>

        <div v-else-if="servers.length" class="space-y-3">
          <div
            v-for="item in servers"
            :key="item.id"
            class="rounded-2xl border border-slate-200/90 bg-[#f8fafc] p-4 dark:border-slate-800 dark:bg-slate-900/75"
          >
            <div class="flex items-start justify-between gap-3">
              <div class="min-w-0 flex-1 space-y-1">
                <div class="flex flex-wrap items-center gap-2">
                  <Wrench class="size-4 text-[#1d63dc] dark:text-sky-400" />
                  <span class="text-sm font-bold text-slate-800 dark:text-slate-100">
                    {{ item.name }}
                  </span>
                  <span
                    class="rounded border border-slate-200 bg-slate-100 px-1.5 py-0.5 font-mono text-[10px] text-slate-600 uppercase dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
                  >
                    {{ item.transport }}
                  </span>
                  <button
                    type="button"
                    class="rounded border border-slate-200 bg-white px-2 py-0.5 font-mono text-[11px] font-semibold text-slate-700 transition hover:border-[#1d63dc]/40 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200"
                    @click="expandedId = expandedId === item.id ? null : item.id"
                  >
                    {{ language('workspace.tools.tools_count', { count: item.tools_count }) }}
                  </button>
                  <span
                    v-if="item.last_status === 'connected'"
                    class="inline-flex items-center gap-1 text-[11px] font-semibold text-emerald-600 dark:text-emerald-400"
                  >
                    <CheckCircle class="size-3.5" />
                    {{ language('workspace.tools.connected') }}
                  </span>
                  <span
                    v-else-if="item.last_status === 'error'"
                    class="inline-flex items-center gap-1 text-[11px] font-semibold text-red-600 dark:text-red-400"
                  >
                    <AlertCircle class="size-3.5" />
                    {{ language('common.status.error') }}
                  </span>
                </div>

                <p class="truncate font-mono text-[11px] text-slate-500 dark:text-slate-400">
                  {{
                    item.transport === 'http'
                      ? item.url
                      : `${item.command} ${(item.args || []).join(' ')}`
                  }}
                </p>
                <p v-if="item.last_error" class="text-[11px] text-red-600 dark:text-red-400">
                  {{ item.last_error }}
                </p>
              </div>

              <div class="flex shrink-0 items-center gap-1">
                <button
                  type="button"
                  :disabled="testingRowId === item.id"
                  class="inline-flex items-center gap-1 rounded-lg border border-slate-200 bg-white px-2.5 py-1 text-[11px] font-semibold text-slate-700 transition hover:border-[#1d63dc]/40 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-200"
                  @click="handleTestRow(item)"
                >
                  <Loader2 v-if="testingRowId === item.id" class="size-3 animate-spin" />
                  <span>{{ language('workspace.tools.test_mcp') }}</span>
                </button>
                <button
                  type="button"
                  :title="language('common.action.edit')"
                  :aria-label="language('common.action.edit')"
                  class="rounded-lg p-1.5 text-slate-400 transition hover:bg-slate-200/70 hover:text-slate-700 dark:hover:bg-slate-800 dark:hover:text-slate-200"
                  @click="openEditModal(item)"
                >
                  <Pencil class="size-3.5" />
                </button>
                <button
                  type="button"
                  :title="language('common.action.delete')"
                  :aria-label="language('common.action.delete')"
                  class="rounded-lg p-1.5 text-slate-400 transition hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40 dark:hover:text-red-400"
                  @click="pendingDeleteServer = item"
                >
                  <Trash2 class="size-3.5" />
                </button>
              </div>
            </div>

            <!-- Discovered Tools Accordion -->
            <div
              v-if="expandedId === item.id && item.tools.length"
              class="mt-3 grid gap-1.5 border-t border-slate-200/80 pt-3 sm:grid-cols-2 dark:border-slate-800"
            >
              <div
                v-for="tool in item.tools"
                :key="tool.name"
                class="rounded-lg border border-slate-200/70 bg-white px-2.5 py-1.5 dark:border-slate-800 dark:bg-slate-950/50"
              >
                <p class="font-mono text-[11px] font-semibold text-slate-800 dark:text-slate-200">
                  {{ tool.name }}
                </p>
                <p v-if="tool.description" class="line-clamp-2 text-[10px] text-slate-500 dark:text-slate-400">
                  {{ tool.description }}
                </p>
              </div>
            </div>
          </div>
        </div>

        <div
          v-else
          class="rounded-2xl border border-slate-200/90 bg-[#f8fafc] px-4 py-8 text-center text-xs text-slate-500 dark:border-slate-800 dark:bg-slate-900/75 dark:text-slate-400"
        >
          {{ language('workspace.tools.mcp_empty') }}
        </div>
      </div>
    </main>

    <!-- Add / Edit MCP Modal -->
    <Teleport to="body">
      <div
        v-if="modalOpen"
        class="fixed inset-0 z-[100] flex items-center justify-center bg-slate-950/60 p-4"
      >
        <div
          class="w-full max-w-lg rounded-2xl border border-slate-200 bg-[#f8fafc] p-5 shadow-xl dark:border-slate-800 dark:bg-[#0b1120]"
        >
          <div class="mb-4 flex items-center justify-between">
            <h2 class="text-sm font-extrabold text-slate-800 dark:text-slate-100">
              {{
                editingId
                  ? language('workspace.tools.edit_mcp')
                  : language('workspace.tools.add_mcp')
              }}
            </h2>
            <button
              type="button"
              :title="language('common.action.close')"
              :aria-label="language('common.action.close')"
              class="rounded-lg p-1 text-slate-400 hover:bg-slate-200/70 dark:hover:bg-slate-800"
              @click="modalOpen = false"
            >
              <X class="size-4" />
            </button>
          </div>

        <div class="space-y-3 text-xs">
          <div>
            <label class="mb-1 block font-semibold text-slate-700 dark:text-slate-300">
              {{ language('workspace.tools.field_name') }}
            </label>
            <input
              v-model="form.name"
              type="text"
              placeholder="filesystem"
              class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 text-xs text-slate-800 outline-none focus:border-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
            />
          </div>

          <div>
            <label class="mb-1 block font-semibold text-slate-700 dark:text-slate-300">
              {{ language('workspace.tools.field_transport') }}
            </label>
            <div class="grid grid-cols-2 gap-2">
              <button
                type="button"
                class="rounded-xl border py-2 text-xs font-bold transition"
                :class="
                  form.transport === 'stdio'
                    ? 'border-[#1d63dc] bg-sky-50 text-[#1d63dc] dark:border-sky-400 dark:bg-slate-800 dark:text-sky-300'
                    : 'border-slate-200 bg-white text-slate-600 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300'
                "
                @click="form.transport = 'stdio'"
              >
                STDIO
              </button>
              <button
                type="button"
                class="rounded-xl border py-2 text-xs font-bold transition"
                :class="
                  form.transport === 'http'
                    ? 'border-[#1d63dc] bg-sky-50 text-[#1d63dc] dark:border-sky-400 dark:bg-slate-800 dark:text-sky-300'
                    : 'border-slate-200 bg-white text-slate-600 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300'
                "
                @click="form.transport = 'http'"
              >
                HTTP / SSE
              </button>
            </div>
          </div>

          <template v-if="form.transport === 'stdio'">
            <div>
              <label class="mb-1 block font-semibold text-slate-700 dark:text-slate-300">
                {{ language('workspace.tools.field_command') }}
              </label>
              <input
                v-model="form.command"
                type="text"
                placeholder="npx"
                class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono text-xs text-slate-800 outline-none focus:border-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
              />
            </div>

            <div>
              <label class="mb-1 block font-semibold text-slate-700 dark:text-slate-300">
                {{ language('workspace.tools.field_args') }}
              </label>
              <input
                v-model="form.argsText"
                type="text"
                placeholder="-y @modelcontextprotocol/server-filesystem /path"
                class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono text-xs text-slate-800 outline-none focus:border-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
              />
            </div>

            <div>
              <label class="mb-1 block font-semibold text-slate-700 dark:text-slate-300">
                {{ language('workspace.tools.field_env') }}
              </label>
              <textarea
                v-model="form.envText"
                rows="2"
                placeholder="KEY=VALUE"
                class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono text-xs text-slate-800 outline-none focus:border-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
              />
            </div>
          </template>

          <template v-else>
            <div>
              <label class="mb-1 block font-semibold text-slate-700 dark:text-slate-300">
                {{ language('workspace.tools.field_url') }}
              </label>
              <input
                v-model="form.url"
                type="text"
                placeholder="https://mcp.example.com/mcp"
                class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono text-xs text-slate-800 outline-none focus:border-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
              />
            </div>

            <div>
              <label class="mb-1 block font-semibold text-slate-700 dark:text-slate-300">
                {{ language('workspace.tools.field_headers') }}
              </label>
              <textarea
                v-model="form.headersText"
                rows="2"
                placeholder="Authorization=Bearer ..."
                class="w-full rounded-xl border border-slate-200 bg-white px-3 py-2 font-mono text-xs text-slate-800 outline-none focus:border-[#1d63dc] dark:border-slate-700 dark:bg-slate-900 dark:text-slate-100"
              />
            </div>
          </template>

          <!-- Test Result Box -->
          <div
            v-if="testResult"
            class="rounded-xl border border-slate-200 bg-white p-3 dark:border-slate-800 dark:bg-slate-900"
          >
            <div class="flex items-center justify-between gap-2 font-semibold">
              <span
                class="inline-flex items-center gap-1.5 text-slate-800 dark:text-slate-100"
              >
                <CheckCircle
                  v-if="testResult.connected"
                  class="size-4 text-emerald-600 dark:text-emerald-400"
                />
                <AlertCircle
                  v-else
                  class="size-4 text-red-600 dark:text-red-400"
                />
                {{
                  testResult.connected
                    ? language('workspace.tools.connected')
                    : language('common.status.error')
                }}
              </span>
              <span class="font-mono text-[11px] text-slate-600 dark:text-slate-300">
                {{ language('workspace.tools.tools_count', { count: testResult.tools_count }) }}
              </span>
            </div>
            <p v-if="testResult.error" class="mt-1 text-[11px] text-red-600 dark:text-red-400">
              {{ testResult.error }}
            </p>
            <div v-if="testResult.tools.length" class="mt-2 flex flex-wrap gap-1">
              <span
                v-for="t in testResult.tools.slice(0, 12)"
                :key="t.name"
                class="rounded border border-slate-200 bg-white px-1.5 py-0.5 font-mono text-[10px] text-slate-700 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300"
              >
                {{ t.name }}
              </span>
            </div>
          </div>

          <p v-if="modalError" class="text-xs font-semibold text-red-600 dark:text-red-400">
            {{ modalError }}
          </p>

          <div class="flex items-center justify-between gap-2 pt-2">
            <button
              type="button"
              :disabled="testingModal"
              class="inline-flex items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3.5 py-2 text-xs font-bold text-slate-700 transition hover:border-[#1d63dc]/40 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-200"
              @click="handleTestModal"
            >
              <Loader2 v-if="testingModal" class="size-3.5 animate-spin" />
              <span>{{ language('workspace.tools.test_mcp') }}</span>
            </button>

            <div class="flex items-center gap-2">
              <button
                type="button"
                class="rounded-xl border border-slate-200 px-3.5 py-2 text-xs font-semibold text-slate-600 hover:bg-slate-100 dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
                @click="modalOpen = false"
              >
                {{ language('common.action.cancel') }}
              </button>
              <button
                type="button"
                :disabled="saving"
                class="rounded-xl bg-[#1d63dc] px-4 py-2 text-xs font-bold text-white transition hover:bg-[#1552bc] disabled:opacity-50"
                @click="handleSave"
              >
                {{ saving ? language('common.action.saving') : language('common.action.save') }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
    </Teleport>

    <ConfirmDialog
      :open="Boolean(pendingDeleteServer)"
      :title="language('common.confirm.delete_title')"
      :message="
        language('common.confirm.delete_message', {
          name: pendingDeleteServer?.name || '',
        })
      "
      @confirm="confirmDeleteServer"
      @cancel="pendingDeleteServer = null"
    />
  </WorkspaceLayout>
</template>
