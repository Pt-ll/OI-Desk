import { PluginStorageGet, PluginStorageSet } from '../../wailsjs/go/main/App'

export interface PluginMessage { id?: string; type: 'hello' | 'ready' | 'request' | 'response' | 'cancel'; nonce?: string; pluginId?: string; method?: string; payload?: unknown; success?: boolean; data?: unknown; error?: { code: string; message: string } }
export interface PluginSession { pluginId: string; port: MessagePort; dispose(): void; request<T>(method: string, payload?: unknown): Promise<T> }

const allowedMethods = new Set(['storage.get', 'storage.set'])

export function createPluginSession(frame: HTMLIFrameElement, pluginId: string, permissions: string[], timeoutMs = 5000): Promise<PluginSession> {
  return new Promise((resolve, reject) => {
    const nonce = crypto.randomUUID()
    const channel = new MessageChannel()
    const pending = new Map<string, { resolve: (value: unknown) => void; reject: (error: Error) => void; timer: number }>()
    let closed = false
    const dispose = () => { closed = true; for (const item of pending.values()) { clearTimeout(item.timer); item.reject(new Error('plugin session closed')) }; pending.clear(); channel.port1.close() }
    const rejectSession = (error: Error) => { dispose(); reject(error) }
    channel.port1.onmessage = async ({ data }: MessageEvent<PluginMessage>) => {
      if (data.type === 'hello') {
        if (data.nonce !== nonce || data.pluginId !== pluginId) return rejectSession(new Error('invalid plugin handshake'))
        channel.port1.postMessage({ type: 'ready', pluginId })
        resolve({ pluginId, port: channel.port1, dispose, request: async <T>(method: string, payload?: unknown) => {
          if (closed) throw new Error('plugin session closed')
          if (!allowedMethods.has(method)) throw new Error('plugin method denied')
          if (method.startsWith('storage.') && !permissions.includes('storage')) throw new Error('storage permission denied')
          const id = crypto.randomUUID()
          const result = new Promise<T>((done, fail) => { const timer = window.setTimeout(() => { pending.delete(id); fail(new Error('plugin request timed out')) }, timeoutMs); pending.set(id, { resolve: done as (value: unknown) => void, reject: fail, timer }) })
          channel.port1.postMessage({ id, type: 'request', method, payload })
          return result
        } })
        return
      }
      if (data.type === 'request' && data.id && data.method) {
        if (!allowedMethods.has(data.method) || (data.method.startsWith('storage.') && !permissions.includes('storage'))) {
          channel.port1.postMessage({ id: data.id, type: 'response', success: false, error: { code: 'PERMISSION_DENIED', message: 'plugin permission denied' } })
          return
        }
        try {
          const payload = (data.payload ?? {}) as { key?: string; value?: string }
          const result = data.method === 'storage.get'
            ? await callPluginStorageGet(pluginId, payload.key ?? '')
            : await callPluginStorageSet(pluginId, payload.key ?? '', payload.value ?? '')
          channel.port1.postMessage({ id: data.id, type: 'response', success: true, data: result })
        } catch (error) {
          channel.port1.postMessage({ id: data.id, type: 'response', success: false, error: { code: 'API_ERROR', message: error instanceof Error ? error.message : 'plugin API failed' } })
        }
        return
      }
      if (data.type !== 'response' || !data.id) return
      const item = pending.get(data.id); if (!item) return
      clearTimeout(item.timer); pending.delete(data.id)
      if (data.success) item.resolve(data.data); else item.reject(new Error(data.error?.message ?? 'plugin request failed'))
    }
    channel.port1.start()
    frame.addEventListener('load', () => frame.contentWindow?.postMessage({ type: 'init', nonce, pluginId }, '*', [channel.port2]), { once: true })
    frame.src = frame.src || '/phase0/plugin.html'
    window.setTimeout(() => { if (!closed) rejectSession(new Error('plugin handshake timed out')) }, timeoutMs)
  })
}

export async function callPluginStorageGet(pluginID: string, key: string): Promise<string> { return PluginStorageGet(pluginID, key) }
export async function callPluginStorageSet(pluginID: string, key: string, value: string): Promise<void> { return PluginStorageSet(pluginID, key, value) }
