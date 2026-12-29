import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { setupService, type ImportedItem, type SetupStatus } from '@/services/setup.service'
import { SUPPORTED_LANGUAGES, useLanguageStore, type LanguageCode } from '@/stores/languageStore'

export const useSetupStore = defineStore('setup', () => {
  const status = ref<SetupStatus | null>(null)
  const installedSkills = ref<ImportedItem[]>([])
  const loading = ref(true)
  const showSplash = ref(true)
  const exitingSplash = ref(false)
  const unlocked = ref(false)
  const errorMessage = ref('')

  const initialized = computed(() => status.value?.initialized ?? false)
  const passwordRequired = computed(() => status.value?.password_required ?? false)
  const needsUnlock = computed(() => initialized.value && passwordRequired.value && !unlocked.value)

  function syncLanguageFromStatus(st: SetupStatus | null | undefined) {
    const lang = st?.default_language
    if (lang && SUPPORTED_LANGUAGES.includes(lang as LanguageCode)) {
      const { setLanguage } = useLanguageStore()
      setLanguage(lang as LanguageCode)
    }
  }

  async function initBoot() {
    loading.value = true
    showSplash.value = true
    exitingSplash.value = false
    errorMessage.value = ''

    const minSplashDelay = new Promise((resolve) => setTimeout(resolve, 1100))

    try {
      const [fetched] = await Promise.all([setupService.getStatus(), minSplashDelay])
      status.value = fetched
      syncLanguageFromStatus(fetched)
      if (!fetched.password_required) {
        unlocked.value = true
      } else if (
        typeof sessionStorage !== 'undefined' &&
        sessionStorage.getItem('kancil_unlocked') === '1'
      ) {
        unlocked.value = true
      }
    } catch {
      await minSplashDelay
      status.value = {
        initialized: false,
        password_required: false,
        imported_count: 0,
      }
    } finally {
      loading.value = false
      exitingSplash.value = true
    }
  }

  function finishSplashExit() {
    showSplash.value = false
    exitingSplash.value = false
  }

  function markCompleted(nextStatus: SetupStatus) {
    status.value = nextStatus
    syncLanguageFromStatus(nextStatus)
    unlocked.value = true
    if (nextStatus.password_required && typeof sessionStorage !== 'undefined') {
      sessionStorage.setItem('kancil_unlocked', '1')
    }
  }

  async function submitUnlock(password: string): Promise<boolean> {
    errorMessage.value = ''
    const { language } = useLanguageStore()
    try {
      const ok = await setupService.unlock(password)
      if (ok) {
        unlocked.value = true
        if (typeof sessionStorage !== 'undefined') {
          sessionStorage.setItem('kancil_unlocked', '1')
        }
        return true
      }
      errorMessage.value = language('chat.unlock.invalid_password')
      return false
    } catch {
      errorMessage.value = language('chat.unlock.invalid_password')
      return false
    }
  }

  async function loadInstalledSkills() {
    try {
      installedSkills.value = await setupService.listInstalledSkills()
    } catch {
      installedSkills.value = status.value?.imported_items ?? []
    }
  }

  return {
    status,
    installedSkills,
    loading,
    showSplash,
    exitingSplash,
    unlocked,
    errorMessage,
    initialized,
    passwordRequired,
    needsUnlock,
    initBoot,
    finishSplashExit,
    markCompleted,
    submitUnlock,
    loadInstalledSkills,
  }
})
