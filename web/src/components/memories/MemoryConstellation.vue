<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  HiOutlineArrowsPointingIn as CompressIcon,
  HiOutlineArrowsPointingOut as ExpandIcon,
  HiOutlinePause as PauseIcon,
  HiOutlinePlay as PlayIcon,
  HiOutlineShare as ShareIcon,
  HiOutlineTrash as TrashIcon,
  HiOutlineXMark as CloseIcon,
} from 'vue-icons-plus/hi2'
import type { MemoryGraphLink, MemoryGraphNode } from '@/services/memory.service'
import { useLanguageStore } from '@/stores/languageStore'
import { useToastStore } from '@/stores/toastStore'

type LinkKind = 'semantic' | 'temporal' | 'entity' | 'causal'

interface Props {
  nodes: MemoryGraphNode[]
  links: MemoryGraphLink[]
  totalCount: number
  kind: 'world' | 'experience' | 'observation'
  colorBy: 'mentioned' | 'occurred' | 'tags'
  groupByScope?: boolean
  dateRange: { min: string; max: string }
  enabledLinks: Record<LinkKind, boolean>
}

const props = withDefaults(defineProps<Props>(), {
  groupByScope: false,
})

const emit = defineEmits<{
  (e: 'toggleLink', type: LinkKind): void
  (e: 'deleteNode', node: MemoryGraphNode): void
}>()

const { language } = useLanguageStore()
const { showToast } = useToastStore()

const LINK_COLORS: Record<LinkKind, string> = {
  semantic: '#3b82f6',
  temporal: '#14b8a6',
  entity: '#f59e0b',
  causal: '#a855f7',
}

interface SimNode {
  id: number
  node: MemoryGraphNode
  x: number
  y: number
  vx: number
  vy: number
  radius: number
  degree: number
  color: string
  phase: number
}

const containerRef = ref<HTMLElement | null>(null)
const canvasRef = ref<HTMLCanvasElement | null>(null)

const paused = ref(false)
const isFullscreen = ref(false)
const zoom = ref(0.85)
const pan = ref({ x: 0, y: 0 })
const hoveredNodeId = ref<number | null>(null)
const selectedNodeId = ref<number | null>(null)
const draggingNodeId = ref<number | null>(null)
const isPanning = ref(false)
const dragMoved = ref(false)
const lastPointer = ref({ x: 0, y: 0 })
const hoverScreenPos = ref({ x: 0, y: 0 })
const labelCount = ref(0)

let simNodes: SimNode[] = []
let simNodeMap = new Map<number, SimNode>()
let alpha = 1
let animFrameId = 0
let resizeObserver: ResizeObserver | null = null
let tickCount = 0

const activeLinks = computed(() =>
  props.links.filter((l) => props.enabledLinks[l.type]),
)

const hoveredNode = computed(() =>
  hoveredNodeId.value !== null ? (simNodeMap.get(hoveredNodeId.value)?.node ?? null) : null,
)

const selectedNode = computed(() =>
  selectedNodeId.value !== null ? (simNodeMap.get(selectedNodeId.value)?.node ?? null) : null,
)

const selectedConnections = computed(() => {
  if (selectedNodeId.value === null) return []
  const out: { node: MemoryGraphNode; type: LinkKind; label: string }[] = []
  for (const link of activeLinks.value) {
    if (link.source === selectedNodeId.value) {
      const other = simNodeMap.get(link.target)?.node
      if (other) out.push({ node: other, type: link.type, label: link.label })
    } else if (link.target === selectedNodeId.value) {
      const other = simNodeMap.get(link.source)?.node
      if (other) out.push({ node: other, type: link.type, label: link.label })
    }
  }
  return out.slice(0, 12)
})

