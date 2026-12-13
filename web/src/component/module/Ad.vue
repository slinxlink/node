<template>
    <Anchor v-if="ad.title" class="ad" :href="ad.link || undefined" target="_blank" rel="noopener">
        <div class="head">
            <div class="logo" :class="{ hide: !ad.logo || failed }">
                <Image v-if="ad.logo" :src="ad.logo" referrerpolicy="no-referrer" @error="failed = true" />
            </div>
            <hgroup>
                <h1>{{ ad.title }}</h1>
                <h2 v-if="ad.subtitle">{{ ad.subtitle }}</h2>
            </hgroup>
            <span v-if="ad.link && !ad.content" class="more">
                了解详情
                <Icon name="open_in_new" />
            </span>
        </div>
        <template v-if="ad.content">
            <Divider />
            <p>{{ ad.content }}</p>
        </template>
        <span v-if="ad.link && ad.content" class="more">
            了解详情
            <Icon name="open_in_new" />
        </span>
    </Anchor>
</template>

<script setup lang="ts">
import Anchor from '@/component/widget/Anchor.vue'
import Divider from '@/component/layout/Divider.vue'
import Icon from '@/component/widget/Icon.vue'
import Image from '@/component/widget/Image.vue'
import { getAd } from '@/api/ad'

const ad = ref({ title: '', subtitle: '', content: '', link: '', logo: '' })
const failed = ref(false)

onMounted(async () => {
    ad.value = await getAd()
})
</script>

<style scoped>
/* 外围是 Anchor，这里把它改成卡片：背景不随状态变，悬停和按下只改边框颜色，里面的排版自己管 */
.ad {
    flex-direction: column;
    align-items: stretch;
    justify-content: flex-start;
    gap: 10px;
    padding: 9px; /* 加上 1px 边框是 10px */
    border: 1px solid var(--background-100);
    border-radius: 20px;
    background-color: var(--background-300);
    box-shadow: var(--shadow);
    text-align: left;
    transition: border-color 0.3s;

    &:hover,
    &:focus-visible {
        border-color: var(--primary-200);
        background-color: var(--background-300);
    }

    &:active {
        border-color: var(--primary-400);
        background-color: var(--background-300);
    }

    .head {
        display: flex;
        align-items: center;

        .logo {
            flex-shrink: 0;
            width: 30px;
            margin-right: 10px;
            overflow: hidden;
            transition:
                width 0.3s,
                margin-right 0.3s;

            &.hide {
                width: 0;
                margin-right: 0;
            }

            img {
                display: block;
                width: 30px;
                height: 30px;
                border-radius: 22%;
            }
        }

        hgroup {
            display: flex;
            flex: 1;
            flex-direction: column;
            min-width: 0;
            margin-right: 10px;

            h1 {
                color: var(--text-100);
                font-size: 14px;
            }

            h2 {
                color: var(--text-300);
                font-size: 12px;
                font-weight: normal;
            }
        }
    }

    p {
        color: var(--text-300);
        font-size: 12px;
        line-height: 1.5;
        white-space: pre-line;
    }

    .more {
        display: flex;
        flex-shrink: 0;
        align-items: center;
        gap: 5px;
        color: var(--primary-100);
        font-size: 12px;

        .icon {
            font-size: 12px;
        }
    }
}
</style>
