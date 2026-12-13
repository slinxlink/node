// composable/coreVersion.ts
import CoreVersion from '@/component/module/CoreVersion.vue'
import { switchCore } from '@/api/core'
import { modal } from '@/composable/modal'
import { toast } from '@/composable/toast'
import { CORE_LIMIT, coreReady, waitRestart } from '@/composable/restart'

// 弹出版本列表并切换核心，切换成功后调 done 刷新页面
export function openCoreVersions(current: string | undefined, done: () => Promise<unknown>) {
    modal.show({
        title: '切换核心版本',
        component: CoreVersion,
        props: { current },
        onConfirm: async ({ picked }) => {
            if (!picked) return false

            toast.loading('切换中...')
            try {
                const { restart } = await switchCore(picked)
                if (restart) await waitRestart(coreReady, CORE_LIMIT)
            } catch (err) {
                toast.failure((err as { error?: string })?.error || '切换失败')

                return false
            }
            await done()
            toast.success('切换成功')
        },
    })
}