function interpolateRecencyColor(t: number): string {
  const clamped = Math.max(0, Math.min(1, t))
  // Indigo/Blue (#6366f1 -> #38bdf8) -> Amber/Coral (#f97316) matching Hindsight gradient
  if (clamped < 0.5) {
    const k = clamped * 2
    const r = Math.round(99 + (56 - 99) * k)
    const g = Math.round(102 + (189 - 102) * k)
    const b = Math.round(241 + (248 - 241) * k)
    return `rgb(${r}, ${g}, ${b})`
  }
  const k = (clamped - 0.5) * 2
  const r = Math.round(56 + (249 - 56) * k)
  const g = Math.round(189 + (115 - 189) * k)
  const b = Math.round(248 + (22 - 248) * k)
  return `rgb(${r}, ${g}, ${b})`
}

function tagPaletteColor(tag: string): string {
  let hash = 0
  for (let i = 0; i < tag.length; i++) {
    hash = (hash * 31 + tag.charCodeAt(i)) >>> 0
  }
  const palette = ['#38bdf8', '#14b8a6', '#f59e0b', '#a855f7', '#fb7185', '#60a5fa']
  return palette[hash % palette.length] ?? '#38bdf8'
}

function rebuildSimulation(preservePositions: boolean) {
  const prevPos = new Map<number, { x: number; y: number; vx: number; vy: number }>()
  if (preservePositions) {
    for (const s of simNodes) {
      prevPos.set(s.id, { x: s.x, y: s.y, vx: s.vx, vy: s.vy })
    }
  }

  const degMap = new Map<number, number>()
  for (const l of props.links) {
    degMap.set(l.source, (degMap.get(l.source) ?? 0) + 1)
    degMap.set(l.target, (degMap.get(l.target) ?? 0) + 1)
  }

  let minMs = Number.POSITIVE_INFINITY
  let maxMs = Number.NEGATIVE_INFINITY
  for (const n of props.nodes) {
    const raw = props.colorBy === 'occurred' ? n.occurred_at : n.mentioned_at
    const ms = Date.parse(raw) || Date.parse(n.created_at) || Date.now()
    if (ms < minMs) minMs = ms
    if (ms > maxMs) maxMs = ms
  }
  const spanMs = Math.max(1, maxMs - minMs)

  const total = Math.max(1, props.nodes.length)
  simNodes = props.nodes.map((n, idx) => {
    const prev = prevPos.get(n.id)
    const angle = (idx / total) * Math.PI * 2 + (idx % 5) * 0.37
    const spiralR = 40 + Math.sqrt(idx + 1) * 26
    const degree = degMap.get(n.id) ?? 0

    let baseRadius = 4.2 + Math.min(3.5, Math.sqrt(degree) * 0.85)
    if (props.kind === 'observation') {
      baseRadius += Math.min(5, Math.sqrt(Math.max(1, n.source_fact_count)) * 1.4)
    }

    let color = '#38bdf8'
    if (props.colorBy === 'tags') {
      color = tagPaletteColor(n.tags[0] || n.scope || n.kind)
    } else {
      const raw = props.colorBy === 'occurred' ? n.occurred_at : n.mentioned_at
      const ms = Date.parse(raw) || Date.parse(n.created_at) || minMs
      color = interpolateRecencyColor(maxMs === minMs ? 0.65 : (ms - minMs) / spanMs)
    }

    return {
      id: n.id,
      node: n,
      x: prev ? prev.x : Math.cos(angle) * spiralR,
      y: prev ? prev.y : Math.sin(angle) * spiralR,
      vx: prev ? prev.vx : 0,
      vy: prev ? prev.vy : 0,
      radius: baseRadius,
      degree,
      color,
      phase: (n.id * 1.618) % (Math.PI * 2),
    }
  })

  simNodeMap = new Map(simNodes.map((s) => [s.id, s]))
  if (selectedNodeId.value !== null && !simNodeMap.has(selectedNodeId.value)) {
    selectedNodeId.value = null
  }
  alpha = preservePositions ? Math.max(alpha, 0.35) : 1.0
}

