import { createRouter, createWebHistory } from 'vue-router'
import { agentsRoutes } from '@/views/agents/router'
import { chatRoutes } from '@/views/chat/router'
import { providersRoutes } from '@/views/providers/router'
import { settingsRoutes } from '@/views/settings/router'
import { toolsRoutes } from '@/views/tools/router'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    ...chatRoutes,
    ...agentsRoutes,
    ...toolsRoutes,
    ...providersRoutes,
    ...settingsRoutes,
  ],
})

export default router
