import type { RouteRecordRaw } from 'vue-router'
import MemoriesView from '@/views/memories/MemoriesView.vue'

export const memoriesRoutes: RouteRecordRaw[] = [
  {
    path: '/memories',
    name: 'memories',
    component: MemoriesView,
  },
]
