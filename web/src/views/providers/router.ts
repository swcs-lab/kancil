import type { RouteRecordRaw } from 'vue-router'

export const providersRoutes: RouteRecordRaw[] = [
  {
    path: '/providers',
    name: 'providers',
    component: () => import('@/views/providers/ProvidersView.vue'),
  },
]