function stepPhysics() {
  const n = simNodes.length
  if (n === 0) return

  const reducedMotion =
    typeof window !== 'undefined' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches

  if (paused.value || reducedMotion) return

  tickCount += 1
  const currentLinks = activeLinks.value

  // Scope cluster anchors when Group by Scope is toggled
  const scopeCentroids = new Map<string, { x: number; y: number }>()
  if (props.groupByScope) {
    const uniqueScopes = Array.from(new Set(simNodes.map((s) => s.node.scope || 'default'))).sort()
    const totalScopes = Math.max(1, uniqueScopes.length)
    uniqueScopes.forEach((sc, i) => {
      if (totalScopes === 1) {
        scopeCentroids.set(sc, { x: 0, y: 0 })
      } else {
        const theta = (i / totalScopes) * Math.PI * 2
        const dist = 140 + totalScopes * 18
        scopeCentroids.set(sc, { x: Math.cos(theta) * dist, y: Math.sin(theta) * dist })
      }
    })
  }

  // 1. Center gravity & subtle ambient living drift (Hindsight breathing feel)
  const gravStrength = alpha > 0.05 ? 0.016 : 0.004
  for (const s of simNodes) {
    if (draggingNodeId.value === s.id) continue
    const target = props.groupByScope
      ? (scopeCentroids.get(s.node.scope || 'default') ?? { x: 0, y: 0 })
      : { x: 0, y: 0 }
    s.vx += (target.x - s.x) * gravStrength
    s.vy += (target.y - s.y) * gravStrength

    // Subtle organic ambient motion when settled
    const drift = 0.032
    s.vx += Math.cos(tickCount * 0.018 + s.phase) * drift
    s.vy += Math.sin(tickCount * 0.015 + s.phase) * drift
  }

  // 2. Pairwise repulsion (spatial sampling beyond 260 nodes for smooth 60fps)
  const stepStride = n > 260 ? Math.ceil(n / 180) : 1
  const repulseStrength = 280 * Math.max(0.18, alpha)
  for (let i = 0; i < n; i++) {
    const a = simNodes[i]!
    for (let j = i + stepStride; j < n; j += stepStride) {
      const b = simNodes[j]!
      const dx = b.x - a.x
      const dy = b.y - a.y
      const distSq = dx * dx + dy * dy + 16
      if (distSq > 90000) continue
      const force = (repulseStrength * stepStride) / distSq
      const invDist = 1 / Math.sqrt(distSq)
      const fx = dx * invDist * force
      const fy = dy * invDist * force
      if (draggingNodeId.value !== a.id) {
        a.vx -= fx
        a.vy -= fy
      }
      if (draggingNodeId.value !== b.id) {
        b.vx += fx
        b.vy += fy
      }
    }
  }

  // 3. Spring attraction along edges
  const springK = 0.028 * Math.max(0.25, alpha)
  for (const link of currentLinks) {
    const src = simNodeMap.get(link.source)
    const tgt = simNodeMap.get(link.target)
    if (!src || !tgt) continue
    const dx = tgt.x - src.x
    const dy = tgt.y - src.y
    const dist = Math.sqrt(dx * dx + dy * dy) || 1
    const targetDist = 56 + (1 - Math.min(1, link.weight)) * 55
    const delta = ((dist - targetDist) / dist) * springK
    const fx = dx * delta
    const fy = dy * delta
    if (draggingNodeId.value !== src.id) {
      src.vx += fx
      src.vy += fy
    }
    if (draggingNodeId.value !== tgt.id) {
      tgt.vx -= fx
      tgt.vy -= fy
    }
  }

  // 4. Integrate with damping
  for (const s of simNodes) {
    if (draggingNodeId.value === s.id) {
      s.vx = 0
      s.vy = 0
      continue
    }
    s.vx *= 0.86
    s.vy *= 0.86
    s.x += Math.max(-18, Math.min(18, s.vx))
    s.y += Math.max(-18, Math.min(18, s.vy))
  }

  alpha = Math.max(0.02, alpha * 0.992)
}

