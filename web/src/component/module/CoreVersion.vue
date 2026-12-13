<!-- component/module/CoreVersion.vue -->
<template>
    <div class="versions">
        <span v-if="!versions.length" class="tip">{{ tip }}</span>
        <Button
            v-for="v in list"
            :key="v"
            class="row"
            :class="{ picked: v === picked }"
            :disabled="v === current"
            @click="picked = v"
        >
            <span>{{ v }}</span>
            <Stamp v-if="v === current" color="green">当前</Stamp>
            <span v-else class="dot"></span>
        </Button>
    </div>
</template>

<script setup lang="ts">
import Button from '@/component/widget/Button.vue'
import Stamp from '@/component/widget/Stamp.vue'
import { getCoreVersions } from '@/api/core'

const props = defineProps<{
    current: string
}>()

const versions = ref<string[]>([])
const picked = ref('')
const tip = ref('加载中...')

// 当前版本可能不在可选列表里，按版本号插到它该在的位置
const list = computed(() => {
    if (!versions.value.length || !props.current || versions.value.includes(props.current)) return versions.value

    return [...versions.value, props.current].sort((a, b) => b.localeCompare(a, undefined, { numeric: true }))
})

onMounted(async () => {
    try {
        versions.value = (await getCoreVersions()).data
    } catch (err) {
        tip.value = (err as { error?: string })?.error || '获取版本列表失败'
    }
})

defineExpose({ picked })
</script>

<style scoped>
.versions {
    display: flex;
    flex-direction: column;
    gap: 5px;
    width: 200px;
    padding: 5px;
    border-radius: 18px;
    background-color: var(--background-200);

    .tip {
        padding: 15px;
        color: var(--text-300);
        font-size: 14px;
    }

    .row {
        justify-content: space-between;
        padding: 5px;
        border-radius: 999px;
        background-color: transparent;

        &:hover,
        &:focus-visible {
            background-color: var(--background-100);
        }

        /* 当前版本不能选，但不需要整行变灰 */
        &:disabled {
            opacity: 1;
            filter: none;
            background-color: transparent;
        }
    }

    /* 标记和圆点一样高(16px)，当前版本那行才不会比别的高 */
    .stamp {
        padding: 3px 6px;
        font-size: 10px;
    }

    /* 单选圆点：选中后中间填主题色 */
    .dot {
        width: 16px;
        height: 16px;
        border: 2px solid var(--background-100);
        border-radius: 50%;
        transition:
            border-width 0.3s,
            border-color 0.3s;
    }

    .picked .dot {
        border: 5px solid var(--primary-300);
    }

    .row:hover .dot {
        border-color: var(--text-300);
    }

    .row.picked .dot {
        border-color: var(--primary-300);
    }
}
</style>
