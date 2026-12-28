import type { RouteRecordRaw } from 'vue-router'

export const agentsRoutes: RouteRecordRaw[] = [
  {
    path: '/agents',
    name: 'agents',
    component: () => import('@/views/agents/AgentsView.vue'),
  },
]
