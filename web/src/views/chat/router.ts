import type { RouteRecordRaw } from 'vue-router'

export const chatRoutes: RouteRecordRaw[] = [
  {
    path: '/',
    name: 'home',
    component: () => import('@/views/chat/ChatView.vue'),
  },
  {
    path: '/project/:projectId',
    name: 'project',
    component: () => import('@/views/chat/ChatView.vue'),
  },
]
