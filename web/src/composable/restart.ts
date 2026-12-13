// composable/restart.ts
import { toast } from '@/composable/toast'
import { request } from '@/util/request'

const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms))

// 重启中的请求可能一直挂着，探测要带超时
const probe = (url: string) => request(url, { signal: AbortSignal.timeout(2000) })

export const CORE_LIMIT = 3000
export const PANEL_LIMIT = 10_000

export const coreReady = async () => (await probe('/api/core/status')).status === 'running'

export const panelReady = (version: string) => async () =>
    (await probe('/api/update/version')).version === version

// 等重启完成；超过 limit 毫秒还没好就直接刷新页面
export async function waitRestart(ready: () => Promise<boolean>, limit: number) {
    toast.loading('重启中...')
    const deadline = Date.now() + limit

    await sleep(1500)
    while (Date.now() < deadline) {
        try {
            if (await ready()) return
        } catch {
            // 还连不上，继续等
        }
        await sleep(500)
    }

    location.reload()
    await new Promise(() => {})
}