function drawCanvas() {
  const canvas = canvasRef.value
  const container = containerRef.value
  if (!canvas || !container) return

  const rect = container.getBoundingClientRect()
  const width = Math.max(300, Math.floor(rect.width))
  const height = Math.max(320, Math.floor(rect.height))
  const dpr = window.devicePixelRatio || 1

  if (canvas.width !== Math.floor(width * dpr) || canvas.height !== Math.floor(height * dpr)) {
    canvas.width = Math.floor(width * dpr)
    canvas.height = Math.floor(height * dpr)
  }

  const ctx = canvas.getContext('2d')
  if (!ctx) return

  ctx.save()
  ctx.scale(dpr, dpr)

  // Deep Hindsight constellation canvas surface
  ctx.fillStyle = '#060911'
  ctx.fillRect(0, 0, width, height)

  const cx = width / 2 + pan.value.x
  const cy = height / 2 + pan.value.y
  const z = zoom.value

  ctx.translate(cx, cy)
  ctx.scale(z, z)

  const focusId = hoveredNodeId.value ?? selectedNodeId.value
  const connectedIds = new Set<number>()
  if (focusId !== null) {
    connectedIds.add(focusId)
    for (const l of activeLinks.value) {
      if (l.source === focusId) connectedIds.add(l.target)
      else if (l.target === focusId) connectedIds.add(l.source)
    }
  }

  // 1. Draw Links
  ctx.lineWidth = Math.max(0.6, 0.9 / Math.sqrt(z))
  for (const link of activeLinks.value) {
    const src = simNodeMap.get(link.source)
    const tgt = simNodeMap.get(link.target)
    if (!src || !tgt) continue

    const isHighlighted =
      focusId !== null && (link.source === focusId || link.target === focusId)
    const isDimmed = focusId !== null && !isHighlighted

    ctx.strokeStyle = LINK_COLORS[link.type]
    ctx.globalAlpha = isHighlighted ? 0.72 : isDimmed ? 0.05 : 0.22
    ctx.beginPath()
    ctx.moveTo(src.x, src.y)
    ctx.lineTo(tgt.x, tgt.y)
    ctx.stroke()
  }

  // 2. Draw Nodes
  for (const s of simNodes) {
    const isFocused = s.id === focusId
    const isNeighbor = focusId !== null && connectedIds.has(s.id)
    const isDimmed = focusId !== null && !isFocused && !isNeighbor

    ctx.globalAlpha = isDimmed ? 0.22 : 1
    if (isFocused) {
      ctx.beginPath()
      ctx.arc(s.x, s.y, s.radius + 5, 0, Math.PI * 2)
      ctx.fillStyle = s.color
      ctx.globalAlpha = 0.22
      ctx.fill()
      ctx.globalAlpha = 1
    }

    ctx.beginPath()
    ctx.arc(s.x, s.y, isFocused ? s.radius * 1.25 : s.radius, 0, Math.PI * 2)
    ctx.fillStyle = s.color
    ctx.fill()

    if (s.id === selectedNodeId.value) {
      ctx.lineWidth = 1.6 / z
      ctx.strokeStyle = '#ffffff'
      ctx.stroke()
    }
  }

  // 3. Draw Sparse Labels (focused + top degree nodes spaced out)
  let renderedLabels = 0
  if (z >= 0.4) {
    const sortedByImportance = [...simNodes].sort((a, b) => {
      if (a.id === focusId) return -1
      if (b.id === focusId) return 1
      return b.degree - a.degree
    })
    const labelLimit = z >= 1.1 ? 28 : 14
    const occupied: { x: number; y: number }[] = []
    ctx.font = `${Math.max(9, Math.round(11 / Math.max(0.6, z)))}px ui-sans-serif, system-ui, sans-serif`
    ctx.textBaseline = 'middle'

    for (const s of sortedByImportance) {
      if (renderedLabels >= labelLimit && s.id !== focusId) break
      const screenX = s.x * z + cx
      const screenY = s.y * z + cy
      if (screenX < 20 || screenX > width - 120 || screenY < 30 || screenY > height - 30) {
        continue
      }
      const overlaps = occupied.some(
        (p) => Math.abs(p.x - screenX) < 125 && Math.abs(p.y - screenY) < 22,
      )
      if (overlaps && s.id !== focusId) continue

      occupied.push({ x: screenX, y: screenY })
      const text =
        s.node.content.length > 34
          ? `${s.node.content.slice(0, 34).trim()}...`
          : s.node.content
      ctx.globalAlpha = s.id === focusId ? 0.96 : 0.46
      ctx.fillStyle = s.id === focusId ? '#f8fafc' : '#94a3b8'
      ctx.fillText(text, s.x + s.radius + 5, s.y)
      renderedLabels += 1
    }
  }
  labelCount.value = renderedLabels
  ctx.restore()
}

