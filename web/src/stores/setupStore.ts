import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { setupService, type SetupStatus } from '@/services/setup.service'

export const useSetupStore = defineStore('setup', () => {
  const status = ref<SetupStatus | null>(null)
  const loading = ref(true)
  const showSplash = ref(true)
  const exitingSplash = ref(false)
  const unlocked = ref(false)
  const errorMessage = ref('')

  const initialized = computed(() => status.value?.initialized ?? false)
  const passwordRequired = computed(() => status.value?.password_required ?? false)
  const needsUnlock = computed(() => initialized.value && passwordRequired.value && !unlocked.value)

  async function initBoot() {
    loading.value = true
    showSplash.value = true
    exitingSplash.value = false
    errorMessage.value = ''

    const minSplashDelay = new Promise((resolve) => setTimeout(resolve, 1100))

    try {
      const [fetched] = await Promise.all([setupService.getStatus(), minSplashDelay])
      status.value = fetched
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
    unlocked.value = true
    if (nextStatus.password_required && typeof sessionStorage !== 'undefined') {
      sessionStorage.setItem('kancil_unlocked', '1')
    }
  }

  async function submitUnlock(password: string): Promise<boolean> {
    errorMessage.value = ''
    try {
      const ok = await setupService.unlock(password)
      if (ok) {
        unlocked.value = true
        if (typeof sessionStorage !== 'undefined') {
          sessionStorage.setItem('kancil_unlocked', '1')
        }
        return true
      }
      errorMessage.value = 'Invalid password'
      return false
    } catch {
      errorMessage.value = 'Invalid password'
      return false
    }
  }

  return {
    status,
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
  }
})
