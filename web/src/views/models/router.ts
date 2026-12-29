import type { RouteRecordRaw } from 'vue-router'

export const modelsRoutes: RouteRecordRaw[] = [
  {
    path: '/models',
    name: 'models',
    component: () => import('@/views/models/ModelsView.vue'),
  },
  {
    path: '/model/providers',
    name: 'model-providers',
    component: () => import('@/views/models/ModelsView.vue'),
  },
  {
    path: '/model/routers',
    name: 'model-routers',
    component: () => import('@/views/models/ModelsView.vue'),
  },
  {
    path: '/model/setting',
    name: 'model-setting',
    component: () => import('@/views/models/ModelsView.vue'),
  },
]