function renderLoop() {
  stepPhysics()
  drawCanvas()
  animFrameId = requestAnimationFrame(renderLoop)
}

function screenToWorld(clientX: number, clientY: number): { x: number; y: number } {
  const container = containerRef.value
  if (!container) return { x: 0, y: 0 }
  const rect = container.getBoundingClientRect()
  const sx = clientX - rect.left
  const sy = clientY - rect.top
  const worldX = (sx - (rect.width / 2 + pan.value.x)) / zoom.value
  const worldY = (sy - (rect.height / 2 + pan.value.y)) / zoom.value
  return { x: worldX, y: worldY }
}

function hitTestNode(worldX: number, worldY: number): SimNode | null {
  const hitPad = 8 / zoom.value
  for (let i = simNodes.length - 1; i >= 0; i--) {
    const s = simNodes[i]!
    const dx = worldX - s.x
    const dy = worldY - s.y
    const r = s.radius + hitPad
    if (dx * dx + dy * dy <= r * r) {
      return s
    }
  }
  return null
}

function handlePointerDown(e: PointerEvent) {
  const canvas = canvasRef.value
  if (!canvas) return
  canvas.setPointerCapture(e.pointerId)
  lastPointer.value = { x: e.clientX, y: e.clientY }
  dragMoved.value = false

  const world = screenToWorld(e.clientX, e.clientY)
  const hit = hitTestNode(world.x, world.y)
  if (hit) {
    draggingNodeId.value = hit.id
    alpha = Math.max(alpha, 0.45)
  } else {
    isPanning.value = true
  }
}

function handlePointerMove(e: PointerEvent) {
  const container = containerRef.value
  if (container) {
    const rect = container.getBoundingClientRect()
    hoverScreenPos.value = {
      x: e.clientX - rect.left,
      y: e.clientY - rect.top,
    }
  }

  const dx = e.clientX - lastPointer.value.x
  const dy = e.clientY - lastPointer.value.y
  if (Math.abs(dx) > 2 || Math.abs(dy) > 2) {
    dragMoved.value = true
  }
  lastPointer.value = { x: e.clientX, y: e.clientY }

  if (draggingNodeId.value !== null) {
    const target = simNodeMap.get(draggingNodeId.value)
    if (target) {
      target.x += dx / zoom.value
      target.y += dy / zoom.value
      alpha = Math.max(alpha, 0.35)
    }
    return
  }

  if (isPanning.value) {
    pan.value = {
      x: pan.value.x + dx,
      y: pan.value.y + dy,
    }
    return
  }

  const world = screenToWorld(e.clientX, e.clientY)
  const hit = hitTestNode(world.x, world.y)
  hoveredNodeId.value = hit ? hit.id : null
}

function handlePointerUp(e: PointerEvent) {
  const canvas = canvasRef.value
  if (canvas && canvas.hasPointerCapture(e.pointerId)) {
    canvas.releasePointerCapture(e.pointerId)
  }
  if (!dragMoved.value) {
    const world = screenToWorld(e.clientX, e.clientY)
    const hit = hitTestNode(world.x, world.y)
    selectedNodeId.value = hit ? (selectedNodeId.value === hit.id ? null : hit.id) : null
  }
  draggingNodeId.value = null
  isPanning.value = false
}

function handleWheel(e: WheelEvent) {
  e.preventDefault()
  const container = containerRef.value
  if (!container) return
  const rect = container.getBoundingClientRect()
  const mx = e.clientX - rect.left - rect.width / 2
  const my = e.clientY - rect.top - rect.height / 2

  const factor = e.deltaY < 0 ? 1.12 : 0.89
  const nextZoom = Math.max(0.15, Math.min(4.0, zoom.value * factor))
  const scaleRatio = nextZoom / zoom.value

  pan.value = {
    x: mx - (mx - pan.value.x) * scaleRatio,
    y: my - (my - pan.value.y) * scaleRatio,
  }
  zoom.value = nextZoom
}

