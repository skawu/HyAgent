import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { Snapshot, NativeBridge } from '../types'

export const useWorkbench = defineStore('workbench-ui', () => {
  const snapshot = ref<Snapshot | null>(null)
  const busy = ref(false)
  const lastError = ref('')
  const connected = computed(() => snapshot.value?.connection === 'CONNECTED')
  // Runtime currently marks generic blockers/deferred work as attention too.
  // Do not convert that into a Human 'continue' request without an explicit
  // Human-authority guard state; show other blockers as factual context only.
  const attentionRequired = computed(() => connected.value &&
    snapshot.value?.goal?.state === 'HUMAN_AUTHORITY_REQUIRED')

  function bridge(): NativeBridge | undefined {
    return window.go?.main?.Bridge
  }

  async function invoke(method: 'ChooseWorkspace' | 'Snapshot' | 'StartRuntime') {
    if (busy.value) return
    busy.value = true
    try {
      const host = bridge()
      if (!host) {
        lastError.value = 'Wails 原生通信未就绪：当前页面不是已安装的工作台'
        return
      }
      const data = await host[method]()
      snapshot.value = data
      lastError.value = ''
    } catch (error) {
      lastError.value = error instanceof Error ? error.message : String(error)
      // Transport errors do not retain stale CONNECTED truth.
      if (snapshot.value) snapshot.value = { ...snapshot.value, connection: 'DISCONNECTED' }
    } finally {
      busy.value = false
    }
  }

  const refresh = () => invoke('Snapshot')
  const choose = () => invoke('ChooseWorkspace')
  const startRuntime = () => invoke('StartRuntime')
  async function focusWork(workId: string) {
    if (busy.value) return
    busy.value = true
    try {
      const host = bridge()
      if (!host) {
        lastError.value = '原生 Runtime 桥接未就绪'
        return
      }
      snapshot.value = await host.FocusWork(workId)
      lastError.value = ''
    } catch (error) {
      lastError.value = error instanceof Error ? error.message : String(error)
      if (snapshot.value) snapshot.value = { ...snapshot.value, connection: 'DISCONNECTED' }
    } finally {
      busy.value = false
    }
  }
  return { snapshot, busy, lastError, connected, attentionRequired, refresh, choose, startRuntime, focusWork }
})
