<!-- view/panel/board/Connect.vue -->
<template>
    <div class="form">
        <Field>
            <template #prefix>面板类型</template>
            <Select v-model:value="form.Type" :items="boardTypes" />
        </Field>
        <Field v-if="form.Type === 'V2Board'">
            <template #prefix>节点协议</template>
            <Select v-model:value="form.Protocol" :items="protocols" />
        </Field>
        <Field>
            <template #prefix>面板地址</template>
            <Input v-model:value="form.Host" placeholder="https://example.com" autocomplete="off" />
        </Field>
        <Field>
            <template #prefix>节点 ID</template>
            <Input v-model:value="form.NodeID" type="number" :min="0" />
        </Field>
        <Field>
            <template #prefix>通讯密钥</template>
            <Input v-model:value="form.Key" autocomplete="off" />
        </Field>
    </div>
</template>

<script setup lang="ts">
import Field from '@/component/layout/Field.vue'
import Input from '@/component/widget/Input.vue'
import Select from '@/component/widget/Select.vue'
import { boardTypes, connectBoard } from '@/api/board'
import { toast } from '@/composable/toast'

const protocols = [
    { label: 'VLESS', value: 'vless' },
    { label: 'VMess', value: 'vmess' },
    { label: 'Trojan', value: 'trojan' },
    { label: 'Hysteria2', value: 'hysteria' },
    { label: 'TUIC', value: 'tuic' },
    { label: 'AnyTLS', value: 'anytls' },
]

const form = ref({
    Type: 'SLINX',
    Protocol: 'vless',
    Host: '',
    NodeID: '0',
    Key: '',
})

// 成功返回 true，失败返回 false（弹窗保持打开）；对接会连面板拉取信息并建好入站，检查都在后端
async function submit(): Promise<boolean> {
    try {
        await connectBoard({ ...form.value, NodeID: Number(form.value.NodeID) })
    } catch (err) {
        toast.failure((err as { error?: string })?.error || '对接失败')

        return false
    }

    toast.success('对接成功')

    return true
}

defineExpose({ submit })
</script>

<style scoped>
.form {
    display: flex;
    flex-direction: column;
    gap: 10px;
    width: 100%;
    text-align: left;

    :deep(.prefix) {
        flex-basis: 100px;
    }
}
</style>