async function handleShare() {
  const summary = {
    kind: props.kind,
    nodes: props.nodes.length,
    links: activeLinks.value.length,
    items: props.nodes.slice(0, 20).map((n) => ({
      id: n.id,
      content: n.content,
      tags: n.tags,
      scope: n.scope,
    })),
  }
  try {
    await navigator.clipboard.writeText(JSON.stringify(summary, null, 2))
    showToast(language('workspace.memories.share_copied'), `${props.nodes.length} nodes`)
  } catch {
    showToast(language('common.status.error'), '')
  }
}

async function toggleFullscreen() {
  const el = containerRef.value
  if (!el) return
  if (document.fullscreenElement === el) {
    await document.exitFullscreen()
    isFullscreen.value = false
  } else if (el.requestFullscreen) {
    await el.requestFullscreen()
    isFullscreen.value = true
  } else {
    isFullscreen.value = !isFullscreen.value
  }
}

function formatDate(raw: string): string {
  if (!raw) return '-'
  const d = new Date(raw)
  return Number.isNaN(d.getTime()) ? raw.slice(0, 10) : d.toISOString().slice(0, 10)
}

watch(
  () => [props.nodes, props.colorBy, props.kind],
  () => {
    rebuildSimulation(false)
  },
  { immediate: true },
)

watch(
  () => props.groupByScope,
  () => {
    alpha = 0.85
  },
)

onMounted(() => {
  animFrameId = requestAnimationFrame(renderLoop)
  if (containerRef.value && typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => drawCanvas())
    resizeObserver.observe(containerRef.value)
  }
})

onBeforeUnmount(() => {
  if (animFrameId) cancelAnimationFrame(animFrameId)
  resizeObserver?.disconnect()
})
</script>

