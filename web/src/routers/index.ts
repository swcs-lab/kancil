import { createRouter, createWebHistory } from 'vue-router'
import { chatRoutes } from '@/views/chat/router'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [...chatRoutes],
})

export default router
