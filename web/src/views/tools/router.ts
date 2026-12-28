import type { RouteRecordRaw } from 'vue-router'

export const toolsRoutes: RouteRecordRaw[] = [
  {
    path: '/tools-skills',
    name: 'tools-skills',
    component: () => import('@/views/tools/ToolsSkillsView.vue'),
  },
]
