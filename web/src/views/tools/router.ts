import type { RouteRecordRaw } from 'vue-router'
import ToolsView from '@/views/tools/ToolsView.vue'

export const toolsRoutes: RouteRecordRaw[] = [
  {
    path: '/tools',
    name: 'tools',
    component: ToolsView,
  },
]
