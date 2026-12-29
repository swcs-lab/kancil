import type { RouteRecordRaw } from 'vue-router'
import SkillsView from '@/views/skills/SkillsView.vue'

export const skillsRoutes: RouteRecordRaw[] = [
  {
    path: '/skills',
    name: 'skills',
    component: SkillsView,
  },
]