<template>
  <div
    ref="containerRef"
    class="relative flex h-[540px] w-full flex-col overflow-hidden rounded-2xl border border-slate-800 bg-[#060911] select-none"
    :class="isFullscreen ? 'fixed inset-0 z-[95] h-screen rounded-none' : ''"
  >
    <canvas
      ref="canvasRef"
      class="h-full w-full cursor-grab active:cursor-grabbing"
      :class="hoveredNodeId !== null ? 'cursor-pointer' : ''"
      @pointerdown="handlePointerDown"
      @pointermove="handlePointerMove"
      @pointerup="handlePointerUp"
      @pointerleave="hoveredNodeId = null"
      @wheel="handleWheel"
    />

    <!-- Top-Left Interactive Hint + Recency Legend -->
    <div class="pointer-events-none absolute top-3.5 left-4 z-10 space-y-2.5">
      <p class="font-mono text-[11px] text-slate-400">
        {{ language('workspace.memories.graph_controls_hint') }}
      </p>

      <div class="space-y-1">
        <p class="font-mono text-[10px] font-semibold tracking-wider text-slate-400 uppercase">
          {{ language('workspace.memories.recency_label') }} ·
          {{
            colorBy === 'occurred'
              ? language('workspace.memories.color_by_occurred')
              : colorBy === 'tags'
                ? language('workspace.memories.color_by_tags')
                : language('workspace.memories.color_by_mentioned')
          }}
        </p>
        <div
          class="h-1.5 w-36 rounded-full"
          style="background: linear-gradient(90deg, #6366f1 0%, #38bdf8 50%, #f97316 100%)"
        />
        <div v-if="dateRange.min" class="flex justify-between font-mono text-[10px] text-slate-400">
          <span>{{ dateRange.min }}</span>
          <span>{{ dateRange.max }}</span>
        </div>
      </div>

      <div v-if="kind === 'observation'" class="space-y-1 pt-0.5">
        <p class="font-mono text-[10px] font-semibold tracking-wider text-slate-400 uppercase">
          {{ language('workspace.memories.source_facts_label') }}
        </p>
        <div class="flex items-center gap-2 font-mono text-[10px] text-slate-400">
          <span>{{ language('workspace.memories.few_label') }}</span>
          <span class="size-1 rounded-full bg-slate-300" />
          <span class="size-1.5 rounded-full bg-slate-300" />
          <span class="size-2.5 rounded-full bg-slate-200" />
          <span>{{ language('workspace.memories.many_label') }}</span>
        </div>
      </div>
    </div>

    <!-- Top-Right Action Controls -->
    <div class="absolute top-3.5 right-4 z-10 flex items-center gap-1.5">
      <button
        type="button"
        :title="language('workspace.memories.share_graph')"
        class="inline-flex items-center gap-1.5 rounded-lg border border-slate-700/90 bg-[#0d1322] px-2.5 py-1.5 text-[11px] font-semibold text-slate-300 transition hover:border-slate-500 hover:text-white"
        @click="handleShare"
      >
        <ShareIcon class="size-3.5" />
        <span>{{ language('workspace.memories.share_graph') }}</span>
      </button>

      <button
        type="button"
        :title="paused ? language('workspace.memories.resume_graph') : language('workspace.memories.pause_graph')"
        class="inline-flex items-center gap-1.5 rounded-lg border border-slate-700/90 bg-[#0d1322] px-2.5 py-1.5 text-[11px] font-semibold text-slate-300 transition hover:border-slate-500 hover:text-white"
        @click="paused = !paused"
      >
        <PlayIcon v-if="paused" class="size-3.5" />
        <PauseIcon v-else class="size-3.5" />
        <span>
          {{ paused ? language('workspace.memories.resume_graph') : language('workspace.memories.pause_graph') }}
        </span>
      </button>

      <button
        type="button"
        :title="language('workspace.memories.fullscreen_graph')"
        class="inline-flex items-center gap-1.5 rounded-lg border border-slate-700/90 bg-[#0d1322] px-2.5 py-1.5 text-[11px] font-semibold text-slate-300 transition hover:border-slate-500 hover:text-white"
        @click="toggleFullscreen"
      >
        <CompressIcon v-if="isFullscreen" class="size-3.5" />
        <ExpandIcon v-else class="size-3.5" />
        <span>{{ language('workspace.memories.fullscreen_graph') }}</span>
      </button>
    </div>

    <!-- Floating Hover Tooltip -->
    <div
      v-if="hoveredNode && hoveredNode.id !== selectedNodeId"
      class="pointer-events-none absolute z-20 max-w-xs rounded-xl border border-slate-700 bg-[#0d1322] px-3 py-2 text-xs text-slate-100 shadow-lg"
      :style="{
        left: `${Math.min(Math.max(12, hoverScreenPos.x + 14), 560)}px`,
        top: `${Math.max(54, hoverScreenPos.y - 12)}px`,
      }"
    >
      <p class="line-clamp-3 leading-relaxed">{{ hoveredNode.content }}</p>
      <div class="mt-1.5 flex flex-wrap items-center gap-1.5 font-mono text-[10px] text-slate-400">
        <span>{{ formatDate(hoveredNode.mentioned_at) }}</span>
        <span v-if="hoveredNode.scope">· {{ hoveredNode.scope }}</span>
        <span v-if="hoveredNode.tags.length">· {{ hoveredNode.tags.join(', ') }}</span>
      </div>
    </div>

    <!-- Selected Node Inspector Drawer -->
    <div
      v-if="selectedNode"
      class="absolute right-4 bottom-12 z-20 max-h-72 w-80 overflow-y-auto rounded-2xl border border-slate-700 bg-[#0d1322] p-5 text-xs text-slate-100 shadow-xl"
    >
      <div class="flex items-start justify-between gap-2">
        <div class="flex flex-wrap items-center gap-1.5">
          <span class="rounded border border-slate-700 bg-slate-800 px-1.5 py-0.5 font-mono text-[10px] text-slate-300">
            {{ selectedNode.kind }}
          </span>
          <span
            v-if="selectedNode.scope"
            class="rounded border border-slate-700 bg-slate-800 px-1.5 py-0.5 font-mono text-[10px] text-slate-300"
          >
            {{ selectedNode.scope }}
          </span>
        </div>
        <div class="flex items-center gap-1">
          <button
            type="button"
            :title="language('common.action.delete')"
            class="rounded-lg p-1 text-slate-400 transition hover:bg-red-950/50 hover:text-red-400"
            @click="emit('deleteNode', selectedNode)"
          >
            <TrashIcon class="size-3.5" />
          </button>
          <button
            type="button"
            :title="language('common.action.close')"
            class="rounded-lg p-1 text-slate-400 transition hover:bg-slate-800 hover:text-white"
            @click="selectedNodeId = null"
          >
            <CloseIcon class="size-3.5" />
          </button>
        </div>
      </div>

      <p class="mt-2.5 leading-relaxed text-slate-100">
        {{ selectedNode.content }}
      </p>

      <div v-if="selectedNode.context" class="mt-2 text-[11px] text-slate-400">
        {{ selectedNode.context }}
      </div>

      <div class="mt-3 space-y-1 font-mono text-[10px] text-slate-400">
        <div>{{ language('workspace.memories.color_by_mentioned') }}: {{ formatDate(selectedNode.mentioned_at) }}</div>
        <div>{{ language('workspace.memories.color_by_occurred') }}: {{ formatDate(selectedNode.occurred_at) }}</div>
        <div v-if="selectedNode.entities.length">
          {{ language('workspace.memories.link_entity') }}: {{ selectedNode.entities.join(', ') }}
        </div>
        <div v-if="selectedNode.tags.length">
          {{ language('workspace.memories.color_by_tags') }}: {{ selectedNode.tags.join(', ') }}
        </div>
      </div>

      <div v-if="selectedConnections.length" class="mt-3 border-t border-slate-800 pt-2.5">
        <p class="mb-1.5 font-mono text-[10px] font-bold text-slate-400 uppercase">
          {{ language('workspace.memories.connected_links') }} ({{ selectedConnections.length }})
        </p>
        <div class="space-y-1">
          <button
            v-for="(conn, idx) in selectedConnections"
            :key="`${conn.node.id}-${conn.type}-${idx}`"
            type="button"
            class="flex w-full items-center gap-2 rounded-lg px-2 py-1 text-start text-[11px] text-slate-300 transition hover:bg-slate-800"
            @click="selectedNodeId = conn.node.id"
          >
            <span
              class="size-2 shrink-0 rounded-full"
              :style="{ backgroundColor: LINK_COLORS[conn.type] }"
            />
            <span class="truncate">{{ conn.node.content }}</span>
          </button>
        </div>
      </div>
    </div>

    <!-- Bottom Telemetry + Interactive Link Filter Pills -->
    <div class="pointer-events-none absolute inset-x-4 bottom-3 z-10 flex flex-wrap items-center justify-between gap-2">
      <p class="font-mono text-[11px] text-slate-400">
        {{ totalCount }} {{ language('workspace.memories.telemetry_memories') }} ·
        {{ nodes.length }} {{ language('workspace.memories.telemetry_visible') }} ·
        {{ labelCount }} {{ language('workspace.memories.telemetry_labels') }} ·
        {{ activeLinks.length }} {{ language('workspace.memories.telemetry_links') }} ·
        zoom {{ zoom.toFixed(2) }}x
      </p>

      <div class="pointer-events-auto flex items-center gap-3">
        <button
          v-for="lType in (['semantic', 'temporal', 'entity', 'causal'] as const)"
          :key="lType"
          type="button"
          class="inline-flex items-center gap-1.5 font-mono text-[11px] transition"
          :class="enabledLinks[lType] ? 'text-slate-200' : 'text-slate-600 line-through'"
          @click="emit('toggleLink', lType)"
        >
          <span
            class="size-2 rounded-full"
            :style="{ backgroundColor: LINK_COLORS[lType], opacity: enabledLinks[lType] ? 1 : 0.35 }"
          />
          <span>{{ lType }}</span>
        </button>
      </div>
    </div>
  </div>
</template>
