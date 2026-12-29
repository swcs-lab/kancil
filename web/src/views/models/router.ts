import type { RouteRecordRaw } from 'vue-router'

export const modelsRoutes: RouteRecordRaw[] = [
  {
    path: '/models',
    name: 'models',
    component: () => import('@/views/models/ModelsView.vue'),
  },
]
